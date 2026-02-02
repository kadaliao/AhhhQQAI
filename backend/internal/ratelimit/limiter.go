package ratelimit

import (
	"math"
	"sync"
	"time"

	"ahhhqqai/internal/domain"
)

type Clock func() time.Time

type LimiterOption func(*Limiter)

func WithClock(now Clock) LimiterOption {
	return func(l *Limiter) {
		if now != nil {
			l.now = now
		}
	}
}

type Limiter struct {
	scope  domain.RateLimitScope
	rate   float64
	burst  float64
	now    Clock
	mu     sync.Mutex
	bucket map[string]*bucket
}

type bucket struct {
	tokens float64
	last   time.Time
}

type RateLimitError struct {
	Scope domain.RateLimitScope
}

func (e *RateLimitError) Error() string {
	return "rate limit exceeded"
}

func NewLimiter(scope domain.RateLimitScope, ratePerSec, burst int, opts ...LimiterOption) *Limiter {
	limiter := &Limiter{
		scope:  scope,
		rate:   float64(ratePerSec),
		burst:  float64(burst),
		now:    time.Now,
		bucket: make(map[string]*bucket),
	}
	for _, opt := range opts {
		opt(limiter)
	}
	return limiter
}

func (l *Limiter) Allow(key string) error {
	if l == nil {
		return nil
	}
	if l.rate <= 0 || l.burst <= 0 {
		return nil
	}
	now := l.now()

	l.mu.Lock()
	defer l.mu.Unlock()

	b := l.bucket[key]
	if b == nil {
		l.bucket[key] = &bucket{
			tokens: l.burst,
			last:   now,
		}
		b = l.bucket[key]
	}

	elapsed := now.Sub(b.last).Seconds()
	if elapsed > 0 {
		b.tokens = math.Min(l.burst, b.tokens+(elapsed*l.rate))
		b.last = now
	}

	if b.tokens < 1 {
		return &RateLimitError{Scope: l.scope}
	}
	b.tokens -= 1
	return nil
}
