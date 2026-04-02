package jetemail

import (
	"encoding/json"
	"fmt"
)

// APIError represents an error response from the JetEmail API.
type APIError struct {
	StatusCode int
	Message    string
	Response   []byte
}

// Error implements the error interface.
func (e *APIError) Error() string {
	return fmt.Sprintf("jetemail: %d - %s", e.StatusCode, e.Message)
}

// apiErrorBody is used to decode error responses.
type apiErrorBody struct {
	Error   string `json:"error"`
	Message string `json:"message"`
}

// handleAPIError parses an error response body into an APIError.
func handleAPIError(statusCode int, body []byte) *APIError {
	var parsed apiErrorBody
	if err := json.Unmarshal(body, &parsed); err == nil {
		msg := parsed.Message
		if msg == "" {
			msg = parsed.Error
		}
		if msg != "" {
			return &APIError{StatusCode: statusCode, Message: msg, Response: body}
		}
	}

	return &APIError{
		StatusCode: statusCode,
		Message:    fmt.Sprintf("HTTP %d error", statusCode),
		Response:   body,
	}
}
