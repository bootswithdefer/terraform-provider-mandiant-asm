// Copyright (c) HashiCorp, Inc.
// SPDX-License-Identifier: MPL-2.0

package sdk

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

// Client represents a Mandiant ASM API client.
type Client struct {
	APIKey     string
	Endpoint   string
	HTTPClient *http.Client
}

// NewClient creates a new Mandiant ASM API client.
func NewClient(apiKey, endpoint string, httpClient *http.Client) *Client {
	return &Client{
		APIKey:     apiKey,
		Endpoint:   endpoint,
		HTTPClient: httpClient,
	}
}

// APIResponse represents a standard Mandiant ASM API response.
type APIResponse struct {
	Success bool            `json:"success"`
	Message string          `json:"message"`
	Result  json.RawMessage `json:"result"`
}

// Get performs a GET request to the Mandiant ASM API.
func (c *Client) Get(ctx context.Context, path string, headers map[string]string) (*APIResponse, error) {
	// Add timeout to context if not already set
	if _, hasDeadline := ctx.Deadline(); !hasDeadline {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, 30*time.Second)
		defer cancel()
	}

	req, err := http.NewRequestWithContext(ctx, "GET", c.Endpoint+path, nil)
	if err != nil {
		return nil, fmt.Errorf("unable to create request: %w", err)
	}

	// Set authentication headers
	req.Header.Set("x-apikey", c.APIKey)

	// Set additional headers
	for key, value := range headers {
		req.Header.Set(key, value)
	}

	resp, err := c.HTTPClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("API returned status %d", resp.StatusCode)
	}

	var apiResp APIResponse
	if err := json.NewDecoder(resp.Body).Decode(&apiResp); err != nil {
		return nil, fmt.Errorf("unable to parse response: %w", err)
	}

	return &apiResp, nil
}
