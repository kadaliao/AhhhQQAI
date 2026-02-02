package ws

import (
	"encoding/json"

	"ahhhqqai/internal/domain"
)

const (
	ErrCodeRateLimitSender = "RATE_LIMIT_SENDER"
	ErrCodeRateLimitRoom   = "RATE_LIMIT_ROOM"
)

type ErrorEvent struct {
	Type                 string `json:"type"`
	Event                string `json:"event"`
	Code                 string `json:"code"`
	ExpectedTopicVersion *int   `json:"expected_topic_version,omitempty"`
}

func BuildErrorEvent(code string, expectedTopicVersion *int) ([]byte, error) {
	payload := ErrorEvent{
		Type:                 "event",
		Event:                "error",
		Code:                 code,
		ExpectedTopicVersion: expectedTopicVersion,
	}
	return json.Marshal(payload)
}

func RateLimitCode(scope domain.RateLimitScope) string {
	switch scope {
	case domain.ScopeSender:
		return ErrCodeRateLimitSender
	case domain.ScopeRoom:
		return ErrCodeRateLimitRoom
	default:
		return "RATE_LIMIT"
	}
}
