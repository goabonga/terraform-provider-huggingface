// SPDX-License-Identifier: MIT
// Copyright (c) 2026 Chris <goabonga@pm.me>

package provider

import (
	"context"
	"regexp"
	"sort"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework-validators/int64validator"
	"github.com/hashicorp/terraform-plugin-framework-validators/listvalidator"
	"github.com/hashicorp/terraform-plugin-framework-validators/mapvalidator"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/booldefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/boolplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/int64planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/listplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/mapplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"github.com/goabonga/terraform-provider-huggingface/internal/client"
)

var (
	_ resource.Resource                = (*scheduledJobResource)(nil)
	_ resource.ResourceWithConfigure   = (*scheduledJobResource)(nil)
	_ resource.ResourceWithImportState = (*scheduledJobResource)(nil)
)

// The names the Hub accepts for the variables, the secrets and the labels
// of a job.
var (
	jobEnvironmentName = regexp.MustCompile(`^[a-zA-Z][_a-zA-Z0-9]+$`)
	jobSecretName      = regexp.MustCompile(`^[a-zA-Z][_a-zA-Z0-9]*$`)
	jobLabelName       = regexp.MustCompile(`^[a-zA-Z0-9_-]{1,100}$`)
	jobLabelValue      = regexp.MustCompile(`^[a-zA-Z0-9_-]{0,100}$`)
)

// scheduledJobResource is the huggingface_scheduled_job resource: a job
// the Hub runs on a CRON schedule.
type scheduledJobResource struct {
	client *client.Client
}

// scheduledJobModel is the state of the resource.
type scheduledJobModel struct {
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
	Secrets        types.Map    `tfsdk:"secrets"`
	Flavor         types.String `tfsdk:"flavor"`
	TimeoutSeconds types.Int64  `tfsdk:"timeout_seconds"`
	Labels         types.Map    `tfsdk:"labels"`
}

// scheduledJobID is the identifier of a scheduled job as a resource:
// namespace/job_id.
func scheduledJobID(namespace, id string) string {
	return namespace + "/" + id
}

// parseScheduledJobID splits the identifier of a scheduled job.
func parseScheduledJobID(id string) (namespace, job string, ok bool) {
	namespace, job, found := strings.Cut(id, "/")
	if !found || namespace == "" || job == "" || strings.Contains(job, "/") {
		return "", "", false
	}
	return namespace, job, true
}

// stringOrNull is a string of the Hub, null when it is empty.
func stringOrNull(s string) types.String {
	if s == "" {
		return types.StringNull()
	}
	return types.StringValue(s)
}

// listOrNull is a list of strings of the Hub, null when it is empty.
func listOrNull(ctx context.Context, values []string, diags *diag.Diagnostics) types.List {
	if len(values) == 0 {
		return types.ListNull(types.StringType)
	}
	list, d := types.ListValueFrom(ctx, types.StringType, values)
	diags.Append(d...)
	return list
}

// mapOrNull is a map of strings of the Hub, null when it is empty.
func mapOrNull(ctx context.Context, values map[string]string, diags *diag.Diagnostics) types.Map {
	if len(values) == 0 {
		return types.MapNull(types.StringType)
	}
	m, d := types.MapValueFrom(ctx, types.StringType, values)
	diags.Append(d...)
	return m
}

