// Copyright (c) HashiCorp, Inc.
// SPDX-License-Identifier: MPL-2.0

package sdk

import (
	"context"
	"net/http"
	"os"
	"testing"
)

func TestClient_GetCollections_Integration(t *testing.T) {
	apiKey := os.Getenv("MANDIANT_ASM_API_KEY")
	if apiKey == "" {
		t.Skip("MANDIANT_ASM_API_KEY not set, skipping integration test")
	}

	endpoint := "https://www.virustotal.com/api/v3/asm"
	client := NewClient(apiKey, endpoint, &http.Client{})
	ctx := context.Background()

	// First get projects to use a valid project ID
	projects, err := client.GetProjects(ctx)
	if err != nil {
		t.Fatalf("GetProjects failed: %v", err)
	}

	if len(projects) == 0 {
		t.Skip("No projects available, skipping collections test")
	}

	projectID := projects[0].UUID

	collections, err := client.GetCollections(ctx, projectID)
	if err != nil {
		t.Fatalf("GetCollections failed: %v", err)
	}

	if len(collections) == 0 {
		t.Log("No collections returned (this may be expected)")
		return
	}

	// Validate collection structure
	collection := collections[0]
	if collection.UUID == "" {
		t.Error("Collection UUID should not be empty")
	}
	if collection.Name == "" {
		t.Error("Collection Name should not be empty")
	}
}
