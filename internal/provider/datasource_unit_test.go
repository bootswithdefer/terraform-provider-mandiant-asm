// Copyright (c) HashiCorp, Inc.
// SPDX-License-Identifier: MPL-2.0

package provider

import (
	"context"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
)

func TestProjectsDataSourceSchema(t *testing.T) {
	ds := &ProjectsDataSource{}

	req := datasource.SchemaRequest{}
	resp := &datasource.SchemaResponse{}

	ds.Schema(context.Background(), req, resp)

	if resp.Diagnostics.HasError() {
		t.Fatalf("Expected no errors, got: %v", resp.Diagnostics.Errors())
	}

	// Check that required attributes exist
	attrs := resp.Schema.Attributes
	if _, ok := attrs["id"]; !ok {
		t.Error("Expected id attribute in schema")
	}
	if _, ok := attrs["projects"]; !ok {
		t.Error("Expected projects attribute in schema")
	}
}

func TestProjectsDataSourceMetadata(t *testing.T) {
	ds := &ProjectsDataSource{}

	req := datasource.MetadataRequest{
		ProviderTypeName: "mandiant-asm",
	}
	resp := &datasource.MetadataResponse{}

	ds.Metadata(context.Background(), req, resp)

	if resp.TypeName != "mandiant-asm_projects" {
		t.Errorf("Expected type name 'mandiant-asm_projects', got: %s", resp.TypeName)
	}
}

func TestCollectionsDataSourceSchema(t *testing.T) {
	ds := &CollectionsDataSource{}

	req := datasource.SchemaRequest{}
	resp := &datasource.SchemaResponse{}

	ds.Schema(context.Background(), req, resp)

	if resp.Diagnostics.HasError() {
		t.Fatalf("Expected no errors, got: %v", resp.Diagnostics.Errors())
	}

	// Check that required attributes exist
	attrs := resp.Schema.Attributes
	if _, ok := attrs["id"]; !ok {
		t.Error("Expected id attribute in schema")
	}
	if _, ok := attrs["collections"]; !ok {
		t.Error("Expected collections attribute in schema")
	}
}

func TestCollectionsDataSourceMetadata(t *testing.T) {
	ds := &CollectionsDataSource{}

	req := datasource.MetadataRequest{
		ProviderTypeName: "mandiant-asm",
	}
	resp := &datasource.MetadataResponse{}

	ds.Metadata(context.Background(), req, resp)

	if resp.TypeName != "mandiant-asm_collections" {
		t.Errorf("Expected type name 'mandiant-asm_collections', got: %s", resp.TypeName)
	}
}

func TestNewProjectsDataSource(t *testing.T) {
	ds := NewProjectsDataSource()
	if ds == nil {
		t.Error("Expected non-nil data source")
	}
}

func TestNewCollectionsDataSource(t *testing.T) {
	ds := NewCollectionsDataSource()
	if ds == nil {
		t.Error("Expected non-nil data source")
	}
}
