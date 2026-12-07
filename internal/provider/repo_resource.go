// SPDX-License-Identifier: MIT
// Copyright (c) 2026 Chris <goabonga@pm.me>

package provider

import (
	"context"
	"fmt"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework-validators/boolvalidator"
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
	_ resource.Resource                   = (*repoResource)(nil)
	_ resource.ResourceWithConfigure      = (*repoResource)(nil)
	_ resource.ResourceWithImportState    = (*repoResource)(nil)
	_ resource.ResourceWithModifyPlan     = (*repoResource)(nil)
	_ resource.ResourceWithValidateConfig = (*repoResource)(nil)
)

// spaceSDKs are the SDKs a Space runs.
var spaceSDKs = []string{"gradio", "docker", "static"}

// repoResource is the huggingface_repo resource: a model, a dataset or a
// Space.
type repoResource struct {
	client *client.Client
}

// repoModel is the state of the resource.
type repoModel struct {
	ID         types.String `tfsdk:"id"`
	Type       types.String `tfsdk:"type"`
	Namespace  types.String `tfsdk:"namespace"`
	Name       types.String `tfsdk:"name"`
	Private    types.Bool   `tfsdk:"private"`
	Visibility types.String `tfsdk:"visibility"`
	SDK        types.String `tfsdk:"sdk"`
	Gated      types.String `tfsdk:"gated"`
	RepoID     types.String `tfsdk:"repo_id"`
	URL        types.String `tfsdk:"url"`
}

// ref names the repository of the model.
func (m *repoModel) ref() client.RepoRef {
	return client.RepoRef{
		Type:      m.Type.ValueString(),
		Namespace: m.Namespace.ValueString(),
		Name:      m.Name.ValueString(),
	}
}

// setRef fills what derives from the name of the repository.
func (m *repoModel) setRef(hub *client.Client, ref client.RepoRef) {
	m.Type = types.StringValue(ref.Type)
	m.Namespace = types.StringValue(ref.Namespace)
	m.Name = types.StringValue(ref.Name)
	m.ID = types.StringValue(repoImportID(ref))
	m.RepoID = types.StringValue(ref.ID())
	m.URL = types.StringValue(hub.RepoURL(ref))
}

// gatedNone is the value of gated for a repository that is not gated.
const gatedNone = "none"

// gatedValue is the gating of a repository as an attribute.
func gatedValue(gated client.Gated) types.String {
	if gated == "" {
		return types.StringValue(gatedNone)
	}
	return types.StringValue(string(gated))
}

// gatedMode is the gating an attribute asks the Hub for: empty for none.
func gatedMode(gated types.String) string {
	if gated.ValueString() == gatedNone {
		return ""
	}
	return gated.ValueString()
}

// repoImportID is the identifier of a repository in the state and for an
// import: type/namespace/name.
func repoImportID(ref client.RepoRef) string {
	return ref.Type + "/" + ref.ID()
}

// parseRepoImportID reads type/namespace/name.
func parseRepoImportID(id string) (client.RepoRef, error) {
	parts := strings.Split(id, "/")
	if len(parts) != 3 || parts[1] == "" || parts[2] == "" {
		return client.RepoRef{}, fmt.Errorf("%q is not type/namespace/name, such as space/alice/demo", id)
	}
	for _, t := range client.RepoTypes {
		if parts[0] == t {
			return client.RepoRef{Type: parts[0], Namespace: parts[1], Name: parts[2]}, nil
		}
	}
	return client.RepoRef{}, fmt.Errorf("%q is not a type of repository: use %s",
		parts[0], strings.Join(client.RepoTypes, ", "))
}

// NewRepoResource returns the huggingface_repo resource.
func NewRepoResource() resource.Resource {
	return &repoResource{}
}

func (r *repoResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_repo"
}

