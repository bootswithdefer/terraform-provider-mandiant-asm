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
var _ datasource.DataSource = &ProjectsDataSource{}

func NewProjectsDataSource() datasource.DataSource {
	return &ProjectsDataSource{}
}

// ProjectsDataSource defines the data source implementation.
type ProjectsDataSource struct {
	client *sdk.Client
}

// ProjectsDataSourceModel describes the data source data model.
type ProjectsDataSourceModel struct {
	Projects []ProjectModel `tfsdk:"projects"`
	ID       types.String   `tfsdk:"id"`
}

type ProjectModel struct {
	ID               types.Int64  `tfsdk:"id"`
	UUID             types.String `tfsdk:"uuid"`
	Name             types.String `tfsdk:"name"`
	Icon             types.String `tfsdk:"icon"`
	Role             types.String `tfsdk:"role"`
	OwnerEmail       types.String `tfsdk:"owner_email"`
	Description      types.String `tfsdk:"description"`
	OrganizationName types.String `tfsdk:"organization_name"`
	OrganizationUUID types.String `tfsdk:"organization_uuid"`
	PlanStatus       types.String `tfsdk:"plan_status"`
	Deleted          types.Bool   `tfsdk:"deleted"`
	Primary          types.Bool   `tfsdk:"primary"`
	CreatedAt        types.String `tfsdk:"created_at"`
}

func (d *ProjectsDataSource) Metadata(ctx context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_projects"
}

func (d *ProjectsDataSource) Schema(ctx context.Context, req datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Fetches the list of projects from Mandiant ASM.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "Placeholder identifier",
			},
			"projects": schema.ListNestedAttribute{
				Computed:            true,
				MarkdownDescription: "List of projects",
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"id": schema.Int64Attribute{
							Computed:            true,
							MarkdownDescription: "Project ID",
						},
						"uuid": schema.StringAttribute{
							Computed:            true,
							MarkdownDescription: "Project UUID",
						},
						"name": schema.StringAttribute{
							Computed:            true,
							MarkdownDescription: "Project name",
						},
						"icon": schema.StringAttribute{
							Computed:            true,
							MarkdownDescription: "Project icon",
						},
						"role": schema.StringAttribute{
							Computed:            true,
							MarkdownDescription: "User role in project",
						},
						"owner_email": schema.StringAttribute{
							Computed:            true,
							MarkdownDescription: "Project owner email",
						},
						"description": schema.StringAttribute{
							Computed:            true,
							MarkdownDescription: "Project description",
						},
						"organization_name": schema.StringAttribute{
							Computed:            true,
							MarkdownDescription: "Organization name",
						},
						"organization_uuid": schema.StringAttribute{
							Computed:            true,
							MarkdownDescription: "Organization UUID",
						},
						"plan_status": schema.StringAttribute{
							Computed:            true,
							MarkdownDescription: "Plan status",
						},
						"deleted": schema.BoolAttribute{
							Computed:            true,
							MarkdownDescription: "Whether project is deleted",
						},
						"primary": schema.BoolAttribute{
							Computed:            true,
							MarkdownDescription: "Whether project is primary",
						},
						"created_at": schema.StringAttribute{
							Computed:            true,
							MarkdownDescription: "Project creation timestamp",
						},
					},
				},
			},
		},
	}
}

func (d *ProjectsDataSource) Configure(ctx context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}

	config, ok := req.ProviderData.(*ASMConfig)
	if !ok {
		resp.Diagnostics.AddError(
			"Unexpected Data Source Configure Type",
			fmt.Sprintf("Expected *ASMConfig, got: %T", req.ProviderData),
		)
		return
	}

	d.client = config.Client
}

func (d *ProjectsDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var data ProjectsDataSourceModel

	resp.Diagnostics.Append(req.Config.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	// Get projects using SDK
	projects, err := d.client.GetProjects(ctx)
	if err != nil {
		resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Unable to read projects: %s", err))
		return
	}

	// Map response to model
	data.ID = types.StringValue("projects")
	data.Projects = make([]ProjectModel, len(projects))

	for i, project := range projects {
		data.Projects[i] = ProjectModel{
			ID:               types.Int64Value(project.ID),
			UUID:             types.StringValue(project.UUID),
			Name:             types.StringValue(project.Name),
			OwnerEmail:       types.StringValue(project.OwnerEmail),
			OrganizationName: types.StringValue(project.OrganizationName),
			OrganizationUUID: types.StringValue(project.OrganizationUUID),
			PlanStatus:       types.StringValue(project.PlanStatus),
			Deleted:          types.BoolValue(project.Deleted),
			Primary:          types.BoolValue(project.Primary),
			CreatedAt:        types.StringValue(project.CreatedAt),
			Role:             types.StringValue(project.Role),
		}

		if project.Description != "" {
			data.Projects[i].Description = types.StringValue(project.Description)
		} else {
			data.Projects[i].Description = types.StringNull()
		}

		if project.Icon != "" {
			data.Projects[i].Icon = types.StringValue(project.Icon)
		} else {
			data.Projects[i].Icon = types.StringNull()
		}
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}
