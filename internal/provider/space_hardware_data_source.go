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
	_ datasource.DataSource              = (*spaceHardwareDataSource)(nil)
	_ datasource.DataSourceWithConfigure = (*spaceHardwareDataSource)(nil)
)

// spaceHardwareDataSource is the huggingface_space_hardware data source:
// the hardware of a Space that the configuration does not manage.
type spaceHardwareDataSource struct {
	client *client.Client
}

// spaceHardwareDataModel is the state of the data source.
type spaceHardwareDataModel struct {
	ID        types.String `tfsdk:"id"`
	RepoID    types.String `tfsdk:"repo_id"`
	Flavor    types.String `tfsdk:"flavor"`
	SleepTime types.Int64  `tfsdk:"sleep_time"`
}

// NewSpaceHardwareDataSource returns the huggingface_space_hardware data source.
func NewSpaceHardwareDataSource() datasource.DataSource {
	return &spaceHardwareDataSource{}
}

func (d *spaceHardwareDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_space_hardware"
}

func (d *spaceHardwareDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "The hardware a Space that exists already runs on, and the time after which it goes to sleep.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Description: "Identifier of the hardware as a resource: the identifier of the Space.",
				Computed:    true,
			},
			"repo_id": schema.StringAttribute{
				Description: "Identifier of the Space: `namespace/name`.",
				Required:    true,
				Validators: []validator.String{
					stringvalidator.RegexMatches(spaceRepoID, "must be namespace/name"),
				},
			},
			"flavor": schema.StringAttribute{
				Description: "Hardware flavor the Space asked for, such as `cpu-basic` or `t4-small`.",
				Computed:    true,
			},
			"sleep_time": schema.Int64Attribute{
				Description: "Number of seconds without a visit after which the Space goes to sleep; " +
					"`-1` when it stays awake.",
				Computed: true,
			},
		},
	}
}

func (d *spaceHardwareDataSource) Configure(_ context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	d.client = hubClient(req.ProviderData, &resp.Diagnostics)
}

func (d *spaceHardwareDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var config spaceHardwareDataModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	if resp.Diagnostics.HasError() {
		return
	}
	repoID := config.RepoID.ValueString()
	runtime, err := d.client.GetSpaceRuntime(ctx, repoID)
	if err != nil {
		addHubError(&resp.Diagnostics, "Unable to read the hardware of the Space "+repoID, err)
		return
	}
	config.ID = config.RepoID
	config.Flavor = types.StringValue(runtime.Hardware)
	config.SleepTime = types.Int64Value(runtime.SleepTime)
	resp.Diagnostics.Append(resp.State.Set(ctx, &config)...)
}