// set writes what the Hub says of a scheduled job into the model. The Hub
// only tells the names of the secrets: their values stay those of the
// model while the names are the same.
func (m *scheduledJobModel) set(ctx context.Context, namespace string, job *client.ScheduledJob, diags *diag.Diagnostics) {
	m.ID = types.StringValue(scheduledJobID(namespace, job.ID))
	m.Namespace = types.StringValue(namespace)
	m.JobID = types.StringValue(job.ID)
	m.Schedule = types.StringValue(job.Schedule)
	m.Suspended = types.BoolValue(job.Suspend)
	m.Concurrency = types.BoolValue(job.Concurrency)
	m.DockerImage = stringOrNull(job.Spec.DockerImage)
	m.SpaceID = stringOrNull(job.Spec.SpaceID)
	m.Command = listOrNull(ctx, job.Spec.Command, diags)
	m.Arguments = listOrNull(ctx, job.Spec.Arguments, diags)
	m.Environment = mapOrNull(ctx, job.Spec.Environment, diags)
	m.Flavor = types.StringValue(job.Spec.Flavor)
	m.TimeoutSeconds = types.Int64Null()
	if job.Spec.TimeoutSeconds > 0 {
		m.TimeoutSeconds = types.Int64Value(job.Spec.TimeoutSeconds)
	}
	m.Labels = mapOrNull(ctx, job.Spec.Labels, diags)

	known := map[string]string{}
	if !m.Secrets.IsNull() && !m.Secrets.IsUnknown() {
		diags.Append(m.Secrets.ElementsAs(ctx, &known, false)...)
	}
	names := make([]string, 0, len(known))
	for name := range known {
		names = append(names, name)
	}
	sort.Strings(names)
	onHub := append([]string(nil), job.Spec.SecretNames...)
	sort.Strings(onHub)
	if strings.Join(names, "\n") != strings.Join(onHub, "\n") {
		// Other secrets than those of the state: their values are unknown.
		unknown := map[string]string{}
		for _, name := range onHub {
			unknown[name] = ""
		}
		m.Secrets = mapOrNull(ctx, unknown, diags)
	}
}

// NewScheduledJobResource returns the huggingface_scheduled_job resource.
func NewScheduledJobResource() resource.Resource {
	return &scheduledJobResource{}
}

func (r *scheduledJobResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_scheduled_job"
}

