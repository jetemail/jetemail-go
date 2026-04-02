package jetemail

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

// Version is the SDK version string.
const Version = "1.0.0"

const (
	defaultBaseURL = "https://api.jetemail.com"
	defaultTimeout = 30 * time.Second
	userAgent      = "jetemail-go/" + Version
)

// Client is the JetEmail API client.
type Client struct {
	ApiKey     string
	BaseURL    string
	HTTPClient *http.Client

	Emails *EmailsSvc
	Batch  *BatchSvc
}

// NewClient creates a new JetEmail client with the given API key.
func NewClient(apiKey string) *Client {
	c := &Client{
		ApiKey:  apiKey,
		BaseURL: defaultBaseURL,
		HTTPClient: &http.Client{
			Timeout: defaultTimeout,
		},
	}

	c.Emails = &EmailsSvc{client: c}
	c.Batch = &BatchSvc{client: c}

	return c
}

// NewCustomClient creates a new JetEmail client with a custom http.Client.
func NewCustomClient(httpClient *http.Client, apiKey string) *Client {
	c := &Client{
		ApiKey:     apiKey,
		BaseURL:    defaultBaseURL,
		HTTPClient: httpClient,
	}

	c.Emails = &EmailsSvc{client: c}
	c.Batch = &BatchSvc{client: c}

	return c
}

// newRequest builds an authenticated HTTP request.
func (c *Client) newRequest(ctx context.Context, method, path string, body interface{}) (*http.Request, error) {
	url := fmt.Sprintf("%s%s", c.BaseURL, path)

	var buf io.Reader
	if body != nil {
		jsonBytes, err := json.Marshal(body)
		if err != nil {
			return nil, fmt.Errorf("failed to marshal request body: %w", err)
		}
		buf = bytes.NewBuffer(jsonBytes)
	}

	req, err := http.NewRequestWithContext(ctx, method, url, buf)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Authorization", "Bearer "+c.ApiKey)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", userAgent)

	return req, nil
}

// perform executes the request and decodes the JSON response into v.
func (c *Client) perform(req *http.Request, v interface{}) (*http.Response, error) {
	resp, err := c.HTTPClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("request failed: %w", err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return resp, fmt.Errorf("failed to read response body: %w", err)
	}

	if resp.StatusCode >= 400 {
		return resp, handleAPIError(resp.StatusCode, respBody)
	}

	if v != nil && len(respBody) > 0 {
		if err := json.Unmarshal(respBody, v); err != nil {
			return resp, fmt.Errorf("failed to decode response: %w", err)
		}
	}

	return resp, nil
}
