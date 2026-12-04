package uuidv7

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"time"

	"github.com/google/uuid"
)

var (
	ErrInvalidVersion = errors.New("UUID harus versi 7")
	ErrInvalidVariant = errors.New("variant UUID tidak sesuai RFC 9562")
	ErrFutureTime     = errors.New("timestamp UUID terlalu jauh di masa depan")
	ErrExpiredTime    = errors.New("timestamp UUID terlalu lama di masa lampau (> 90 hari)")
)

// New generates a new RFC 9562 UUIDv7 using the current UTC timestamp.
func New() uuid.UUID {
	return NewAt(time.Now().UTC())
}

// NewAt generates an RFC 9562 UUIDv7 for a specific timestamp (useful for tests).
func NewAt(t time.Time) uuid.UUID {
	var u uuid.UUID
	rawMs := t.UnixMilli()
	if rawMs < 0 {
		rawMs = 0
	}
	ms := uint64(rawMs)

	// 48-bit big-endian Unix epoch milliseconds
	u[0] = byte(ms >> 40)
	u[1] = byte(ms >> 32)
	u[2] = byte(ms >> 24)
	u[3] = byte(ms >> 16)
	u[4] = byte(ms >> 8)
	u[5] = byte(ms)

	// 10 random bytes for rand_a and rand_b
	_, _ = rand.Read(u[6:])

	// Set version = 7 (0111xxxx)
	u[6] = (u[6] & 0x0f) | 0x70
	// Set variant = RFC 9562 / 4122 (10xxxxxx)
	u[8] = (u[8] & 0x3f) | 0x80

	return u
}

// ExtractTimestamp returns the embedded millisecond timestamp of a UUIDv7.
func ExtractTimestamp(u uuid.UUID) time.Time {
	var buf [8]byte
	copy(buf[2:], u[0:6])
	ms := binary.BigEndian.Uint64(buf[:])
	if ms > math.MaxInt64 {
		ms = math.MaxInt64
	}
	return time.UnixMilli(int64(ms)).UTC() // #nosec G115 -- dibatasi MaxInt64
}

// ValidateOfflineID verifies that u is a valid RFC 9562 UUIDv7 and that its
// embedded timestamp is within [-90 days, +15 minutes] relative to now (D-020).
func ValidateOfflineID(u uuid.UUID, now time.Time) error {
	if u.Version() != 7 {
		return ErrInvalidVersion
	}
	if u.Variant() != uuid.RFC4122 {
		return ErrInvalidVariant
	}
	ts := ExtractTimestamp(u)
	if ts.After(now.Add(15 * time.Minute)) {
		return ErrFutureTime
	}
	if ts.Before(now.Add(-90 * 24 * time.Hour)) {
		return ErrExpiredTime
	}
	return nil
}

// PayloadHash computes a canonical SHA-256 hex digest of a JSON-serializable
// payload for idempotency conflict detection (409 Conflict).
func PayloadHash(v any) (string, error) {
	b, err := json.Marshal(v)
	if err != nil {
		return "", fmt.Errorf("marshal payload: %w", err)
	}
	sum := sha256.Sum256(b)
	return hex.EncodeToString(sum[:]), nil
}
