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
	_ datasource.DataSource              = (*spaceVariableDataSource)(nil)
	_ datasource.DataSourceWithConfigure = (*spaceVariableDataSource)(nil)
)

// spaceVariableDataSource is the huggingface_space_variable data source:
// a variable of a Space that the configuration does not manage.
type spaceVariableDataSource struct {
	client *client.Client
}

// spaceVariableDataModel is the state of the data source.
type spaceVariableDataModel struct {
	ID          types.String `tfsdk:"id"`
	RepoID      types.String `tfsdk:"repo_id"`
	Key         types.String `tfsdk:"key"`
	Value       types.String `tfsdk:"value"`
	Description types.String `tfsdk:"description"`
}

// NewSpaceVariableDataSource returns the huggingface_space_variable data source.
func NewSpaceVariableDataSource() datasource.DataSource {
	return &spaceVariableDataSource{}
}

func (d *spaceVariableDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_space_variable"
}

func (d *spaceVariableDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "A variable of a Space that exists already: a public environment variable of its container.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Description: "Identifier of the variable as a resource: `namespace/name/KEY`.",
				Computed:    true,
			},
			"repo_id": schema.StringAttribute{
				Description: "Identifier of the Space: `namespace/name`.",
				Required:    true,
				Validators: []validator.String{
					stringvalidator.RegexMatches(spaceRepoID, "must be namespace/name"),
				},
			},
			"key": schema.StringAttribute{
				Description: "Name of the environment variable.",
				Required:    true,
				Validators: []validator.String{
					stringvalidator.RegexMatches(spaceKey, "must be a letter followed by letters, digits and underscores"),
				},
			},
			"value": schema.StringAttribute{
				Description: "Value of the variable.",
				Computed:    true,
			},
			"description": schema.StringAttribute{
				Description: "What the variable is for.",
				Computed:    true,
			},
		},
	}
}

func (d *spaceVariableDataSource) Configure(_ context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	d.client = hubClient(req.ProviderData, &resp.Diagnostics)
}

func (d *spaceVariableDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var config spaceVariableDataModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	if resp.Diagnostics.HasError() {
		return
	}
	repoID, key := config.RepoID.ValueString(), config.Key.ValueString()
	found, err := d.client.GetSpaceVariable(ctx, repoID, key)
	if err != nil {
		addHubError(&resp.Diagnostics, "Unable to read the variable "+key+" of the Space "+repoID, err)
		return
	}
	config.ID = types.StringValue(repoID + "/" + key)
	config.Value = types.StringValue(found.Value)
	config.Description = types.StringValue(found.Description)
	resp.Diagnostics.Append(resp.State.Set(ctx, &config)...)
}
