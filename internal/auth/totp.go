package auth

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha1" // #nosec G505 -- RFC 6238 TOTP wajib memakai HMAC-SHA1 agar kompatibel dengan aplikasi Authenticator
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base32"
	"encoding/binary"
	"encoding/hex"
	"fmt"
	"net/url"
	"strings"
	"time"
)

const (
	totpPeriod = 30
	totpDigits = 6
)

// GenerateTOTPSecret creates a 20-byte random base32-encoded TOTP secret.
func GenerateTOTPSecret() (string, error) {
	buf := make([]byte, 20)
	if _, err := rand.Read(buf); err != nil {
		return "", fmt.Errorf("generate totp secret: %w", err)
	}
	return base32.StdEncoding.WithPadding(base32.NoPadding).EncodeToString(buf), nil
}

// TOTPProvisioningURI builds an otpauth:// URI for QR code scanning.
func TOTPProvisioningURI(issuer, username, secret string) string {
	label := url.PathEscape(issuer + ":" + username)
	q := url.Values{}
	q.Set("secret", secret)
	q.Set("issuer", issuer)
	q.Set("algorithm", "SHA1")
	q.Set("digits", "6")
	q.Set("period", "30")
	return fmt.Sprintf("otpauth://totp/%s?%s", label, q.Encode())
}

// GenerateTOTPCode computes the 6-digit RFC 6238 code at timestamp t.
func GenerateTOTPCode(secret string, t time.Time) (string, error) {
	clean := strings.ToUpper(strings.TrimSpace(secret))
	key, err := base32.StdEncoding.WithPadding(base32.NoPadding).DecodeString(clean)
	if err != nil {
		return "", fmt.Errorf("decode base32 secret: %w", err)
	}

	step := t.Unix() / totpPeriod
	if step < 0 {
		step = 0
	}
	counter := uint64(step) // #nosec G115 -- diverifikasi non-negatif
	var msg [8]byte
	binary.BigEndian.PutUint64(msg[:], counter)

	mac := hmac.New(sha1.New, key)
	_, _ = mac.Write(msg[:])
	sum := mac.Sum(nil)

	offset := sum[len(sum)-1] & 0x0f
	codeInt := (uint32(sum[offset]&0x7f) << 24) |
		(uint32(sum[offset+1]) << 16) |
		(uint32(sum[offset+2]) << 8) |
		uint32(sum[offset+3])

	mod := uint32(1)
	for i := 0; i < totpDigits; i++ {
		mod *= 10
	}
	return fmt.Sprintf("%06d", codeInt%mod), nil
}

// VerifyTOTP checks code against t-30s, t, and t+30s windows.
func VerifyTOTP(secret, code string, now time.Time) bool {
	code = strings.TrimSpace(code)
	if len(code) != totpDigits {
		return false
	}
	for _, offset := range []time.Duration{-totpPeriod * time.Second, 0, totpPeriod * time.Second} {
		expected, err := GenerateTOTPCode(secret, now.Add(offset))
		if err != nil {
			return false
		}
		if subtle.ConstantTimeCompare([]byte(code), []byte(expected)) == 1 {
			return true
		}
	}
	return false
}

// GenerateRecoveryCodes produces 8 human-readable recovery codes and their SHA-256 hashes.
func GenerateRecoveryCodes() (plain []string, hashes []string, err error) {
	const count = 8
	plain = make([]string, count)
	hashes = make([]string, count)

	for i := 0; i < count; i++ {
		b := make([]byte, 5)
		if _, err := rand.Read(b); err != nil {
			return nil, nil, fmt.Errorf("generate recovery code: %w", err)
		}
		raw := strings.ToUpper(hex.EncodeToString(b))
		formatted := raw[:5] + "-" + raw[5:]
		plain[i] = formatted
		hashes[i] = HashRecoveryCode(formatted)
	}
	return plain, hashes, nil
}

// HashRecoveryCode normalizes and hashes a recovery code with SHA-256.
func HashRecoveryCode(code string) string {
	norm := strings.ToUpper(strings.ReplaceAll(strings.TrimSpace(code), "-", ""))
	sum := sha256.Sum256([]byte(norm))
	return hex.EncodeToString(sum[:])
}

// ConsumeRecoveryCode checks if input matches any unused hash and returns the
// remaining hashes along with matched=true.
func ConsumeRecoveryCode(hashes []string, input string) (remaining []string, matched bool) {
	target := HashRecoveryCode(input)
	remaining = make([]string, 0, len(hashes))
	for _, h := range hashes {
		if !matched && subtle.ConstantTimeCompare([]byte(h), []byte(target)) == 1 {
			matched = true
			continue
		}
		remaining = append(remaining, h)
	}
	return remaining, matched
}
