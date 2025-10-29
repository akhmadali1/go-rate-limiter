package integration_test

import (
	"context"
	"encoding/json"
	"net/http"
	"testing"
)

// HTTP GET: /test-api/protected-by-ip.
func TestHTTPGetProtectedByIP(t *testing.T) {
	url := basePath + "/test-api/protected-by-ip"
	ctx, cancel := context.WithTimeout(context.Background(), requestTimeout)

	defer cancel()

	resp, err := doWebRequestWithTimeout(ctx, http.MethodGet, url, http.NoBody)
	if err != nil {
		t.Fatalf("Failed to send request: %v", err)
	}

	defer resp.Body.Close()

	var body struct {
		Message string `json:"message"`
		Time    string `json:"time"`
		Client  string `json:"client"`
	}

	if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
		t.Fatalf("Failed to decode response body: %v", err)
	}

	if resp.StatusCode == http.StatusOK && body.Message != "This is a protected endpoint by IP" {
		t.Errorf("Expected message status OK %s, got %s", "This is a protected endpoint by IP", body.Message)
	} else if resp.StatusCode == 429 && body.Message != "" {
		t.Errorf("Expected message status 429 %s, got %s", "", body.Message)
	}
}

// HTTP GET: /test-api/protected-by-token.
func TestHTTPGetProtectedByToken(t *testing.T) {
	url := basePath + "/test-api/protected-by-token"
	ctx, cancel := context.WithTimeout(context.Background(), requestTimeout)

	defer cancel()

	resp, err := doWebRequestWithTimeout(ctx, http.MethodGet, url, http.NoBody)
	if err != nil {
		t.Fatalf("Failed to send request: %v", err)
	}

	defer resp.Body.Close()

	var body struct {
		Message string `json:"message"`
		Time    string `json:"time"`
		Client  string `json:"client"`
	}

	if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
		t.Fatalf("Failed to decode response body: %v", err)
	}

	if resp.StatusCode == http.StatusOK && body.Message != "This is a protected endpoint by IP" {
		t.Errorf("Expected message status OK %s, got %s", "This is a protected endpoint by IP", body.Message)
	} else if resp.StatusCode == 429 && body.Message != "" {
		t.Errorf("Expected message status 429 %s, got %s", "", body.Message)
	}
}

// HTTP GET: /test-api/protected-by-api-key.
func TestHTTPGetProtectedByAPIKey(t *testing.T) {
	url := basePath + "/test-api/protected-by-api-key"
	ctx, cancel := context.WithTimeout(context.Background(), requestTimeout)

	defer cancel()

	resp, err := doWebRequestWithTimeout(ctx, http.MethodGet, url, http.NoBody)
	if err != nil {
		t.Fatalf("Failed to send request: %v", err)
	}

	defer resp.Body.Close()

	var body struct {
		Message string `json:"message"`
		Time    string `json:"time"`
		Client  string `json:"client"`
	}

	if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
		t.Fatalf("Failed to decode response body: %v", err)
	}

	if resp.StatusCode == http.StatusOK && body.Message != "This is a protected endpoint by IP" {
		t.Errorf("Expected message status OK %s, got %s", "This is a protected endpoint by IP", body.Message)
	} else if resp.StatusCode == 429 && body.Message != "" {
		t.Errorf("Expected message status 429 %s, got %s", "", body.Message)
	}
}
