package crypto_test

import (
	"bytes"
	"testing"

	"github.com/satriaimaniar/lumbung/internal/platform/crypto"
)

func TestKeyRingEncryptDecryptAndRotation(t *testing.T) {
	k1 := bytes.Repeat([]byte{0x11}, 32)
	k2 := bytes.Repeat([]byte{0x22}, 32)

	kr1, err := crypto.NewKeyRing(map[byte][]byte{1: k1}, 1)
	if err != nil {
		t.Fatal(err)
	}

	secret := []byte("JBSWY3DPEHPK3PXP")
	cipher1, err := kr1.Encrypt(secret)
	if err != nil {
		t.Fatal(err)
	}
	if cipher1[0] != 1 {
		t.Fatalf("expected version prefix 1, got %d", cipher1[0])
	}

	// Rotate to key version 2 while keeping version 1 for decryption
	kr2, err := crypto.NewKeyRing(map[byte][]byte{1: k1, 2: k2}, 2)
	if err != nil {
		t.Fatal(err)
	}

	plain1, err := kr2.Decrypt(cipher1)
	if err != nil {
		t.Fatalf("expected v1 ciphertext to decrypt with v2 keyring: %v", err)
	}
	if !bytes.Equal(plain1, secret) {
		t.Fatalf("decrypted mismatch: got %q, want %q", plain1, secret)
	}

	cipher2, err := kr2.Encrypt(secret)
	if err != nil {
		t.Fatal(err)
	}
	if cipher2[0] != 2 {
		t.Fatalf("expected version prefix 2, got %d", cipher2[0])
	}
}
