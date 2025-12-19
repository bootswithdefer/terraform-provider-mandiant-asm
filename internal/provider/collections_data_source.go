// Copyright (c) HashiCorp, Inc.
// SPDX-License-Identifier: MPL-2.0

package provider

import (
	"context"
	"fmt"

	"github.com/enterprise-technology/terraform-provider-mandiant-asm/internal/sdk"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// Ensure provider defined types fully satisfy framework interfaces.
var _ datasource.DataSource = &CollectionsDataSource{}

func NewCollectionsDataSource() datasource.DataSource {
	return &CollectionsDataSource{}
}

// CollectionsDataSource defines the data source implementation.
type CollectionsDataSource struct {
	client *sdk.Client
}

// CollectionsDataSourceModel describes the data source data model.
type CollectionsDataSourceModel struct {
	ID          types.String      `tfsdk:"id"`
	ProjectID   types.String      `tfsdk:"project_id"`
	Collections []CollectionModel `tfsdk:"collections"`
}

type CollectionModel struct {
	ID            types.Int64  `tfsdk:"id"`
	UUID          types.String `tfsdk:"uuid"`
	Name          types.String `tfsdk:"name"`
	PrintableName types.String `tfsdk:"printable_name"`
	Type          types.String `tfsdk:"type"`
	EntityCount   types.Int64  `tfsdk:"entity_count"`
	CreatedAt     types.String `tfsdk:"created_at"`
	ProjectID     types.Int64  `tfsdk:"project_id"`
	ProjectUUID   types.String `tfsdk:"project_uuid"`
	ProjectName   types.String `tfsdk:"project_name"`
}

func (d *CollectionsDataSource) Metadata(ctx context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_collections"
}

func (d *CollectionsDataSource) Schema(ctx context.Context, req datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Collections data source",

		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				MarkdownDescription: "Collections identifier",
				Computed:            true,
			},
			"project_id": schema.StringAttribute{
				MarkdownDescription: "Project ID to retrieve collections for",
				Required:            true,
			},
			"collections": schema.ListNestedAttribute{
				MarkdownDescription: "List of collections",
				Computed:            true,
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"id": schema.Int64Attribute{
							MarkdownDescription: "Collection ID",
							Computed:            true,
						},
						"uuid": schema.StringAttribute{
							MarkdownDescription: "Collection UUID",
							Computed:            true,
						},
						"name": schema.StringAttribute{
							MarkdownDescription: "Collection name",
							Computed:            true,
						},
						"printable_name": schema.StringAttribute{
							MarkdownDescription: "Collection printable name",
							Computed:            true,
						},
						"type": schema.StringAttribute{
							MarkdownDescription: "Collection type",
							Computed:            true,
						},
						"entity_count": schema.Int64Attribute{
							MarkdownDescription: "Number of entities in collection",
							Computed:            true,
						},
						"created_at": schema.StringAttribute{
							MarkdownDescription: "Collection creation timestamp",
							Computed:            true,
						},
						"project_id": schema.Int64Attribute{
							MarkdownDescription: "Project ID",
							Computed:            true,
						},
						"project_uuid": schema.StringAttribute{
							MarkdownDescription: "Project UUID",
							Computed:            true,
						},
						"project_name": schema.StringAttribute{
							MarkdownDescription: "Project name",
							Computed:            true,
						},
					},
				},
			},
		},
	}
}

func (d *CollectionsDataSource) Configure(ctx context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}

	config, ok := req.ProviderData.(*ASMConfig)

	if !ok {
		resp.Diagnostics.AddError(
			"Unexpected Data Source Configure Type",
			fmt.Sprintf("Expected *ASMConfig, got: %T. Please report this issue to the provider developers.", req.ProviderData),
		)

		return
	}

	d.client = config.Client
}

func (d *CollectionsDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var data CollectionsDataSourceModel

	// Read Terraform configuration data into the model
	resp.Diagnostics.Append(req.Config.Get(ctx, &data)...)

	if resp.Diagnostics.HasError() {
		return
	}

	// Get collections using SDK
	collections, err := d.client.GetCollections(ctx, data.ProjectID.ValueString())
	if err != nil {
		resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Unable to read collections: %s", err))
		return
	}

	// Map response to model
	data.ID = types.StringValue("collections")
	data.Collections = make([]CollectionModel, len(collections))

	for i, collection := range collections {
		data.Collections[i] = CollectionModel{
			ID:            types.Int64Value(collection.ID),
			UUID:          types.StringValue(collection.UUID),
			Name:          types.StringValue(collection.Name),
			PrintableName: types.StringValue(collection.PrintableName),
			Type:          types.StringValue(collection.Type),
			EntityCount:   types.Int64Value(collection.EntityCount),
			CreatedAt:     types.StringValue(collection.CreatedAt),
			ProjectID:     types.Int64Value(collection.ProjectID),
			ProjectUUID:   types.StringValue(collection.ProjectUUID),
			ProjectName:   types.StringValue(collection.ProjectName),
		}
	}

	// Save data into Terraform state
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}
