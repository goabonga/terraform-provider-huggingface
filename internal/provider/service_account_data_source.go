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
	_ datasource.DataSource              = (*serviceAccountDataSource)(nil)
	_ datasource.DataSourceWithConfigure = (*serviceAccountDataSource)(nil)
)

// serviceAccountDataSource is the huggingface_service_account data source:
// a service account that the configuration does not manage.
type serviceAccountDataSource struct {
	client *client.Client
}

// NewServiceAccountDataSource returns the huggingface_service_account data
// source.
func NewServiceAccountDataSource() datasource.DataSource {
	return &serviceAccountDataSource{}
}

func (d *serviceAccountDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_service_account"
}

func (d *serviceAccountDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "A service account of an organization that exists already.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Description: "Identifier of the service account as a resource: `organization/account_id`.",
				Computed:    true,
			},
			"organization": schema.StringAttribute{
				Description: "Name of the organization.",
				Required:    true,
				Validators:  []validator.String{stringvalidator.LengthAtLeast(1)},
			},
			"account_id": schema.StringAttribute{
				Description: "Identifier of the service account in its organization.",
				Required:    true,
				Validators:  []validator.String{stringvalidator.LengthAtLeast(1)},
			},
			"name": schema.StringAttribute{
				Description: "Display name of the service account.",
				Computed:    true,
			},
			"description": schema.StringAttribute{
				Description: "What the service account is used for, when it says so.",
				Computed:    true,
			},
			"username": schema.StringAttribute{
				Description: "Name of the service account as a user of the Hub.",
				Computed:    true,
			},
		},
	}
}

func (d *serviceAccountDataSource) Configure(_ context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	d.client = hubClient(req.ProviderData, &resp.Diagnostics)
}

func (d *serviceAccountDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var config serviceAccountModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	if resp.Diagnostics.HasError() {
		return
	}
	org, id := config.Organization.ValueString(), config.AccountID.ValueString()
	account, err := d.client.GetServiceAccount(ctx, org, id)
	if err != nil {
		addHubError(&resp.Diagnostics, "Unable to read the service account "+org+"/"+id, err)
		return
	}
	config.set(org, account)
	resp.Diagnostics.Append(resp.State.Set(ctx, &config)...)
}
