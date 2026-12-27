// SPDX-License-Identifier: MIT
// Copyright (c) 2026 Chris <goabonga@pm.me>

package provider

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework-validators/int64validator"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"github.com/goabonga/terraform-provider-huggingface/internal/client"
)

var (
	_ resource.Resource              = (*inferenceProviderSettingsResource)(nil)
	_ resource.ResourceWithConfigure = (*inferenceProviderSettingsResource)(nil)
)

// inferenceProviderSettingsID is the identifier of the settings: the owner
// of a token has one set of them.
const inferenceProviderSettingsID = "inference-provider-settings"

// inferenceProviderSettingsResource is the
// huggingface_inference_provider_settings resource: the settings of the
// inference providers of the owner of the token.
type inferenceProviderSettingsResource struct {
	client *client.Client
}

// inferenceProviderSettingsModel is the state of the resource.
type inferenceProviderSettingsModel struct {
	ID                 types.String `tfsdk:"id"`
	SpendingLimitCents types.Int64  `tfsdk:"spending_limit_cents"`
}

// NewInferenceProviderSettingsResource returns the
// huggingface_inference_provider_settings resource.
func NewInferenceProviderSettingsResource() resource.Resource {
	return &inferenceProviderSettingsResource{}
}

func (r *inferenceProviderSettingsResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_inference_provider_settings"
}

func (r *inferenceProviderSettingsResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "The settings of the inference providers of the owner of the token: the monthly " +
			"spending limit. The Hub only lets them be written: a change made outside of the " +
			"configuration is not seen, the resource cannot be imported, and removing it leaves the " +
			"limit as it is. Declare it once per token.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Description:   "Identifier of the resource: `" + inferenceProviderSettingsID + "`.",
				Computed:      true,
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
			"spending_limit_cents": schema.Int64Attribute{
				Description: "Monthly spending limit of the inference providers, in cents of a dollar, " +
					"beyond the included credits: `0` to `200000`.",
				Required: true,
				Validators: []validator.Int64{
					int64validator.Between(0, client.MaxInferenceSpendingLimit),
				},
			},
		},
	}
}

func (r *inferenceProviderSettingsResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	r.client = hubClient(req.ProviderData, &resp.Diagnostics)
}

// write sends the settings of the plan and returns the new state.
func (r *inferenceProviderSettingsResource) write(ctx context.Context, plan inferenceProviderSettingsModel, resp interface {
	AddError(summary, detail string)
}) (inferenceProviderSettingsModel, bool) {
	if err := r.client.SetInferenceSpendingLimit(ctx, plan.SpendingLimitCents.ValueInt64()); err != nil {
		resp.AddError("Unable to set the spending limit of the inference providers",
			err.Error()+"\n\nThe token must be allowed to change the billing settings of its owner.")
		return plan, false
	}
	plan.ID = types.StringValue(inferenceProviderSettingsID)
	return plan, true
}

func (r *inferenceProviderSettingsResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan inferenceProviderSettingsModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if state, ok := r.write(ctx, plan, &resp.Diagnostics); ok {
		resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
	}
}

// Read keeps the state: the Hub has no call to read the settings.
func (r *inferenceProviderSettingsResource) Read(context.Context, resource.ReadRequest, *resource.ReadResponse) {
}

func (r *inferenceProviderSettingsResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan inferenceProviderSettingsModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if state, ok := r.write(ctx, plan, &resp.Diagnostics); ok {
		resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
	}
}

// Delete only forgets the settings: there is no default to put back.
func (r *inferenceProviderSettingsResource) Delete(_ context.Context, _ resource.DeleteRequest, resp *resource.DeleteResponse) {
	resp.Diagnostics.AddWarning("The spending limit of the inference providers is left as it is",
		"The Hub has no default to put back: the limit stays the last one that was applied.")
}
