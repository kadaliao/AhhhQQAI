package ws

import "encoding/json"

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
