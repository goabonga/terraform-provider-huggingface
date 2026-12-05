// SPDX-License-Identifier: MIT
// Copyright (c) 2026 Chris <goabonga@pm.me>

package provider

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"github.com/goabonga/terraform-provider-huggingface/internal/client"
)

var (
	_ resource.Resource                = (*serviceAccountResource)(nil)
	_ resource.ResourceWithConfigure   = (*serviceAccountResource)(nil)
	_ resource.ResourceWithImportState = (*serviceAccountResource)(nil)
)

// serviceAccountResource is the huggingface_service_account resource: a
// service account of an organization.
type serviceAccountResource struct {
	client *client.Client
}

// serviceAccountModel is the state of the resource and of the data source.
type serviceAccountModel struct {
	ID           types.String `tfsdk:"id"`
	Organization types.String `tfsdk:"organization"`
	AccountID    types.String `tfsdk:"account_id"`
	Name         types.String `tfsdk:"name"`
	Description  types.String `tfsdk:"description"`
	Username     types.String `tfsdk:"username"`
}

// set writes what the Hub says of a service account into the model.
func (m *serviceAccountModel) set(org string, account *client.ServiceAccount) {
	m.ID = types.StringValue(org + "/" + account.ID)
	m.Organization = types.StringValue(org)
	m.AccountID = types.StringValue(account.ID)
	m.Name = types.StringValue(account.Name)
	m.Description = stringOrNull(account.Description)
	m.Username = types.StringValue(account.User)
}

// NewServiceAccountResource returns the huggingface_service_account
// resource.
func NewServiceAccountResource() resource.Resource {
	return &serviceAccountResource{}
}

func (r *serviceAccountResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_service_account"
}

func (r *serviceAccountResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	replace := []planmodifier.String{stringplanmodifier.RequiresReplace()}
	keep := []planmodifier.String{stringplanmodifier.UseStateForUnknown()}
	resp.Schema = schema.Schema{
		Description: "A service account of an organization: a user that is not a person, for " +
			"pipelines and applications, with access tokens of its own. The Hub cannot change a " +
			"service account: every change replaces it, and its tokens with it.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Description:   "Identifier of the resource: `organization/account_id`.",
				Computed:      true,
				PlanModifiers: keep,
			},
			"account_id": schema.StringAttribute{
				Description:   "Identifier of the service account in its organization.",
				Computed:      true,
				PlanModifiers: keep,
			},
			"organization": schema.StringAttribute{
				Description:   "Name of the organization.",
				Required:      true,
				Validators:    []validator.String{stringvalidator.LengthAtLeast(1)},
				PlanModifiers: replace,
			},
			"name": schema.StringAttribute{
				Description:   "Display name of the service account: at most 50 characters.",
				Required:      true,
				Validators:    []validator.String{stringvalidator.LengthBetween(1, 50)},
				PlanModifiers: replace,
			},
			"description": schema.StringAttribute{
				Description:   "What the service account is used for: at most 500 characters.",
				Optional:      true,
				Validators:    []validator.String{stringvalidator.LengthBetween(1, 500)},
				PlanModifiers: replace,
			},
			"username": schema.StringAttribute{
				Description:   "Name of the service account as a user of the Hub.",
				Computed:      true,
				PlanModifiers: keep,
			},
		},
	}
}

func (r *serviceAccountResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	r.client = hubClient(req.ProviderData, &resp.Diagnostics)
}

func (r *serviceAccountResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan serviceAccountModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	org := plan.Organization.ValueString()
	account, err := r.client.CreateServiceAccount(ctx, org, plan.Name.ValueString(), plan.Description.ValueString())
	if err != nil {
		addHubError(&resp.Diagnostics, "Unable to create the service account "+plan.Name.ValueString()+" in "+org, err)
		return
	}
	plan.set(org, account)
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *serviceAccountResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state serviceAccountModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	org := state.Organization.ValueString()
	account, err := r.client.GetServiceAccount(ctx, org, state.AccountID.ValueString())
	if client.IsNotFound(err) {
		resp.State.RemoveResource(ctx)
		return
	}
	if err != nil {
		addHubError(&resp.Diagnostics, "Unable to read the service account "+state.ID.ValueString(), err)
		return
	}
	state.set(org, account)
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

// Update is never called: every attribute replaces the resource.
func (r *serviceAccountResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan serviceAccountModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *serviceAccountResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state serviceAccountModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	err := r.client.DeleteServiceAccount(ctx, state.Organization.ValueString(), state.AccountID.ValueString())
	if err != nil && !client.IsNotFound(err) {
		addHubError(&resp.Diagnostics, "Unable to delete the service account "+state.ID.ValueString(), err)
	}
}

func (r *serviceAccountResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	parts, ok := splitID(req.ID, 2)
	if !ok {
		resp.Diagnostics.AddError("Invalid import identifier",
			"\""+req.ID+"\" is not the identifier of a service account: organization/account_id, "+
				"such as acme/6b1489e35f905d98005d0042.")
		return
	}
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), req.ID)...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("organization"), parts[0])...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("account_id"), parts[1])...)
}
