package db

import (
	"context"
	"net/netip"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
)

// LoginCredentials holds credentials returned by auth_get_credentials_for_login.
type LoginCredentials struct {
	ID                 uuid.UUID
	Username           string
	DisplayName        string
	PasswordHash       string
	TotpSecretEnc      []byte
	RecoveryCodes      []byte
	IsActive           bool
	MustChangePassword bool
	FontSize           string
	Theme              string
	SimpleMode         bool
	Language           string
}

// GetCredentialsForLogin calls the SECURITY DEFINER function auth_get_credentials_for_login.
func GetCredentialsForLogin(ctx context.Context, tx pgx.Tx, username string) (LoginCredentials, error) {
	var c LoginCredentials
	err := tx.QueryRow(ctx, `
		SELECT id, username, display_name, password_hash, totp_secret_enc, recovery_codes,
		       is_active, must_change_password, font_size, theme, simple_mode, language
		FROM auth_get_credentials_for_login($1)`, username,
	).Scan(
		&c.ID, &c.Username, &c.DisplayName, &c.PasswordHash, &c.TotpSecretEnc, &c.RecoveryCodes,
		&c.IsActive, &c.MustChangePassword, &c.FontSize, &c.Theme, &c.SimpleMode, &c.Language,
	)
	return c, err
}

// UserSecrets holds sensitive user columns returned by auth_get_user_secrets.
type UserSecrets struct {
	PasswordHash  string
	TotpSecretEnc []byte
	RecoveryCodes []byte
}

// GetUserSecrets calls the SECURITY DEFINER function auth_get_user_secrets.
func GetUserSecrets(ctx context.Context, tx pgx.Tx, userID uuid.UUID) (UserSecrets, error) {
	var s UserSecrets
	err := tx.QueryRow(ctx, `
		SELECT password_hash, totp_secret_enc, recovery_codes
		FROM auth_get_user_secrets($1)`, userID,
	).Scan(&s.PasswordHash, &s.TotpSecretEnc, &s.RecoveryCodes)
	return s, err
}

// SessionInfo holds session and user preferences returned by auth_get_session_by_token.
type SessionInfo struct {
	SessionID          uuid.UUID
	UserID             uuid.UUID
	FarmID             uuid.NullUUID
	Remember           bool
	ExpiresAt          time.Time
	AbsoluteExpiresAt  time.Time
	Username           string
	DisplayName        string
	IsActive           bool
	MustChangePassword bool
	FontSize           string
	Theme              string
	SimpleMode         bool
	Language           string
	Has2FA             bool
}

// GetSessionByToken calls the SECURITY DEFINER function auth_get_session_by_token.
func GetSessionByToken(ctx context.Context, tx pgx.Tx, tokenHash []byte) (SessionInfo, error) {
	var s SessionInfo
	err := tx.QueryRow(ctx, `
		SELECT session_id, user_id, farm_id, remember, expires_at, absolute_expires_at,
		       username, display_name, is_active, must_change_password,
		       font_size, theme, simple_mode, language, has_2fa
		FROM auth_get_session_by_token($1)`, tokenHash,
	).Scan(
		&s.SessionID, &s.UserID, &s.FarmID, &s.Remember, &s.ExpiresAt, &s.AbsoluteExpiresAt,
		&s.Username, &s.DisplayName, &s.IsActive, &s.MustChangePassword,
		&s.FontSize, &s.Theme, &s.SimpleMode, &s.Language, &s.Has2FA,
	)
	return s, err
}

// RateLimitStatus holds failed login count and last attempt time.
type RateLimitStatus struct {
	FailedCount   int64
	LastAttemptAt pgtype.Timestamptz
}

// CheckLoginRateLimit calls the SECURITY DEFINER function auth_check_login_rate_limit.
func CheckLoginRateLimit(ctx context.Context, tx pgx.Tx, username string, ip netip.Addr) (RateLimitStatus, error) {
	var r RateLimitStatus
	err := tx.QueryRow(ctx, `
		SELECT failed_count, last_attempt_at
		FROM auth_check_login_rate_limit($1, $2)`, username, ip,
	).Scan(&r.FailedCount, &r.LastAttemptAt)
	return r, err
}
