package support

import (
	"net/http"
	"testing"
	"time"
)

func TestLoginAttemptLimiterBlocksAndResets(t *testing.T) {
	t.Parallel()

	now := time.Date(2026, 5, 15, 10, 0, 0, 0, time.UTC)
	limiter := NewLoginAttemptLimiter(2, time.Minute, 5*time.Minute)
	limiter.now = func() time.Time { return now }

	if err := limiter.Allow("admin:127.0.0.1"); err != nil {
		t.Fatalf("first allow error = %v", err)
	}
	if err := limiter.RecordFailure("admin:127.0.0.1"); err != nil {
		t.Fatalf("first failure should not block, got %v", err)
	}
	if err := limiter.RecordFailure("admin:127.0.0.1"); err == nil {
		t.Fatal("second failure should block")
	} else if appErr, ok := AsAppError(err); !ok || appErr.Status != http.StatusTooManyRequests {
		t.Fatalf("expected 429 app error, got %#v", err)
	}
	if err := limiter.Allow("admin:127.0.0.1"); err == nil {
		t.Fatal("blocked key should not be allowed")
	}

	limiter.Reset("admin:127.0.0.1")
	if err := limiter.Allow("admin:127.0.0.1"); err != nil {
		t.Fatalf("reset key should be allowed, got %v", err)
	}
}

func TestLoginAttemptLimiterExpiresWindow(t *testing.T) {
	t.Parallel()

	now := time.Date(2026, 5, 15, 10, 0, 0, 0, time.UTC)
	limiter := NewLoginAttemptLimiter(2, time.Minute, 5*time.Minute)
	limiter.now = func() time.Time { return now }

	if err := limiter.RecordFailure("user:127.0.0.1"); err != nil {
		t.Fatalf("first failure should not block, got %v", err)
	}

	now = now.Add(2 * time.Minute)
	if err := limiter.RecordFailure("user:127.0.0.1"); err != nil {
		t.Fatalf("failure after window should start a new window, got %v", err)
	}
}
