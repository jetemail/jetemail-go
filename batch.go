package jetemail

import (
	"context"
	"errors"
	"fmt"
	"net/http"
)

// BatchSendRequest is the request body for the batch email endpoint.
type BatchSendRequest struct {
	Emails []*SendEmailRequest `json:"emails"`
}

// BatchSendResponse is the response from the batch email endpoint.
type BatchSendResponse struct {
	Summary BatchSummary        `json:"summary"`
	Results []BatchResultItem   `json:"results"`
}

// BatchSummary contains counts for the batch operation.
type BatchSummary struct {
	Total      int `json:"total"`
	Successful int `json:"successful"`
	Failed     int `json:"failed"`
}

// BatchResultItem represents the result of a single email in a batch.
type BatchResultItem struct {
	Status   string           `json:"status"`
	Id       string           `json:"id,omitempty"`
	Response string           `json:"response,omitempty"`
	Error    string           `json:"error,omitempty"`
	Email    *SendEmailRequest `json:"email,omitempty"`
}

// BatchSvc handles sending batch emails.
type BatchSvc struct {
	client *Client
}

// Send sends a batch of emails using the default background context.
func (s *BatchSvc) Send(params []*SendEmailRequest) (*BatchSendResponse, error) {
	return s.SendWithContext(context.Background(), params)
}

// SendWithContext sends a batch of emails with the provided context.
func (s *BatchSvc) SendWithContext(ctx context.Context, params []*SendEmailRequest) (*BatchSendResponse, error) {
	if len(params) == 0 {
		return nil, errors.New("jetemail: at least one email is required")
	}
	if len(params) > 100 {
		return nil, errors.New("jetemail: a maximum of 100 emails can be sent per batch")
	}

	for i, email := range params {
		if err := validateEmail(email); err != nil {
			return nil, &BatchValidationError{Index: i, Err: err}
		}
	}

	body := BatchSendRequest{Emails: params}

	req, err := s.client.newRequest(ctx, http.MethodPost, "/email-batch", body)
	if err != nil {
		return nil, err
	}

	resp := new(BatchSendResponse)
	if _, err := s.client.perform(req, resp); err != nil {
		return nil, err
	}

	return resp, nil
}

// BatchValidationError indicates which email in the batch failed validation.
type BatchValidationError struct {
	Index int
	Err   error
}

func (e *BatchValidationError) Error() string {
	return fmt.Sprintf("jetemail: email at index %d: %s", e.Index, e.Err.Error())
}

func (e *BatchValidationError) Unwrap() error {
	return e.Err
}
