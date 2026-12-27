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
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringdefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"github.com/goabonga/terraform-provider-huggingface/internal/client"
)

var (
	_ resource.Resource                = (*repoTagResource)(nil)
	_ resource.ResourceWithConfigure   = (*repoTagResource)(nil)
	_ resource.ResourceWithImportState = (*repoTagResource)(nil)
)

// replaceUnlessImportedBy is the plan modifier of another attribute the Hub
// does not keep: revision names the attribute that tells an import.
func replaceUnlessImportedBy(revision string) planmodifier.String {
	return stringplanmodifier.RequiresReplaceIf(
		func(ctx context.Context, req planmodifier.StringRequest, resp *stringplanmodifier.RequiresReplaceIfFuncResponse) {
			var known types.String
			resp.Diagnostics.Append(req.State.GetAttribute(ctx, path.Root(revision), &known)...)
			resp.RequiresReplace = !known.IsNull()
		},
		"Replaces the resource when the value changes, except right after an import.",
		"Replaces the resource when the value changes, except right after an import.",
	)
}

// repoTagResource is the huggingface_repo_tag resource: a tag of a
// repository.
type repoTagResource struct {
	client *client.Client
}

// repoTagModel is the state of the resource.
type repoTagModel struct {
	ID           types.String `tfsdk:"id"`
	RepoType     types.String `tfsdk:"repo_type"`
	RepoID       types.String `tfsdk:"repo_id"`
	Name         types.String `tfsdk:"name"`
	Revision     types.String `tfsdk:"revision"`
	Message      types.String `tfsdk:"message"`
	TargetCommit types.String `tfsdk:"target_commit"`
}

// NewRepoTagResource returns the huggingface_repo_tag resource.
func NewRepoTagResource() resource.Resource {
	return &repoTagResource{}
}

func (r *repoTagResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_repo_tag"
}

func (r *repoTagResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "A tag of a repository: a name for one of its revisions, such as a release.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Description: "Identifier of the tag: `repo_type/namespace/name/tag`.",
				Computed:    true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"repo_type": schema.StringAttribute{
				Description: "Kind of the repository: `model`, `dataset`, `space` or `kernel`. Defaults to `model`. " +
					"Changing it replaces the tag.",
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
			"repo_id": schema.StringAttribute{
				Description: "Identifier of the repository: `namespace/name`, the `repo_id` of a " +
					"`huggingface_repo`. Changing it replaces the tag.",
				Required: true,
				Validators: []validator.String{
					stringvalidator.RegexMatches(spaceRepoID, "must be namespace/name"),
				},
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"name": schema.StringAttribute{
				Description: "Name of the tag. Changing it replaces the tag.",
				Required:    true,
				Validators: []validator.String{
					stringvalidator.LengthAtLeast(1),
				},
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"revision": schema.StringAttribute{
				Description: "Revision the tag marks: a branch, a tag or a commit. Defaults to `main`, as it is when the tag is created. The Hub does not keep it: changing it replaces the tag, except right after an import.",
				Optional:    true,
				Computed:    true,
				Default:     stringdefault.StaticString(client.DefaultBranch),
				Validators: []validator.String{
					stringvalidator.LengthAtLeast(1),
				},
				PlanModifiers: []planmodifier.String{
					replaceUnlessImported,
				},
			},
			"message": schema.StringAttribute{
				Description: "Message of the tag, which makes it an annotated tag. Changing it replaces the " +
					"tag, except right after an import.",
				Optional: true,
				Validators: []validator.String{
					stringvalidator.LengthAtLeast(1),
				},
				PlanModifiers: []planmodifier.String{
					replaceUnlessImportedBy("revision"),
				},
			},
			"target_commit": schema.StringAttribute{
				Description: "Commit the tag marks, or the identifier of the tag itself when it has a message.",
				Computed:    true,
			},
		},
	}
}

func (r *repoTagResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	r.client = hubClient(req.ProviderData, &resp.Diagnostics)
}

// refresh reads the tag of a model into it.
func (r *repoTagResource) refresh(ctx context.Context, m *repoTagModel) error {
	repo, name := gitRefRepo(m.RepoType, m.RepoID), m.Name.ValueString()
	found, err := r.client.GetTag(ctx, repo, name)
	if err != nil {
		return err
	}
	m.ID = types.StringValue(gitRefID(repo, name))
	m.TargetCommit = types.StringValue(found.TargetCommit)
	return nil
}

func (r *repoTagResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan repoTagModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	repo, name := gitRefRepo(plan.RepoType, plan.RepoID), plan.Name.ValueString()
	if err := r.client.CreateTag(ctx, repo, name, plan.Revision.ValueString(), plan.Message.ValueString()); err != nil {
		addHubError(&resp.Diagnostics, "Unable to create the tag "+name+" of the "+repo.Type+" "+repo.ID(), err)
		return
	}
	if err := r.refresh(ctx, &plan); err != nil {
		addHubError(&resp.Diagnostics, "Unable to read the tag "+name+" of the "+repo.Type+" "+repo.ID(), err)
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *repoTagResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state repoTagModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	err := r.refresh(ctx, &state)
	if client.IsNotFound(err) {
		resp.State.RemoveResource(ctx)
		return
	}
	if err != nil {
		addHubError(&resp.Diagnostics, "Unable to read the tag "+state.ID.ValueString(), err)
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

// Update only happens after an import: the state learns what the
// configuration says of the tag, and nothing changes on the Hub.
func (r *repoTagResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan repoTagModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if err := r.refresh(ctx, &plan); err != nil {
		addHubError(&resp.Diagnostics, "Unable to read the tag "+plan.ID.ValueString(), err)
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *repoTagResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state repoTagModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	err := r.client.DeleteTag(ctx, gitRefRepo(state.RepoType, state.RepoID), state.Name.ValueString())
	if err != nil && !client.IsNotFound(err) {
		addHubError(&resp.Diagnostics, "Unable to delete the tag "+state.ID.ValueString(), err)
	}
}

func (r *repoTagResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	repo, name, ok := parseGitRefID(req.ID)
	if !ok {
		resp.Diagnostics.AddError("Invalid import identifier",
			"\""+req.ID+"\" is not the identifier of a tag: repo_type/namespace/name/tag, such as model/alice/bert/v1.0.")
		return
	}
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), req.ID)...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("repo_type"), repo.Type)...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("repo_id"), repo.ID())...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("name"), name)...)
}
