package auth

import (
	"time"
)

// ComputeRetryAfterSeconds implements D-017 exponential backoff after 5 failed
// login attempts: 2^(n-5) seconds, capped at 15 minutes (900s).
// Returns 0 if the request is allowed immediately.
func ComputeRetryAfterSeconds(failedCount int64, lastAttempt time.Time, now time.Time) int {
	if failedCount < 5 {
		return 0
	}
	shift := failedCount - 5
	if shift > 10 {
		shift = 10
	}
	delaySec := int(1 << shift)
	if delaySec > 900 {
		delaySec = 900
	}
	unlockAt := lastAttempt.Add(time.Duration(delaySec) * time.Second)
	if now.Before(unlockAt) {
		rem := int(unlockAt.Sub(now).Seconds()) + 1
		if rem > 900 {
			rem = 900
		}
		return rem
	}
	return 0
}
