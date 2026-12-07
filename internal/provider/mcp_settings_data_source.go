// SPDX-License-Identifier: MIT
// Copyright (c) 2026 Chris <goabonga@pm.me>

package provider

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"github.com/goabonga/terraform-provider-huggingface/internal/client"
)

var (
	_ datasource.DataSource              = (*mcpSettingsDataSource)(nil)
	_ datasource.DataSourceWithConfigure = (*mcpSettingsDataSource)(nil)
)

// mcpSettingsDataSource is the huggingface_mcp_settings data source: the
// MCP settings of the owner of the token, which the configuration does not
// manage.
type mcpSettingsDataSource struct {
	client *client.Client
}

// NewMCPSettingsDataSource returns the huggingface_mcp_settings data
// source.
func NewMCPSettingsDataSource() datasource.DataSource {
	return &mcpSettingsDataSource{}
}

func (d *mcpSettingsDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_mcp_settings"
}

func (d *mcpSettingsDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "The MCP settings of the owner of the token, as they are: the Spaces the MCP " +
			"server of the Hub offers as tools to their agents.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Description: "Identifier of the settings: `" + mcpSettingsID + "`.",
				Computed:    true,
			},
			"spaces": schema.SetAttribute{
				Description: "Spaces offered as tools: `namespace/name`.",
				Computed:    true,
				ElementType: types.StringType,
			},
		},
	}
}

func (d *mcpSettingsDataSource) Configure(_ context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	d.client = hubClient(req.ProviderData, &resp.Diagnostics)
}

func (d *mcpSettingsDataSource) Read(ctx context.Context, _ datasource.ReadRequest, resp *datasource.ReadResponse) {
	settings, err := d.client.GetMCPSettings(ctx)
	if err != nil {
		addHubError(&resp.Diagnostics, "Unable to read the MCP settings", err)
		return
	}
	var state mcpSettingsModel
	state.set(settings)
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}
