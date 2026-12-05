// SPDX-License-Identifier: MIT
// Copyright (c) 2026 Chris <goabonga@pm.me>

package provider

import (
	"context"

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
	_ resource.Resource                = (*spaceSecretResource)(nil)
	_ resource.ResourceWithConfigure   = (*spaceSecretResource)(nil)
	_ resource.ResourceWithImportState = (*spaceSecretResource)(nil)
)

// spaceSecretResource is the huggingface_space_secret resource.
type spaceSecretResource struct {
	client *client.Client
}

// spaceSecretModel is the state of the resource.
type spaceSecretModel struct {
	ID          types.String `tfsdk:"id"`
	RepoID      types.String `tfsdk:"repo_id"`
	Key         types.String `tfsdk:"key"`
	Value       types.String `tfsdk:"value"`
	Description types.String `tfsdk:"description"`
}

// NewSpaceSecretResource returns the huggingface_space_secret resource.
func NewSpaceSecretResource() resource.Resource {
	return &spaceSecretResource{}
}

func (r *spaceSecretResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_space_secret"
}

func (r *spaceSecretResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "A secret of a Space: an environment variable of its container whose value cannot be read back. The value is stored in the state.",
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
					"`huggingface_repo`. Changing it replaces the secret.",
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
					"underscores. Changing it replaces the secret.",
				Required: true,
				Validators: []validator.String{
					stringvalidator.RegexMatches(spaceKey, "must be a letter followed by letters, digits and underscores"),
				},
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"value": schema.StringAttribute{
				Description: "Value of the secret. The Hub never gives it back: a change made outside of the configuration is not detected, and an imported secret is written again by the next apply.",
				Required:    true,
				Sensitive:   true,
			},
			"description": schema.StringAttribute{
				Description: "What the secret is for. Defaults to an empty description.",
				Optional:    true,
				Computed:    true,
				Default:     stringdefault.StaticString(""),
			},
		},
	}
}

func (r *spaceSecretResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	r.client = hubClient(req.ProviderData, &resp.Diagnostics)
}

// write creates or replaces the secret of the plan.
func (r *spaceSecretResource) write(ctx context.Context, plan *spaceSecretModel) error {
	return r.client.SetSpaceSecret(ctx, plan.RepoID.ValueString(), client.SpaceVariable{
		Key:         plan.Key.ValueString(),
		Value:       plan.Value.ValueString(),
		Description: plan.Description.ValueString(),
	})
}

func (r *spaceSecretResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan spaceSecretModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if err := r.write(ctx, &plan); err != nil {
		addHubError(&resp.Diagnostics, "Unable to set the secret "+plan.Key.ValueString()+
			" of the Space "+plan.RepoID.ValueString(), err)
		return
	}
	plan.ID = types.StringValue(plan.RepoID.ValueString() + "/" + plan.Key.ValueString())
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *spaceSecretResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state spaceSecretModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	found, err := r.client.GetSpaceSecret(ctx, state.RepoID.ValueString(), state.Key.ValueString())
	if client.IsNotFound(err) {
		resp.State.RemoveResource(ctx)
		return
	}
	if err != nil {
		addHubError(&resp.Diagnostics, "Unable to read the secret "+state.Key.ValueString()+
			" of the Space "+state.RepoID.ValueString(), err)
		return
	}
	state.Description = types.StringValue(found.Description)
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func (r *spaceSecretResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan spaceSecretModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if err := r.write(ctx, &plan); err != nil {
		addHubError(&resp.Diagnostics, "Unable to set the secret "+plan.Key.ValueString()+
			" of the Space "+plan.RepoID.ValueString(), err)
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *spaceSecretResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state spaceSecretModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	err := r.client.DeleteSpaceSecret(ctx, state.RepoID.ValueString(), state.Key.ValueString())
	if err != nil && !client.IsNotFound(err) {
		addHubError(&resp.Diagnostics, "Unable to delete the secret "+state.Key.ValueString()+
			" of the Space "+state.RepoID.ValueString(), err)
	}
}

func (r *spaceSecretResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	repoID, key, err := parseSpaceKeyID(req.ID)
	if err != nil {
		resp.Diagnostics.AddError("Invalid import identifier", err.Error())
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &spaceSecretModel{
		ID:          types.StringValue(req.ID),
		RepoID:      types.StringValue(repoID),
		Key:         types.StringValue(key),
		Value:       types.StringNull(),
		Description: types.StringNull(),
	})...)
}