func (r *repoResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "A repository of the Hub: a model, a dataset or a Space. " +
			"Deleting the resource deletes the repository and everything it holds.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Description: "Identifier of the resource: `type/namespace/name`.",
				Computed:    true,
			},
			"type": schema.StringAttribute{
				Description: "Kind of repository: `model`, `dataset` or `space`. Defaults to `model`. " +
					"Changing it replaces the repository.",
				Optional: true,
				Computed: true,
				Default:  stringdefault.StaticString(client.RepoTypeModel),
				Validators: []validator.String{
					stringvalidator.OneOf(client.RepoTypes...),
				},
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"namespace": schema.StringAttribute{
				Description: "User or organization that owns the repository. Defaults to the owner of " +
					"the token. Changing it transfers the repository.",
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
				Description: "Name of the repository in its namespace. Changing it renames the repository.",
				Required:    true,
				Validators: []validator.String{
					stringvalidator.LengthAtLeast(1),
				},
			},
			"private": schema.BoolAttribute{
				Description: "Whether the repository is private: `true` is the `private` visibility and " +
					"`false` the `public` one. Use `visibility` instead for a protected Space; both cannot " +
					"be set. Defaults to `false`, and reads `true` for a protected Space.",
				Optional: true,
				Computed: true,
				Validators: []validator.Bool{
					boolvalidator.ConflictsWith(path.MatchRoot("visibility")),
				},
			},
			"visibility": schema.StringAttribute{
				Description: "Who sees the repository: `public`, `private` or, for a Space, `protected`: " +
					"everyone uses the Space while its files stay private. Cannot be set along with " +
					"`private`. Defaults to `public`.",
				Optional: true,
				Computed: true,
				Validators: []validator.String{
					stringvalidator.OneOf(client.RepoVisibilities...),
				},
			},
			"sdk": schema.StringAttribute{
				Description: "SDK of a Space: `gradio`, `docker` or `static`. Required for a Space, " +
					"not allowed otherwise. Changing it replaces the Space.",
				Optional: true,
				Validators: []validator.String{
					stringvalidator.OneOf(spaceSDKs...),
				},
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"gated": schema.StringAttribute{
				Description: "How the access to the repository is gated: its users ask for it and get " +
					"it at once (`auto`) or when an owner accepts (`manual`), or it is not gated (`none`). " +
					"The gating of the Hub is left as it is when unset.",
				Optional: true,
				Computed: true,
				Validators: []validator.String{
					stringvalidator.OneOf(append([]string{gatedNone}, client.RepoGatedModes...)...),
				},
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"repo_id": schema.StringAttribute{
				Description: "Identifier of the repository on the Hub: `namespace/name`.",
				Computed:    true,
			},
			"url": schema.StringAttribute{
				Description: "Address of the page of the repository.",
				Computed:    true,
			},
		},
	}
}

func (r *repoResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	r.client = hubClient(req.ProviderData, &resp.Diagnostics)
}

// ValidateConfig ties the SDK and the protected visibility to the kind of
// repository.
func (r *repoResource) ValidateConfig(ctx context.Context, req resource.ValidateConfigRequest, resp *resource.ValidateConfigResponse) {
	var config repoModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	if resp.Diagnostics.HasError() || config.Type.IsUnknown() || config.SDK.IsUnknown() {
		return
	}
	kind := client.RepoTypeModel
	if !config.Type.IsNull() {
		kind = config.Type.ValueString()
	}
	switch {
	case kind == client.RepoTypeSpace && config.SDK.IsNull():
		resp.Diagnostics.AddAttributeError(path.Root("sdk"), "Missing SDK",
			"A Space needs an SDK: set sdk to "+strings.Join(spaceSDKs, ", ")+".")
	case kind != client.RepoTypeSpace && !config.SDK.IsNull():
		resp.Diagnostics.AddAttributeError(path.Root("sdk"), "Unexpected SDK",
			"Only a Space has an SDK: remove sdk or set type to space.")
	}
	if kind != client.RepoTypeSpace && config.Visibility.ValueString() == client.RepoVisibilityProtected {
		resp.Diagnostics.AddAttributeError(path.Root("visibility"), "Unexpected visibility",
			"Only a Space can be protected: set visibility to public or private, or type to space.")
	}
}

// ModifyPlan makes private and visibility say the same thing, whichever
// the configuration sets, and shows the identifiers that derive from the
// name of the repository as soon as it is known.
func (r *repoResource) ModifyPlan(ctx context.Context, req resource.ModifyPlanRequest, resp *resource.ModifyPlanResponse) {
	if req.Plan.Raw.IsNull() || r.client == nil {
		return
	}
	var plan, config repoModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	if resp.Diagnostics.HasError() {
		return
	}
	plan.Private, plan.Visibility = plannedVisibility(config.Private, config.Visibility)
	if !plan.Type.IsUnknown() && !plan.Namespace.IsUnknown() && !plan.Name.IsUnknown() {
		plan.setRef(r.client, plan.ref())
	}
	resp.Diagnostics.Append(resp.Plan.Set(ctx, &plan)...)
}

// plannedVisibility is what private and visibility are planned to be from
// the one the configuration sets: a repository is public unless it says
// otherwise, and private means exactly the private visibility.
func plannedVisibility(private types.Bool, visibility types.String) (types.Bool, types.String) {
	switch {
	case private.IsUnknown() || visibility.IsUnknown():
		return types.BoolUnknown(), types.StringUnknown()
	case !visibility.IsNull():
		return types.BoolValue(visibility.ValueString() != client.RepoVisibilityPublic), visibility
	case private.ValueBool():
		return types.BoolValue(true), types.StringValue(client.RepoVisibilityPrivate)
	default:
		return types.BoolValue(false), types.StringValue(client.RepoVisibilityPublic)
	}
}

