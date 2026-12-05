// SPDX-License-Identifier: MIT
// Copyright (c) 2026 Chris <goabonga@pm.me>

package provider

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"

	"github.com/goabonga/terraform-provider-huggingface/internal/client"
)

var (
	_ datasource.DataSource              = (*resourceGroupMemberDataSource)(nil)
	_ datasource.DataSourceWithConfigure = (*resourceGroupMemberDataSource)(nil)
)

// resourceGroupMemberDataSource is the huggingface_resource_group_member
// data source: a member of a resource group that the configuration does
// not manage.
type resourceGroupMemberDataSource struct {
	client *client.Client
}

// NewResourceGroupMemberDataSource returns the
// huggingface_resource_group_member data source.
func NewResourceGroupMemberDataSource() datasource.DataSource {
	return &resourceGroupMemberDataSource{}
}

func (d *resourceGroupMemberDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_resource_group_member"
}

func (d *resourceGroupMemberDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	required := []validator.String{stringvalidator.LengthAtLeast(1)}
	resp.Schema = schema.Schema{
		Description: "A member of a resource group that is in it already.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Description: "Identifier of the membership as a resource: `organization/resource_group_id/username`.",
				Computed:    true,
			},
			"organization": schema.StringAttribute{
				Description: "Name of the organization.",
				Required:    true,
				Validators:  required,
			},
			"resource_group_id": schema.StringAttribute{
				Description: "Identifier of the resource group.",
				Required:    true,
				Validators:  required,
			},
			"username": schema.StringAttribute{
				Description: "Name of the user.",
				Required:    true,
				Validators:  required,
			},
			"role": schema.StringAttribute{
				Description: "Role of the user in the group; `inherit` is the role the user has in the organization.",
				Computed:    true,
			},
		},
	}
}

func (d *resourceGroupMemberDataSource) Configure(_ context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	d.client = hubClient(req.ProviderData, &resp.Diagnostics)
}

func (d *resourceGroupMemberDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var config resourceGroupMemberModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if err := config.read(ctx, d.client); err != nil {
		addHubError(&resp.Diagnostics, "Unable to read "+config.describe(), err)
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &config)...)
}
