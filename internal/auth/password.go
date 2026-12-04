package auth

import (
	"context"
	"crypto/rand"
	"crypto/subtle"
	"encoding/base64"
	"errors"
	"fmt"
	"strings"

	"golang.org/x/crypto/argon2"
)

const (
	// D-016: m=46 MiB (47104 KiB), t=2, p=1, keyLen=32 (~92 MiB peak with semaphore=2).
	argonMemory  uint32 = 47104
	argonTime    uint32 = 2
	argonThreads uint8  = 1
	argonKeyLen  uint32 = 32
	argonSaltLen        = 16
)

var ErrInvalidHashFormat = errors.New("format hash password tidak valid")

// Hasher limits concurrent Argon2id operations using a semaphore of size 2 (D-016).
type Hasher struct {
	sem chan struct{}
}

// NewHasher creates a new Argon2id password hasher with max 2 concurrent operations.
func NewHasher() *Hasher {
	return &Hasher{
		sem: make(chan struct{}, 2),
	}
}

// Hash generates an Argon2id PHC string for the given password.
func (h *Hasher) Hash(ctx context.Context, password string) (string, error) {
	select {
	case h.sem <- struct{}{}:
		defer func() { <-h.sem }()
	case <-ctx.Done():
		return "", ctx.Err()
	}

	salt := make([]byte, argonSaltLen)
	if _, err := rand.Read(salt); err != nil {
		return "", fmt.Errorf("generate salt: %w", err)
	}

	hash := argon2.IDKey([]byte(password), salt, argonTime, argonMemory, argonThreads, argonKeyLen)
	b64Salt := base64.RawStdEncoding.EncodeToString(salt)
	b64Hash := base64.RawStdEncoding.EncodeToString(hash)

	return fmt.Sprintf("$argon2id$v=%d$m=%d,t=%d,p=%d$%s$%s",
		argon2.Version, argonMemory, argonTime, argonThreads, b64Salt, b64Hash), nil
}

// Verify checks whether password matches the stored Argon2id PHC string.
func (h *Hasher) Verify(ctx context.Context, password, encodedHash string) (bool, error) {
	select {
	case h.sem <- struct{}{}:
		defer func() { <-h.sem }()
	case <-ctx.Done():
		return false, ctx.Err()
	}

	parts := strings.Split(encodedHash, "$")
	if len(parts) != 6 || parts[1] != "argon2id" {
		return false, ErrInvalidHashFormat
	}

	var version int
	if _, err := fmt.Sscanf(parts[2], "v=%d", &version); err != nil || version != argon2.Version {
		return false, ErrInvalidHashFormat
	}

	var mem, t uint32
	var p uint8
	if _, err := fmt.Sscanf(parts[3], "m=%d,t=%d,p=%d", &mem, &t, &p); err != nil {
		return false, ErrInvalidHashFormat
	}

	salt, err := base64.RawStdEncoding.DecodeString(parts[4])
	if err != nil {
		return false, ErrInvalidHashFormat
	}
	expectedHash, err := base64.RawStdEncoding.DecodeString(parts[5])
	if err != nil {
		return false, ErrInvalidHashFormat
	}

	if len(expectedHash) == 0 || len(expectedHash) > 128 {
		return false, ErrInvalidHashFormat
	}
	keyLen := uint32(len(expectedHash)) // #nosec G115 -- dibatasi 1..128

	actualHash := argon2.IDKey([]byte(password), salt, t, mem, p, keyLen)
	return subtle.ConstantTimeCompare(actualHash, expectedHash) == 1, nil
}
