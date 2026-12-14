package models_test

import (
	"testing"
	"time"

	"app/models"
)

func TestPINFailuresLockAfterFiveAttempts(t *testing.T) {
	now := time.Date(2026, time.January, 2, 9, 0, 0, 0, time.UTC)
	cashier := models.User{}

	for attempt := 1; attempt < 5; attempt++ {
		cashier.RegisterFailedPIN(now)
		if cashier.PINStatus(now) != models.PINStatusActive {
			t.Fatalf("attempt %d should not lock the cashier", attempt)
		}
	}

	cashier.RegisterFailedPIN(now)
	if cashier.PINStatus(now) != models.PINStatusLocked {
		t.Fatalf("expected the fifth failure to lock, got %q", cashier.PINStatus(now))
	}
	if !cashier.IsPINLocked(now.Add(14 * time.Minute)) {
		t.Fatal("expected the lock to hold for 15 minutes")
	}
	if cashier.IsPINLocked(now.Add(15 * time.Minute)) {
		t.Fatal("expected the lock to lapse after 15 minutes")
	}

	cashier.ResetPINFailures()
	if cashier.PINStatus(now) != models.PINStatusActive {
		t.Fatalf("expected a reset PIN to be active, got %q", cashier.PINStatus(now))
	}
	if cashier.PINFailAttempts != 0 || cashier.PINLockedUntil != nil {
		t.Fatalf("expected a cleared counter and lock, got %d and %v", cashier.PINFailAttempts, cashier.PINLockedUntil)
	}
}
