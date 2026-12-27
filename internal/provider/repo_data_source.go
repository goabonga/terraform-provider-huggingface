// SPDX-License-Identifier: MIT
// Copyright (c) 2026 Chris <goabonga@pm.me>

package provider

import (
	"context"
	"errors"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"github.com/goabonga/terraform-provider-huggingface/internal/client"
)

var (
	_ datasource.DataSource              = (*repoDataSource)(nil)
	_ datasource.DataSourceWithConfigure = (*repoDataSource)(nil)
)

// repoDataSource is the huggingface_repo data source: a model, a dataset or
// a Space that the configuration does not manage.
type repoDataSource struct {
	client *client.Client
}

// NewRepoDataSource returns the huggingface_repo data source.
func NewRepoDataSource() datasource.DataSource {
	return &repoDataSource{}
}

func (d *repoDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_repo"
}

func (d *repoDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "A repository of the Hub that exists already: a model, a dataset or a Space.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Description: "Identifier of the repository as a resource: `type/namespace/name`.",
				Computed:    true,
			},
			"type": schema.StringAttribute{
				Description: "Kind of repository: `model`, `dataset` or `space`. Defaults to `model`.",
				Optional:    true,
				Validators: []validator.String{
					stringvalidator.OneOf(client.RepoTypes...),
				},
			},
			"namespace": schema.StringAttribute{
				Description: "User or organization that owns the repository.",
				Required:    true,
				Validators: []validator.String{
					stringvalidator.LengthAtLeast(1),
				},
			},
			"name": schema.StringAttribute{
				Description: "Name of the repository in its namespace.",
				Required:    true,
				Validators: []validator.String{
					stringvalidator.LengthAtLeast(1),
				},
			},
			"private": schema.BoolAttribute{
				Description: "Whether the repository is private.",
				Computed:    true,
			},
			"sdk": schema.StringAttribute{
				Description: "SDK of a Space: `gradio`, `docker` or `static`. Null for another repository.",
				Computed:    true,
			},
			"gated": schema.StringAttribute{
				Description: "How the access to the repository is gated: its users ask for it and get " +
					"it at once (`auto`) or when an owner accepts (`manual`), or it is not gated (`none`).",
				Computed: true,
			},
			"discussions_disabled": schema.BoolAttribute{
				Description: "Whether the discussions and the pull requests of the repository are disabled. " +
					"Null when the token may not read them.",
				Computed: true,
			},
			"repo_id": schema.StringAttribute{
				Description: "Identifier of the repository on the Hub: `namespace/name`. It is the current " +
					"one when the repository was renamed.",
				Computed: true,
			},
			"url": schema.StringAttribute{
				Description: "Address of the page of the repository.",
				Computed:    true,
			},
		},
	}
}

func (d *repoDataSource) Configure(_ context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	d.client = hubClient(req.ProviderData, &resp.Diagnostics)
}

func (d *repoDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var config repoModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if config.Type.IsNull() {
		config.Type = types.StringValue(client.RepoTypeModel)
	}
	asked := config.ref()
	repo, err := d.client.GetRepo(ctx, asked)
	if err != nil {
		addHubError(&resp.Diagnostics, "Unable to read the "+asked.Type+" "+asked.ID(), err)
		return
	}
	// The configuration keeps the name it asked for; the identifiers follow
	// the repository when it was renamed.
	current := asked
	if namespace, name, ok := strings.Cut(repo.ID, "/"); ok {
		current.Namespace, current.Name = namespace, name
	}
	state := config
	state.ID = types.StringValue(repoImportID(current))
	state.RepoID = types.StringValue(current.ID())
	state.URL = types.StringValue(d.client.RepoURL(current))
	state.Private = types.BoolValue(repo.Private)
	state.Gated = gatedValue(repo.Gated)
	disabled, err := d.client.GetRepoDiscussionsDisabled(ctx, current)
	if err != nil && !errors.Is(err, client.ErrDiscussionsRefused) {
		addHubError(&resp.Diagnostics, "Unable to read the discussions of the "+current.Type+" "+current.ID(), err)
		return
	}
	state.DiscussionsDisabled = types.BoolNull()
	if err == nil {
		state.DiscussionsDisabled = types.BoolValue(disabled)
	}
	state.SDK = types.StringNull()
	if asked.Type == client.RepoTypeSpace {
		state.SDK = types.StringValue(repo.SDK)
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}
