package uuidv7_test

import (
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/satriaimaniar/lumbung/internal/platform/uuidv7"
)

func TestValidateOfflineID(t *testing.T) {
	now := time.Now().UTC()

	valid := uuidv7.NewAt(now.Add(-5 * time.Minute))
	if err := uuidv7.ValidateOfflineID(valid, now); err != nil {
		t.Fatalf("expected valid UUIDv7, got error: %v", err)
	}

	v4 := uuid.New()
	if err := uuidv7.ValidateOfflineID(v4, now); err == nil {
		t.Fatal("expected UUIDv4 to be rejected")
	}

	future := uuidv7.NewAt(now.Add(20 * time.Minute))
	if err := uuidv7.ValidateOfflineID(future, now); err == nil {
		t.Fatal("expected >15m future UUIDv7 to be rejected")
	}

	expired := uuidv7.NewAt(now.Add(-91 * 24 * time.Hour))
	if err := uuidv7.ValidateOfflineID(expired, now); err == nil {
		t.Fatal("expected >90d old UUIDv7 to be rejected")
	}
}

func TestPayloadHash(t *testing.T) {
	h1, err := uuidv7.PayloadHash(map[string]any{"qty": 10, "unit": "butir"})
	if err != nil {
		t.Fatal(err)
	}
	h2, err := uuidv7.PayloadHash(map[string]any{"qty": 10, "unit": "butir"})
	if err != nil {
		t.Fatal(err)
	}
	h3, err := uuidv7.PayloadHash(map[string]any{"qty": 12, "unit": "butir"})
	if err != nil {
		t.Fatal(err)
	}
	if h1 != h2 {
		t.Fatal("identical payloads must produce identical hashes")
	}
	if h1 == h3 {
		t.Fatal("different payloads must produce different hashes")
	}
}
