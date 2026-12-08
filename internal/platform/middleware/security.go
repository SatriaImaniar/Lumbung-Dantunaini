package middleware

import (
	"context"
	"crypto/rand"
	"crypto/subtle"
	"encoding/base64"
	"log/slog"
	"net"
	"net/http"
	"net/netip"
	"net/url"
	"strings"
	"time"

	"github.com/satriaimaniar/lumbung/internal/platform/i18n"
)

type ctxKey int

const (
	requestIDKey ctxKey = 1
	clientIPKey  ctxKey = 2
	csrfTokenKey ctxKey = 3
)

// RequestIDFromContext returns the per-request ID string.
func RequestIDFromContext(ctx context.Context) string {
	v, _ := ctx.Value(requestIDKey).(string)
	return v
}

// ClientIPFromContext returns the sanitized client IP address.
func ClientIPFromContext(ctx context.Context) *netip.Addr {
	v, _ := ctx.Value(clientIPKey).(*netip.Addr)
	return v
}

// CSRFTokenFromContext returns the active CSRF token for rendering in forms/meta.
func CSRFTokenFromContext(ctx context.Context) string {
	v, _ := ctx.Value(csrfTokenKey).(string)
	return v
}

// RequestID attaches a random request ID to the context and X-Request-ID header.
func RequestID(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b := make([]byte, 8)
		_, _ = rand.Read(b)
		id := base64.RawURLEncoding.EncodeToString(b)
		w.Header().Set("X-Request-ID", id)
		ctx := context.WithValue(r.Context(), requestIDKey, id)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

// TrustedProxy resolves the client IP, trusting X-Real-IP / X-Forwarded-For
// ONLY when RemoteAddr belongs to trustedProxies (D-017).
func TrustedProxy(trustedProxies []netip.Prefix) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			peerIP := parseRemoteIP(r.RemoteAddr)
			clientIP := peerIP

			if peerIP != nil && isTrusted(*peerIP, trustedProxies) {
				if xri := strings.TrimSpace(r.Header.Get("X-Real-IP")); xri != "" {
					if addr, err := netip.ParseAddr(xri); err == nil {
						clientIP = &addr
					}
				} else if xff := strings.TrimSpace(r.Header.Get("X-Forwarded-For")); xff != "" {
					parts := strings.Split(xff, ",")
					for i := len(parts) - 1; i >= 0; i-- {
						cand := strings.TrimSpace(parts[i])
						if addr, err := netip.ParseAddr(cand); err == nil {
							clientIP = &addr
							if !isTrusted(addr, trustedProxies) {
								break
							}
						}
					}
				}
			}

			ctx := context.WithValue(r.Context(), clientIPKey, clientIP)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

func parseRemoteIP(remoteAddr string) *netip.Addr {
	host, _, err := net.SplitHostPort(remoteAddr)
	if err != nil {
		host = remoteAddr
	}
	addr, err := netip.ParseAddr(strings.TrimSpace(host))
	if err != nil {
		return nil
	}
	return &addr
}

func isTrusted(addr netip.Addr, prefixes []netip.Prefix) bool {
	for _, p := range prefixes {
		if p.Contains(addr) {
			return true
		}
	}
	return false
}

// SecurityHeaders applies strict CSP (D-018) and defensive HTTP headers.
func SecurityHeaders(next http.Handler) http.Handler {
	const csp = "default-src 'none'; " +
		"script-src 'self'; " +
		"style-src 'self'; " +
		"img-src 'self' data: blob:; " +
		"font-src 'self'; " +
		"connect-src 'self'; " +
		"manifest-src 'self'; " +
		"worker-src 'self'; " +
		"base-uri 'none'; " +
		"form-action 'self'; " +
		"object-src 'none'; " +
		"frame-ancestors 'none'"

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h := w.Header()
		h.Set("Content-Security-Policy", csp)
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("X-Frame-Options", "DENY")
		h.Set("Referrer-Policy", "strict-origin-when-cross-origin")
		h.Set("Permissions-Policy", "geolocation=(self), camera=(self), microphone=()")
		next.ServeHTTP(w, r)
	})
}

const (
	prodCSRFCookie = "__Host-lumbung_csrf"
	devCSRFCookie  = "lumbung_csrf"
)

func csrfCookieName(devMode bool) string {
	if devMode {
		return devCSRFCookie
	}
	return prodCSRFCookie
}

