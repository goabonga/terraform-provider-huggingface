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
	_ datasource.DataSource              = (*scheduledJobDataSource)(nil)
	_ datasource.DataSourceWithConfigure = (*scheduledJobDataSource)(nil)
)

// scheduledJobDataSource is the huggingface_scheduled_job data source: a
// scheduled job that the configuration does not manage.
type scheduledJobDataSource struct {
	client *client.Client
}

// scheduledJobDataModel is the state of the data source.
type scheduledJobDataModel struct {
	ID             types.String `tfsdk:"id"`
	Namespace      types.String `tfsdk:"namespace"`
	JobID          types.String `tfsdk:"job_id"`
	Schedule       types.String `tfsdk:"schedule"`
	Suspended      types.Bool   `tfsdk:"suspended"`
	Concurrency    types.Bool   `tfsdk:"concurrency"`
	DockerImage    types.String `tfsdk:"docker_image"`
	SpaceID        types.String `tfsdk:"space_id"`
	Command        types.List   `tfsdk:"command"`
	Arguments      types.List   `tfsdk:"arguments"`
	Environment    types.Map    `tfsdk:"environment"`
	SecretNames    types.Set    `tfsdk:"secret_names"`
	Flavor         types.String `tfsdk:"flavor"`
	TimeoutSeconds types.Int64  `tfsdk:"timeout_seconds"`
	Labels         types.Map    `tfsdk:"labels"`
}

// NewScheduledJobDataSource returns the huggingface_scheduled_job data
// source.
func NewScheduledJobDataSource() datasource.DataSource {
	return &scheduledJobDataSource{}
}

func (d *scheduledJobDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_scheduled_job"
}

func (d *scheduledJobDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "A scheduled job of the Hub that exists already.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Description: "Identifier of the job as a resource: `namespace/job_id`.",
				Computed:    true,
			},
			"namespace": schema.StringAttribute{
				Description: "User or organization that owns the job.",
				Required:    true,
				Validators:  []validator.String{stringvalidator.LengthAtLeast(1)},
			},
			"job_id": schema.StringAttribute{
				Description: "Identifier of the scheduled job in its namespace.",
				Required:    true,
				Validators:  []validator.String{stringvalidator.LengthAtLeast(1)},
			},
			"schedule": schema.StringAttribute{
				Description: "When the job runs: a CRON expression or a shortcut such as `@daily`.",
				Computed:    true,
			},
			"suspended": schema.BoolAttribute{
				Description: "Whether the job is paused.",
				Computed:    true,
			},
			"concurrency": schema.BoolAttribute{
				Description: "Whether a run may start while the previous one is still running.",
				Computed:    true,
			},
			"docker_image": schema.StringAttribute{
				Description: "Docker image the job runs, when it runs one.",
				Computed:    true,
			},
			"space_id": schema.StringAttribute{
				Description: "Space the job runs the image of, when it runs one.",
				Computed:    true,
			},
			"command": schema.ListAttribute{
				Description: "Command the job runs, when it is not the one of the image.",
				Computed:    true,
				ElementType: types.StringType,
			},
			"arguments": schema.ListAttribute{
				Description: "Arguments given to the command.",
				Computed:    true,
				ElementType: types.StringType,
			},
			"environment": schema.MapAttribute{
				Description: "Environment variables of the job.",
				Computed:    true,
				ElementType: types.StringType,
			},
			"secret_names": schema.SetAttribute{
				Description: "Names of the secret environment variables of the job. The Hub never tells their values.",
				Computed:    true,
				ElementType: types.StringType,
			},
			"flavor": schema.StringAttribute{
				Description: "Hardware the job runs on.",
				Computed:    true,
			},
			"timeout_seconds": schema.Int64Attribute{
				Description: "Time after which a run is stopped, in seconds, when the job sets one.",
				Computed:    true,
			},
			"labels": schema.MapAttribute{
				Description: "Labels of the job.",
				Computed:    true,
				ElementType: types.StringType,
			},
		},
	}
}

func (d *scheduledJobDataSource) Configure(_ context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	d.client = hubClient(req.ProviderData, &resp.Diagnostics)
}

func (d *scheduledJobDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var config scheduledJobDataModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	if resp.Diagnostics.HasError() {
		return
	}
	namespace, id := config.Namespace.ValueString(), config.JobID.ValueString()
	job, err := d.client.GetScheduledJob(ctx, namespace, id)
	if err != nil {
		addHubError(&resp.Diagnostics, "Unable to read the scheduled job "+scheduledJobID(namespace, id), err)
		return
	}
	// The resource knows how the Hub describes a job.
	var described scheduledJobModel
	described.Secrets = types.MapNull(types.StringType)
	described.set(ctx, namespace, job, &resp.Diagnostics)
	names, diags := types.SetValueFrom(ctx, types.StringType, append([]string{}, job.Spec.SecretNames...))
	resp.Diagnostics.Append(diags...)
	resp.Diagnostics.Append(resp.State.Set(ctx, &scheduledJobDataModel{
		ID: described.ID, Namespace: described.Namespace, JobID: described.JobID,
		Schedule: described.Schedule, Suspended: described.Suspended, Concurrency: described.Concurrency,
		DockerImage: described.DockerImage, SpaceID: described.SpaceID,
		Command: described.Command, Arguments: described.Arguments, Environment: described.Environment,
		SecretNames: names, Flavor: described.Flavor, TimeoutSeconds: described.TimeoutSeconds, Labels: described.Labels,
	})...)
}
