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
	_ resource.Resource                = (*resourceGroupMemberResource)(nil)
	_ resource.ResourceWithConfigure   = (*resourceGroupMemberResource)(nil)
	_ resource.ResourceWithImportState = (*resourceGroupMemberResource)(nil)
)

// resourceGroupMemberResource is the huggingface_resource_group_member
// resource: a member of a resource group and its role.
type resourceGroupMemberResource struct {
	client *client.Client
}

// resourceGroupMemberModel is the state of the resource and of the data
// source.
type resourceGroupMemberModel struct {
	ID              types.String `tfsdk:"id"`
	Organization    types.String `tfsdk:"organization"`
	ResourceGroupID types.String `tfsdk:"resource_group_id"`
	Username        types.String `tfsdk:"username"`
	Role            types.String `tfsdk:"role"`
}

// describe is the member in a diagnostic.
func (m *resourceGroupMemberModel) describe() string {
	return m.Username.ValueString() + " in the resource group " + m.Organization.ValueString() + "/" + m.ResourceGroupID.ValueString()
}

// read fills the model with the role the Hub has for the member. A member
// or a group that does not exist is a not-found error.
func (m *resourceGroupMemberModel) read(ctx context.Context, hub *client.Client) error {
	org, id, username := m.Organization.ValueString(), m.ResourceGroupID.ValueString(), m.Username.ValueString()
	group, err := hub.GetResourceGroup(ctx, org, id)
	if err != nil {
		return err
	}
	user := group.User(username)
	if user == nil {
		return &client.Error{StatusCode: 404, Message: username + " is not in the resource group"}
	}
	m.ID = types.StringValue(org + "/" + id + "/" + username)
	m.Role = types.StringValue(user.AssignedRole)
	return nil
}

// NewResourceGroupMemberResource returns the
// huggingface_resource_group_member resource.
func NewResourceGroupMemberResource() resource.Resource {
	return &resourceGroupMemberResource{}
}

func (r *resourceGroupMemberResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_resource_group_member"
}

func (r *resourceGroupMemberResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	replace := []planmodifier.String{stringplanmodifier.RequiresReplace()}
	resp.Schema = schema.Schema{
		Description: "A member of a resource group, with its role in the group. The user is a " +
			"member of the organization already.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Description:   "Identifier of the resource: `organization/resource_group_id/username`.",
				Computed:      true,
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
			"organization": schema.StringAttribute{
				Description:   "Name of the organization. Changing it replaces the membership.",
				Required:      true,
				Validators:    []validator.String{stringvalidator.LengthAtLeast(1)},
				PlanModifiers: replace,
			},
			"resource_group_id": schema.StringAttribute{
				Description: "Identifier of the resource group: the `group_id` of a " +
					"`huggingface_resource_group`. Changing it replaces the membership.",
				Required:      true,
				Validators:    []validator.String{stringvalidator.LengthAtLeast(1)},
				PlanModifiers: replace,
			},
			"username": schema.StringAttribute{
				Description:   "Name of the user. Changing it replaces the membership.",
				Required:      true,
				Validators:    []validator.String{stringvalidator.LengthAtLeast(1)},
				PlanModifiers: replace,
			},
			"role": schema.StringAttribute{
				Description: "Role of the user in the group: `admin`, `write`, `contributor`, `read`, " +
					"`no_access`, or `inherit` for the role the user has in the organization.",
				Required:   true,
				Validators: []validator.String{stringvalidator.OneOf(client.ResourceGroupRoles...)},
			},
		},
	}
}

func (r *resourceGroupMemberResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	r.client = hubClient(req.ProviderData, &resp.Diagnostics)
}

func (r *resourceGroupMemberResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan resourceGroupMemberModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	org, id, username := plan.Organization.ValueString(), plan.ResourceGroupID.ValueString(), plan.Username.ValueString()
	if err := r.client.AddResourceGroupUser(ctx, org, id, username, plan.Role.ValueString()); err != nil {
		addHubError(&resp.Diagnostics, "Unable to add "+plan.describe(), err)
		return
	}
	plan.ID = types.StringValue(org + "/" + id + "/" + username)
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *resourceGroupMemberResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state resourceGroupMemberModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	err := state.read(ctx, r.client)
	if client.IsNotFound(err) {
		resp.State.RemoveResource(ctx)
		return
	}
	if err != nil {
		addHubError(&resp.Diagnostics, "Unable to read "+state.describe(), err)
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func (r *resourceGroupMemberResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan resourceGroupMemberModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	err := r.client.SetResourceGroupUserRole(ctx, plan.Organization.ValueString(), plan.ResourceGroupID.ValueString(),
		plan.Username.ValueString(), plan.Role.ValueString())
	if err != nil {
		addHubError(&resp.Diagnostics, "Unable to change the role of "+plan.describe(), err)
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *resourceGroupMemberResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state resourceGroupMemberModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	err := r.client.RemoveResourceGroupUser(ctx, state.Organization.ValueString(), state.ResourceGroupID.ValueString(), state.Username.ValueString())
	if err != nil && !client.IsNotFound(err) {
		addHubError(&resp.Diagnostics, "Unable to remove "+state.describe(), err)
	}
}

func (r *resourceGroupMemberResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	parts, ok := splitID(req.ID, 3)
	if !ok {
		resp.Diagnostics.AddError("Invalid import identifier",
			"\""+req.ID+"\" is not the identifier of a member of a resource group: "+
				"organization/resource_group_id/username, such as acme/6b1489e35f905d98005d0042/bob.")
		return
	}
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), req.ID)...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("organization"), parts[0])...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("resource_group_id"), parts[1])...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("username"), parts[2])...)
}