func (r *repoResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan repoModel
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
	err := r.client.CreateRepo(ctx, ref, client.CreateRepoOptions{
		Private: plan.Private.ValueBool(),
		SDK:     plan.SDK.ValueString(),
	})
	if err != nil {
		addHubError(&resp.Diagnostics, "Unable to create the "+ref.Type+" "+ref.ID(), err)
		return
	}
	plan.setRef(r.client, ref)
	// The repository exists: the state keeps it, whatever happens next.
	gated, visibility := plan.Gated, plan.Visibility
	plan.Gated = types.StringValue(gatedNone)
	if visibility.ValueString() == client.RepoVisibilityProtected {
		// A protected Space is created private: it is never public.
		plan.Visibility = types.StringValue(client.RepoVisibilityPrivate)
		resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
		if err := r.client.SetRepoVisibility(ctx, ref, client.RepoVisibilityProtected); err != nil {
			addHubError(&resp.Diagnostics, "Unable to protect the "+ref.Type+" "+ref.ID(), err)
			return
		}
		plan.Visibility = visibility
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
	if gatedMode(gated) == "" {
		return
	}
	if err := r.client.SetRepoGated(ctx, ref, gatedMode(gated)); err != nil {
		addHubError(&resp.Diagnostics, "Unable to gate the "+ref.Type+" "+ref.ID(), err)
		return
	}
	plan.Gated = gated
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *repoResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state repoModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	ref := state.ref()
	repo, err := r.client.GetRepo(ctx, ref)
	if client.IsNotFound(err) {
		resp.State.RemoveResource(ctx)
		return
	}
	if err != nil {
		addHubError(&resp.Diagnostics, "Unable to read the "+ref.Type+" "+ref.ID(), err)
		return
	}
	// The Hub answers a renamed repository under its old name.
	if namespace, name, ok := strings.Cut(repo.ID, "/"); ok {
		ref.Namespace, ref.Name = namespace, name
	}
	state.setRef(r.client, ref)
	state.Private = types.BoolValue(repo.Private)
	state.Visibility = types.StringValue(repo.Visibility)
	state.Gated = gatedValue(repo.Gated)
	state.SDK = types.StringNull()
	if ref.Type == client.RepoTypeSpace {
		state.SDK = types.StringValue(repo.SDK)
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func (r *repoResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan, state repoModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	from, to := state.ref(), plan.ref()
	if from != to {
		if err := r.client.MoveRepo(ctx, from, to); err != nil {
			addHubError(&resp.Diagnostics, "Unable to move the "+from.Type+" "+from.ID()+" to "+to.ID(), err)
			return
		}
		// The repository has moved: the state follows it, whatever happens
		// next.
		state.setRef(r.client, to)
		resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
	}
	if !plan.Visibility.Equal(state.Visibility) {
		if err := r.client.SetRepoVisibility(ctx, to, plan.Visibility.ValueString()); err != nil {
			addHubError(&resp.Diagnostics, "Unable to change the visibility of the "+to.Type+" "+to.ID(), err)
			return
		}
	}
	if plan.Gated.IsUnknown() || plan.Gated.IsNull() {
		// The configuration says nothing of the gating: it stays.
		plan.Gated = state.Gated
	}
	if !plan.Gated.Equal(state.Gated) {
		if err := r.client.SetRepoGated(ctx, to, gatedMode(plan.Gated)); err != nil {
			addHubError(&resp.Diagnostics, "Unable to change the gating of the "+to.Type+" "+to.ID(), err)
			return
		}
	}
	plan.setRef(r.client, to)
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *repoResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state repoModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	ref := state.ref()
	if err := r.client.DeleteRepo(ctx, ref); err != nil && !client.IsNotFound(err) {
		addHubError(&resp.Diagnostics, "Unable to delete the "+ref.Type+" "+ref.ID(), err)
	}
}

func (r *repoResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	ref, err := parseRepoImportID(req.ID)
	if err != nil {
		resp.Diagnostics.AddError("Invalid import identifier", err.Error())
		return
	}
	var state repoModel
	state.setRef(r.client, ref)
	state.Private = types.BoolNull()
	state.Visibility = types.StringNull()
	state.SDK = types.StringNull()
	state.Gated = types.StringNull()
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}
