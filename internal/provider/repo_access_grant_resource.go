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
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringdefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"github.com/goabonga/terraform-provider-huggingface/internal/client"
)

var (
	_ resource.Resource                = (*repoAccessGrantResource)(nil)
	_ resource.ResourceWithConfigure   = (*repoAccessGrantResource)(nil)
	_ resource.ResourceWithImportState = (*repoAccessGrantResource)(nil)
)

// accessGrantRepoTypes are the kinds of repository whose access can be
// gated.
var accessGrantRepoTypes = []string{client.RepoTypeModel, client.RepoTypeDataset}

// userName is the name of a user: it has no slash.
var userName = regexp.MustCompile(`^[^/\s]+$`)

// repoAccessGrantResource is the huggingface_repo_access_grant resource:
// the access of a user to a gated repository.
type repoAccessGrantResource struct {
	client *client.Client
}

// repoAccessGrantModel is the state of the resource and of the data source.
type repoAccessGrantModel struct {
	ID       types.String `tfsdk:"id"`
	RepoType types.String `tfsdk:"repo_type"`
	RepoID   types.String `tfsdk:"repo_id"`
	User     types.String `tfsdk:"user"`
}

// NewRepoAccessGrantResource returns the huggingface_repo_access_grant
// resource.
func NewRepoAccessGrantResource() resource.Resource {
	return &repoAccessGrantResource{}
}

func (r *repoAccessGrantResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_repo_access_grant"
}

func (r *repoAccessGrantResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "The access of a user to a gated repository, given without a request of theirs. " +
			"The repository must be gated: see `gated` of `huggingface_repo`. Deleting the resource " +
			"takes the access back; the user may ask for it again.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Description: "Identifier of the grant: `repo_type/namespace/name/user`.",
				Computed:    true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"repo_type": schema.StringAttribute{
				Description: "Kind of the repository: `model` or `dataset`. Defaults to `model`. " +
					"Changing it replaces the grant.",
				Optional: true,
				Computed: true,
				Default:  stringdefault.StaticString(client.RepoTypeModel),
				Validators: []validator.String{
					stringvalidator.OneOf(accessGrantRepoTypes...),
				},
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"repo_id": schema.StringAttribute{
				Description: "Identifier of the repository: `namespace/name`, the `repo_id` of a " +
					"`huggingface_repo`. Changing it replaces the grant.",
				Required: true,
				Validators: []validator.String{
					stringvalidator.RegexMatches(spaceRepoID, "must be namespace/name"),
				},
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"user": schema.StringAttribute{
				Description: "Name of the user who gets the access. Changing it replaces the grant.",
				Required:    true,
				Validators: []validator.String{
					stringvalidator.RegexMatches(userName, "must be the name of a user"),
				},
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
		},
	}
}

func (r *repoAccessGrantResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	r.client = hubClient(req.ProviderData, &resp.Diagnostics)
}

func (r *repoAccessGrantResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan repoAccessGrantModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	repo, user := gitRefRepo(plan.RepoType, plan.RepoID), plan.User.ValueString()
	if err := r.client.GrantRepoAccess(ctx, repo, user); err != nil {
		addHubError(&resp.Diagnostics, "Unable to give "+user+" the access to the "+repo.Type+" "+repo.ID(), err)
		return
	}
	plan.ID = types.StringValue(gitRefID(repo, user))
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *repoAccessGrantResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state repoAccessGrantModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	repo, user := gitRefRepo(state.RepoType, state.RepoID), state.User.ValueString()
	granted, err := r.client.HasRepoAccess(ctx, repo, user)
	if client.IsNotFound(err) || (err == nil && !granted) {
		resp.State.RemoveResource(ctx)
		return
	}
	if err != nil {
		addHubError(&resp.Diagnostics, "Unable to read the access of "+user+" to the "+repo.Type+" "+repo.ID(), err)
		return
	}
	state.ID = types.StringValue(gitRefID(repo, user))
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

// Update never happens: every attribute replaces the grant.
func (r *repoAccessGrantResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan repoAccessGrantModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *repoAccessGrantResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state repoAccessGrantModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	repo, user := gitRefRepo(state.RepoType, state.RepoID), state.User.ValueString()
	if err := r.client.RevokeRepoAccess(ctx, repo, user); err != nil && !client.IsNotFound(err) {
		addHubError(&resp.Diagnostics, "Unable to take the access to the "+repo.Type+" "+repo.ID()+" back from "+user, err)
	}
}

func (r *repoAccessGrantResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	repo, user, ok := parseGitRefID(req.ID)
	gatable := repo.Type == client.RepoTypeModel || repo.Type == client.RepoTypeDataset
	if !ok || !gatable || !userName.MatchString(user) {
		resp.Diagnostics.AddError("Invalid import identifier",
			"\""+req.ID+"\" is not the identifier of an access grant: repo_type/namespace/name/user, "+
				"such as model/alice/bert/bob, of a model or of a dataset.")
		return
	}
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), req.ID)...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("repo_type"), repo.Type)...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("repo_id"), repo.ID())...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("user"), user)...)
}
