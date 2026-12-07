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
	_ datasource.DataSource              = (*repoTagDataSource)(nil)
	_ datasource.DataSourceWithConfigure = (*repoTagDataSource)(nil)
)

// repoTagDataSource is the huggingface_repo_tag data source: a tag that
// the configuration does not manage.
type repoTagDataSource struct {
	client *client.Client
}

// repoTagDataModel is the state of the data source.
type repoTagDataModel struct {
	ID           types.String `tfsdk:"id"`
	RepoType     types.String `tfsdk:"repo_type"`
	RepoID       types.String `tfsdk:"repo_id"`
	Name         types.String `tfsdk:"name"`
	TargetCommit types.String `tfsdk:"target_commit"`
}

// NewRepoTagDataSource returns the huggingface_repo_tag data source.
func NewRepoTagDataSource() datasource.DataSource {
	return &repoTagDataSource{}
}

func (d *repoTagDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_repo_tag"
}

func (d *repoTagDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "A tag of a repository that exists already.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Description: "Identifier of the tag as a resource: `repo_type/namespace/name/tag`.",
				Computed:    true,
			},
			"repo_type": schema.StringAttribute{
				Description: "Kind of the repository: `model`, `dataset`, `space` or `kernel`. Defaults to `model`.",
				Optional:    true,
				Validators: []validator.String{
					stringvalidator.OneOf(client.RepoTypes...),
				},
			},
			"repo_id": schema.StringAttribute{
				Description: "Identifier of the repository: `namespace/name`.",
				Required:    true,
				Validators: []validator.String{
					stringvalidator.RegexMatches(spaceRepoID, "must be namespace/name"),
				},
			},
			"name": schema.StringAttribute{
				Description: "Name of the tag.",
				Required:    true,
				Validators: []validator.String{
					stringvalidator.LengthAtLeast(1),
				},
			},
			"target_commit": schema.StringAttribute{
				Description: "Commit the tag marks, or the identifier of the tag itself when it has a message.",
				Computed:    true,
			},
		},
	}
}

func (d *repoTagDataSource) Configure(_ context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	d.client = hubClient(req.ProviderData, &resp.Diagnostics)
}

func (d *repoTagDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var config repoTagDataModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if config.RepoType.IsNull() {
		config.RepoType = types.StringValue(client.RepoTypeModel)
	}
	repo, name := gitRefRepo(config.RepoType, config.RepoID), config.Name.ValueString()
	found, err := d.client.GetTag(ctx, repo, name)
	if err != nil {
		addHubError(&resp.Diagnostics, "Unable to read the tag "+name+" of the "+repo.Type+" "+repo.ID(), err)
		return
	}
	config.ID = types.StringValue(gitRefID(repo, name))
	config.TargetCommit = types.StringValue(found.TargetCommit)
	resp.Diagnostics.Append(resp.State.Set(ctx, &config)...)
}
