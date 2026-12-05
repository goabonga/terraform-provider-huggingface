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
	_ datasource.DataSource              = (*webhookDataSource)(nil)
	_ datasource.DataSourceWithConfigure = (*webhookDataSource)(nil)
)

// webhookDataSource is the huggingface_webhook data source: a webhook that
// the configuration does not manage.
type webhookDataSource struct {
	client *client.Client
}

// webhookDataModel is the state of the data source.
type webhookDataModel struct {
	ID        types.String `tfsdk:"id"`
	URL       types.String `tfsdk:"url"`
	Watched   types.Set    `tfsdk:"watched"`
	Domains   types.Set    `tfsdk:"domains"`
	HasSecret types.Bool   `tfsdk:"has_secret"`
	Disabled  types.Bool   `tfsdk:"disabled"`
}

// NewWebhookDataSource returns the huggingface_webhook data source.
func NewWebhookDataSource() datasource.DataSource {
	return &webhookDataSource{}
}

func (d *webhookDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_webhook"
}

func (d *webhookDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "A webhook of the owner of the token that exists already.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Description: "Identifier of the webhook, as its settings page shows it.",
				Required:    true,
				Validators: []validator.String{
					stringvalidator.LengthAtLeast(1),
				},
			},
			"url": schema.StringAttribute{
				Description: "Address the Hub sends the events to. Null for a webhook that runs a job.",
				Computed:    true,
			},
			"watched": schema.SetNestedAttribute{
				Description: "What the webhook watches.",
				Computed:    true,
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"type": schema.StringAttribute{
							Description: "Kind of what is watched: a kind of repository, `user` or `org`.",
							Computed:    true,
						},
						"name": schema.StringAttribute{
							Description: "Name of what is watched: `namespace/name` for a repository.",
							Computed:    true,
						},
					},
				},
			},
			"domains": schema.SetAttribute{
				Description: "Kinds of events the webhook receives: `repo`, `discussion`.",
				Computed:    true,
				ElementType: types.StringType,
			},
			"has_secret": schema.BoolAttribute{
				Description: "Whether the Hub sends a secret with every call. The Hub never gives the secret back.",
				Computed:    true,
			},
			"disabled": schema.BoolAttribute{
				Description: "Whether the webhook is disabled, by its owner or by the Hub.",
				Computed:    true,
			},
		},
	}
}

func (d *webhookDataSource) Configure(_ context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	d.client = hubClient(req.ProviderData, &resp.Diagnostics)
}

func (d *webhookDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var config webhookDataModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	if resp.Diagnostics.HasError() {
		return
	}
	webhook, err := d.client.GetWebhook(ctx, config.ID.ValueString())
	if err != nil {
		addHubError(&resp.Diagnostics, "Unable to read the webhook "+config.ID.ValueString(), err)
		return
	}
	var read webhookModel
	setWebhook(ctx, &read, webhook, &resp.Diagnostics)
	state := webhookDataModel{
		ID:        config.ID,
		URL:       read.URL,
		Watched:   read.Watched,
		Domains:   read.Domains,
		HasSecret: types.BoolValue(webhook.HasSecret),
		Disabled:  read.Disabled,
	}
	if webhook.URL == "" {
		state.URL = types.StringNull()
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}
