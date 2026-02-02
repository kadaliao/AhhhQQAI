package http

import (
	"encoding/json"
	"net/http"
)

type ErrorResponse struct {
	Code                 string `json:"code"`
	Message              string `json:"message"`
	ExpectedTopicVersion *int   `json:"expected_topic_version,omitempty"`
}

func WriteError(w http.ResponseWriter, status int, code string, message string, expectedTopicVersion *int) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	resp := ErrorResponse{
		Code:                 code,
		Message:              message,
		ExpectedTopicVersion: expectedTopicVersion,
	}
	_ = json.NewEncoder(w).Encode(resp)
}
