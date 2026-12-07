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
	_ datasource.DataSource              = (*repoAccessGrantDataSource)(nil)
	_ datasource.DataSourceWithConfigure = (*repoAccessGrantDataSource)(nil)
)

// repoAccessGrantDataSource is the huggingface_repo_access_grant data
// source: the access a user has to a gated repository, which the
// configuration does not manage.
type repoAccessGrantDataSource struct {
	client *client.Client
}

// NewRepoAccessGrantDataSource returns the huggingface_repo_access_grant
// data source.
func NewRepoAccessGrantDataSource() datasource.DataSource {
	return &repoAccessGrantDataSource{}
}

func (d *repoAccessGrantDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_repo_access_grant"
}

func (d *repoAccessGrantDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "The access a user has to a gated repository already. Reading it fails for a " +
			"user without the access.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Description: "Identifier of the grant as a resource: `repo_type/namespace/name/user`.",
				Computed:    true,
			},
			"repo_type": schema.StringAttribute{
				Description: "Kind of the repository: `model` or `dataset`. Defaults to `model`.",
				Optional:    true,
				Validators: []validator.String{
					stringvalidator.OneOf(accessGrantRepoTypes...),
				},
			},
			"repo_id": schema.StringAttribute{
				Description: "Identifier of the repository: `namespace/name`.",
				Required:    true,
				Validators: []validator.String{
					stringvalidator.RegexMatches(spaceRepoID, "must be namespace/name"),
				},
			},
			"user": schema.StringAttribute{
				Description: "Name of the user who has the access.",
				Required:    true,
				Validators: []validator.String{
					stringvalidator.RegexMatches(userName, "must be the name of a user"),
				},
			},
		},
	}
}

func (d *repoAccessGrantDataSource) Configure(_ context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	d.client = hubClient(req.ProviderData, &resp.Diagnostics)
}

func (d *repoAccessGrantDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var config repoAccessGrantModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if config.RepoType.IsNull() {
		config.RepoType = types.StringValue(client.RepoTypeModel)
	}
	repo, user := gitRefRepo(config.RepoType, config.RepoID), config.User.ValueString()
	granted, err := d.client.HasRepoAccess(ctx, repo, user)
	if err != nil {
		addHubError(&resp.Diagnostics, "Unable to read the access of "+user+" to the "+repo.Type+" "+repo.ID(), err)
		return
	}
	if !granted {
		resp.Diagnostics.AddError("No access of "+user+" to the "+repo.Type+" "+repo.ID(),
			"The user was not given the access to the repository. Give it with a "+
				"huggingface_repo_access_grant resource, or accept their request on the Hub.")
		return
	}
	config.ID = types.StringValue(gitRefID(repo, user))
	resp.Diagnostics.Append(resp.State.Set(ctx, &config)...)
}
