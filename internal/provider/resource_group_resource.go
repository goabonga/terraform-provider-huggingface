// SPDX-License-Identifier: MIT
// Copyright (c) 2026 Chris <goabonga@pm.me>

package provider

import (
	"context"
	"strings"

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
	_ resource.Resource                = (*resourceGroupResource)(nil)
	_ resource.ResourceWithConfigure   = (*resourceGroupResource)(nil)
	_ resource.ResourceWithImportState = (*resourceGroupResource)(nil)
)

// resourceGroupResource is the huggingface_resource_group resource: a
// resource group of an organization.
type resourceGroupResource struct {
	client *client.Client
}

// resourceGroupModel is the state of the resource and of the data source.
type resourceGroupModel struct {
	ID           types.String `tfsdk:"id"`
	Organization types.String `tfsdk:"organization"`
	GroupID      types.String `tfsdk:"group_id"`
	Name         types.String `tfsdk:"name"`
	Description  types.String `tfsdk:"description"`
}

// set writes what the Hub says of a resource group into the model.
func (m *resourceGroupModel) set(org string, group *client.ResourceGroup) {
	m.ID = types.StringValue(org + "/" + group.ID)
	m.Organization = types.StringValue(org)
	m.GroupID = types.StringValue(group.ID)
	m.Name = types.StringValue(group.Name)
	m.Description = stringOrNull(group.Description)
}

// splitID splits an identifier made of n parts separated by slashes, none
// of them empty.
func splitID(id string, n int) ([]string, bool) {
	parts := strings.Split(id, "/")
	if len(parts) != n {
		return nil, false
	}
	for _, part := range parts {
		if part == "" {
			return nil, false
		}
	}
	return parts, true
}

// NewResourceGroupResource returns the huggingface_resource_group resource.
func NewResourceGroupResource() resource.Resource {
	return &resourceGroupResource{}
}

func (r *resourceGroupResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_resource_group"
}

func (r *resourceGroupResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "A resource group of an organization: repositories that only its members reach, " +
			"with a role of their own. Resource groups need a Team or Enterprise plan.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Description:   "Identifier of the resource: `organization/group_id`.",
				Computed:      true,
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
			"group_id": schema.StringAttribute{
				Description:   "Identifier of the resource group in its organization.",
				Computed:      true,
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
			"organization": schema.StringAttribute{
				Description:   "Name of the organization. Changing it replaces the resource group.",
				Required:      true,
				Validators:    []validator.String{stringvalidator.LengthAtLeast(1)},
				PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()},
			},
			"name": schema.StringAttribute{
				Description: "Name of the resource group: at most 200 characters.",
				Required:    true,
				Validators:  []validator.String{stringvalidator.LengthBetween(1, 200)},
			},
			"description": schema.StringAttribute{
				Description: "Description of the resource group: at most 500 characters.",
				Optional:    true,
				Validators:  []validator.String{stringvalidator.LengthBetween(1, 500)},
			},
		},
	}
}

func (r *resourceGroupResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	r.client = hubClient(req.ProviderData, &resp.Diagnostics)
}

func (r *resourceGroupResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan resourceGroupModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	org := plan.Organization.ValueString()
	group, err := r.client.CreateResourceGroup(ctx, org, plan.Name.ValueString(), plan.Description.ValueString())
	if err != nil {
		addHubError(&resp.Diagnostics, "Unable to create the resource group "+plan.Name.ValueString()+" in "+org, err)
		return
	}
	plan.set(org, group)
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *resourceGroupResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state resourceGroupModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	org := state.Organization.ValueString()
	group, err := r.client.GetResourceGroup(ctx, org, state.GroupID.ValueString())
	if client.IsNotFound(err) {
		resp.State.RemoveResource(ctx)
		return
	}
	if err != nil {
		addHubError(&resp.Diagnostics, "Unable to read the resource group "+state.ID.ValueString(), err)
		return
	}
	state.set(org, group)
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func (r *resourceGroupResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan, state resourceGroupModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	err := r.client.UpdateResourceGroup(ctx, state.Organization.ValueString(), state.GroupID.ValueString(),
		plan.Name.ValueString(), plan.Description.ValueString())
	if err != nil {
		addHubError(&resp.Diagnostics, "Unable to update the resource group "+state.ID.ValueString(), err)
		return
	}
	plan.ID, plan.GroupID = state.ID, state.GroupID
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *resourceGroupResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state resourceGroupModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	err := r.client.DeleteResourceGroup(ctx, state.Organization.ValueString(), state.GroupID.ValueString())
	if err != nil && !client.IsNotFound(err) {
		addHubError(&resp.Diagnostics, "Unable to delete the resource group "+state.ID.ValueString(), err)
	}
}

func (r *resourceGroupResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	parts, ok := splitID(req.ID, 2)
	if !ok {
		resp.Diagnostics.AddError("Invalid import identifier",
			"\""+req.ID+"\" is not the identifier of a resource group: organization/group_id, "+
				"such as acme/6b1489e35f905d98005d0042.")
		return
	}
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), req.ID)...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("organization"), parts[0])...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("group_id"), parts[1])...)
}
