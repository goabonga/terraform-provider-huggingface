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
	_ datasource.DataSource              = (*spaceVolumesDataSource)(nil)
	_ datasource.DataSourceWithConfigure = (*spaceVolumesDataSource)(nil)
)

// spaceVolumesDataSource is the huggingface_space_volumes data source: the
// volumes of a Space that the configuration does not manage.
type spaceVolumesDataSource struct {
	client *client.Client
}

// NewSpaceVolumesDataSource returns the huggingface_space_volumes data source.
func NewSpaceVolumesDataSource() datasource.DataSource {
	return &spaceVolumesDataSource{}
}

func (d *spaceVolumesDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_space_volumes"
}

func (d *spaceVolumesDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "The buckets and the repositories a Space that exists already mounts in its container.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Description: "Identifier of the volumes as a resource: the identifier of the Space.",
				Computed:    true,
			},
			"repo_id": schema.StringAttribute{
				Description: "Identifier of the Space: `namespace/name`.",
				Required:    true,
				Validators: []validator.String{
					stringvalidator.RegexMatches(spaceRepoID, "must be namespace/name"),
				},
			},
			"volumes": schema.ListNestedAttribute{
				Description: "Volumes of the Space; empty when it mounts nothing.",
				Computed:    true,
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"type": schema.StringAttribute{
							Description: "Kind of source: `bucket`, `model`, `dataset` or `space`.",
							Computed:    true,
						},
						"source": schema.StringAttribute{
							Description: "Identifier of the bucket or of the repository: `namespace/name`.",
							Computed:    true,
						},
						"mount_path": schema.StringAttribute{
							Description: "Where the source is mounted in the container.",
							Computed:    true,
						},
						"revision": schema.StringAttribute{
							Description: "Revision of a repository that is mounted. Null when the Space did not ask for one.",
							Computed:    true,
						},
						"path": schema.StringAttribute{
							Description: "Folder of the source that is mounted. Null when all of it is.",
							Computed:    true,
						},
						"read_only": schema.BoolAttribute{
							Description: "Whether the Space cannot write to the volume.",
							Computed:    true,
						},
					},
				},
			},
		},
	}
}

func (d *spaceVolumesDataSource) Configure(_ context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	d.client = hubClient(req.ProviderData, &resp.Diagnostics)
}

func (d *spaceVolumesDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var config spaceVolumesModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	if resp.Diagnostics.HasError() {
		return
	}
	repoID := config.RepoID.ValueString()
	volumes, err := d.client.GetSpaceVolumes(ctx, repoID)
	if err != nil {
		addHubError(&resp.Diagnostics, "Unable to read the volumes of the Space "+repoID, err)
		return
	}
	config.set(volumes)
	resp.Diagnostics.Append(resp.State.Set(ctx, &config)...)
}
