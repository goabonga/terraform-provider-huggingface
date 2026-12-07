// SPDX-License-Identifier: MIT
// Copyright (c) 2026 Chris <goabonga@pm.me>

package provider

import (
	"context"
	"regexp"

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
	_ resource.Resource                = (*spaceCustomDomainResource)(nil)
	_ resource.ResourceWithConfigure   = (*spaceCustomDomainResource)(nil)
	_ resource.ResourceWithImportState = (*spaceCustomDomainResource)(nil)
)

// domainName is a domain as the Hub accepts it: lowercase labels.
var domainName = regexp.MustCompile(`^([a-z0-9]+(-[a-z0-9_]+)*\.)+[a-z]{2,}$`)

// spaceCustomDomainResource is the huggingface_space_custom_domain
// resource: the domain of its owner a Space is served on.
type spaceCustomDomainResource struct {
	client *client.Client
}

// spaceCustomDomainModel is the state of the resource and of the data
// source.
type spaceCustomDomainModel struct {
	ID     types.String `tfsdk:"id"`
	RepoID types.String `tfsdk:"repo_id"`
	Domain types.String `tfsdk:"domain"`
	Status types.String `tfsdk:"status"`
}

// NewSpaceCustomDomainResource returns the huggingface_space_custom_domain
// resource.
func NewSpaceCustomDomainResource() resource.Resource {
	return &spaceCustomDomainResource{}
}

func (r *spaceCustomDomainResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_space_custom_domain"
}

func (r *spaceCustomDomainResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "The domain of its owner a Space is served on, besides its `hf.space` one. The Hub " +
			"serves it once the DNS of the domain points to it. Deleting the resource removes the " +
			"domain from the Space. Use one resource per Space.",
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
			"domain": schema.StringAttribute{
				Description: "Domain the Space is served on, in lowercase, such as `demo.example.com`.",
				Required:    true,
				Validators: []validator.String{
					stringvalidator.RegexMatches(domainName, "must be a domain name in lowercase"),
				},
			},
			"status": schema.StringAttribute{
				Description: "How far the Hub is with the domain, such as `PENDING` or `READY`.",
				Computed:    true,
			},
		},
	}
}

func (r *spaceCustomDomainResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	r.client = hubClient(req.ProviderData, &resp.Diagnostics)
}

// set serves the Space on the domain of the plan and reads it back.
func (r *spaceCustomDomainResource) set(ctx context.Context, plan *spaceCustomDomainModel) (string, error) {
	repoID := plan.RepoID.ValueString()
	if err := r.client.SetSpaceCustomDomain(ctx, repoID, plan.Domain.ValueString()); err != nil {
		return "Unable to set the custom domain of the Space " + repoID, err
	}
	domain, err := r.client.GetSpaceCustomDomain(ctx, repoID)
	if err != nil {
		return "Unable to read the custom domain of the Space " + repoID, err
	}
	plan.ID = plan.RepoID
	plan.Domain = types.StringValue(domain.Domain)
	plan.Status = types.StringValue(domain.Stage)
	return "", nil
}

func (r *spaceCustomDomainResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan spaceCustomDomainModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if summary, err := r.set(ctx, &plan); err != nil {
		addHubError(&resp.Diagnostics, summary, err)
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *spaceCustomDomainResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state spaceCustomDomainModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	repoID := state.RepoID.ValueString()
	domain, err := r.client.GetSpaceCustomDomain(ctx, repoID)
	if client.IsNotFound(err) {
		resp.State.RemoveResource(ctx)
		return
	}
	if err != nil {
		addHubError(&resp.Diagnostics, "Unable to read the custom domain of the Space "+repoID, err)
		return
	}
	state.ID = state.RepoID
	state.Domain = types.StringValue(domain.Domain)
	state.Status = types.StringValue(domain.Stage)
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func (r *spaceCustomDomainResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan spaceCustomDomainModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if summary, err := r.set(ctx, &plan); err != nil {
		addHubError(&resp.Diagnostics, summary, err)
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *spaceCustomDomainResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state spaceCustomDomainModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	repoID := state.RepoID.ValueString()
	if err := r.client.DeleteSpaceCustomDomain(ctx, repoID); err != nil && !client.IsNotFound(err) {
		addHubError(&resp.Diagnostics, "Unable to remove the custom domain of the Space "+repoID, err)
	}
}

func (r *spaceCustomDomainResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	if !spaceRepoID.MatchString(req.ID) {
		resp.Diagnostics.AddError("Invalid import identifier",
			"\""+req.ID+"\" is not the identifier of a Space: namespace/name, such as alice/demo.")
		return
	}
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), req.ID)...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("repo_id"), req.ID)...)
}
