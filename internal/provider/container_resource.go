// SPDX-License-Identifier: MIT
// Copyright (c) 2026 Chris <goabonga@pm.me>

package provider

import (
	"context"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/booldefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/setplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"github.com/goabonga/terraform-provider-huggingface/internal/client"
)

var (
	_ resource.Resource                = (*containerResource)(nil)
	_ resource.ResourceWithConfigure   = (*containerResource)(nil)
	_ resource.ResourceWithImportState = (*containerResource)(nil)
	_ resource.ResourceWithModifyPlan  = (*containerResource)(nil)
)

// containerResource is the huggingface_container resource: a container
// repository of the Hub.
type containerResource struct {
	client *client.Client
}

// containerModel is the state of the resource and of the data source.
type containerModel struct {
	ID          types.String `tfsdk:"id"`
	Namespace   types.String `tfsdk:"namespace"`
	Name        types.String `tfsdk:"name"`
	Private     types.Bool   `tfsdk:"private"`
	Description types.String `tfsdk:"description"`
	CDNRegions  types.Set    `tfsdk:"cdn_regions"`
	URL         types.String `tfsdk:"url"`
}

func (m *containerModel) ref() client.ContainerRef {
	return client.ContainerRef{Namespace: m.Namespace.ValueString(), Name: m.Name.ValueString()}
}

func (m *containerModel) settings(ctx context.Context, diags *diag.Diagnostics) client.ContainerSettings {
	return client.ContainerSettings{
		Private:     m.Private.ValueBool(),
		Description: m.Description.ValueString(),
		CDNRegions:  cdnRegions(ctx, m.CDNRegions, diags),
	}
}

// set writes what the Hub says of a container into the model.
func (m *containerModel) set(hub *client.Client, ref client.ContainerRef, container *client.Container) {
	m.ID = types.StringValue(ref.ID())
	m.Namespace = types.StringValue(ref.Namespace)
	m.Name = types.StringValue(ref.Name)
	m.URL = types.StringValue(hub.ContainerURL(ref))
	m.Private = types.BoolValue(container.Private)
	m.Description = types.StringNull()
	if container.Description != "" {
		m.Description = types.StringValue(container.Description)
	}
	m.CDNRegions = cdnRegionsValue(container.CDNRegions)
}

// parseContainerID splits the identifier of a container: namespace/name.
func parseContainerID(id string) (client.ContainerRef, bool) {
	namespace, name, found := strings.Cut(id, "/")
	if !found || namespace == "" || name == "" || strings.Contains(name, "/") {
		return client.ContainerRef{}, false
	}
	return client.ContainerRef{Namespace: namespace, Name: name}, true
}

// NewContainerResource returns the huggingface_container resource.
func NewContainerResource() resource.Resource {
	return &containerResource{}
}

func (r *containerResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_container"
}

func (r *containerResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "A container repository of the Hub: the place the tags of an image are pushed " +
			"to. The resource manages the repository, not the images. The owner of the container " +
			"needs container publishing enabled on the Hub. Deleting the resource deletes the " +
			"container and the images it holds.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Description: "Identifier of the container: `namespace/name`.",
				Computed:    true,
			},
			"namespace": schema.StringAttribute{
				Description: "User or organization that owns the container. Defaults to the owner of the " +
					"token. Changing it transfers the container.",
				Optional: true,
				Computed: true,
				Validators: []validator.String{
					stringvalidator.LengthAtLeast(1),
				},
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"name": schema.StringAttribute{
				Description: "Name of the container in its namespace. Changing it renames the container.",
				Required:    true,
				Validators: []validator.String{
					stringvalidator.LengthAtLeast(1),
				},
			},
			"private": schema.BoolAttribute{
				Description: "Whether the container is private. Defaults to `false`.",
				Optional:    true,
				Computed:    true,
				Default:     booldefault.StaticBool(false),
			},
			"description": schema.StringAttribute{
				Description: "Description of the container.",
				Optional:    true,
				Validators: []validator.String{
					stringvalidator.LengthAtLeast(1),
				},
			},
			"cdn_regions": schema.SetNestedAttribute{
				Description: "Regions of the cloud providers where the CDN of the Hub is warmed up with " +
					"the content of the container; `[]` for none. The regions of the Hub are left as they are when unset.",
				Optional: true,
				Computed: true,
				PlanModifiers: []planmodifier.Set{
					setplanmodifier.UseStateForUnknown(),
				},
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"provider": schema.StringAttribute{
							Description: "Cloud provider: `gcp` or `aws`.",
							Required:    true,
							Validators: []validator.String{
								stringvalidator.OneOf(client.CDNProviders...),
							},
						},
						"region": schema.StringAttribute{
							Description: "Region of the cloud provider: `us` or `eu`.",
							Required:    true,
							Validators: []validator.String{
								stringvalidator.OneOf(client.CDNRegionNames...),
							},
						},
					},
				},
			},
			"url": schema.StringAttribute{
				Description: "Address of the page of the container.",
				Computed:    true,
			},
		},
	}
}

