package jetemail

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestBatchSend(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("/email-batch", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Errorf("expected POST, got %s", r.Method)
		}

		var body BatchSendRequest
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Fatal(err)
		}
		if len(body.Emails) != 2 {
			t.Errorf("expected 2 emails, got %d", len(body.Emails))
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(207)
		json.NewEncoder(w).Encode(BatchSendResponse{
			Summary: BatchSummary{Total: 2, Successful: 2, Failed: 0},
			Results: []BatchResultItem{
				{Status: "success", Id: "msg_1", Response: "Queued"},
				{Status: "success", Id: "msg_2", Response: "Queued"},
			},
		})
	})

	server := httptest.NewServer(mux)
	defer server.Close()

	client := NewClient("test-key")
	client.BaseURL = server.URL

	emails := []*SendEmailRequest{
		{
			From:    "sender@example.com",
			To:      []string{"a@example.com"},
			Subject: "Email 1",
			Html:    "<p>One</p>",
		},
		{
			From:    "sender@example.com",
			To:      []string{"b@example.com"},
			Subject: "Email 2",
			Text:    "Two",
		},
	}

	resp, err := client.Batch.Send(emails)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if resp.Summary.Total != 2 {
		t.Errorf("expected total 2, got %d", resp.Summary.Total)
	}
	if resp.Summary.Successful != 2 {
		t.Errorf("expected successful 2, got %d", resp.Summary.Successful)
	}
	if len(resp.Results) != 2 {
		t.Errorf("expected 2 results, got %d", len(resp.Results))
	}
	if resp.Results[0].Id != "msg_1" {
		t.Errorf("expected first id msg_1, got %s", resp.Results[0].Id)
	}
}

func TestBatchSendEmpty(t *testing.T) {
	client := NewClient("test-key")

	_, err := client.Batch.Send([]*SendEmailRequest{})
	if err == nil {
		t.Fatal("expected error, got nil")
	}
	if !strings.Contains(err.Error(), "at least one email is required") {
		t.Errorf("unexpected error: %v", err)
	}
}

func TestBatchSendExceedsMax(t *testing.T) {
	client := NewClient("test-key")

	emails := make([]*SendEmailRequest, 101)
	for i := range emails {
		emails[i] = &SendEmailRequest{
			From:    "sender@example.com",
			To:      []string{"to@example.com"},
			Subject: "Test",
			Html:    "<p>Hi</p>",
		}
	}

	_, err := client.Batch.Send(emails)
	if err == nil {
		t.Fatal("expected error, got nil")
	}
	if !strings.Contains(err.Error(), "maximum of 100") {
		t.Errorf("unexpected error: %v", err)
	}
}

func TestBatchSendValidationError(t *testing.T) {
	client := NewClient("test-key")

	emails := []*SendEmailRequest{
		{
			From:    "sender@example.com",
			To:      []string{"a@example.com"},
			Subject: "Valid",
			Html:    "<p>OK</p>",
		},
		{
			// Missing From
			To:      []string{"b@example.com"},
			Subject: "Invalid",
			Html:    "<p>Nope</p>",
		},
	}

	_, err := client.Batch.Send(emails)
	if err == nil {
		t.Fatal("expected error, got nil")
	}

	batchErr, ok := err.(*BatchValidationError)
	if !ok {
		t.Fatalf("expected *BatchValidationError, got %T", err)
	}
	if batchErr.Index != 1 {
		t.Errorf("expected index 1, got %d", batchErr.Index)
	}
	if !strings.Contains(batchErr.Error(), "index 1") {
		t.Errorf("expected error to contain index, got: %s", batchErr.Error())
	}
}

func TestBatchSendPartialFailure(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("/email-batch", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(207)
		json.NewEncoder(w).Encode(BatchSendResponse{
			Summary: BatchSummary{Total: 2, Successful: 1, Failed: 1},
			Results: []BatchResultItem{
				{Status: "success", Id: "msg_1", Response: "Queued"},
				{Status: "error", Error: "Invalid recipient"},
			},
		})
	})

	server := httptest.NewServer(mux)
	defer server.Close()

	client := NewClient("test-key")
	client.BaseURL = server.URL

	emails := []*SendEmailRequest{
		{From: "s@example.com", To: []string{"a@example.com"}, Subject: "S", Html: "<p>H</p>"},
		{From: "s@example.com", To: []string{"b@example.com"}, Subject: "S", Html: "<p>H</p>"},
	}

	resp, err := client.Batch.Send(emails)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if resp.Summary.Failed != 1 {
		t.Errorf("expected 1 failed, got %d", resp.Summary.Failed)
	}
	if resp.Results[1].Error != "Invalid recipient" {
		t.Errorf("unexpected error message: %s", resp.Results[1].Error)
	}
}
