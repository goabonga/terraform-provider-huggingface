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
	_ datasource.DataSource              = (*bucketDataSource)(nil)
	_ datasource.DataSourceWithConfigure = (*bucketDataSource)(nil)
)

// bucketDataSource is the huggingface_bucket data source: a bucket that
// the configuration does not manage.
type bucketDataSource struct {
	client *client.Client
}

// NewBucketDataSource returns the huggingface_bucket data source.
func NewBucketDataSource() datasource.DataSource {
	return &bucketDataSource{}
}

func (d *bucketDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_bucket"
}

func (d *bucketDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "A storage bucket of the Hub that exists already.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Description: "Identifier of the bucket: `namespace/name`.",
				Computed:    true,
			},
			"namespace": schema.StringAttribute{
				Description: "User or organization that owns the bucket.",
				Required:    true,
				Validators: []validator.String{
					stringvalidator.LengthAtLeast(1),
				},
			},
			"name": schema.StringAttribute{
				Description: "Name of the bucket in its namespace.",
				Required:    true,
				Validators: []validator.String{
					stringvalidator.LengthAtLeast(1),
				},
			},
			"private": schema.BoolAttribute{
				Description: "Whether the bucket is private.",
				Computed:    true,
			},
			"description": schema.StringAttribute{
				Description: "Description of the bucket, when it has one.",
				Computed:    true,
			},
			"cdn_regions": schema.SetNestedAttribute{
				Description: "Regions of the cloud providers where the CDN of the Hub is warmed up with " +
					"the content of the bucket, when it has some.",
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
				Description: "Address of the page of the bucket.",
				Computed:    true,
			},
		},
	}
}

func (d *bucketDataSource) Configure(_ context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	d.client = hubClient(req.ProviderData, &resp.Diagnostics)
}

func (d *bucketDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var config bucketModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	if resp.Diagnostics.HasError() {
		return
	}
	ref := config.ref()
	bucket, err := d.client.GetBucket(ctx, ref)
	if err != nil {
		addHubError(&resp.Diagnostics, "Unable to read the bucket "+ref.ID(), err)
		return
	}
	config.set(d.client, ref, bucket)
	resp.Diagnostics.Append(resp.State.Set(ctx, &config)...)
}
