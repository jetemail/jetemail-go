package jetemail

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"strings"
	"testing"
	"time"
)

func makeSignature(secret string, body []byte) string {
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write(body)
	return hex.EncodeToString(mac.Sum(nil))
}

func TestVerifyWebhook(t *testing.T) {
	secret := "whsec_test_secret_123"
	body := []byte(`{"type":"outbound.delivered","data":{"id":"msg_123"}}`)
	timestamp := fmt.Sprintf("%d", time.Now().Unix())
	signature := makeSignature(secret, body)

	err := VerifyWebhook(VerifyWebhookParams{
		Signature: signature,
		Timestamp: timestamp,
		Body:      body,
		Secret:    secret,
	})
	if err != nil {
		t.Fatalf("expected no error, got: %v", err)
	}
}

func TestVerifyWebhookInvalidSignature(t *testing.T) {
	secret := "whsec_test_secret_123"
	body := []byte(`{"type":"outbound.delivered"}`)
	timestamp := fmt.Sprintf("%d", time.Now().Unix())

	err := VerifyWebhook(VerifyWebhookParams{
		Signature: "invalidsignature",
		Timestamp: timestamp,
		Body:      body,
		Secret:    secret,
	})
	if err == nil {
		t.Fatal("expected error, got nil")
	}
	if !strings.Contains(err.Error(), "signature verification failed") {
		t.Errorf("unexpected error: %v", err)
	}
}

func TestVerifyWebhookExpiredTimestamp(t *testing.T) {
	secret := "whsec_test_secret_123"
	body := []byte(`{"type":"outbound.delivered"}`)
	// 10 minutes ago, exceeds 5 min tolerance
	timestamp := fmt.Sprintf("%d", time.Now().Add(-10*time.Minute).Unix())
	signature := makeSignature(secret, body)

	err := VerifyWebhook(VerifyWebhookParams{
		Signature: signature,
		Timestamp: timestamp,
		Body:      body,
		Secret:    secret,
	})
	if err == nil {
		t.Fatal("expected error, got nil")
	}
	if !strings.Contains(err.Error(), "timestamp is too old") {
		t.Errorf("unexpected error: %v", err)
	}
}

func TestVerifyWebhookCustomTolerance(t *testing.T) {
	secret := "whsec_test_secret_123"
	body := []byte(`{"type":"outbound.bounced"}`)
	// 3 minutes ago
	timestamp := fmt.Sprintf("%d", time.Now().Add(-3*time.Minute).Unix())
	signature := makeSignature(secret, body)

	// Should fail with 2-minute tolerance
	err := VerifyWebhookWithTolerance(VerifyWebhookParams{
		Signature: signature,
		Timestamp: timestamp,
		Body:      body,
		Secret:    secret,
	}, 2*time.Minute)
	if err == nil {
		t.Fatal("expected error with 2m tolerance, got nil")
	}

	// Should pass with 5-minute tolerance
	err = VerifyWebhookWithTolerance(VerifyWebhookParams{
		Signature: signature,
		Timestamp: timestamp,
		Body:      body,
		Secret:    secret,
	}, 5*time.Minute)
	if err != nil {
		t.Fatalf("expected no error with 5m tolerance, got: %v", err)
	}
}

func TestVerifyWebhookMissingSecret(t *testing.T) {
	err := VerifyWebhook(VerifyWebhookParams{
		Signature: "sig",
		Timestamp: "123",
		Body:      []byte("body"),
		Secret:    "",
	})
	if err == nil {
		t.Fatal("expected error, got nil")
	}
	if !strings.Contains(err.Error(), "secret is required") {
		t.Errorf("unexpected error: %v", err)
	}
}

func TestVerifyWebhookMissingSignature(t *testing.T) {
	err := VerifyWebhook(VerifyWebhookParams{
		Signature: "",
		Timestamp: "123",
		Body:      []byte("body"),
		Secret:    "secret",
	})
	if err == nil {
		t.Fatal("expected error, got nil")
	}
	if !strings.Contains(err.Error(), "signature header is required") {
		t.Errorf("unexpected error: %v", err)
	}
}

func TestVerifyWebhookMissingTimestamp(t *testing.T) {
	err := VerifyWebhook(VerifyWebhookParams{
		Signature: "sig",
		Timestamp: "",
		Body:      []byte("body"),
		Secret:    "secret",
	})
	if err == nil {
		t.Fatal("expected error, got nil")
	}
	if !strings.Contains(err.Error(), "timestamp header is required") {
		t.Errorf("unexpected error: %v", err)
	}
}

func TestVerifyWebhookInvalidTimestamp(t *testing.T) {
	err := VerifyWebhook(VerifyWebhookParams{
		Signature: "sig",
		Timestamp: "not-a-number",
		Body:      []byte("body"),
		Secret:    "secret",
	})
	if err == nil {
		t.Fatal("expected error, got nil")
	}
	if !strings.Contains(err.Error(), "invalid webhook timestamp") {
		t.Errorf("unexpected error: %v", err)
	}
}

func TestVerifyWebhookTamperedBody(t *testing.T) {
	secret := "whsec_test_secret_123"
	originalBody := []byte(`{"type":"outbound.delivered","data":{"id":"msg_123"}}`)
	tamperedBody := []byte(`{"type":"outbound.delivered","data":{"id":"msg_999"}}`)
	timestamp := fmt.Sprintf("%d", time.Now().Unix())
	signature := makeSignature(secret, originalBody)

	err := VerifyWebhook(VerifyWebhookParams{
		Signature: signature,
		Timestamp: timestamp,
		Body:      tamperedBody,
		Secret:    secret,
	})
	if err == nil {
		t.Fatal("expected error for tampered body, got nil")
	}
	if !strings.Contains(err.Error(), "signature verification failed") {
		t.Errorf("unexpected error: %v", err)
	}
}

func TestWebhookEventConstants(t *testing.T) {
	events := map[string]string{
		"EventOutboundQueued":    EventOutboundQueued,
		"EventOutboundDelivered": EventOutboundDelivered,
		"EventOutboundBounced":   EventOutboundBounced,
		"EventOutboundRejected":  EventOutboundRejected,
		"EventOutboundDeferred":  EventOutboundDeferred,
		"EventOutboundSpam":      EventOutboundSpam,
		"EventOutboundDropped":   EventOutboundDropped,
		"EventOutboundVirus":     EventOutboundVirus,
		"EventOutboundOpened":    EventOutboundOpened,
		"EventOutboundClicked":   EventOutboundClicked,
		"EventOutboundComplaint": EventOutboundComplaint,
	}

	for name, val := range events {
		if val == "" {
			t.Errorf("event constant %s is empty", name)
		}
	}
}
