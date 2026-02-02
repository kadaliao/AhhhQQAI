package domain

type RateLimitScope string

const (
	ScopeSender RateLimitScope = "SENDER"
	ScopeRoom   RateLimitScope = "ROOM"
)

type RateLimitPolicy struct {
	Scope      RateLimitScope
	RatePerSec int
	Burst      int
}
