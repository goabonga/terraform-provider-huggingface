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
	_ resource.Resource                = (*organizationMemberResource)(nil)
	_ resource.ResourceWithConfigure   = (*organizationMemberResource)(nil)
	_ resource.ResourceWithImportState = (*organizationMemberResource)(nil)
)

// organizationMemberResource is the huggingface_organization_member
// resource: the role of a member of an organization.
type organizationMemberResource struct {
	client *client.Client
}

// organizationMemberModel is the state of the resource.
type organizationMemberModel struct {
	ID           types.String `tfsdk:"id"`
	Organization types.String `tfsdk:"organization"`
	Username     types.String `tfsdk:"username"`
	Role         types.String `tfsdk:"role"`
}

// NewOrganizationMemberResource returns the
// huggingface_organization_member resource.
func NewOrganizationMemberResource() resource.Resource {
	return &organizationMemberResource{}
}

func (r *organizationMemberResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_organization_member"
}

func (r *organizationMemberResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	replace := []planmodifier.String{stringplanmodifier.RequiresReplace()}
	resp.Schema = schema.Schema{
		Description: "The role of a member of an organization. The Hub has no call to invite a user " +
			"or to remove a member: the user is a member already, and removing the resource leaves " +
			"the member in the organization with the role it has. Changing a role needs a paid plan.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Description:   "Identifier of the resource: `organization/username`.",
				Computed:      true,
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
			"organization": schema.StringAttribute{
				Description:   "Name of the organization.",
				Required:      true,
				Validators:    []validator.String{stringvalidator.LengthAtLeast(1)},
				PlanModifiers: replace,
			},
			"username": schema.StringAttribute{
				Description:   "Name of the member.",
				Required:      true,
				Validators:    []validator.String{stringvalidator.LengthAtLeast(1)},
				PlanModifiers: replace,
			},
			"role": schema.StringAttribute{
				Description: "Role of the member in the organization: `admin`, `write`, `contributor`, " +
					"`read` or `no_access`.",
				Required:   true,
				Validators: []validator.String{stringvalidator.OneOf(client.OrgRoles...)},
			},
		},
	}
}

func (r *organizationMemberResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	r.client = hubClient(req.ProviderData, &resp.Diagnostics)
}

// write gives the member the role of the plan and returns the new state.
func (r *organizationMemberResource) write(ctx context.Context, plan organizationMemberModel, resp interface {
	AddError(summary, detail string)
}) (organizationMemberModel, bool) {
	org, username := plan.Organization.ValueString(), plan.Username.ValueString()
	if err := r.client.SetOrgMemberRole(ctx, org, username, plan.Role.ValueString()); err != nil {
		resp.AddError("Unable to change the role of "+username+" in "+org,
			err.Error()+"\n\nThe user must be a member of the organization already, and the token one of its administrators.")
		return plan, false
	}
	plan.ID = types.StringValue(org + "/" + username)
	return plan, true
}

func (r *organizationMemberResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan organizationMemberModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if state, ok := r.write(ctx, plan, &resp.Diagnostics); ok {
		resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
	}
}

func (r *organizationMemberResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state organizationMemberModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	org, username := state.Organization.ValueString(), state.Username.ValueString()
	member, err := r.client.GetOrgMember(ctx, org, username)
	if client.IsNotFound(err) {
		resp.State.RemoveResource(ctx)
		return
	}
	if err != nil {
		addHubError(&resp.Diagnostics, "Unable to read the member "+username+" of "+org, err)
		return
	}
	state.ID = types.StringValue(org + "/" + username)
	state.Role = types.StringValue(member.Role)
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func (r *organizationMemberResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan organizationMemberModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if state, ok := r.write(ctx, plan, &resp.Diagnostics); ok {
		resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
	}
}

// Delete only forgets the member: the Hub has no call to remove one.
func (r *organizationMemberResource) Delete(context.Context, resource.DeleteRequest, *resource.DeleteResponse) {
}

func (r *organizationMemberResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	parts, ok := splitID(req.ID, 2)
	if !ok {
		resp.Diagnostics.AddError("Invalid import identifier",
			"\""+req.ID+"\" is not the identifier of a member: organization/username, such as acme/bob.")
		return
	}
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), req.ID)...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("organization"), parts[0])...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("username"), parts[1])...)
}
