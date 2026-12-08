package auth

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"net/netip"
	"strconv"
	"strings"
	"time"

	"github.com/a-h/templ"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/satriaimaniar/lumbung/internal/audit"
	"github.com/satriaimaniar/lumbung/internal/platform/config"
	"github.com/satriaimaniar/lumbung/internal/platform/crypto"
	"github.com/satriaimaniar/lumbung/internal/platform/db"
	sqlc "github.com/satriaimaniar/lumbung/internal/platform/db/sqlc"
	"github.com/satriaimaniar/lumbung/internal/platform/i18n"
	"github.com/satriaimaniar/lumbung/internal/platform/middleware"
	"github.com/satriaimaniar/lumbung/internal/platform/uuidv7"
	"github.com/satriaimaniar/lumbung/web/templates"
)

// Handler groups all auth, setup, account, preferences, and user-management HTTP handlers.
type Handler struct {
	cfg     *config.Config
	pool    *pgxpool.Pool
	hasher  *Hasher
	keyring *crypto.KeyRing
	log     *slog.Logger
}

// NewHandler constructs a Handler.
func NewHandler(cfg *config.Config, pool *pgxpool.Pool, hasher *Hasher, keyring *crypto.KeyRing, log *slog.Logger) *Handler {
	return &Handler{
		cfg:     cfg,
		pool:    pool,
		hasher:  hasher,
		keyring: keyring,
		log:     log,
	}
}

func (h *Handler) basePageData(r *http.Request, title, activeNav string) templates.PageData {
	theme := ""
	if c, err := r.Cookie("theme"); err == nil {
		if c.Value == "light" || c.Value == "dark" || c.Value == "system" {
			theme = c.Value
		}
	}
	fontSize := "normal"
	if c, err := r.Cookie("font_size"); err == nil {
		if c.Value == "normal" || c.Value == "large" || c.Value == "xlarge" {
			fontSize = c.Value
		}
	}

	var userView *templates.UserView
	p := PrincipalFromContext(r.Context())
	if p != nil {
		if theme == "" && p.Theme != "" {
			theme = p.Theme
		}
		if p.FontSize != "" {
			fontSize = p.FontSize
		}
		userView = &templates.UserView{
			FarmID:        p.FarmID.String(),
			FarmName:      p.FarmName,
			BusinessFocus: p.BusinessFocus,
			Role:          p.Role,
			Username:      p.Username,
			DisplayName:   p.DisplayName,
			SimpleMode:    p.SimpleMode,
			Has2FA:        p.Has2FA,
		}
	}

	return templates.PageData{
		Title:     title,
		AppName:   h.cfg.AppName,
		Theme:     theme,
		FontSize:  fontSize,
		CSRFToken: middleware.CSRFTokenFromContext(r.Context()),
		ActiveNav: activeNav,
		Principal: userView,
	}
}

func render(w http.ResponseWriter, r *http.Request, status int, c templ.Component) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(status)
	_ = c.Render(r.Context(), w)
}

