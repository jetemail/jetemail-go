package jetemail

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestSendEmail(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("/email", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Errorf("expected POST, got %s", r.Method)
		}
		if r.Header.Get("Authorization") != "Bearer test-api-key" {
			t.Errorf("unexpected authorization header: %s", r.Header.Get("Authorization"))
		}
		if r.Header.Get("Content-Type") != "application/json" {
			t.Errorf("unexpected content type: %s", r.Header.Get("Content-Type"))
		}

		var body SendEmailRequest
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Fatal(err)
		}

		if body.From != "Test <test@example.com>" {
			t.Errorf("unexpected from: %s", body.From)
		}
		if len(body.To) != 1 || body.To[0] != "recipient@example.com" {
			t.Errorf("unexpected to: %v", body.To)
		}
		if body.Subject != "Hello" {
			t.Errorf("unexpected subject: %s", body.Subject)
		}
		if body.Html != "<p>Hi</p>" {
			t.Errorf("unexpected html: %s", body.Html)
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		json.NewEncoder(w).Encode(SendEmailResponse{
			Id:       "msg_123",
			Response: "Email queued",
		})
	})

	server := httptest.NewServer(mux)
	defer server.Close()

	client := NewClient("test-api-key")
	client.BaseURL = server.URL

	resp, err := client.Emails.Send(&SendEmailRequest{
		From:    "Test <test@example.com>",
		To:      []string{"recipient@example.com"},
		Subject: "Hello",
		Html:    "<p>Hi</p>",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if resp.Id != "msg_123" {
		t.Errorf("expected id msg_123, got %s", resp.Id)
	}
	if resp.Response != "Email queued" {
		t.Errorf("expected response 'Email queued', got %s", resp.Response)
	}
}

func TestSendEmailWithText(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("/email", func(w http.ResponseWriter, r *http.Request) {
		var body SendEmailRequest
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Fatal(err)
		}
		if body.Text != "Hello plain" {
			t.Errorf("unexpected text: %s", body.Text)
		}
		if body.Html != "" {
			t.Errorf("expected empty html, got: %s", body.Html)
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		json.NewEncoder(w).Encode(SendEmailResponse{Id: "msg_456", Response: "Email queued"})
	})

	server := httptest.NewServer(mux)
	defer server.Close()

	client := NewClient("test-key")
	client.BaseURL = server.URL

	resp, err := client.Emails.Send(&SendEmailRequest{
		From:    "sender@example.com",
		To:      []string{"recipient@example.com"},
		Subject: "Test",
		Text:    "Hello plain",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if resp.Id != "msg_456" {
		t.Errorf("expected id msg_456, got %s", resp.Id)
	}
}

func TestSendEmailWithAllFields(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("/email", func(w http.ResponseWriter, r *http.Request) {
		var body SendEmailRequest
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Fatal(err)
		}

		if len(body.Cc) != 1 || body.Cc[0] != "cc@example.com" {
			t.Errorf("unexpected cc: %v", body.Cc)
		}
		if len(body.Bcc) != 1 || body.Bcc[0] != "bcc@example.com" {
			t.Errorf("unexpected bcc: %v", body.Bcc)
		}
		if len(body.ReplyTo) != 1 || body.ReplyTo[0] != "reply@example.com" {
			t.Errorf("unexpected reply_to: %v", body.ReplyTo)
		}
		if body.Headers["X-Custom"] != "value" {
			t.Errorf("unexpected headers: %v", body.Headers)
		}
		if len(body.Attachments) != 1 || body.Attachments[0].Filename != "test.txt" {
			t.Errorf("unexpected attachments: %v", body.Attachments)
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		json.NewEncoder(w).Encode(SendEmailResponse{Id: "msg_789", Response: "Email queued"})
	})

	server := httptest.NewServer(mux)
	defer server.Close()

	client := NewClient("test-key")
	client.BaseURL = server.URL

	_, err := client.Emails.Send(&SendEmailRequest{
		From:    "sender@example.com",
		To:      []string{"recipient@example.com"},
		Subject: "Test",
		Html:    "<p>Hello</p>",
		Cc:      []string{"cc@example.com"},
		Bcc:     []string{"bcc@example.com"},
		ReplyTo: []string{"reply@example.com"},
		Headers: map[string]string{"X-Custom": "value"},
		Attachments: []Attachment{
			{Filename: "test.txt", Data: "dGVzdA=="},
		},
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestSendEmailWithContext(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("/email", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		json.NewEncoder(w).Encode(SendEmailResponse{Id: "msg_ctx", Response: "Email queued"})
	})

	server := httptest.NewServer(mux)
	defer server.Close()

	client := NewClient("test-key")
	client.BaseURL = server.URL

	ctx := context.Background()
	resp, err := client.Emails.SendWithContext(ctx, &SendEmailRequest{
		From:    "sender@example.com",
		To:      []string{"recipient@example.com"},
		Subject: "Test",
		Html:    "<p>Hello</p>",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if resp.Id != "msg_ctx" {
		t.Errorf("expected id msg_ctx, got %s", resp.Id)
	}
}

func TestSendEmailValidation(t *testing.T) {
	client := NewClient("test-key")

	tests := []struct {
		name    string
		params  *SendEmailRequest
		wantErr string
	}{
		{
			name:    "missing from",
			params:  &SendEmailRequest{To: []string{"to@example.com"}, Subject: "S", Html: "<p>H</p>"},
			wantErr: "\"from\" field is required",
		},
		{
			name:    "missing to",
			params:  &SendEmailRequest{From: "f@example.com", Subject: "S", Html: "<p>H</p>"},
			wantErr: "\"to\" field is required",
		},
		{
			name:    "missing subject",
			params:  &SendEmailRequest{From: "f@example.com", To: []string{"to@example.com"}, Html: "<p>H</p>"},
			wantErr: "\"subject\" field is required",
		},
		{
			name:    "missing body",
			params:  &SendEmailRequest{From: "f@example.com", To: []string{"to@example.com"}, Subject: "S"},
			wantErr: "\"html\" or \"text\" must be provided",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := client.Emails.Send(tt.params)
			if err == nil {
				t.Fatal("expected error, got nil")
			}
			if !strings.Contains(err.Error(), tt.wantErr) {
				t.Errorf("expected error containing %q, got %q", tt.wantErr, err.Error())
			}
		})
	}
}

func TestSendEmailAPIError(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("/email", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusUnauthorized)
		json.NewEncoder(w).Encode(map[string]string{"message": "Invalid API key"})
	})

	server := httptest.NewServer(mux)
	defer server.Close()

	client := NewClient("bad-key")
	client.BaseURL = server.URL

	_, err := client.Emails.Send(&SendEmailRequest{
		From:    "sender@example.com",
		To:      []string{"recipient@example.com"},
		Subject: "Test",
		Html:    "<p>Hello</p>",
	})
	if err == nil {
		t.Fatal("expected error, got nil")
	}

	apiErr, ok := err.(*APIError)
	if !ok {
		t.Fatalf("expected *APIError, got %T", err)
	}
	if apiErr.StatusCode != http.StatusUnauthorized {
		t.Errorf("expected status 401, got %d", apiErr.StatusCode)
	}
	if apiErr.Message != "Invalid API key" {
		t.Errorf("expected message 'Invalid API key', got %s", apiErr.Message)
	}
}

