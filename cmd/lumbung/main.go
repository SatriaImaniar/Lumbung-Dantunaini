package main

import (
	"context"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"fmt"
	"io/fs"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/satriaimaniar/lumbung/internal/auth"
	"github.com/satriaimaniar/lumbung/internal/platform/config"
	"github.com/satriaimaniar/lumbung/internal/platform/crypto"
	"github.com/satriaimaniar/lumbung/internal/platform/db"
	sqlc "github.com/satriaimaniar/lumbung/internal/platform/db/sqlc"
	"github.com/satriaimaniar/lumbung/internal/platform/logger"
	"github.com/satriaimaniar/lumbung/internal/platform/middleware"
	"github.com/satriaimaniar/lumbung/internal/platform/uuidv7"
	"github.com/satriaimaniar/lumbung/web/static"
)

func main() {
	if len(os.Args) > 1 {
		switch os.Args[1] {
		case "healthcheck":
			os.Exit(runHealthcheck())
		case "create-setup-token":
			os.Exit(runCreateSetupToken())
		case "create-admin":
			os.Exit(runCreateAdmin())
		}
	}

	cfg, err := config.Load()
	if err != nil {
		fmt.Fprintf(os.Stderr, "config error: %v\n", err)
		os.Exit(1)
	}
	log := logger.New(cfg.LogLevel, os.Stdout)

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	pool, err := db.NewPool(ctx, cfg.DatabaseURL)
	cancel()
	if err != nil {
		log.Error("database_connect_failed", slog.String("error", err.Error()))
		os.Exit(1)
	}
	defer pool.Close()

	// Bootstrap one-time setup token if no users exist yet (D-027)
	_ = db.WithTx(context.Background(), pool, func(_ pgx.Tx, q *sqlc.Queries) error {
		hasUsers, err := q.SetupHasUsers(context.Background())
		if err != nil || hasUsers {
			return err
		}
		hasTok, err := q.SetupHasActiveToken(context.Background())
		if err != nil || hasTok {
			return err
		}
		raw, err := auth.GenerateAndStoreSetupToken(pool, log)
		if err == nil {
			fmt.Printf("\n====================================================================\n")
			fmt.Printf("TOKEN SETUP AWAL (berlaku 60 menit): %s\n", raw)
			fmt.Printf("Buka /setup di browser untuk membuat akun Pemilik pertama.\n")
			fmt.Printf("====================================================================\n\n")
		}
		return nil
	})

	kr, err := crypto.NewKeyRing(cfg.EncryptionKeys, cfg.CurrentKeyVersion)
	if err != nil {
		log.Error("keyring_init_failed", slog.String("error", err.Error()))
		os.Exit(1)
	}
	hasher := auth.NewHasher()
	authHandler := auth.NewHandler(cfg, pool, hasher, kr, log)

	r := buildRouter(cfg, pool, authHandler, log)

	srv := &http.Server{
		Addr:              cfg.ListenAddr,
		Handler:           r,
		ReadHeaderTimeout: 10 * time.Second,
		ReadTimeout:       30 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	go func() {
		log.Info("server_starting",
			slog.String("listen_addr", cfg.ListenAddr),
			slog.Bool("dev_mode", cfg.DevMode),
		)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Error("server_failed", slog.String("error", err.Error()))
			os.Exit(1)
		}
	}()

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)
	<-stop

	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer shutdownCancel()
	_ = srv.Shutdown(shutdownCtx)
}

func buildRouter(cfg *config.Config, pool interface{ Ping(context.Context) error }, h *auth.Handler, log *slog.Logger) http.Handler {
	r := chi.NewRouter()

	r.Use(middleware.RequestID)
	r.Use(middleware.TrustedProxy(cfg.TrustedProxies))
	r.Use(middleware.Recover(log, h.RenderServerError))
	r.Use(middleware.Logger(log))
	r.Use(middleware.SecurityHeaders)
	r.Use(middleware.CSRF(cfg.DevMode))

	// Internal health endpoints (blocked publicly by Caddy)
	r.Get("/healthz", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ok"))
	})
	r.Get("/readyz", func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
		defer cancel()
		if err := pool.Ping(ctx); err != nil {
			http.Error(w, "db_unavailable", http.StatusServiceUnavailable)
			return
		}
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ready"))
	})

	// Embedded self-hosted static files
	staticSub, _ := fs.Sub(static.FS, ".")
	fileServer := http.FileServer(http.FS(staticSub))
	r.Handle("/static/*", http.StripPrefix("/static/", http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		w.Header().Set("Cache-Control", "public, max-age=86400")
		fileServer.ServeHTTP(w, req)
	})))

	// Public auth & setup routes
	r.Get("/login", h.GetLogin)
	r.Post("/login", h.PostLogin)
	r.Get("/setup", h.GetSetup)
	r.Post("/setup", h.PostSetup)
	r.Post("/preferences/theme", h.PostPreferenceTheme)

	if cfg.DevMode {
		r.Get("/dev/csp-test", h.GetCSPTest)
		r.Post("/dev/csp-test/ping", h.PostCSPTestPing)
	}

	// Authenticated routes
	r.Group(func(pr chi.Router) {
		pr.Use(h.RequireAuth)

		pr.Get("/", h.GetDashboard)
		pr.Post("/logout", h.PostLogout)
		pr.Post("/logout-all", h.PostLogoutAll)

		pr.Get("/account", h.GetAccount)
		pr.Post("/account/password", h.PostChangePassword)
		pr.Post("/account/2fa/setup", h.Post2FASetup)
		pr.Post("/account/2fa/confirm", h.Post2FAConfirm)
		pr.Post("/account/2fa/disable", h.Post2FADisable)

		pr.Post("/preferences/display", h.PostPreferenceDisplay)
		pr.Post("/preferences/farm", h.PostPreferenceFarm)

		pr.Group(func(or chi.Router) {
			or.Use(auth.RequirePermission(auth.PermManageUsers, h.RenderForbidden))
			or.Get("/settings/users", h.GetUsers)
			or.Post("/settings/users", h.PostCreateUser)
			or.Post("/settings/users/toggle", h.PostToggleUser)
		})
	})

	r.NotFound(h.RenderNotFound)
	return r
}