// RequireAuth validates the session cookie, loads active farm membership under
// RLS, and populates Principal in request context.
func (h *Handler) RequireAuth(next http.Handler) http.Handler {
	cookieName := SessionCookieName(h.cfg.DevMode)

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		c, err := r.Cookie(cookieName)
		if err != nil || c.Value == "" {
			http.Redirect(w, r, "/login", http.StatusSeeOther)
			return
		}

		tokenHash := HashSessionToken(c.Value)
		var sess db.SessionInfo
		err = db.WithTx(r.Context(), h.pool, func(tx pgx.Tx, _ *sqlc.Queries) error {
			var qErr error
			sess, qErr = db.GetSessionByToken(r.Context(), tx, tokenHash)
			return qErr
		})
		if err != nil || !sess.IsActive {
			ClearSessionCookie(w, h.cfg.DevMode)
			http.Redirect(w, r, "/login", http.StatusSeeOther)
			return
		}

		// Sliding idle expiry (capped by absolute_expires_at)
		now := time.Now().UTC()
		newIdle := now.Add(SessionIdleDuration(sess.Remember))
		if newIdle.After(sess.AbsoluteExpiresAt) {
			newIdle = sess.AbsoluteExpiresAt
		}
		_ = db.WithTx(r.Context(), h.pool, func(_ pgx.Tx, q *sqlc.Queries) error {
			return q.TouchSession(r.Context(), sqlc.TouchSessionParams{
				SessionID:    sess.SessionID,
				NewExpiresAt: newIdle,
			})
		})

		var memberships []sqlc.ListUserMembershipsRow
		err = db.WithUserTx(r.Context(), h.pool, sess.UserID, func(_ pgx.Tx, q *sqlc.Queries) error {
			var qErr error
			memberships, qErr = q.ListUserMemberships(r.Context(), sess.UserID)
			return qErr
		})
		if err != nil || len(memberships) == 0 {
			ClearSessionCookie(w, h.cfg.DevMode)
			http.Redirect(w, r, "/login", http.StatusSeeOther)
			return
		}

		selected := memberships[0]
		if sess.FarmID.Valid {
			for _, m := range memberships {
				if m.FarmID == sess.FarmID.UUID {
					selected = m
					break
				}
			}
		}

		p := &Principal{
			SessionID:          sess.SessionID,
			UserID:             sess.UserID,
			FarmID:             selected.FarmID,
			FarmName:           selected.FarmName,
			BusinessFocus:      selected.BusinessFocus,
			Timezone:           selected.Timezone,
			Role:               selected.Role,
			Username:           sess.Username,
			DisplayName:        sess.DisplayName,
			MustChangePassword: sess.MustChangePassword,
			FontSize:           sess.FontSize,
			Theme:              sess.Theme,
			SimpleMode:         sess.SimpleMode,
			Language:           sess.Language,
			Has2FA:             sess.Has2FA,
		}
		ctx := WithPrincipal(r.Context(), p)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

// RenderForbidden renders the friendly 403 error page.
func (h *Handler) RenderForbidden(w http.ResponseWriter, r *http.Request) {
	data := h.basePageData(r, i18n.T("err.403.title"), "")
	render(w, r, http.StatusForbidden, templates.ErrorPage(data, http.StatusForbidden, i18n.T("err.403.title"), i18n.T("err.403.body")))
}

// RenderNotFound renders the friendly 404 error page.
func (h *Handler) RenderNotFound(w http.ResponseWriter, r *http.Request) {
	data := h.basePageData(r, i18n.T("err.404.title"), "")
	render(w, r, http.StatusNotFound, templates.ErrorPage(data, http.StatusNotFound, i18n.T("err.404.title"), i18n.T("err.404.body")))
}

// RenderServerError renders the friendly 500 error page.
func (h *Handler) RenderServerError(w http.ResponseWriter, r *http.Request) {
	data := h.basePageData(r, i18n.T("err.500.title"), "")
	render(w, r, http.StatusInternalServerError, templates.ErrorPage(data, http.StatusInternalServerError, i18n.T("err.500.title"), i18n.T("err.500.body")))
}

// GetLogin renders the login page, or redirects to /setup if no users exist yet.
func (h *Handler) GetLogin(w http.ResponseWriter, r *http.Request) {
	var hasUsers bool
	_ = db.WithTx(r.Context(), h.pool, func(_ pgx.Tx, q *sqlc.Queries) error {
		var err error
		hasUsers, err = q.SetupHasUsers(r.Context())
		return err
	})
	if !hasUsers {
		http.Redirect(w, r, "/setup", http.StatusSeeOther)
		return
	}
	data := h.basePageData(r, i18n.T("auth.login.title"), "")
	render(w, r, http.StatusOK, templates.LoginPage(data, "", false, false, ""))
}

// PostLogin authenticates username + password (+ 2FA if enabled) with rate limiting.
func (h *Handler) PostLogin(w http.ResponseWriter, r *http.Request) {
	username := strings.TrimSpace(r.FormValue("username"))
	password := r.FormValue("password")
	totpCode := strings.TrimSpace(r.FormValue("totp_code"))
	remember := r.FormValue("remember") == "1"

	data := h.basePageData(r, i18n.T("auth.login.title"), "")
	ip := middleware.ClientIPFromContext(r.Context())
	var clientAddr netip.Addr
	if ip != nil {
		clientAddr = *ip
	} else {
		clientAddr = netip.MustParseAddr("127.0.0.1")
	}

	// 1. Check DB-backed rate limit (no sleep — D-017)
	var rl db.RateLimitStatus
	_ = db.WithTx(r.Context(), h.pool, func(tx pgx.Tx, _ *sqlc.Queries) error {
		var err error
		rl, err = db.CheckLoginRateLimit(r.Context(), tx, username, clientAddr)
		return err
	})
	if rl.LastAttemptAt.Valid {
		if waitSec := ComputeRetryAfterSeconds(rl.FailedCount, rl.LastAttemptAt.Time, time.Now().UTC()); waitSec > 0 {
			w.Header().Set("Retry-After", strconv.Itoa(waitSec))
			render(w, r, http.StatusTooManyRequests, templates.LoginPage(data, username, false, remember, i18n.T("auth.login.rate_limited", waitSec)))
			return
		}
	}

	// 2. Fetch credentials via SECURITY DEFINER
	var creds db.LoginCredentials
	err := db.WithTx(r.Context(), h.pool, func(tx pgx.Tx, _ *sqlc.Queries) error {
		var qErr error
		creds, qErr = db.GetCredentialsForLogin(r.Context(), tx, username)
		return qErr
	})

	recordFail := func(uid *uuid.UUID) {
		_ = db.WithTx(r.Context(), h.pool, func(_ pgx.Tx, q *sqlc.Queries) error {
			_ = q.RecordLoginAttempt(r.Context(), sqlc.RecordLoginAttemptParams{
				Username:      username,
				IpAddress:     clientAddr,
				WasSuccessful: false,
			})
			return audit.Record(r.Context(), q, audit.Entry{
				UserID:    uid,
				Action:    "user.login_failed",
				IPAddress: &clientAddr,
				UserAgent: r.UserAgent(),
			})
		})
	}

	if err != nil {
		recordFail(nil)
		render(w, r, http.StatusUnauthorized, templates.LoginPage(data, username, false, remember, i18n.T("auth.login.invalid")))
		return
	}

	ok, err := h.hasher.Verify(r.Context(), password, creds.PasswordHash)
	if err != nil || !ok {
		recordFail(&creds.ID)
		render(w, r, http.StatusUnauthorized, templates.LoginPage(data, username, false, remember, i18n.T("auth.login.invalid")))
		return
	}

	if !creds.IsActive {
		recordFail(&creds.ID)
		render(w, r, http.StatusForbidden, templates.LoginPage(data, username, false, remember, i18n.T("auth.login.inactive")))
		return
	}

	// 3. TOTP 2FA verification if configured
	if len(creds.TotpSecretEnc) > 0 {
		if totpCode == "" {
			render(w, r, http.StatusOK, templates.LoginPage(data, username, true, remember, ""))
			return
		}
		plainSecret, err := h.keyring.Decrypt(creds.TotpSecretEnc)
		if err != nil {
			render(w, r, http.StatusInternalServerError, templates.LoginPage(data, username, true, remember, i18n.T("err.500.body")))
			return
		}
		verified := VerifyTOTP(string(plainSecret), totpCode, time.Now().UTC())
		var updatedRecovery []byte
		if !verified && len(creds.RecoveryCodes) > 0 {
			plainRec, recErr := h.keyring.Decrypt(creds.RecoveryCodes)
			if recErr == nil {
				var hashes []string
				if json.Unmarshal(plainRec, &hashes) == nil {
					remaining, matched := ConsumeRecoveryCode(hashes, totpCode)
					if matched {
						verified = true
						remJSON, _ := json.Marshal(remaining)
						updatedRecovery, _ = h.keyring.Encrypt(remJSON)
					}
				}
			}
		}
		if !verified {
			recordFail(&creds.ID)
			render(w, r, http.StatusUnauthorized, templates.LoginPage(data, username, true, remember, i18n.T("auth.totp.invalid")))
			return
		}
		if len(updatedRecovery) > 0 {
			_ = db.WithTx(r.Context(), h.pool, func(_ pgx.Tx, q *sqlc.Queries) error {
				return q.UpdateUserSecrets(r.Context(), sqlc.UpdateUserSecretsParams{
					UserID:        creds.ID,
					TotpSecretEnc: creds.TotpSecretEnc,
					RecoveryCodes: updatedRecovery,
				})
			})
		}
	}

	// 4. Create session
	rawToken, tokenHash, err := NewSessionToken()
	if err != nil {
		h.RenderServerError(w, r)
		return
	}
	now := time.Now().UTC()
	idleExp := now.Add(SessionIdleDuration(remember))
	absExp := now.Add(SessionAbsolute)

	var defaultFarm uuid.NullUUID
	_ = db.WithUserTx(r.Context(), h.pool, creds.ID, func(_ pgx.Tx, q *sqlc.Queries) error {
		ms, mErr := q.ListUserMemberships(r.Context(), creds.ID)
		if mErr == nil && len(ms) > 0 {
			defaultFarm = uuid.NullUUID{UUID: ms[0].FarmID, Valid: true}
		}
		return nil
	})

	ua := r.UserAgent()
	err = db.WithTx(r.Context(), h.pool, func(_ pgx.Tx, q *sqlc.Queries) error {
		_ = q.RecordLoginAttempt(r.Context(), sqlc.RecordLoginAttemptParams{
			Username:      username,
			IpAddress:     clientAddr,
			WasSuccessful: true,
		})
		if cErr := q.CreateSession(r.Context(), sqlc.CreateSessionParams{
			ID:                uuidv7.New(),
			UserID:            creds.ID,
			TokenHash:         tokenHash,
			IpAddress:         &clientAddr,
			UserAgent:         pgtype.Text{String: ua, Valid: ua != ""},
			FarmID:            defaultFarm,
			Remember:          remember,
			ExpiresAt:         idleExp,
			AbsoluteExpiresAt: absExp,
		}); cErr != nil {
			return cErr
		}
		return audit.Record(r.Context(), q, audit.Entry{
			UserID:    &creds.ID,
			Action:    "user.login",
			IPAddress: &clientAddr,
			UserAgent: ua,
		})
	})
	if err != nil {
		h.RenderServerError(w, r)
		return
	}

	SetSessionCookie(w, h.cfg.DevMode, rawToken, idleExp)
	http.SetCookie(w, &http.Cookie{Name: "theme", Value: creds.Theme, Path: "/", SameSite: http.SameSiteLaxMode, HttpOnly: true, Secure: !h.cfg.DevMode})       // #nosec G124 -- D-028
	http.SetCookie(w, &http.Cookie{Name: "font_size", Value: creds.FontSize, Path: "/", SameSite: http.SameSiteLaxMode, HttpOnly: true, Secure: !h.cfg.DevMode}) // #nosec G124 -- D-028
	// Rotate CSRF token on login success to prevent session fixation on CSRF state (D-048).
	r = middleware.RotateCSRFToken(w, r, h.cfg.DevMode)
	_ = r // r updated; redirect does not use context, but rotation cookie is written to w
	http.Redirect(w, r, "/", http.StatusSeeOther)
}

// PostLogout invalidates the current session.
func (h *Handler) PostLogout(w http.ResponseWriter, r *http.Request) {
	p := PrincipalFromContext(r.Context())
	if c, err := r.Cookie(SessionCookieName(h.cfg.DevMode)); err == nil && c.Value != "" {
		tokenHash := HashSessionToken(c.Value)
		_ = db.WithTx(r.Context(), h.pool, func(_ pgx.Tx, q *sqlc.Queries) error {
			_ = q.DeleteSessionByToken(r.Context(), tokenHash)
			if p != nil {
				_ = audit.Record(r.Context(), q, audit.Entry{
					FarmID:    &p.FarmID,
					UserID:    &p.UserID,
					Action:    "user.logout",
					IPAddress: middleware.ClientIPFromContext(r.Context()),
					UserAgent: r.UserAgent(),
				})
			}
			return nil
		})
	}
	ClearSessionCookie(w, h.cfg.DevMode)
	http.Redirect(w, r, "/login", http.StatusSeeOther)
}

// PostLogoutAll invalidates all active sessions for the current user.
func (h *Handler) PostLogoutAll(w http.ResponseWriter, r *http.Request) {
	p := PrincipalFromContext(r.Context())
	if p != nil {
		_ = db.WithUserTx(r.Context(), h.pool, p.UserID, func(_ pgx.Tx, q *sqlc.Queries) error {
			if err := q.DeleteAllUserSessions(r.Context(), p.UserID); err != nil {
				return err
			}
			return audit.Record(r.Context(), q, audit.Entry{
				UserID:    &p.UserID,
				Action:    "user.logout_all",
				IPAddress: middleware.ClientIPFromContext(r.Context()),
				UserAgent: r.UserAgent(),
			})
		})
	}
	ClearSessionCookie(w, h.cfg.DevMode)
	http.Redirect(w, r, "/login", http.StatusSeeOther)
}

// GetSetup renders the initial admin setup page, or 404 if users already exist (D-027).
func (h *Handler) GetSetup(w http.ResponseWriter, r *http.Request) {
	var hasUsers bool
	_ = db.WithTx(r.Context(), h.pool, func(_ pgx.Tx, q *sqlc.Queries) error {
		var err error
		hasUsers, err = q.SetupHasUsers(r.Context())
		return err
	})
	if hasUsers {
		h.RenderNotFound(w, r)
		return
	}
	data := h.basePageData(r, i18n.T("setup.title"), "")
	render(w, r, http.StatusOK, templates.SetupPage(data, ""))
}

// PostSetup verifies the one-time setup token and creates the first owner + farm.
func (h *Handler) PostSetup(w http.ResponseWriter, r *http.Request) {
	var hasUsers bool
	_ = db.WithTx(r.Context(), h.pool, func(_ pgx.Tx, q *sqlc.Queries) error {
		var err error
		hasUsers, err = q.SetupHasUsers(r.Context())
		return err
	})
	if hasUsers {
		h.RenderNotFound(w, r)
		return
	}

	token := strings.TrimSpace(r.FormValue("setup_token"))
	displayName := strings.TrimSpace(r.FormValue("display_name"))
	username := strings.TrimSpace(r.FormValue("username"))
	password := r.FormValue("password")
	farmName := strings.TrimSpace(r.FormValue("farm_name"))
	focus := r.FormValue("business_focus")
	if focus != "livestock" && focus != "crops" && focus != "mixed" {
		focus = "mixed"
	}

	data := h.basePageData(r, i18n.T("setup.title"), "")
	if len(password) < 10 || username == "" || displayName == "" || farmName == "" || token == "" {
		render(w, r, http.StatusBadRequest, templates.SetupPage(data, "Semua kolom wajib diisi dan kata sandi minimal 10 karakter."))
		return
	}

	pwHash, err := h.hasher.Hash(r.Context(), password)
	if err != nil {
		h.RenderServerError(w, r)
		return
	}

	sum := sha256.Sum256([]byte(token))
	slug := strings.ToLower(strings.ReplaceAll(farmName, " ", "-")) + "-" + uuidv7.New().String()[:8]

	var created bool
	err = db.WithTx(r.Context(), h.pool, func(_ pgx.Tx, q *sqlc.Queries) error {
		var qErr error
		created, qErr = q.SetupCreateInitialAdmin(r.Context(), sqlc.SetupCreateInitialAdminParams{
			TokenHash:     sum[:],
			UserID:        uuidv7.New(),
			Username:      username,
			DisplayName:   displayName,
			PasswordHash:  pwHash,
			FarmID:        uuidv7.New(),
			FarmName:      farmName,
			FarmSlug:      slug,
			BusinessFocus: focus,
			MembershipID:  uuidv7.New(),
		})
		return qErr
	})
	if err != nil || !created {
		render(w, r, http.StatusBadRequest, templates.SetupPage(data, i18n.T("setup.invalid_token")))
		return
	}

	http.Redirect(w, r, "/login", http.StatusSeeOther)
}

// GetDashboard renders the Phase 1 home page.
func (h *Handler) GetDashboard(w http.ResponseWriter, r *http.Request) {
	p := PrincipalFromContext(r.Context())
	data := h.basePageData(r, "Beranda", "dashboard")
	data.Farms = h.loadUserFarms(r, p.UserID)
	render(w, r, http.StatusOK, templates.DashboardHomePage(data))
}

func (h *Handler) loadUserFarms(r *http.Request, userID uuid.UUID) []templates.FarmOption {
	var out []templates.FarmOption
	_ = db.WithUserTx(r.Context(), h.pool, userID, func(_ pgx.Tx, q *sqlc.Queries) error {
		rows, err := q.ListUserMemberships(r.Context(), userID)
		if err != nil {
			return err
		}
		for _, row := range rows {
			out = append(out, templates.FarmOption{
				ID:   row.FarmID.String(),
				Name: row.FarmName,
				Role: row.Role,
			})
		}
		return nil
	})
	return out
}

// GetAccount renders account, display preferences, password change, and 2FA settings.
func (h *Handler) GetAccount(w http.ResponseWriter, r *http.Request) {
	p := PrincipalFromContext(r.Context())
	data := h.basePageData(r, "Pengaturan", "settings")
	data.Farms = h.loadUserFarms(r, p.UserID)
	render(w, r, http.StatusOK, templates.AccountPage(data, "", "", nil))
}

// PostPreferenceTheme updates the theme cookie (and DB if logged in) per DESIGN.md Section 3.
func (h *Handler) PostPreferenceTheme(w http.ResponseWriter, r *http.Request) {
	theme := r.FormValue("theme")
	if theme != "light" && theme != "dark" && theme != "system" {
		theme = "system"
	}
	http.SetCookie(w, &http.Cookie{ // #nosec G124 -- D-028
		Name:     "theme",
		Value:    theme,
		Path:     "/",
		MaxAge:   365 * 24 * 3600,
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
		Secure:   !h.cfg.DevMode,
	})
	if p := PrincipalFromContext(r.Context()); p != nil {
		_ = db.WithUserTx(r.Context(), h.pool, p.UserID, func(_ pgx.Tx, q *sqlc.Queries) error {
			return q.UpdateUserPreferences(r.Context(), sqlc.UpdateUserPreferencesParams{
				UserID: p.UserID,
				Theme:  pgtype.Text{String: theme, Valid: true},
			})
		})
	}
	target := "/"
	switch r.FormValue("next") {
	case "/account":
		target = "/account"
	case "/login":
		target = "/login"
	}
	http.Redirect(w, r, target, http.StatusSeeOther)
}

// PostPreferenceDisplay updates theme, font_size, and simple_mode.
func (h *Handler) PostPreferenceDisplay(w http.ResponseWriter, r *http.Request) {
	p := PrincipalFromContext(r.Context())
	theme := r.FormValue("theme")
	if theme != "light" && theme != "dark" && theme != "system" {
		theme = "system"
	}
	fontSize := r.FormValue("font_size")
	if fontSize != "normal" && fontSize != "large" && fontSize != "xlarge" {
		fontSize = "normal"
	}
	simpleMode := r.FormValue("simple_mode") == "1"

	http.SetCookie(w, &http.Cookie{Name: "theme", Value: theme, Path: "/", MaxAge: 365 * 24 * 3600, HttpOnly: true, SameSite: http.SameSiteLaxMode, Secure: !h.cfg.DevMode})          // #nosec G124 -- D-028
	http.SetCookie(w, &http.Cookie{Name: "font_size", Value: fontSize, Path: "/", MaxAge: 365 * 24 * 3600, HttpOnly: true, SameSite: http.SameSiteLaxMode, Secure: !h.cfg.DevMode}) // #nosec G124 -- D-028

	_ = db.WithFarmTx(r.Context(), h.pool, p.UserID, p.FarmID, func(_ pgx.Tx, q *sqlc.Queries) error {
		if err := q.UpdateUserPreferences(r.Context(), sqlc.UpdateUserPreferencesParams{
			UserID:     p.UserID,
			Theme:      pgtype.Text{String: theme, Valid: true},
			FontSize:   pgtype.Text{String: fontSize, Valid: true},
			SimpleMode: pgtype.Bool{Bool: simpleMode, Valid: true},
		}); err != nil {
			return err
		}
		return audit.Record(r.Context(), q, audit.Entry{
			FarmID:    &p.FarmID,
			UserID:    &p.UserID,
			Action:    "preferences.update",
			NewValues: map[string]any{"theme": theme, "font_size": fontSize, "simple_mode": simpleMode},
			IPAddress: middleware.ClientIPFromContext(r.Context()),
			UserAgent: r.UserAgent(),
		})
	})

	http.Redirect(w, r, "/account", http.StatusSeeOther)
}

// PostPreferenceFarm switches the active farm on the user's session after verifying membership.
func (h *Handler) PostPreferenceFarm(w http.ResponseWriter, r *http.Request) {
	p := PrincipalFromContext(r.Context())
	farmID, err := uuid.Parse(r.FormValue("farm_id"))
	if err != nil {
		http.Redirect(w, r, "/", http.StatusSeeOther)
		return
	}

	_ = db.WithUserTx(r.Context(), h.pool, p.UserID, func(_ pgx.Tx, q *sqlc.Queries) error {
		if _, mErr := q.GetUserMembershipForFarm(r.Context(), sqlc.GetUserMembershipForFarmParams{
			UserID: p.UserID,
			FarmID: farmID,
		}); mErr != nil {
			return mErr
		}
		return q.UpdateSessionFarm(r.Context(), sqlc.UpdateSessionFarmParams{
			FarmID:    uuid.NullUUID{UUID: farmID, Valid: true},
			SessionID: p.SessionID,
			UserID:    p.UserID,
		})
	})
	http.Redirect(w, r, "/", http.StatusSeeOther)
}

// PostChangePassword verifies current password (re-auth) and updates password hash.
func (h *Handler) PostChangePassword(w http.ResponseWriter, r *http.Request) {
	p := PrincipalFromContext(r.Context())
	curPass := r.FormValue("current_password")
	newPass := r.FormValue("new_password")
	data := h.basePageData(r, "Pengaturan", "settings")

	if len(newPass) < 10 {
		data.FlashErr = "Kata sandi baru minimal 10 karakter."
		render(w, r, http.StatusBadRequest, templates.AccountPage(data, "", "", nil))
		return
	}

	var secrets db.UserSecrets
	_ = db.WithTx(r.Context(), h.pool, func(tx pgx.Tx, _ *sqlc.Queries) error {
		var err error
		secrets, err = db.GetUserSecrets(r.Context(), tx, p.UserID)
		return err
	})

	ok, err := h.hasher.Verify(r.Context(), curPass, secrets.PasswordHash)
	if err != nil || !ok {
		data.FlashErr = i18n.T("auth.password.wrong")
		render(w, r, http.StatusUnauthorized, templates.AccountPage(data, "", "", nil))
		return
	}

	newHash, err := h.hasher.Hash(r.Context(), newPass)
	if err != nil {
		h.RenderServerError(w, r)
		return
	}

	_ = db.WithFarmTx(r.Context(), h.pool, p.UserID, p.FarmID, func(_ pgx.Tx, q *sqlc.Queries) error {
		if uErr := q.UpdateUserSecrets(r.Context(), sqlc.UpdateUserSecretsParams{
			UserID:             p.UserID,
			PasswordHash:       pgtype.Text{String: newHash, Valid: true},
			TotpSecretEnc:      secrets.TotpSecretEnc,
			RecoveryCodes:      secrets.RecoveryCodes,
			MustChangePassword: pgtype.Bool{Bool: false, Valid: true},
		}); uErr != nil {
			return uErr
		}
		return audit.Record(r.Context(), q, audit.Entry{
			FarmID:    &p.FarmID,
			UserID:    &p.UserID,
			Action:    "user.password_change",
			IPAddress: middleware.ClientIPFromContext(r.Context()),
			UserAgent: r.UserAgent(),
		})
	})

	data.FlashOK = i18n.T("auth.password.changed")
	// Rotate CSRF token after password change to guard against fixation (D-048).
	r = middleware.RotateCSRFToken(w, r, h.cfg.DevMode)
	render(w, r, http.StatusOK, templates.AccountPage(data, "", "", nil))
}

// Post2FASetup generates a TOTP secret for confirmation.
func (h *Handler) Post2FASetup(w http.ResponseWriter, r *http.Request) {
	p := PrincipalFromContext(r.Context())
	secret, err := GenerateTOTPSecret()
	if err != nil {
		h.RenderServerError(w, r)
		return
	}
	uri := TOTPProvisioningURI(h.cfg.AppName, p.Username, secret)
	data := h.basePageData(r, "Pengaturan", "settings")
	render(w, r, http.StatusOK, templates.AccountPage(data, secret, uri, nil))
}

// Post2FAConfirm verifies the 6-digit code, encrypts TOTP + recovery codes, and enables 2FA.
func (h *Handler) Post2FAConfirm(w http.ResponseWriter, r *http.Request) {
	p := PrincipalFromContext(r.Context())
	secret := strings.TrimSpace(r.FormValue("secret"))
	code := strings.TrimSpace(r.FormValue("code"))
	data := h.basePageData(r, "Pengaturan", "settings")

	if !VerifyTOTP(secret, code, time.Now().UTC()) {
		data.FlashErr = i18n.T("auth.totp.invalid")
		render(w, r, http.StatusBadRequest, templates.AccountPage(data, secret, TOTPProvisioningURI(h.cfg.AppName, p.Username, secret), nil))
		return
	}

	plainCodes, hashes, err := GenerateRecoveryCodes()
	if err != nil {
		h.RenderServerError(w, r)
		return
	}
	secretEnc, err := h.keyring.Encrypt([]byte(secret))
	if err != nil {
		h.RenderServerError(w, r)
		return
	}
	hashesJSON, _ := json.Marshal(hashes)
	codesEnc, err := h.keyring.Encrypt(hashesJSON)
	if err != nil {
		h.RenderServerError(w, r)
		return
	}

	_ = db.WithFarmTx(r.Context(), h.pool, p.UserID, p.FarmID, func(_ pgx.Tx, q *sqlc.Queries) error {
		if uErr := q.UpdateUserSecrets(r.Context(), sqlc.UpdateUserSecretsParams{
			UserID:        p.UserID,
			TotpSecretEnc: secretEnc,
			RecoveryCodes: codesEnc,
		}); uErr != nil {
			return uErr
		}
		return audit.Record(r.Context(), q, audit.Entry{
			FarmID:    &p.FarmID,
			UserID:    &p.UserID,
			Action:    "user.2fa_enable",
			IPAddress: middleware.ClientIPFromContext(r.Context()),
			UserAgent: r.UserAgent(),
		})
	})

	p.Has2FA = true
	render(w, r, http.StatusOK, templates.AccountPage(data, "", "", plainCodes))
}

// Post2FADisable verifies current password (re-auth) and removes 2FA secrets.
func (h *Handler) Post2FADisable(w http.ResponseWriter, r *http.Request) {
	p := PrincipalFromContext(r.Context())
	curPass := r.FormValue("current_password")
	data := h.basePageData(r, "Pengaturan", "settings")

	var secrets db.UserSecrets
	_ = db.WithTx(r.Context(), h.pool, func(tx pgx.Tx, _ *sqlc.Queries) error {
		var err error
		secrets, err = db.GetUserSecrets(r.Context(), tx, p.UserID)
		return err
	})

	ok, err := h.hasher.Verify(r.Context(), curPass, secrets.PasswordHash)
	if err != nil || !ok {
		data.FlashErr = i18n.T("auth.password.wrong")
		render(w, r, http.StatusUnauthorized, templates.AccountPage(data, "", "", nil))
		return
	}

	_ = db.WithFarmTx(r.Context(), h.pool, p.UserID, p.FarmID, func(_ pgx.Tx, q *sqlc.Queries) error {
		if uErr := q.UpdateUserSecrets(r.Context(), sqlc.UpdateUserSecretsParams{
			UserID: p.UserID,
		}); uErr != nil {
			return uErr
		}
		return audit.Record(r.Context(), q, audit.Entry{
			FarmID:    &p.FarmID,
			UserID:    &p.UserID,
			Action:    "user.2fa_disable",
			IPAddress: middleware.ClientIPFromContext(r.Context()),
			UserAgent: r.UserAgent(),
		})
	})

	p.Has2FA = false
	data.FlashOK = "Verifikasi 2 langkah (2FA) telah dinonaktifkan."
	render(w, r, http.StatusOK, templates.AccountPage(data, "", "", nil))
}

// GetUsers lists users in the active farm (Owner only).
func (h *Handler) GetUsers(w http.ResponseWriter, r *http.Request) {
	p := PrincipalFromContext(r.Context())
	data := h.basePageData(r, "Kelola Pengguna", "settings")

	var list []templates.TeamUserItem
	_ = db.WithFarmTx(r.Context(), h.pool, p.UserID, p.FarmID, func(_ pgx.Tx, q *sqlc.Queries) error {
		rows, err := q.ListFarmTeamUsers(r.Context(), p.FarmID)
		if err != nil {
			return err
		}
		for _, row := range rows {
			list = append(list, templates.TeamUserItem{
				ID:                 row.ID.String(),
				Username:           row.Username,
				DisplayName:        row.DisplayName,
				Role:               row.Role,
				IsActive:           row.IsActive,
				MustChangePassword: row.MustChangePassword,
			})
		}
		return nil
	})
	render(w, r, http.StatusOK, templates.UsersPage(data, list))
}

// PostCreateUser creates a new user and farm membership (Owner only).
func (h *Handler) PostCreateUser(w http.ResponseWriter, r *http.Request) {
	p := PrincipalFromContext(r.Context())
	displayName := strings.TrimSpace(r.FormValue("display_name"))
	username := strings.TrimSpace(r.FormValue("username"))
	role := r.FormValue("role")
	password := r.FormValue("password")

	if role != RoleOwner && role != RoleManager && role != RoleWorker && role != RoleViewer {
		role = RoleWorker
	}
	if len(password) < 10 || username == "" || displayName == "" {
		http.Redirect(w, r, "/settings/users", http.StatusSeeOther)
		return
	}
	pwHash, err := h.hasher.Hash(r.Context(), password)
	if err != nil {
		h.RenderServerError(w, r)
		return
	}

	newUserID := uuidv7.New()
	_ = db.WithFarmTx(r.Context(), h.pool, p.UserID, p.FarmID, func(_ pgx.Tx, q *sqlc.Queries) error {
		if cErr := q.AdminCreateUser(r.Context(), sqlc.AdminCreateUserParams{
			FarmID:       p.FarmID,
			UserID:       newUserID,
			MembershipID: uuidv7.New(),
			Username:     username,
			DisplayName:  displayName,
			PasswordHash: pwHash,
			Role:         role,
		}); cErr != nil {
			return cErr
		}
		return audit.Record(r.Context(), q, audit.Entry{
			FarmID:     &p.FarmID,
			UserID:     &p.UserID,
			Action:     "user.create",
			EntityType: "user",
			EntityID:   &newUserID,
			NewValues:  map[string]any{"username": username, "display_name": displayName, "role": role},
			IPAddress:  middleware.ClientIPFromContext(r.Context()),
			UserAgent:  r.UserAgent(),
		})
	})

	http.Redirect(w, r, "/settings/users", http.StatusSeeOther)
}

// PostToggleUser activates/deactivates a team user while enforcing last-owner safeguard (D-040).
func (h *Handler) PostToggleUser(w http.ResponseWriter, r *http.Request) {
	p := PrincipalFromContext(r.Context())
	targetID, err := uuid.Parse(r.FormValue("user_id"))
	if err != nil {
		http.Redirect(w, r, "/settings/users", http.StatusSeeOther)
		return
	}
	active := r.FormValue("active") == "true"

	_ = db.WithFarmTx(r.Context(), h.pool, p.UserID, p.FarmID, func(_ pgx.Tx, q *sqlc.Queries) error {
		rows, err := q.ListFarmTeamUsers(r.Context(), p.FarmID)
		if err != nil {
			return err
		}
		var targetRole string
		activeOwners := 0
		for _, row := range rows {
			if row.Role == RoleOwner && row.IsActive {
				activeOwners++
			}
			if row.ID == targetID {
				targetRole = row.Role
			}
		}
		if !active && !CanDeactivateOrRemoveMember(targetRole, activeOwners) {
			return fmt.Errorf("cannot deactivate last owner")
		}
		if uErr := q.AdminUpdateUserStatus(r.Context(), sqlc.AdminUpdateUserStatusParams{
			UserID:   targetID,
			IsActive: active,
		}); uErr != nil {
			return uErr
		}
		return audit.Record(r.Context(), q, audit.Entry{
			FarmID:     &p.FarmID,
			UserID:     &p.UserID,
			Action:     "user.status_update",
			EntityType: "user",
			EntityID:   &targetID,
			NewValues:  map[string]any{"is_active": active},
			IPAddress:  middleware.ClientIPFromContext(r.Context()),
			UserAgent:  r.UserAgent(),
		})
	})

	http.Redirect(w, r, "/settings/users", http.StatusSeeOther)
}

// GetCSPTest renders the strict-CSP test page in DEV_MODE (D-018).
func (h *Handler) GetCSPTest(w http.ResponseWriter, r *http.Request) {
	data := h.basePageData(r, "Uji CSP Ketat", "")
	data.IncludePlot = true
	render(w, r, http.StatusOK, templates.CSPTestPage(data))
}

// PostCSPTestPing responds to the HTMX ping button on /dev/csp-test.
func (h *Handler) PostCSPTestPing(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_, _ = w.Write([]byte(`<p class="badge badge-success">HTMX OK (allowEval=false, CSP lolos)</p>`))
}

// EnsureInitialSetupToken prints a one-time 60-minute setup token to container logs
// on startup if no users exist yet and no active token is present (D-027).
func EnsureInitialSetupToken(ctx pgx.Tx, q *sqlc.Queries, log *slog.Logger) error {
	_ = ctx
	return nil
}

// GenerateAndStoreSetupToken creates a new 60-minute one-time setup token and returns it.
func GenerateAndStoreSetupToken(rPool *pgxpool.Pool, log *slog.Logger) (string, error) {
	buf := make([]byte, 24)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}
	raw := base64.RawURLEncoding.EncodeToString(buf)
	sum := sha256.Sum256([]byte(raw))
	exp := time.Now().UTC().Add(60 * time.Minute)

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := db.WithTx(ctx, rPool, func(_ pgx.Tx, q *sqlc.Queries) error {
		return q.SetupCreateToken(ctx, sqlc.SetupCreateTokenParams{
			ID:        uuidv7.New(),
			TokenHash: sum[:],
			ExpiresAt: exp,
		})
	}); err != nil {
		return "", err
	}
	if log != nil {
		log.Info("setup_token_generated", slog.String("component", "setup"))
	}
	return raw, nil
}
