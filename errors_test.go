package jetemail

import (
	"testing"
)

func TestAPIError(t *testing.T) {
	err := &APIError{
		StatusCode: 401,
		Message:    "Unauthorized",
		Response:   []byte(`{"message":"Unauthorized"}`),
	}

	expected := "jetemail: 401 - Unauthorized"
	if err.Error() != expected {
		t.Errorf("expected %q, got %q", expected, err.Error())
	}
}

func TestHandleAPIErrorWithMessage(t *testing.T) {
	body := []byte(`{"message":"Bad request: invalid from address"}`)
	err := handleAPIError(400, body)

	if err.StatusCode != 400 {
		t.Errorf("expected 400, got %d", err.StatusCode)
	}
	if err.Message != "Bad request: invalid from address" {
		t.Errorf("expected 'Bad request: invalid from address', got %q", err.Message)
	}
}

func TestHandleAPIErrorWithErrorField(t *testing.T) {
	body := []byte(`{"error":"Not found"}`)
	err := handleAPIError(404, body)

	if err.Message != "Not found" {
		t.Errorf("expected 'Not found', got %q", err.Message)
	}
}

func TestHandleAPIErrorInvalidJSON(t *testing.T) {
	body := []byte(`not json`)
	err := handleAPIError(500, body)

	if err.StatusCode != 500 {
		t.Errorf("expected 500, got %d", err.StatusCode)
	}
	if err.Message != "HTTP 500 error" {
		t.Errorf("expected 'HTTP 500 error', got %q", err.Message)
	}
}

func TestHandleAPIErrorEmptyBody(t *testing.T) {
	err := handleAPIError(503, []byte(""))

	if err.StatusCode != 503 {
		t.Errorf("expected 503, got %d", err.StatusCode)
	}
}
