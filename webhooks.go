package jetemail

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"strconv"
	"time"
)

// Default tolerance for webhook timestamp verification (5 minutes).
const DefaultWebhookTolerance = 300 * time.Second

// Webhook event type constants.
const (
	EventOutboundQueued    = "outbound.queued"
	EventOutboundDelivered = "outbound.delivered"
	EventOutboundBounced   = "outbound.bounced"
	EventOutboundRejected  = "outbound.rejected"
	EventOutboundDeferred  = "outbound.deferred"
	EventOutboundSpam      = "outbound.spam"
	EventOutboundDropped   = "outbound.dropped"
	EventOutboundVirus     = "outbound.virus"
	EventOutboundOpened    = "outbound.opened"
	EventOutboundClicked   = "outbound.clicked"
	EventOutboundComplaint = "outbound.complaint"
)

// WebhookEvent represents an incoming webhook event payload.
type WebhookEvent struct {
	Type      string                 `json:"type"`
	Timestamp int64                  `json:"timestamp"`
	Data      map[string]interface{} `json:"data"`
}

// VerifyWebhookParams contains the parameters needed to verify a webhook signature.
type VerifyWebhookParams struct {
	// Signature is the value of the X-Webhook-Signature header.
	Signature string

	// Timestamp is the value of the X-Webhook-Timestamp header.
	Timestamp string

	// Body is the raw request body bytes.
	Body []byte

	// Secret is the webhook secret for this endpoint.
	Secret string
}

// VerifyWebhook verifies the signature and timestamp of an incoming webhook.
// It uses the default tolerance of 5 minutes.
func VerifyWebhook(params VerifyWebhookParams) error {
	return VerifyWebhookWithTolerance(params, DefaultWebhookTolerance)
}

// VerifyWebhookWithTolerance verifies the webhook signature and checks
// that the timestamp is within the given tolerance window.
func VerifyWebhookWithTolerance(params VerifyWebhookParams, tolerance time.Duration) error {
	if params.Secret == "" {
		return errors.New("jetemail: webhook secret is required")
	}
	if params.Signature == "" {
		return errors.New("jetemail: webhook signature header is required")
	}
	if params.Timestamp == "" {
		return errors.New("jetemail: webhook timestamp header is required")
	}

	// Verify timestamp is within tolerance
	ts, err := strconv.ParseInt(params.Timestamp, 10, 64)
	if err != nil {
		return fmt.Errorf("jetemail: invalid webhook timestamp: %w", err)
	}

	now := time.Now().Unix()
	diff := now - ts
	if diff < 0 {
		diff = -diff
	}
	if diff > int64(tolerance.Seconds()) {
		return errors.New("jetemail: webhook timestamp is too old")
	}

	// Compute expected signature: HMAC-SHA256(secret, body)
	mac := hmac.New(sha256.New, []byte(params.Secret))
	mac.Write(params.Body)
	expected := hex.EncodeToString(mac.Sum(nil))

	// Constant-time comparison
	if !hmac.Equal([]byte(expected), []byte(params.Signature)) {
		return errors.New("jetemail: webhook signature verification failed")
	}

	return nil
}
