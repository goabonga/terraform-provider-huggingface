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
	_ datasource.DataSource              = (*resourceGroupDataSource)(nil)
	_ datasource.DataSourceWithConfigure = (*resourceGroupDataSource)(nil)
)

// resourceGroupDataSource is the huggingface_resource_group data source: a
// resource group that the configuration does not manage.
type resourceGroupDataSource struct {
	client *client.Client
}

// NewResourceGroupDataSource returns the huggingface_resource_group data
// source.
func NewResourceGroupDataSource() datasource.DataSource {
	return &resourceGroupDataSource{}
}

func (d *resourceGroupDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_resource_group"
}

func (d *resourceGroupDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "A resource group of an organization that exists already.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Description: "Identifier of the resource group as a resource: `organization/group_id`.",
				Computed:    true,
			},
			"organization": schema.StringAttribute{
				Description: "Name of the organization.",
				Required:    true,
				Validators:  []validator.String{stringvalidator.LengthAtLeast(1)},
			},
			"group_id": schema.StringAttribute{
				Description: "Identifier of the resource group in its organization.",
				Required:    true,
				Validators:  []validator.String{stringvalidator.LengthAtLeast(1)},
			},
			"name": schema.StringAttribute{
				Description: "Name of the resource group.",
				Computed:    true,
			},
			"description": schema.StringAttribute{
				Description: "Description of the resource group, when it has one.",
				Computed:    true,
			},
		},
	}
}

func (d *resourceGroupDataSource) Configure(_ context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	d.client = hubClient(req.ProviderData, &resp.Diagnostics)
}

func (d *resourceGroupDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var config resourceGroupModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	if resp.Diagnostics.HasError() {
		return
	}
	org, id := config.Organization.ValueString(), config.GroupID.ValueString()
	group, err := d.client.GetResourceGroup(ctx, org, id)
	if err != nil {
		addHubError(&resp.Diagnostics, "Unable to read the resource group "+org+"/"+id, err)
		return
	}
	config.set(org, group)
	resp.Diagnostics.Append(resp.State.Set(ctx, &config)...)
}
