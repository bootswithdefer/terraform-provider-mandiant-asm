// Copyright (c) HashiCorp, Inc.
// SPDX-License-Identifier: MPL-2.0

package provider

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"os"

	"github.com/enterprise-technology/terraform-provider-mandiant-asm/internal/sdk"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/provider"
	"github.com/hashicorp/terraform-plugin-framework/provider/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// Ensure MandiantASMProvider satisfies various provider interfaces.
var _ provider.Provider = &MandiantASMProvider{}

// MandiantASMProvider defines the provider implementation.
type MandiantASMProvider struct {
	// version is set to the provider version on release, "dev" when the
	// provider is built and ran locally, and "test" when running acceptance
	// testing.
	version string
}

// MandiantASMProviderModel describes the provider data model.
type MandiantASMProviderModel struct {
	APIKey   types.String `tfsdk:"api_key"`
	Endpoint types.String `tfsdk:"endpoint"`
}

func (p *MandiantASMProvider) Metadata(ctx context.Context, req provider.MetadataRequest, resp *provider.MetadataResponse) {
	resp.TypeName = "mandiant-asm"
	resp.Version = p.version
}

func (p *MandiantASMProvider) Schema(ctx context.Context, req provider.SchemaRequest, resp *provider.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "The Mandiant Attack Surface Management (ASM) provider allows you to interact with Mandiant ASM resources.",
		Attributes: map[string]schema.Attribute{
			"api_key": schema.StringAttribute{
				MarkdownDescription: "API key for Mandiant ASM. Can also be set via the MANDIANT_ASM_API_KEY environment variable.",
				Optional:            true,
				Sensitive:           true,
			},
			"endpoint": schema.StringAttribute{
				MarkdownDescription: "API endpoint for Mandiant ASM. Defaults to https://www.virustotal.com/api/v3/asm",
				Optional:            true,
			},
		},
	}
}

func (p *MandiantASMProvider) Configure(ctx context.Context, req provider.ConfigureRequest, resp *provider.ConfigureResponse) {
	var data MandiantASMProviderModel

	resp.Diagnostics.Append(req.Config.Get(ctx, &data)...)

	if resp.Diagnostics.HasError() {
		return
	}

	// Get API key from config or environment variable
	apiKey := data.APIKey.ValueString()
	if apiKey == "" {
		apiKey = os.Getenv("MANDIANT_ASM_API_KEY")
	}

	if apiKey == "" {
		resp.Diagnostics.AddError(
			"Missing API Key",
			"API key must be provided via the api_key attribute or MANDIANT_ASM_API_KEY environment variable",
		)
		return
	}

	// Default endpoint
	endpoint := "https://www.virustotal.com/api/v3/asm"
	if !data.Endpoint.IsNull() {
		endpoint = data.Endpoint.ValueString()
	}

	// Validate endpoint URL format
	if _, err := url.Parse(endpoint); err != nil {
		resp.Diagnostics.AddError(
			"Invalid Endpoint URL",
			fmt.Sprintf("The provided endpoint URL is invalid: %s", err),
		)
		return
	}

	// Create HTTP client with configuration
	client := &http.Client{}

	// Store configuration for data sources and resources
	config := &ASMConfig{
		Client: sdk.NewClient(apiKey, endpoint, client),
	}

	resp.DataSourceData = config
	resp.ResourceData = config
}

func (p *MandiantASMProvider) Resources(ctx context.Context) []func() resource.Resource {
	return []func() resource.Resource{}
}

func (p *MandiantASMProvider) DataSources(ctx context.Context) []func() datasource.DataSource {
	return []func() datasource.DataSource{
		NewProjectsDataSource,
		NewCollectionsDataSource,
	}
}

func New(version string) func() provider.Provider {
	return func() provider.Provider {
		return &MandiantASMProvider{
			version: version,
		}
	}
}

// ASMConfig holds the provider configuration.
type ASMConfig struct {
	Client *sdk.Client
}
