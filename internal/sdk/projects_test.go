// Copyright (c) HashiCorp, Inc.
// SPDX-License-Identifier: MPL-2.0

package sdk

import (
	"context"
	"net/http"
	"os"
	"testing"
)

func TestClient_GetProjects_Integration(t *testing.T) {
	apiKey := os.Getenv("MANDIANT_ASM_API_KEY")
	if apiKey == "" {
		t.Skip("MANDIANT_ASM_API_KEY not set, skipping integration test")
	}

	endpoint := "https://www.virustotal.com/api/v3/asm"
	client := NewClient(apiKey, endpoint, &http.Client{})
	ctx := context.Background()

	projects, err := client.GetProjects(ctx)
	if err != nil {
		t.Fatalf("GetProjects failed: %v", err)
	}

	if len(projects) == 0 {
		t.Log("No projects returned (this may be expected)")
		return
	}

	// Validate project structure
	project := projects[0]
	if project.UUID == "" {
		t.Error("Project UUID should not be empty")
	}
	if project.Name == "" {
		t.Error("Project Name should not be empty")
	}
}
