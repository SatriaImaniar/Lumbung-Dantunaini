package auth

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"net/http"
	"time"
)

const (
	ProdSessionCookieName = "__Host-lumbung_session"
	DevSessionCookieName  = "lumbung_session"

	SessionIdleShort = 12 * time.Hour
	SessionIdleLong  = 14 * 24 * time.Hour
	SessionAbsolute  = 90 * 24 * time.Hour
)

// SessionCookieName returns the cookie name based on DEV_MODE (D-028).
func SessionCookieName(devMode bool) string {
	if devMode {
		return DevSessionCookieName
	}
	return ProdSessionCookieName
}

// NewSessionToken generates a cryptographically random 32-byte token (base64url)
// and its SHA-256 digest for database storage.
func NewSessionToken() (rawToken string, tokenHash []byte, err error) {
	buf := make([]byte, 32)
	if _, err := rand.Read(buf); err != nil {
		return "", nil, err
	}
	rawToken = base64.RawURLEncoding.EncodeToString(buf)
	sum := sha256.Sum256([]byte(rawToken))
	return rawToken, sum[:], nil
}

// HashSessionToken hashes a raw cookie token with SHA-256.
func HashSessionToken(rawToken string) []byte {
	sum := sha256.Sum256([]byte(rawToken))
	return sum[:]
}

// SessionIdleDuration returns 14 days if remember=true, otherwise 12 hours (D-026).
func SessionIdleDuration(remember bool) time.Duration {
	if remember {
		return SessionIdleLong
	}
	return SessionIdleShort
}

// SetSessionCookie writes the session cookie with strict security attributes.
func SetSessionCookie(w http.ResponseWriter, devMode bool, rawToken string, expiresAt time.Time) {
	http.SetCookie(w, &http.Cookie{ // #nosec G124 -- Secure=false hanya saat DEV_MODE=true (HTTP lokal, D-028)
		Name:     SessionCookieName(devMode),
		Value:    rawToken,
		Path:     "/",
		Expires:  expiresAt,
		HttpOnly: true,
		Secure:   !devMode,
		SameSite: http.SameSiteLaxMode,
	})
}

// ClearSessionCookie expires the session cookie immediately.
func ClearSessionCookie(w http.ResponseWriter, devMode bool) {
	http.SetCookie(w, &http.Cookie{ // #nosec G124 -- Secure=false hanya saat DEV_MODE=true (HTTP lokal, D-028)
		Name:     SessionCookieName(devMode),
		Value:    "",
		Path:     "/",
		MaxAge:   -1,
		Expires:  time.Unix(0, 0),
		HttpOnly: true,
		Secure:   !devMode,
		SameSite: http.SameSiteLaxMode,
	})
}
