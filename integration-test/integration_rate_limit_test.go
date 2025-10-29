package integration_test

import (
	"context"
	"encoding/json"
	"net/http"
	"testing"
)

// HTTP GET: /rate-limit.
func TestHTTPGetRateLimit(t *testing.T) {
	url := basePath + "/rate-limit"
	ctx, cancel := context.WithTimeout(context.Background(), requestTimeout)

	defer cancel()

	resp, err := doWebRequestWithTimeout(ctx, http.MethodGet, url, http.NoBody)
	if err != nil {
		t.Fatalf("Failed to send request: %v", err)
	}

	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Errorf("Expected status %d, got %d", http.StatusOK, resp.StatusCode)
	}

	var body struct {
		RateLimit *struct {
			Message          string         `json:"message"`
			RateLimitConfigs map[string]any `json:"rate_limit_configs"`
		} `json:"rate_limit"`
	}

	if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
		t.Fatalf("Failed to decode response body: %v", err)
	}

	if body.RateLimit != nil {
		t.Error("Expected empty rate limit")
	}
}

// HTTP POST: /rate-limit.
func TestHTTPPostRateLimit(t *testing.T) {
	url := basePath + "/rate-limit"
	ctx, cancel := context.WithTimeout(context.Background(), requestTimeout)

	defer cancel()
	resp, err := doWebRequestWithTimeout(ctx, http.MethodPost, url, http.NoBody)
	if err != nil {
		t.Fatalf("Failed to send request: %v", err)
	}

	defer resp.Body.Close()

	if resp.StatusCode != http.StatusBadRequest {
		t.Errorf("Expected status %d, got %d", http.StatusBadRequest, resp.StatusCode)
	}
}

// HTTP PUT: /rate-limit.
func TestHTTPPutRateLimit(t *testing.T) {
	url := basePath + "/rate-limit"
	ctx, cancel := context.WithTimeout(context.Background(), requestTimeout)

	defer cancel()
	resp, err := doWebRequestWithTimeout(ctx, http.MethodPut, url, http.NoBody)
	if err != nil {
		t.Fatalf("Failed to send request: %v", err)
	}

	defer resp.Body.Close()

	if resp.StatusCode != http.StatusBadRequest {
		t.Errorf("Expected status %d, got %d", http.StatusBadRequest, resp.StatusCode)
	}
}

// HTTP DELETE: /rate-limit.
func TestHTTPDeleteRateLimit(t *testing.T) {
	url := basePath + "/rate-limit"
	ctx, cancel := context.WithTimeout(context.Background(), requestTimeout)

	defer cancel()
	resp, err := doWebRequestWithTimeout(ctx, http.MethodDelete, url, http.NoBody)
	if err != nil {
		t.Fatalf("Failed to send request: %v", err)
	}

	defer resp.Body.Close()

	if resp.StatusCode != http.StatusBadRequest {
		t.Errorf("Expected status %d, got %d", http.StatusBadRequest, resp.StatusCode)
	}
}
