// SPDX-License-Identifier: MIT
// Copyright (c) 2026 Chris <goabonga@pm.me>

package provider

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework-validators/setvalidator"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"github.com/goabonga/terraform-provider-huggingface/internal/client"
)

var (
	_ resource.Resource              = (*serviceAccountTokenResource)(nil)
	_ resource.ResourceWithConfigure = (*serviceAccountTokenResource)(nil)
)

// serviceAccountTokenPermissions lists the permissions a token of a
// service account can have.
var serviceAccountTokenPermissions = []string{
	"repo.content.read", "repo.contribute.write", "repo.write",
	"inference.serverless.write", "inference.endpoints.infer.write", "inference.endpoints.write",
	"org.read", "org.write", "collection.read", "collection.write", "resourceGroup.write", "job.write",
	"org.serviceAccounts.read", "org.serviceAccounts.write",
}

// serviceAccountTokenResource is the huggingface_service_account_token
// resource: an access token of a service account.
type serviceAccountTokenResource struct {
	client *client.Client
}

// serviceAccountTokenModel is the state of the resource.
type serviceAccountTokenModel struct {
	ID               types.String `tfsdk:"id"`
	Organization     types.String `tfsdk:"organization"`
	ServiceAccountID types.String `tfsdk:"service_account_id"`
	TokenID          types.String `tfsdk:"token_id"`
	DisplayName      types.String `tfsdk:"display_name"`
	Permissions      types.Set    `tfsdk:"permissions"`
	Token            types.String `tfsdk:"token"`
}

// permissions returns the permissions of the model.
func (m *serviceAccountTokenModel) permissions(ctx context.Context, diags *diag.Diagnostics) []string {
	permissions := []string{}
	diags.Append(m.Permissions.ElementsAs(ctx, &permissions, false)...)
	return permissions
}

// NewServiceAccountTokenResource returns the
// huggingface_service_account_token resource.
func NewServiceAccountTokenResource() resource.Resource {
	return &serviceAccountTokenResource{}
}

func (r *serviceAccountTokenResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_service_account_token"
}

func (r *serviceAccountTokenResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	replace := []planmodifier.String{stringplanmodifier.RequiresReplace()}
	keep := []planmodifier.String{stringplanmodifier.UseStateForUnknown()}
	resp.Schema = schema.Schema{
		Description: "An access token of a service account. The Hub tells its secret once, when " +
			"the token is created: it is kept in the state, and the token cannot be imported.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Description:   "Identifier of the resource: `organization/service_account_id/token_id`.",
				Computed:      true,
				PlanModifiers: keep,
			},
			"token_id": schema.StringAttribute{
				Description:   "Identifier of the token in its service account.",
				Computed:      true,
				PlanModifiers: keep,
			},
			"organization": schema.StringAttribute{
				Description:   "Name of the organization. Changing it replaces the token.",
				Required:      true,
				Validators:    []validator.String{stringvalidator.LengthAtLeast(1)},
				PlanModifiers: replace,
			},
			"service_account_id": schema.StringAttribute{
				Description: "Identifier of the service account: the `account_id` of a " +
					"`huggingface_service_account`. Changing it replaces the token.",
				Required:      true,
				Validators:    []validator.String{stringvalidator.LengthAtLeast(1)},
				PlanModifiers: replace,
			},
			"display_name": schema.StringAttribute{
				Description: "Name of the token: at most 100 characters.",
				Required:    true,
				Validators:  []validator.String{stringvalidator.LengthBetween(1, 100)},
			},
			"permissions": schema.SetAttribute{
				Description: "What the token may do in the organization, such as `repo.content.read`, " +
					"`repo.write`, `inference.serverless.write`, `collection.write` or `job.write`.",
				Required:    true,
				ElementType: types.StringType,
				Validators: []validator.Set{
					setvalidator.SizeAtLeast(1),
					setvalidator.ValueStringsAre(stringvalidator.OneOf(serviceAccountTokenPermissions...)),
				},
			},
			"token": schema.StringAttribute{
				Description:   "Secret of the token.",
				Computed:      true,
				Sensitive:     true,
				PlanModifiers: keep,
			},
		},
	}
}

func (r *serviceAccountTokenResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	r.client = hubClient(req.ProviderData, &resp.Diagnostics)
}

func (r *serviceAccountTokenResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan serviceAccountTokenModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	permissions := plan.permissions(ctx, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}
	org, account := plan.Organization.ValueString(), plan.ServiceAccountID.ValueString()
	secret, token, err := r.client.CreateServiceAccountToken(ctx, org, account, plan.DisplayName.ValueString(), permissions)
	if err != nil {
		addHubError(&resp.Diagnostics, "Unable to create a token of the service account "+org+"/"+account, err)
		return
	}
	plan.ID = types.StringValue(org + "/" + account + "/" + token.ID)
	plan.TokenID = types.StringValue(token.ID)
	plan.Token = types.StringValue(secret)
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *serviceAccountTokenResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state serviceAccountTokenModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	account, err := r.client.GetServiceAccount(ctx, state.Organization.ValueString(), state.ServiceAccountID.ValueString())
	if err != nil && !client.IsNotFound(err) {
		addHubError(&resp.Diagnostics, "Unable to read the token "+state.ID.ValueString(), err)
		return
	}
	var token *client.ServiceAccountToken
	if account != nil {
		token = account.Token(state.TokenID.ValueString())
	}
	if token == nil {
		resp.State.RemoveResource(ctx)
		return
	}
	state.DisplayName = types.StringValue(token.DisplayName)
	permissions, diags := types.SetValueFrom(ctx, types.StringType, append([]string{}, token.Permissions...))
	resp.Diagnostics.Append(diags...)
	state.Permissions = permissions
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func (r *serviceAccountTokenResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan, state serviceAccountTokenModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	permissions := plan.permissions(ctx, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}
	err := r.client.UpdateServiceAccountToken(ctx, state.Organization.ValueString(), state.ServiceAccountID.ValueString(),
		state.TokenID.ValueString(), plan.DisplayName.ValueString(), permissions)
	if err != nil {
		addHubError(&resp.Diagnostics, "Unable to update the token "+state.ID.ValueString(), err)
		return
	}
	plan.ID, plan.TokenID, plan.Token = state.ID, state.TokenID, state.Token
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *serviceAccountTokenResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state serviceAccountTokenModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	err := r.client.DeleteServiceAccountToken(ctx, state.Organization.ValueString(), state.ServiceAccountID.ValueString(), state.TokenID.ValueString())
	if err != nil && !client.IsNotFound(err) {
		addHubError(&resp.Diagnostics, "Unable to delete the token "+state.ID.ValueString(), err)
	}
}
