package unit

import (
	"testing"
	"time"

	"ahhhqqai/internal/domain"
	"ahhhqqai/internal/ratelimit"
)

type manualClock struct {
	now time.Time
}

func (c *manualClock) Now() time.Time {
	return c.now
}

func (c *manualClock) Advance(d time.Duration) {
	c.now = c.now.Add(d)
}

func TestLimiterAllowsBurst(t *testing.T) {
	clock := &manualClock{now: time.Unix(0, 0)}
	limiter := ratelimit.NewLimiter(domain.ScopeSender, 1, 2, ratelimit.WithClock(clock.Now))

	if err := limiter.Allow("sender-a"); err != nil {
		t.Fatalf("expected first token allowed: %v", err)
	}
	if err := limiter.Allow("sender-a"); err != nil {
		t.Fatalf("expected second token allowed: %v", err)
	}
	if err := limiter.Allow("sender-a"); err == nil {
		t.Fatalf("expected rate limit error")
	}
}

func TestLimiterRefillsAfterTime(t *testing.T) {
	clock := &manualClock{now: time.Unix(0, 0)}
	limiter := ratelimit.NewLimiter(domain.ScopeSender, 1, 1, ratelimit.WithClock(clock.Now))

	if err := limiter.Allow("sender-a"); err != nil {
		t.Fatalf("expected first token allowed: %v", err)
	}
	if err := limiter.Allow("sender-a"); err == nil {
		t.Fatalf("expected rate limit error")
	}

	clock.Advance(time.Second)
	if err := limiter.Allow("sender-a"); err != nil {
		t.Fatalf("expected token after refill: %v", err)
	}
}

func TestLimiterSeparatesKeys(t *testing.T) {
	clock := &manualClock{now: time.Unix(0, 0)}
	limiter := ratelimit.NewLimiter(domain.ScopeSender, 1, 1, ratelimit.WithClock(clock.Now))

	if err := limiter.Allow("sender-a"); err != nil {
		t.Fatalf("expected first token allowed: %v", err)
	}
	if err := limiter.Allow("sender-a"); err == nil {
		t.Fatalf("expected rate limit error for sender-a")
	}
	if err := limiter.Allow("sender-b"); err != nil {
		t.Fatalf("expected sender-b to have independent tokens: %v", err)
	}
}

func TestLimiterErrorScope(t *testing.T) {
	clock := &manualClock{now: time.Unix(0, 0)}
	limiter := ratelimit.NewLimiter(domain.ScopeRoom, 1, 1, ratelimit.WithClock(clock.Now))

	_ = limiter.Allow("room-1")
	err := limiter.Allow("room-1")
	if err == nil {
		t.Fatalf("expected rate limit error")
	}
	rateErr, ok := err.(*ratelimit.RateLimitError)
	if !ok {
		t.Fatalf("expected RateLimitError, got %T", err)
	}
	if rateErr.Scope != domain.ScopeRoom {
		t.Fatalf("expected scope %s, got %s", domain.ScopeRoom, rateErr.Scope)
	}
}