func (r *scheduledJobResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	replaceString := []planmodifier.String{stringplanmodifier.RequiresReplace()}
	resp.Schema = schema.Schema{
		Description: "A job the Hub runs on a CRON schedule, from a Docker image or a Space. Every run " +
			"is billed for the time it takes on its hardware. The schedule, the labels and the " +
			"suspension change in place; the Hub cannot change what a scheduled job runs: any other " +
			"change replaces it.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Description:   "Identifier of the resource: `namespace/job_id`.",
				Computed:      true,
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
			"job_id": schema.StringAttribute{
				Description:   "Identifier of the scheduled job in its namespace.",
				Computed:      true,
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
			"namespace": schema.StringAttribute{
				Description: "User or organization that owns the job and pays for its runs. Defaults to " +
					"the owner of the token.",
				Optional:   true,
				Computed:   true,
				Validators: []validator.String{stringvalidator.LengthAtLeast(1)},
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
					stringplanmodifier.RequiresReplace(),
				},
			},
			"schedule": schema.StringAttribute{
				Description: "When the job runs: a CRON expression, such as `0 9 * * 1` for every Monday " +
					"at 9:00 UTC, or a shortcut such as `@daily`.",
				Required:   true,
				Validators: []validator.String{stringvalidator.LengthAtLeast(1)},
			},
			"suspended": schema.BoolAttribute{
				Description: "Whether the job is paused: it keeps its schedule but does not run. " +
					"Defaults to `false`.",
				Optional: true,
				Computed: true,
				Default:  booldefault.StaticBool(false),
			},
			"concurrency": schema.BoolAttribute{
				Description: "Whether a run may start while the previous one is still running. " +
					"Defaults to `false`.",
				Optional:      true,
				Computed:      true,
				Default:       booldefault.StaticBool(false),
				PlanModifiers: []planmodifier.Bool{boolplanmodifier.RequiresReplace()},
			},
			"docker_image": schema.StringAttribute{
				Description: "Docker image the job runs, such as `python:3.12`. Exactly one of " +
					"`docker_image` and `space_id` is set.",
				Optional: true,
				Validators: []validator.String{
					stringvalidator.LengthAtLeast(1),
					stringvalidator.ExactlyOneOf(path.MatchRoot("docker_image"), path.MatchRoot("space_id")),
				},
				PlanModifiers: replaceString,
			},
			"space_id": schema.StringAttribute{
				Description: "Space the job runs the image of: `namespace/name`.",
				Optional:    true,
				Validators: []validator.String{
					stringvalidator.RegexMatches(spaceRepoID, "must be namespace/name"),
				},
				PlanModifiers: replaceString,
			},
			"command": schema.ListAttribute{
				Description: "Command the job runs, in place of the one of the image: the program, " +
					"then its first arguments.",
				Optional:    true,
				ElementType: types.StringType,
				Validators: []validator.List{
					listvalidator.SizeAtLeast(1),
					listvalidator.ValueStringsAre(stringvalidator.LengthAtLeast(1)),
				},
				PlanModifiers: []planmodifier.List{listplanmodifier.RequiresReplace()},
			},
			"arguments": schema.ListAttribute{
				Description:   "Arguments given to the command.",
				Optional:      true,
				ElementType:   types.StringType,
				Validators:    []validator.List{listvalidator.SizeAtLeast(1)},
				PlanModifiers: []planmodifier.List{listplanmodifier.RequiresReplace()},
			},
			"environment": schema.MapAttribute{
				Description: "Environment variables of the job. A name is a letter followed by at " +
					"least one letter, digit or underscore.",
				Optional:    true,
				ElementType: types.StringType,
				Validators: []validator.Map{
					mapvalidator.SizeAtLeast(1),
					mapvalidator.KeysAre(stringvalidator.RegexMatches(jobEnvironmentName,
						"must be a letter followed by at least one letter, digit or underscore")),
				},
				PlanModifiers: []planmodifier.Map{mapplanmodifier.RequiresReplace()},
			},
			"secrets": schema.MapAttribute{
				Description: "Secret environment variables of the job. The Hub never tells their " +
					"values: those of the configuration are kept in the state.",
				Optional:    true,
				Sensitive:   true,
				ElementType: types.StringType,
				Validators: []validator.Map{
					mapvalidator.SizeAtLeast(1),
					mapvalidator.KeysAre(stringvalidator.RegexMatches(jobSecretName,
						"must be a letter followed by letters, digits or underscores")),
				},
				PlanModifiers: []planmodifier.Map{mapplanmodifier.RequiresReplace()},
			},
			"flavor": schema.StringAttribute{
				Description: "Hardware the job runs on, such as `cpu-basic`, `cpu-upgrade` or " +
					"`t4-small`. It sets the price of a run.",
				Required:      true,
				Validators:    []validator.String{stringvalidator.LengthAtLeast(1)},
				PlanModifiers: replaceString,
			},
			"timeout_seconds": schema.Int64Attribute{
				Description:   "Time after which a run is stopped, in seconds. Defaults to the one of the Hub.",
				Optional:      true,
				Validators:    []validator.Int64{int64validator.AtLeast(1)},
				PlanModifiers: []planmodifier.Int64{int64planmodifier.RequiresReplace()},
			},
			"labels": schema.MapAttribute{
				Description: "Labels of the job. Names and values are made of at most 100 letters, " +
					"digits, dashes and underscores.",
				Optional:    true,
				ElementType: types.StringType,
				Validators: []validator.Map{
					mapvalidator.SizeAtLeast(1),
					mapvalidator.KeysAre(stringvalidator.RegexMatches(jobLabelName,
						"must be 1 to 100 letters, digits, dashes or underscores")),
					mapvalidator.ValueStringsAre(stringvalidator.RegexMatches(jobLabelValue,
						"must be at most 100 letters, digits, dashes or underscores")),
				},
			},
		},
	}
}

func (r *scheduledJobResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	r.client = hubClient(req.ProviderData, &resp.Diagnostics)
}

// labels returns the labels of the model.
func (m *scheduledJobModel) labels(ctx context.Context, diags *diag.Diagnostics) map[string]string {
	labels := map[string]string{}
	if !m.Labels.IsNull() {
		diags.Append(m.Labels.ElementsAs(ctx, &labels, false)...)
	}
	return labels
}

