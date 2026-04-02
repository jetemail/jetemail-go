package jetemail

import (
	"context"
	"errors"
	"net/http"
)

// SendEmailRequest contains the parameters for sending a single email.
type SendEmailRequest struct {
	// From is the sender address in "Name <email>" format.
	From string `json:"from"`

	// To is one or more recipient email addresses (max 50).
	To []string `json:"to"`

	// Subject is the email subject line.
	Subject string `json:"subject"`

	// Html is the HTML body content.
	Html string `json:"html,omitempty"`

	// Text is the plain text body content.
	Text string `json:"text,omitempty"`

	// Cc is the list of CC recipients (max 50).
	Cc []string `json:"cc,omitempty"`

	// Bcc is the list of BCC recipients (max 50).
	Bcc []string `json:"bcc,omitempty"`

	// ReplyTo is the list of reply-to addresses (max 50).
	ReplyTo []string `json:"reply_to,omitempty"`

	// Headers are custom email headers.
	Headers map[string]string `json:"headers,omitempty"`

	// Attachments are base64-encoded file attachments (max 40MB total).
	Attachments []Attachment `json:"attachments,omitempty"`

	// Eu restricts email processing to EU infrastructure only.
	Eu bool `json:"eu,omitempty"`
}

// Attachment represents an email attachment.
type Attachment struct {
	// Filename is the name of the attached file.
	Filename string `json:"filename"`

	// Data is the base64-encoded file content.
	Data string `json:"data"`
}

// SendEmailResponse is the response from sending a single email.
type SendEmailResponse struct {
	Id       string `json:"id"`
	Response string `json:"response"`
}

// EmailsSvc handles sending single emails.
type EmailsSvc struct {
	client *Client
}

// Send sends a single email using the default background context.
func (s *EmailsSvc) Send(params *SendEmailRequest) (*SendEmailResponse, error) {
	return s.SendWithContext(context.Background(), params)
}

// SendWithContext sends a single email with the provided context.
func (s *EmailsSvc) SendWithContext(ctx context.Context, params *SendEmailRequest) (*SendEmailResponse, error) {
	if err := validateEmail(params); err != nil {
		return nil, err
	}

	req, err := s.client.newRequest(ctx, http.MethodPost, "/email", params)
	if err != nil {
		return nil, err
	}

	resp := new(SendEmailResponse)
	if _, err := s.client.perform(req, resp); err != nil {
		return nil, err
	}

	return resp, nil
}

func validateEmail(params *SendEmailRequest) error {
	if params.From == "" {
		return errors.New("jetemail: the \"from\" field is required")
	}
	if len(params.To) == 0 {
		return errors.New("jetemail: the \"to\" field is required")
	}
	if params.Subject == "" {
		return errors.New("jetemail: the \"subject\" field is required")
	}
	if params.Html == "" && params.Text == "" {
		return errors.New("jetemail: at least one of \"html\" or \"text\" must be provided")
	}
	return nil
}
