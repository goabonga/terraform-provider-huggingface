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
	_ datasource.DataSource              = (*repoFileDataSource)(nil)
	_ datasource.DataSourceWithConfigure = (*repoFileDataSource)(nil)
)

// repoFileDataSource is the huggingface_repo_file data source: a text file
// of a repository that the configuration does not manage.
type repoFileDataSource struct {
	client *client.Client
}

// repoFileDataModel is the state of the data source.
type repoFileDataModel struct {
	ID       types.String `tfsdk:"id"`
	RepoType types.String `tfsdk:"repo_type"`
	RepoID   types.String `tfsdk:"repo_id"`
	Revision types.String `tfsdk:"revision"`
	Path     types.String `tfsdk:"path"`
	Content  types.String `tfsdk:"content"`
	BlobID   types.String `tfsdk:"blob_id"`
	Size     types.Int64  `tfsdk:"size"`
}

// NewRepoFileDataSource returns the huggingface_repo_file data source.
func NewRepoFileDataSource() datasource.DataSource {
	return &repoFileDataSource{}
}

func (d *repoFileDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_repo_file"
}

func (d *repoFileDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "A text file of a repository that exists already, such as a configuration, read at " +
			"a branch, a tag or a commit. A large or binary file, stored with Git LFS, cannot be read.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Description: "Identifier of the file: `repo_type/namespace/name/revision:path`.",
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
			"revision": schema.StringAttribute{
				Description: "Revision the file is read at: a branch, a tag or a commit. Defaults to `main`.",
				Optional:    true,
				Validators: []validator.String{
					stringvalidator.LengthAtLeast(1),
				},
			},
			"path": schema.StringAttribute{
				Description: "Path of the file from the root of the repository, such as `config.json`.",
				Required:    true,
				Validators: []validator.String{
					repoPathValidator{},
				},
			},
			"content": schema.StringAttribute{
				Description: "Content of the file, as text.",
				Computed:    true,
			},
			"blob_id": schema.StringAttribute{
				Description: "Git identifier of the content of the file.",
				Computed:    true,
			},
			"size": schema.Int64Attribute{
				Description: "Size of the file, in bytes.",
				Computed:    true,
			},
		},
	}
}

func (d *repoFileDataSource) Configure(_ context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	d.client = hubClient(req.ProviderData, &resp.Diagnostics)
}

func (d *repoFileDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var config repoFileDataModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if config.RepoType.IsNull() {
		config.RepoType = types.StringValue(client.RepoTypeModel)
	}
	if config.Revision.IsNull() {
		config.Revision = types.StringValue(client.DefaultBranch)
	}
	repo, revision, file := gitRefRepo(config.RepoType, config.RepoID), config.Revision.ValueString(), config.Path.ValueString()
	summary := "Unable to read " + file + " at " + revision + " in the " + repo.Type + " " + repo.ID()
	found, err := d.client.GetRepoFile(ctx, repo, revision, file)
	if err != nil {
		addHubError(&resp.Diagnostics, summary, err)
		return
	}
	if !readableRepoFile(found, summary, &resp.Diagnostics) {
		return
	}
	content, err := d.client.ReadRepoFile(ctx, repo, revision, file)
	if err != nil {
		addHubError(&resp.Diagnostics, summary, err)
		return
	}
	config.ID = types.StringValue(repoFileID(repo, revision, file))
	config.Content = types.StringValue(content)
	config.BlobID = types.StringValue(found.BlobID)
	config.Size = types.Int64Value(found.Size)
	resp.Diagnostics.Append(resp.State.Set(ctx, &config)...)
}