func runHealthcheck() int {
	portNum := 8080
	if raw := strings.TrimSpace(os.Getenv("APP_PORT")); raw != "" {
		if n, err := strconv.Atoi(raw); err == nil && n > 0 && n <= 65535 {
			portNum = n
		}
	}
	client := &http.Client{Timeout: 3 * time.Second}
	resp, err := client.Get(fmt.Sprintf("http://127.0.0.1:%d/readyz", portNum)) // #nosec G704 -- loopback healthcheck port tervalidasi 1..65535
	if err != nil {
		return 1
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != http.StatusOK {
		return 1
	}
	return 0
}

func runCreateSetupToken() int {
	cfg, err := config.Load()
	if err != nil {
		fmt.Fprintf(os.Stderr, "config error: %v\n", err)
		return 1
	}
	pool, err := db.NewPool(context.Background(), cfg.DatabaseURL)
	if err != nil {
		fmt.Fprintf(os.Stderr, "db error: %v\n", err)
		return 1
	}
	defer pool.Close()

	raw, err := auth.GenerateAndStoreSetupToken(pool, nil)
	if err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		return 1
	}
	fmt.Printf("TOKEN SETUP BARU (60 menit): %s\n", raw)
	return 0
}

func runCreateAdmin() int {
	cfg, err := config.Load()
	if err != nil {
		fmt.Fprintf(os.Stderr, "config error: %v\n", err)
		return 1
	}
	username := strings.TrimSpace(os.Getenv("ADMIN_USERNAME"))
	password := os.Getenv("ADMIN_PASSWORD")
	farmName := strings.TrimSpace(os.Getenv("ADMIN_FARM"))
	if username == "" {
		username = "pemilik"
	}
	if farmName == "" {
		farmName = "Kebun Utama"
	}
	if len(password) < 10 {
		fmt.Fprintln(os.Stderr, "ADMIN_PASSWORD minimal 10 karakter")
		return 1
	}

	pool, err := db.NewPool(context.Background(), cfg.DatabaseURL)
	if err != nil {
		fmt.Fprintf(os.Stderr, "db error: %v\n", err)
		return 1
	}
	defer pool.Close()

	hasher := auth.NewHasher()
	pwHash, err := hasher.Hash(context.Background(), password)
	if err != nil {
		fmt.Fprintf(os.Stderr, "hash error: %v\n", err)
		return 1
	}

	slug := strings.ToLower(strings.ReplaceAll(farmName, " ", "-")) + "-" + uuidv7.New().String()[:8]
	// Pass nil token_hash for CLI bootstrap
	var created bool
	err = db.WithTx(context.Background(), pool, func(_ pgx.Tx, q *sqlc.Queries) error {
		var qErr error
		created, qErr = q.SetupCreateInitialAdmin(context.Background(), sqlc.SetupCreateInitialAdminParams{
			UserID:        uuidv7.New(),
			Username:      username,
			DisplayName:   "Pemilik",
			PasswordHash:  pwHash,
			FarmID:        uuidv7.New(),
			FarmName:      farmName,
			FarmSlug:      slug,
			BusinessFocus: "mixed",
			MembershipID:  uuidv7.New(),
		})
		return qErr
	})
	if err != nil || !created {
		fmt.Fprintf(os.Stderr, "gagal membuat admin (mungkin user sudah ada): %v\n", err)
		return 1
	}
	_ = sha256.New()
	_ = base64.RawURLEncoding
	_ = pgtype.Timestamptz{}
	fmt.Printf("Admin '%s' dan farm '%s' berhasil dibuat.\n", username, farmName)
	return 0
}
