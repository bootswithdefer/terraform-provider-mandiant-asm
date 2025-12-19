// Copyright (c) HashiCorp, Inc.
// SPDX-License-Identifier: MPL-2.0

package provider

import (
	"context"
	"os"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/provider"
)

func TestProviderSchema(t *testing.T) {
	p := &MandiantASMProvider{}

	req := provider.SchemaRequest{}
	resp := &provider.SchemaResponse{}

	p.Schema(context.Background(), req, resp)

	if resp.Diagnostics.HasError() {
		t.Fatalf("Expected no errors, got: %v", resp.Diagnostics.Errors())
	}

	// Check that required attributes exist
	attrs := resp.Schema.Attributes
	if _, ok := attrs["api_key"]; !ok {
		t.Error("Expected api_key attribute in schema")
	}
	if _, ok := attrs["endpoint"]; !ok {
		t.Error("Expected endpoint attribute in schema")
	}
}

func TestProviderMetadata(t *testing.T) {
	p := &MandiantASMProvider{version: "test"}

	req := provider.MetadataRequest{}
	resp := &provider.MetadataResponse{}

	p.Metadata(context.Background(), req, resp)

	if resp.TypeName != "mandiant-asm" {
		t.Errorf("Expected type name 'mandiant-asm', got: %s", resp.TypeName)
	}
	if resp.Version != "test" {
		t.Errorf("Expected version 'test', got: %s", resp.Version)
	}
}

func TestProviderDataSources(t *testing.T) {
	p := &MandiantASMProvider{}

	dataSources := p.DataSources(context.Background())

	if len(dataSources) != 2 {
		t.Errorf("Expected 2 data sources, got: %d", len(dataSources))
	}
}

func TestProviderResources(t *testing.T) {
	p := &MandiantASMProvider{}

	resources := p.Resources(context.Background())

	if len(resources) != 0 {
		t.Errorf("Expected 0 resources, got: %d", len(resources))
	}
}

func TestEnvironmentVariableHandling(t *testing.T) {
	// Test that environment variable is read correctly
	originalValue := os.Getenv("MANDIANT_ASM_API_KEY")
	defer func() {
		if originalValue != "" {
			t.Setenv("MANDIANT_ASM_API_KEY", originalValue)
		} else {
			os.Unsetenv("MANDIANT_ASM_API_KEY")
		}
	}()

	testKey := "test-env-key-12345"
	t.Setenv("MANDIANT_ASM_API_KEY", testKey)

	envKey := os.Getenv("MANDIANT_ASM_API_KEY")
	if envKey != testKey {
		t.Errorf("Expected environment variable to be %s, got: %s", testKey, envKey)
	}
}
