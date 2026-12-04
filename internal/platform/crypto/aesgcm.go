package crypto

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"errors"
	"fmt"
	"io"
)

var (
	ErrEmptyCiphertext = errors.New("ciphertext kosong")
	ErrUnknownKeyVer   = errors.New("versi kunci enkripsi tidak ditemukan")
)

// KeyRing manages versioned AES-256-GCM keys with a 1-byte version prefix (D-024).
type KeyRing struct {
	keys       map[byte][]byte
	currentVer byte
}

// NewKeyRing constructs a KeyRing from versioned 32-byte AES keys.
func NewKeyRing(keys map[byte][]byte, currentVer byte) (*KeyRing, error) {
	if _, ok := keys[currentVer]; !ok {
		return nil, fmt.Errorf("current key version %d not in keyring", currentVer)
	}
	return &KeyRing{keys: keys, currentVer: currentVer}, nil
}

// Encrypt encrypts plaintext using the latest key version and prefixes the
// output with [1-byte key version][12-byte nonce][ciphertext+tag].
func (kr *KeyRing) Encrypt(plaintext []byte) ([]byte, error) {
	key := kr.keys[kr.currentVer]
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, fmt.Errorf("new aes cipher: %w", err)
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, fmt.Errorf("new gcm: %w", err)
	}

	nonce := make([]byte, gcm.NonceSize())
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		return nil, fmt.Errorf("generate nonce: %w", err)
	}

	sealed := gcm.Seal(nil, nonce, plaintext, []byte{kr.currentVer})
	out := make([]byte, 0, 1+len(nonce)+len(sealed))
	out = append(out, kr.currentVer)
	out = append(out, nonce...)
	out = append(out, sealed...)
	return out, nil
}

// Decrypt reads the 1-byte version prefix and decrypts the payload.
func (kr *KeyRing) Decrypt(data []byte) ([]byte, error) {
	if len(data) < 2 {
		return nil, ErrEmptyCiphertext
	}
	ver := data[0]
	key, ok := kr.keys[ver]
	if !ok {
		return nil, fmt.Errorf("%w: %d", ErrUnknownKeyVer, ver)
	}
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, fmt.Errorf("new aes cipher: %w", err)
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, fmt.Errorf("new gcm: %w", err)
	}

	nonceSize := gcm.NonceSize()
	if len(data) < 1+nonceSize {
		return nil, ErrEmptyCiphertext
	}
	nonce := data[1 : 1+nonceSize]
	ciphertext := data[1+nonceSize:]

	plain, err := gcm.Open(nil, nonce, ciphertext, []byte{ver})
	if err != nil {
		return nil, fmt.Errorf("decrypt gcm: %w", err)
	}
	return plain, nil
}