func (r *containerResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	r.client = hubClient(req.ProviderData, &resp.Diagnostics)
}

// ModifyPlan shows the identifier and the address, which derive from the
// name of the container, as soon as it is known.
func (r *containerResource) ModifyPlan(ctx context.Context, req resource.ModifyPlanRequest, resp *resource.ModifyPlanResponse) {
	if req.Plan.Raw.IsNull() || r.client == nil {
		return
	}
	var plan containerModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() || plan.Namespace.IsUnknown() || plan.Name.IsUnknown() {
		return
	}
	plan.ID = types.StringValue(plan.ref().ID())
	plan.URL = types.StringValue(r.client.ContainerURL(plan.ref()))
	resp.Diagnostics.Append(resp.Plan.Set(ctx, &plan)...)
}

func (r *containerResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan containerModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	ref := plan.ref()
	if plan.Namespace.IsUnknown() || plan.Namespace.IsNull() {
		who, err := r.client.WhoAmI(ctx)
		if err != nil {
			addHubError(&resp.Diagnostics, "Unable to read the owner of the token", err)
			return
		}
		ref.Namespace = who.Name
	}
	settings := plan.settings(ctx, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}
	if err := r.client.CreateContainer(ctx, ref, settings); err != nil {
		addHubError(&resp.Diagnostics, "Unable to create the container "+ref.ID(), err)
		return
	}
	plan.set(r.client, ref, &client.Container{
		Private: settings.Private, Description: settings.Description, CDNRegions: settings.CDNRegions,
	})
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *containerResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state containerModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	ref := state.ref()
	container, err := r.client.GetContainer(ctx, ref)
	if client.IsNotFound(err) {
		resp.State.RemoveResource(ctx)
		return
	}
	if err != nil {
		addHubError(&resp.Diagnostics, "Unable to read the container "+ref.ID(), err)
		return
	}
	// The Hub answers a renamed container under its old name.
	if current, ok := parseContainerID(container.ID); ok {
		ref = current
	}
	state.set(r.client, ref, container)
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func (r *containerResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan, state containerModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if plan.CDNRegions.IsUnknown() || plan.CDNRegions.IsNull() {
		// The configuration says nothing of the regions: they stay.
		plan.CDNRegions = state.CDNRegions
	}
	ref, regions, settings := plan.ref(), plan.CDNRegions, plan.settings(ctx, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}
	if regions.Equal(state.CDNRegions) {
		settings.CDNRegions = nil
	}
	if from := state.ref(); from != ref {
		if err := r.client.MoveContainer(ctx, from, ref); err != nil {
			addHubError(&resp.Diagnostics, "Unable to move the container "+from.ID()+" to "+ref.ID(), err)
			return
		}
		// The container has moved: the state follows it, whatever happens
		// next.
		state.ID = types.StringValue(ref.ID())
		state.Namespace = types.StringValue(ref.Namespace)
		state.Name = types.StringValue(ref.Name)
		state.URL = types.StringValue(r.client.ContainerURL(ref))
		resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
	}
	if err := r.client.UpdateContainer(ctx, ref, settings); err != nil {
		addHubError(&resp.Diagnostics, "Unable to update the container "+ref.ID(), err)
		return
	}
	plan.set(r.client, ref, &client.Container{Private: settings.Private, Description: settings.Description})
	plan.CDNRegions = regions
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *containerResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state containerModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	ref := state.ref()
	if err := r.client.DeleteContainer(ctx, ref); err != nil && !client.IsNotFound(err) {
		addHubError(&resp.Diagnostics, "Unable to delete the container "+ref.ID(), err)
	}
}

func (r *containerResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	ref, ok := parseContainerID(req.ID)
	if !ok {
		resp.Diagnostics.AddError("Invalid import identifier",
			"\""+req.ID+"\" is not the identifier of a container: namespace/name, such as alice/app.")
		return
	}
	state := containerModel{
		ID:          types.StringValue(ref.ID()),
		Namespace:   types.StringValue(ref.Namespace),
		Name:        types.StringValue(ref.Name),
		Private:     types.BoolNull(),
		Description: types.StringNull(),
		CDNRegions:  types.SetNull(cdnRegionType),
		URL:         types.StringValue(r.client.ContainerURL(ref)),
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}
