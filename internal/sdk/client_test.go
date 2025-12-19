// Copyright (c) HashiCorp, Inc.
// SPDX-License-Identifier: MPL-2.0

package sdk

import (
	"context"
	"net/http"
	"os"
	"testing"
)

func TestNewClient(t *testing.T) {
	apiKey := "test-key"
	endpoint := "https://api.example.com"
	httpClient := &http.Client{}

	client := NewClient(apiKey, endpoint, httpClient)

	if client.APIKey != apiKey {
		t.Errorf("Expected APIKey %s, got %s", apiKey, client.APIKey)
	}
	if client.Endpoint != endpoint {
		t.Errorf("Expected Endpoint %s, got %s", endpoint, client.Endpoint)
	}
	if client.HTTPClient != httpClient {
		t.Error("HTTPClient not set correctly")
	}
}

func TestClient_Get_Integration(t *testing.T) {
	apiKey := os.Getenv("MANDIANT_ASM_API_KEY")
	if apiKey == "" {
		t.Skip("MANDIANT_ASM_API_KEY not set, skipping integration test")
	}

	endpoint := "https://www.virustotal.com/api/v3/asm"
	client := NewClient(apiKey, endpoint, &http.Client{})
	ctx := context.Background()

	resp, err := client.Get(ctx, "/projects", nil)
	if err != nil {
		t.Fatalf("Get request failed: %v", err)
	}

	if !resp.Success {
		t.Errorf("Expected success=true, got %v", resp.Success)
	}
}
