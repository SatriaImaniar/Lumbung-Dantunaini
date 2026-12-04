package auth_test

import (
	"context"
	"sync"
	"testing"
	"time"

	"github.com/satriaimaniar/lumbung/internal/auth"
)

func TestArgon2idHashVerifyAndSemaphore(t *testing.T) {
	hasher := auth.NewHasher()
	ctx := context.Background()

	hash, err := hasher.Hash(ctx, "SandiKandangAman2026!")
	if err != nil {
		t.Fatal(err)
	}

	ok, err := hasher.Verify(ctx, "SandiKandangAman2026!", hash)
	if err != nil || !ok {
		t.Fatalf("expected password verification to succeed, ok=%v err=%v", ok, err)
	}

	bad, err := hasher.Verify(ctx, "salah-password", hash)
	if err != nil || bad {
		t.Fatalf("expected wrong password to fail, bad=%v err=%v", bad, err)
	}

	// Verify concurrent hashing respects semaphore without deadlock
	var wg sync.WaitGroup
	for i := 0; i < 4; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if _, hErr := hasher.Hash(ctx, "ConcurrentPass123!"); hErr != nil {
				t.Errorf("concurrent hash failed: %v", hErr)
			}
		}()
	}
	wg.Wait()
}

func TestTOTPRoundTripAndRecoveryCodes(t *testing.T) {
	secret, err := auth.GenerateTOTPSecret()
	if err != nil {
		t.Fatal(err)
	}
	now := time.Now().UTC()
	code, err := auth.GenerateTOTPCode(secret, now)
	if err != nil {
		t.Fatal(err)
	}
	if !auth.VerifyTOTP(secret, code, now) {
		t.Fatal("expected valid TOTP code to verify")
	}
	if auth.VerifyTOTP(secret, "000000", now) && code != "000000" {
		t.Fatal("expected wrong TOTP code to fail")
	}

	plain, hashes, err := auth.GenerateRecoveryCodes()
	if err != nil || len(plain) != 8 || len(hashes) != 8 {
		t.Fatalf("expected 8 recovery codes, got plain=%d hashes=%d err=%v", len(plain), len(hashes), err)
	}
	rem, matched := auth.ConsumeRecoveryCode(hashes, plain[2])
	if !matched || len(rem) != 7 {
		t.Fatalf("expected recovery code to be consumed once, matched=%v rem=%d", matched, len(rem))
	}
	_, matchedAgain := auth.ConsumeRecoveryCode(rem, plain[2])
	if matchedAgain {
		t.Fatal("consumed recovery code must not match a second time")
	}
}

func TestRateLimitBackoff(t *testing.T) {
	now := time.Now().UTC()
	if wait := auth.ComputeRetryAfterSeconds(4, now, now); wait != 0 {
		t.Fatalf("expected 0 wait under 5 failures, got %d", wait)
	}
	if wait := auth.ComputeRetryAfterSeconds(5, now, now); wait <= 0 {
		t.Fatalf("expected positive Retry-After at 5 failures, got %d", wait)
	}
	if wait := auth.ComputeRetryAfterSeconds(20, now, now); wait > 900 {
		t.Fatalf("expected Retry-After capped at 900s, got %d", wait)
	}
}

func TestRBACAndLastOwnerSafeguard(t *testing.T) {
	if !auth.HasPermission(auth.RoleOwner, auth.PermManageUsers) {
		t.Fatal("owner must have PermManageUsers")
	}
	if auth.HasPermission(auth.RoleWorker, auth.PermManageUsers) {
		t.Fatal("worker must not have PermManageUsers")
	}
	if auth.HasPermission(auth.RoleViewer, auth.PermRecordDaily) {
		t.Fatal("viewer must not have PermRecordDaily")
	}
	if auth.CanDeactivateOrRemoveMember(auth.RoleOwner, 1) {
		t.Fatal("must reject removing last active owner (D-040)")
	}
	if !auth.CanDeactivateOrRemoveMember(auth.RoleOwner, 2) {
		t.Fatal("must allow removing owner when 2+ active owners exist")
	}
}
