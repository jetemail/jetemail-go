package jetemail

import (
	"net/http"
	"testing"
)

func TestNewClient(t *testing.T) {
	client := NewClient("api_test_key")

	if client.ApiKey != "api_test_key" {
		t.Errorf("expected api key 'api_test_key', got '%s'", client.ApiKey)
	}
	if client.BaseURL != defaultBaseURL {
		t.Errorf("expected base url '%s', got '%s'", defaultBaseURL, client.BaseURL)
	}
	if client.HTTPClient == nil {
		t.Error("expected HTTPClient to be set")
	}
	if client.Emails == nil {
		t.Error("expected Emails service to be set")
	}
	if client.Batch == nil {
		t.Error("expected Batch service to be set")
	}
}

func TestNewCustomClient(t *testing.T) {
	customHTTP := &http.Client{}
	client := NewCustomClient(customHTTP, "api_custom_key")

	if client.ApiKey != "api_custom_key" {
		t.Errorf("expected api key 'api_custom_key', got '%s'", client.ApiKey)
	}
	if client.HTTPClient != customHTTP {
		t.Error("expected custom HTTPClient")
	}
	if client.Emails == nil {
		t.Error("expected Emails service to be set")
	}
	if client.Batch == nil {
		t.Error("expected Batch service to be set")
	}
}

func TestClientBaseURLOverride(t *testing.T) {
	client := NewClient("key")
	client.BaseURL = "https://custom.api.com"

	if client.BaseURL != "https://custom.api.com" {
		t.Errorf("expected custom base url, got '%s'", client.BaseURL)
	}
}
