// SPDX-License-Identifier: MIT
// Copyright (c) 2026 Chris <goabonga@pm.me>

package provider

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"github.com/goabonga/terraform-provider-huggingface/internal/client"
)

var (
	_ datasource.DataSource              = (*organizationNetworkSecurityDataSource)(nil)
	_ datasource.DataSourceWithConfigure = (*organizationNetworkSecurityDataSource)(nil)
)

// organizationNetworkSecurityDataSource is the
// huggingface_organization_network_security data source.
type organizationNetworkSecurityDataSource struct {
	client *client.Client
}

// NewOrganizationNetworkSecurityDataSource returns the
// huggingface_organization_network_security data source.
func NewOrganizationNetworkSecurityDataSource() datasource.DataSource {
	return &organizationNetworkSecurityDataSource{}
}

func (d *organizationNetworkSecurityDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_organization_network_security"
}

func (d *organizationNetworkSecurityDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "The network security settings of an organization.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Description: "Identifier of the settings: the name of the organization.",
				Computed:    true,
			},
			"organization": schema.StringAttribute{
				Description: "Name of the organization.",
				Required:    true,
				Validators:  []validator.String{stringvalidator.LengthAtLeast(1)},
			},
			"enforce_auth": schema.BoolAttribute{
				Description: "Whether the requests to the repositories of the organization must be authenticated.",
				Computed:    true,
			},
			"enforce_ip_restriction": schema.BoolAttribute{
				Description: "Whether the repositories of the organization are only reached from the addresses of `ip_ranges`.",
				Computed:    true,
			},
			"high_rate_limits": schema.BoolAttribute{
				Description: "Whether the addresses of `ip_ranges` get higher rate limits.",
				Computed:    true,
			},
			"ip_ranges": schema.SetAttribute{
				Description: "CIDR ranges of the addresses of the organization.",
				Computed:    true,
				ElementType: types.StringType,
			},
			"keep_repos_metadata_visible": schema.BoolAttribute{
				Description: "Whether the metadata of the repositories stays visible to the requests the other settings refuse.",
				Computed:    true,
			},
		},
	}
}

func (d *organizationNetworkSecurityDataSource) Configure(_ context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	d.client = hubClient(req.ProviderData, &resp.Diagnostics)
}

func (d *organizationNetworkSecurityDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var config organizationNetworkSecurityModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	if resp.Diagnostics.HasError() {
		return
	}
	org := config.Organization.ValueString()
	settings, err := d.client.GetNetworkSecurity(ctx, org)
	if err != nil {
		addHubError(&resp.Diagnostics, "Unable to read the network security settings of "+org, err)
		return
	}
	config.set(ctx, org, settings, &resp.Diagnostics)
	resp.Diagnostics.Append(resp.State.Set(ctx, &config)...)
}
