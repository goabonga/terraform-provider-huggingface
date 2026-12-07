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
	_ datasource.DataSource              = (*spaceCustomDomainDataSource)(nil)
	_ datasource.DataSourceWithConfigure = (*spaceCustomDomainDataSource)(nil)
)

// spaceCustomDomainDataSource is the huggingface_space_custom_domain data
// source: the custom domain of a Space that the configuration does not
// manage.
type spaceCustomDomainDataSource struct {
	client *client.Client
}

// NewSpaceCustomDomainDataSource returns the
// huggingface_space_custom_domain data source.
func NewSpaceCustomDomainDataSource() datasource.DataSource {
	return &spaceCustomDomainDataSource{}
}

func (d *spaceCustomDomainDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_space_custom_domain"
}

func (d *spaceCustomDomainDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "The domain of its owner a Space that exists already is served on, besides its `hf.space` one.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Description: "Identifier of the domain as a resource: the identifier of the Space.",
				Computed:    true,
			},
			"repo_id": schema.StringAttribute{
				Description: "Identifier of the Space: `namespace/name`.",
				Required:    true,
				Validators: []validator.String{
					stringvalidator.RegexMatches(spaceRepoID, "must be namespace/name"),
				},
			},
			"domain": schema.StringAttribute{
				Description: "Domain the Space is served on. Null when it has no custom domain.",
				Computed:    true,
			},
			"status": schema.StringAttribute{
				Description: "How far the Hub is with the domain, such as `PENDING` or `READY`. Null " +
					"when the Space has no custom domain.",
				Computed: true,
			},
		},
	}
}

func (d *spaceCustomDomainDataSource) Configure(_ context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	d.client = hubClient(req.ProviderData, &resp.Diagnostics)
}

func (d *spaceCustomDomainDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var config spaceCustomDomainModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	if resp.Diagnostics.HasError() {
		return
	}
	repoID := config.RepoID.ValueString()
	// A Space without a custom domain answers as a Space that does not
	// exist: the Space is read first.
	if _, err := d.client.GetSpaceRuntime(ctx, repoID); err != nil {
		addHubError(&resp.Diagnostics, "Unable to read the Space "+repoID, err)
		return
	}
	config.ID = config.RepoID
	config.Domain, config.Status = types.StringNull(), types.StringNull()
	domain, err := d.client.GetSpaceCustomDomain(ctx, repoID)
	switch {
	case client.IsNotFound(err):
	case err != nil:
		addHubError(&resp.Diagnostics, "Unable to read the custom domain of the Space "+repoID, err)
		return
	default:
		config.Domain = types.StringValue(domain.Domain)
		config.Status = types.StringValue(domain.Stage)
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &config)...)
}
