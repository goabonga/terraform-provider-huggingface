// SPDX-License-Identifier: MIT
// Copyright (c) 2026 Chris <goabonga@pm.me>

package provider

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework-validators/int64validator"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/int64planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"github.com/goabonga/terraform-provider-huggingface/internal/client"
)

var (
	_ resource.Resource                = (*spaceHardwareResource)(nil)
	_ resource.ResourceWithConfigure   = (*spaceHardwareResource)(nil)
	_ resource.ResourceWithImportState = (*spaceHardwareResource)(nil)
)

// spaceHardwareResource is the huggingface_space_hardware resource: the
// hardware a Space runs on and its sleep time.
type spaceHardwareResource struct {
	client *client.Client
}

// spaceHardwareModel is the state of the resource.
type spaceHardwareModel struct {
	ID        types.String `tfsdk:"id"`
	RepoID    types.String `tfsdk:"repo_id"`
	Flavor    types.String `tfsdk:"flavor"`
	SleepTime types.Int64  `tfsdk:"sleep_time"`
}

// NewSpaceHardwareResource returns the huggingface_space_hardware resource.
func NewSpaceHardwareResource() resource.Resource {
	return &spaceHardwareResource{}
}

func (r *spaceHardwareResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_space_hardware"
}

func (r *spaceHardwareResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "The hardware a Space runs on and the time after which it goes to sleep. " +
			"Paid hardware is billed to the owner of the Space. Deleting the resource puts the Space " +
			"back on the free `" + client.SpaceHardwareDefault + "` hardware. Use one resource per Space.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Description: "Identifier of the resource: the identifier of the Space.",
				Computed:    true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"repo_id": schema.StringAttribute{
				Description: "Identifier of the Space: `namespace/name`, the `repo_id` of a " +
					"`huggingface_repo`. Changing it replaces the resource.",
				Required: true,
				Validators: []validator.String{
					stringvalidator.RegexMatches(spaceRepoID, "must be namespace/name"),
				},
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"flavor": schema.StringAttribute{
				Description: "Hardware flavor, such as `cpu-basic`, `cpu-upgrade`, `t4-small` or `l4x1`. " +
					"Changing it restarts the Space.",
				Required: true,
				Validators: []validator.String{
					stringvalidator.LengthAtLeast(1),
				},
			},
			"sleep_time": schema.Int64Attribute{
				Description: "Number of seconds without a visit after which the Space goes to sleep; " +
					"`-1` keeps it awake. The Hub only accepts it on paid hardware. " +
					"Defaults to the sleep time the Hub gives to the flavor.",
				Optional: true,
				Computed: true,
				Validators: []validator.Int64{
					int64validator.Any(int64validator.OneOf(client.SpaceSleepNever), int64validator.AtLeast(1)),
				},
				PlanModifiers: []planmodifier.Int64{
					int64planmodifier.UseStateForUnknown(),
				},
			},
		},
	}
}

func (r *spaceHardwareResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	r.client = hubClient(req.ProviderData, &resp.Diagnostics)
}

// refresh reads the hardware and the sleep time of the Space into the model.
func (r *spaceHardwareResource) refresh(ctx context.Context, m *spaceHardwareModel) error {
	runtime, err := r.client.GetSpaceRuntime(ctx, m.RepoID.ValueString())
	if err != nil {
		return err
	}
	m.ID = m.RepoID
	m.Flavor = types.StringValue(runtime.Hardware)
	m.SleepTime = types.Int64Value(runtime.SleepTime)
	return nil
}

func (r *spaceHardwareResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan spaceHardwareModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	repoID := plan.RepoID.ValueString()
	var sleepTime *int64
	if !plan.SleepTime.IsNull() && !plan.SleepTime.IsUnknown() {
		sleepTime = plan.SleepTime.ValueInt64Pointer()
	}
	if err := r.client.SetSpaceHardware(ctx, repoID, plan.Flavor.ValueString(), sleepTime); err != nil {
		addHubError(&resp.Diagnostics, "Unable to set the hardware of the Space "+repoID, err)
		return
	}
	if err := r.refresh(ctx, &plan); err != nil {
		addHubError(&resp.Diagnostics, "Unable to read the hardware of the Space "+repoID, err)
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *spaceHardwareResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state spaceHardwareModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	err := r.refresh(ctx, &state)
	if client.IsNotFound(err) {
		resp.State.RemoveResource(ctx)
		return
	}
	if err != nil {
		addHubError(&resp.Diagnostics, "Unable to read the hardware of the Space "+state.RepoID.ValueString(), err)
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func (r *spaceHardwareResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan, state spaceHardwareModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	repoID := plan.RepoID.ValueString()
	var sleepTime *int64
	if !plan.SleepTime.IsNull() && !plan.SleepTime.IsUnknown() {
		sleepTime = plan.SleepTime.ValueInt64Pointer()
	}
	var err error
	if plan.Flavor.Equal(state.Flavor) {
		// Only the sleep time changes: the Space does not restart.
		if sleepTime != nil {
			err = r.client.SetSpaceSleepTime(ctx, repoID, *sleepTime)
		}
	} else {
		err = r.client.SetSpaceHardware(ctx, repoID, plan.Flavor.ValueString(), sleepTime)
	}
	if err != nil {
		addHubError(&resp.Diagnostics, "Unable to set the hardware of the Space "+repoID, err)
		return
	}
	if err := r.refresh(ctx, &plan); err != nil {
		addHubError(&resp.Diagnostics, "Unable to read the hardware of the Space "+repoID, err)
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

// Delete puts the Space back on the free hardware: a Space always runs on
// some hardware.
func (r *spaceHardwareResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state spaceHardwareModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if state.Flavor.ValueString() == client.SpaceHardwareDefault {
		return
	}
	repoID := state.RepoID.ValueString()
	err := r.client.SetSpaceHardware(ctx, repoID, client.SpaceHardwareDefault, nil)
	if err != nil && !client.IsNotFound(err) {
		addHubError(&resp.Diagnostics, "Unable to put the Space "+repoID+" back on "+client.SpaceHardwareDefault, err)
	}
}

func (r *spaceHardwareResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	if !spaceRepoID.MatchString(req.ID) {
		resp.Diagnostics.AddError("Invalid import identifier",
			"\""+req.ID+"\" is not the identifier of a Space: namespace/name, such as alice/demo.")
		return
	}
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), req.ID)...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("repo_id"), req.ID)...)
}