// RotateCSRFToken replaces the CSRF double-submit cookie with a fresh 32-byte
// random token and updates the value in the response context so that any
// subsequent template render in the same request lifecycle reflects the new
// token. Call this immediately after a login or password-change succeeds
// (D-048: rotation at privilege-change points).
func RotateCSRFToken(w http.ResponseWriter, r *http.Request, devMode bool) *http.Request {
	cookieName := csrfCookieName(devMode)
	b := make([]byte, 32)
	_, _ = rand.Read(b)
	newToken := base64.RawURLEncoding.EncodeToString(b)

	http.SetCookie(w, &http.Cookie{ // #nosec G124 -- Secure=false hanya saat DEV_MODE=true (HTTP lokal, D-028)
		Name:     cookieName,
		Value:    newToken,
		Path:     "/",
		HttpOnly: true,
		Secure:   !devMode,
		SameSite: http.SameSiteLaxMode,
	})

	ctx := context.WithValue(r.Context(), csrfTokenKey, newToken)
	return r.WithContext(ctx)
}

// CSRF enforces double-submit cookie + Origin/Sec-Fetch-Site verification on
// state-changing requests (POST, PUT, PATCH, DELETE), compatible with HTMX.
func CSRF(devMode bool) func(http.Handler) http.Handler {
	cookieName := csrfCookieName(devMode)

	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			var token string
			if c, err := r.Cookie(cookieName); err == nil && len(c.Value) >= 32 {
				token = c.Value
			} else {
				b := make([]byte, 32)
				_, _ = rand.Read(b)
				token = base64.RawURLEncoding.EncodeToString(b)
				http.SetCookie(w, &http.Cookie{ // #nosec G124 -- Secure=false hanya saat DEV_MODE=true (HTTP lokal, D-028)
					Name:     cookieName,
					Value:    token,
					Path:     "/",
					HttpOnly: true,
					Secure:   !devMode,
					SameSite: http.SameSiteLaxMode,
				})
			}

			ctx := context.WithValue(r.Context(), csrfTokenKey, token)
			r = r.WithContext(ctx)

			switch r.Method {
			case http.MethodGet, http.MethodHead, http.MethodOptions, http.MethodTrace:
				next.ServeHTTP(w, r)
				return
			}

			// Verify Sec-Fetch-Site or Origin when present
			if sfs := r.Header.Get("Sec-Fetch-Site"); sfs != "" && sfs != "same-origin" && sfs != "none" {
				http.Error(w, i18n.T("err.csrf"), http.StatusForbidden)
				return
			}
			if origin := r.Header.Get("Origin"); origin != "" {
				u, err := url.Parse(origin)
				if err != nil || !strings.EqualFold(u.Host, r.Host) {
					http.Error(w, i18n.T("err.csrf"), http.StatusForbidden)
					return
				}
			}

			submitted := r.Header.Get("X-CSRF-Token")
			if submitted == "" {
				submitted = r.FormValue("csrf_token")
			}
			if submitted == "" || subtle.ConstantTimeCompare([]byte(submitted), []byte(token)) != 1 {
				http.Error(w, i18n.T("err.csrf"), http.StatusForbidden)
				return
			}

			next.ServeHTTP(w, r)
		})
	}
}

type statusWriter struct {
	http.ResponseWriter
	status int
}

func (sw *statusWriter) WriteHeader(code int) {
	sw.status = code
	sw.ResponseWriter.WriteHeader(code)
}

// Logger records structured JSON access logs using whitelisted attributes only.
func Logger(log *slog.Logger) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			start := time.Now()
			sw := &statusWriter{ResponseWriter: w, status: http.StatusOK}
			next.ServeHTTP(sw, r)

			ipStr := ""
			if ip := ClientIPFromContext(r.Context()); ip != nil {
				ipStr = ip.String()
			}

			log.Info("http_request",
				slog.String("request_id", RequestIDFromContext(r.Context())),
				slog.String("method", r.Method),
				slog.String("path", r.URL.Path),
				slog.Int("status", sw.status),
				slog.Int64("duration_ms", time.Since(start).Milliseconds()),
				slog.String("ip", ipStr),
			)
		})
	}
}

// Recover catches panics and renders a friendly 500 response without leaking stack traces.
func Recover(log *slog.Logger, onError func(http.ResponseWriter, *http.Request)) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			defer func() {
				if rec := recover(); rec != nil {
					log.Error("panic_recovered",
						slog.String("request_id", RequestIDFromContext(r.Context())),
						slog.String("path", r.URL.Path),
					)
					onError(w, r)
				}
			}()
			next.ServeHTTP(w, r)
		})
	}
}
