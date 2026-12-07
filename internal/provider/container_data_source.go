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
	_ datasource.DataSource              = (*containerDataSource)(nil)
	_ datasource.DataSourceWithConfigure = (*containerDataSource)(nil)
)

// containerDataSource is the huggingface_container data source: a container that
// the configuration does not manage.
type containerDataSource struct {
	client *client.Client
}

// NewContainerDataSource returns the huggingface_container data source.
func NewContainerDataSource() datasource.DataSource {
	return &containerDataSource{}
}

func (d *containerDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_container"
}

func (d *containerDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "A container repository of the Hub that exists already: the place the tags of an image are pushed to.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Description: "Identifier of the container: `namespace/name`.",
				Computed:    true,
			},
			"namespace": schema.StringAttribute{
				Description: "User or organization that owns the container.",
				Required:    true,
				Validators: []validator.String{
					stringvalidator.LengthAtLeast(1),
				},
			},
			"name": schema.StringAttribute{
				Description: "Name of the container in its namespace.",
				Required:    true,
				Validators: []validator.String{
					stringvalidator.LengthAtLeast(1),
				},
			},
			"private": schema.BoolAttribute{
				Description: "Whether the container is private.",
				Computed:    true,
			},
			"description": schema.StringAttribute{
				Description: "Description of the container, when it has one.",
				Computed:    true,
			},
			"cdn_regions": schema.SetNestedAttribute{
				Description: "Regions of the cloud providers where the CDN of the Hub is warmed up with " +
					"the content of the container, when it has some.",
				Computed: true,
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"provider": schema.StringAttribute{
							Description: "Cloud provider: `gcp` or `aws`.",
							Computed:    true,
						},
						"region": schema.StringAttribute{
							Description: "Region of the cloud provider: `us` or `eu`.",
							Computed:    true,
						},
					},
				},
			},
			"url": schema.StringAttribute{
				Description: "Address of the page of the container.",
				Computed:    true,
			},
		},
	}
}

func (d *containerDataSource) Configure(_ context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	d.client = hubClient(req.ProviderData, &resp.Diagnostics)
}

func (d *containerDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var config containerModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	if resp.Diagnostics.HasError() {
		return
	}
	ref := config.ref()
	container, err := d.client.GetContainer(ctx, ref)
	if err != nil {
		addHubError(&resp.Diagnostics, "Unable to read the container "+ref.ID(), err)
		return
	}
	config.set(d.client, ref, container)
	resp.Diagnostics.Append(resp.State.Set(ctx, &config)...)
}