func (r *scheduledJobResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan scheduledJobModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	namespace := plan.Namespace.ValueString()
	if plan.Namespace.IsUnknown() || plan.Namespace.IsNull() {
		who, err := r.client.WhoAmI(ctx)
		if err != nil {
			addHubError(&resp.Diagnostics, "Unable to read the owner of the token", err)
			return
		}
		namespace = who.Name
	}
	wanted := client.ScheduledJob{
		Schedule: plan.Schedule.ValueString(), Suspend: plan.Suspended.ValueBool(), Concurrency: plan.Concurrency.ValueBool(),
		Spec: client.JobSpec{
			DockerImage: plan.DockerImage.ValueString(), SpaceID: plan.SpaceID.ValueString(),
			Flavor: plan.Flavor.ValueString(), TimeoutSeconds: plan.TimeoutSeconds.ValueInt64(),
			Labels: plan.labels(ctx, &resp.Diagnostics),
		},
	}
	if !plan.Command.IsNull() {
		resp.Diagnostics.Append(plan.Command.ElementsAs(ctx, &wanted.Spec.Command, false)...)
	}
	if !plan.Arguments.IsNull() {
		resp.Diagnostics.Append(plan.Arguments.ElementsAs(ctx, &wanted.Spec.Arguments, false)...)
	}
	if !plan.Environment.IsNull() {
		resp.Diagnostics.Append(plan.Environment.ElementsAs(ctx, &wanted.Spec.Environment, false)...)
	}
	if !plan.Secrets.IsNull() {
		resp.Diagnostics.Append(plan.Secrets.ElementsAs(ctx, &wanted.Spec.Secrets, false)...)
	}
	if resp.Diagnostics.HasError() {
		return
	}
	created, err := r.client.CreateScheduledJob(ctx, namespace, wanted)
	if err != nil {
		addHubError(&resp.Diagnostics, "Unable to schedule the job in "+namespace, err)
		return
	}
	plan.set(ctx, namespace, created, &resp.Diagnostics)
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *scheduledJobResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state scheduledJobModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	namespace := state.Namespace.ValueString()
	job, err := r.client.GetScheduledJob(ctx, namespace, state.JobID.ValueString())
	if client.IsNotFound(err) {
		resp.State.RemoveResource(ctx)
		return
	}
	if err != nil {
		addHubError(&resp.Diagnostics, "Unable to read the scheduled job "+state.ID.ValueString(), err)
		return
	}
	state.set(ctx, namespace, job, &resp.Diagnostics)
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func (r *scheduledJobResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan, state scheduledJobModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	namespace, id := state.Namespace.ValueString(), state.JobID.ValueString()
	summary := "Unable to update the scheduled job " + state.ID.ValueString()
	if !plan.Schedule.Equal(state.Schedule) {
		if err := r.client.SetScheduledJobSchedule(ctx, namespace, id, plan.Schedule.ValueString()); err != nil {
			addHubError(&resp.Diagnostics, summary, err)
			return
		}
	}
	if !plan.Labels.Equal(state.Labels) {
		labels := plan.labels(ctx, &resp.Diagnostics)
		if resp.Diagnostics.HasError() {
			return
		}
		if err := r.client.SetScheduledJobLabels(ctx, namespace, id, labels); err != nil {
			addHubError(&resp.Diagnostics, summary, err)
			return
		}
	}
	if !plan.Suspended.Equal(state.Suspended) {
		if err := r.client.SuspendScheduledJob(ctx, namespace, id, plan.Suspended.ValueBool()); err != nil {
			addHubError(&resp.Diagnostics, summary, err)
			return
		}
	}
	plan.ID, plan.JobID, plan.Namespace = state.ID, state.JobID, state.Namespace
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *scheduledJobResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state scheduledJobModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	err := r.client.DeleteScheduledJob(ctx, state.Namespace.ValueString(), state.JobID.ValueString())
	if err != nil && !client.IsNotFound(err) {
		addHubError(&resp.Diagnostics, "Unable to delete the scheduled job "+state.ID.ValueString(), err)
	}
}

func (r *scheduledJobResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	namespace, id, ok := parseScheduledJobID(req.ID)
	if !ok {
		resp.Diagnostics.AddError("Invalid import identifier",
			"\""+req.ID+"\" is not the identifier of a scheduled job: namespace/job_id, "+
				"such as alice/6b1489e35f905d98005d0042.")
		return
	}
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), req.ID)...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("namespace"), namespace)...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("job_id"), id)...)
}
