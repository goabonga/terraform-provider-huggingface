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
	_ datasource.DataSource              = (*repoTrustedPublisherDataSource)(nil)
	_ datasource.DataSourceWithConfigure = (*repoTrustedPublisherDataSource)(nil)
)

// repoTrustedPublisherDataSource is the huggingface_repo_trusted_publisher
// data source: a trusted publisher that the configuration does not manage.
type repoTrustedPublisherDataSource struct {
	client *client.Client
}

// NewRepoTrustedPublisherDataSource returns the
// huggingface_repo_trusted_publisher data source.
func NewRepoTrustedPublisherDataSource() datasource.DataSource {
	return &repoTrustedPublisherDataSource{}
}

func (d *repoTrustedPublisherDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_repo_trusted_publisher"
}

func (d *repoTrustedPublisherDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "A trusted publisher of a repository that exists already.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Description: "Identifier of the trusted publisher as a resource: `repo_type/namespace/name/publisher_id`.",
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
			"publisher_id": schema.StringAttribute{
				Description: "Identifier of the trusted publisher in its repository.",
				Required:    true,
				Validators: []validator.String{
					stringvalidator.LengthAtLeast(1),
				},
			},
			"issuer_url": schema.StringAttribute{
				Description: "Address of the OIDC issuer.",
				Computed:    true,
			},
			"claims": schema.MapNestedAttribute{
				Description: "Claims a token must match, by the name of the claim.",
				Computed:    true,
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"kind": schema.StringAttribute{
							Description: "How the claim is matched: `eq` or `prefix`.",
							Computed:    true,
						},
						"value": schema.StringAttribute{
							Description: "Value the claim is matched with.",
							Computed:    true,
						},
					},
				},
			},
			"permissions": schema.SetAttribute{
				Description: "What the exchanged token may do on the repository.",
				Computed:    true,
				ElementType: types.StringType,
			},
		},
	}
}

func (d *repoTrustedPublisherDataSource) Configure(_ context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	d.client = hubClient(req.ProviderData, &resp.Diagnostics)
}

func (d *repoTrustedPublisherDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var config repoTrustedPublisherModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if config.RepoType.IsNull() {
		config.RepoType = types.StringValue(client.RepoTypeModel)
	}
	repo, id := gitRefRepo(config.RepoType, config.RepoID), config.PublisherID.ValueString()
	found, err := d.client.GetTrustedPublisher(ctx, repo, id)
	if err != nil {
		addHubError(&resp.Diagnostics, "Unable to read the trusted publisher "+id+" of the "+repo.Type+" "+repo.ID(), err)
		return
	}
	config.set(ctx, repo, found, &resp.Diagnostics)
	resp.Diagnostics.Append(resp.State.Set(ctx, &config)...)
}
