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
	_ datasource.DataSource              = (*organizationMemberDataSource)(nil)
	_ datasource.DataSourceWithConfigure = (*organizationMemberDataSource)(nil)
)

// organizationMemberDataSource is the huggingface_organization_member
// data source: a member of an organization.
type organizationMemberDataSource struct {
	client *client.Client
}

// organizationMemberDataModel is the state of the data source.
type organizationMemberDataModel struct {
	ID           types.String `tfsdk:"id"`
	Organization types.String `tfsdk:"organization"`
	Username     types.String `tfsdk:"username"`
	Role         types.String `tfsdk:"role"`
	Fullname     types.String `tfsdk:"fullname"`
	External     types.Bool   `tfsdk:"external"`
}

// NewOrganizationMemberDataSource returns the
// huggingface_organization_member data source.
func NewOrganizationMemberDataSource() datasource.DataSource {
	return &organizationMemberDataSource{}
}

func (d *organizationMemberDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_organization_member"
}

func (d *organizationMemberDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "A member of an organization.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Description: "Identifier of the member as a resource: `organization/username`.",
				Computed:    true,
			},
			"organization": schema.StringAttribute{
				Description: "Name of the organization.",
				Required:    true,
				Validators:  []validator.String{stringvalidator.LengthAtLeast(1)},
			},
			"username": schema.StringAttribute{
				Description: "Name of the member.",
				Required:    true,
				Validators:  []validator.String{stringvalidator.LengthAtLeast(1)},
			},
			"role": schema.StringAttribute{
				Description: "Role of the member in the organization.",
				Computed:    true,
			},
			"fullname": schema.StringAttribute{
				Description: "Full name of the member.",
				Computed:    true,
			},
			"external": schema.BoolAttribute{
				Description: "Whether the member is an external collaborator, who does not sign in " +
					"with the SSO of the organization.",
				Computed: true,
			},
		},
	}
}

func (d *organizationMemberDataSource) Configure(_ context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	d.client = hubClient(req.ProviderData, &resp.Diagnostics)
}

func (d *organizationMemberDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var config organizationMemberDataModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	if resp.Diagnostics.HasError() {
		return
	}
	org, username := config.Organization.ValueString(), config.Username.ValueString()
	member, err := d.client.GetOrgMember(ctx, org, username)
	if err != nil {
		addHubError(&resp.Diagnostics, "Unable to read the member "+username+" of "+org, err)
		return
	}
	config.ID = types.StringValue(org + "/" + username)
	config.Role = types.StringValue(member.Role)
	config.Fullname = types.StringValue(member.Fullname)
	config.External = types.BoolValue(member.External)
	resp.Diagnostics.Append(resp.State.Set(ctx, &config)...)
}
