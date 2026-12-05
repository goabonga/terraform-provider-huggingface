// SPDX-License-Identifier: MIT
// Copyright (c) 2026 Chris <goabonga@pm.me>

package provider

import (
	"context"
	"fmt"
	"regexp"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringdefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"github.com/goabonga/terraform-provider-huggingface/internal/client"
)

var (
	_ resource.Resource                = (*spaceVariableResource)(nil)
	_ resource.ResourceWithConfigure   = (*spaceVariableResource)(nil)
	_ resource.ResourceWithImportState = (*spaceVariableResource)(nil)
)

// spaceRepoID matches the identifier of a Space: namespace/name.
var spaceRepoID = regexp.MustCompile(`^[^/\s]+/[^/\s]+$`)

// spaceKey matches the key of a variable or of a secret of a Space.
var spaceKey = regexp.MustCompile(`^[a-zA-Z][_a-zA-Z0-9]*$`)

// parseSpaceKeyID reads the identifier of a variable or of a secret of a
// Space: namespace/name/KEY.
func parseSpaceKeyID(id string) (repoID, key string, err error) {
	i := strings.LastIndex(id, "/")
	if i < 0 || !spaceRepoID.MatchString(id[:i]) || !spaceKey.MatchString(id[i+1:]) {
		return "", "", fmt.Errorf("%q is not namespace/name/KEY, such as alice/demo/MODEL_ID", id)
	}
	return id[:i], id[i+1:], nil
}

// spaceVariableResource is the huggingface_space_variable resource.
type spaceVariableResource struct {
	client *client.Client
}

// spaceVariableModel is the state of the resource.
type spaceVariableModel struct {
	ID          types.String `tfsdk:"id"`
	RepoID      types.String `tfsdk:"repo_id"`
	Key         types.String `tfsdk:"key"`
	Value       types.String `tfsdk:"value"`
	Description types.String `tfsdk:"description"`
}

// NewSpaceVariableResource returns the huggingface_space_variable resource.
func NewSpaceVariableResource() resource.Resource {
	return &spaceVariableResource{}
}

func (r *spaceVariableResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_space_variable"
}

func (r *spaceVariableResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "A variable of a Space: a public environment variable of its container. Use `huggingface_space_secret` for a value that must stay private.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Description: "Identifier of the resource: `namespace/name/KEY`.",
				Computed:    true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"repo_id": schema.StringAttribute{
				Description: "Identifier of the Space: `namespace/name`, the `repo_id` of a " +
					"`huggingface_repo`. Changing it replaces the variable.",
				Required: true,
				Validators: []validator.String{
					stringvalidator.RegexMatches(spaceRepoID, "must be namespace/name"),
				},
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"key": schema.StringAttribute{
				Description: "Name of the environment variable: a letter, then letters, digits and " +
					"underscores. Changing it replaces the variable.",
				Required: true,
				Validators: []validator.String{
					stringvalidator.RegexMatches(spaceKey, "must be a letter followed by letters, digits and underscores"),
				},
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"value": schema.StringAttribute{
				Description: "Value of the variable.",
				Required:    true,
			},
			"description": schema.StringAttribute{
				Description: "What the variable is for. Defaults to an empty description.",
				Optional:    true,
				Computed:    true,
				Default:     stringdefault.StaticString(""),
			},
		},
	}
}

func (r *spaceVariableResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	r.client = hubClient(req.ProviderData, &resp.Diagnostics)
}

// write creates or replaces the variable of the plan.
func (r *spaceVariableResource) write(ctx context.Context, plan *spaceVariableModel) error {
	return r.client.SetSpaceVariable(ctx, plan.RepoID.ValueString(), client.SpaceVariable{
		Key:         plan.Key.ValueString(),
		Value:       plan.Value.ValueString(),
		Description: plan.Description.ValueString(),
	})
}

func (r *spaceVariableResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan spaceVariableModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if err := r.write(ctx, &plan); err != nil {
		addHubError(&resp.Diagnostics, "Unable to set the variable "+plan.Key.ValueString()+
			" of the Space "+plan.RepoID.ValueString(), err)
		return
	}
	plan.ID = types.StringValue(plan.RepoID.ValueString() + "/" + plan.Key.ValueString())
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *spaceVariableResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state spaceVariableModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	found, err := r.client.GetSpaceVariable(ctx, state.RepoID.ValueString(), state.Key.ValueString())
	if client.IsNotFound(err) {
		resp.State.RemoveResource(ctx)
		return
	}
	if err != nil {
		addHubError(&resp.Diagnostics, "Unable to read the variable "+state.Key.ValueString()+
			" of the Space "+state.RepoID.ValueString(), err)
		return
	}
	state.Value = types.StringValue(found.Value)
	state.Description = types.StringValue(found.Description)
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func (r *spaceVariableResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan spaceVariableModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if err := r.write(ctx, &plan); err != nil {
		addHubError(&resp.Diagnostics, "Unable to set the variable "+plan.Key.ValueString()+
			" of the Space "+plan.RepoID.ValueString(), err)
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *spaceVariableResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state spaceVariableModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	err := r.client.DeleteSpaceVariable(ctx, state.RepoID.ValueString(), state.Key.ValueString())
	if err != nil && !client.IsNotFound(err) {
		addHubError(&resp.Diagnostics, "Unable to delete the variable "+state.Key.ValueString()+
			" of the Space "+state.RepoID.ValueString(), err)
	}
}

func (r *spaceVariableResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	repoID, key, err := parseSpaceKeyID(req.ID)
	if err != nil {
		resp.Diagnostics.AddError("Invalid import identifier", err.Error())
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &spaceVariableModel{
		ID:          types.StringValue(req.ID),
		RepoID:      types.StringValue(repoID),
		Key:         types.StringValue(key),
		Value:       types.StringNull(),
		Description: types.StringNull(),
	})...)
}
