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
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringdefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"github.com/goabonga/terraform-provider-huggingface/internal/client"
)

var (
	_ resource.Resource                = (*repoBranchResource)(nil)
	_ resource.ResourceWithConfigure   = (*repoBranchResource)(nil)
	_ resource.ResourceWithImportState = (*repoBranchResource)(nil)
)

// The Hub does not keep the revision a branch or a tag was made from: the
// state does, and it does not know it after an import. The configuration
// then says it without anything to change on the Hub; otherwise another
// revision makes another branch or tag.

// replaceUnlessImported is the plan modifier of the revision.
var replaceUnlessImported = stringplanmodifier.RequiresReplaceIf(
	func(_ context.Context, req planmodifier.StringRequest, resp *stringplanmodifier.RequiresReplaceIfFuncResponse) {
		resp.RequiresReplace = !req.StateValue.IsNull()
	},
	"Replaces the resource when the value changes, except right after an import.",
	"Replaces the resource when the value changes, except right after an import.",
)

// gitRefRepo is the repository of a branch or of a tag.
func gitRefRepo(repoType, repoID types.String) client.RepoRef {
	namespace, name, _ := strings.Cut(repoID.ValueString(), "/")
	return client.RepoRef{Type: repoType.ValueString(), Namespace: namespace, Name: name}
}

// gitRefID is the identifier of a branch or of a tag as a resource:
// repo_type/namespace/name/ref.
func gitRefID(repo client.RepoRef, name string) string {
	return repo.Type + "/" + repo.ID() + "/" + name
}

// parseGitRefID splits the import identifier of a branch or of a tag,
// whose name may have slashes of its own.
func parseGitRefID(id string) (repo client.RepoRef, name string, ok bool) {
	parts := strings.SplitN(id, "/", 4)
	if len(parts) != 4 || parts[1] == "" || parts[2] == "" || parts[3] == "" {
		return client.RepoRef{}, "", false
	}
	for _, known := range client.RepoTypes {
		if parts[0] == known {
			return client.RepoRef{Type: parts[0], Namespace: parts[1], Name: parts[2]}, parts[3], true
		}
	}
	return client.RepoRef{}, "", false
}

// repoBranchResource is the huggingface_repo_branch resource: a branch of a
// repository.
type repoBranchResource struct {
	client *client.Client
}

// repoBranchModel is the state of the resource.
type repoBranchModel struct {
	ID            types.String `tfsdk:"id"`
	RepoType      types.String `tfsdk:"repo_type"`
	RepoID        types.String `tfsdk:"repo_id"`
	Name          types.String `tfsdk:"name"`
	StartingPoint types.String `tfsdk:"starting_point"`
	TargetCommit  types.String `tfsdk:"target_commit"`
}

// NewRepoBranchResource returns the huggingface_repo_branch resource.
func NewRepoBranchResource() resource.Resource {
	return &repoBranchResource{}
}

func (r *repoBranchResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_repo_branch"
}

func (r *repoBranchResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "A branch of a repository. Commits move it: `target_commit` follows them. The default branch `main` exists already and cannot be deleted: it is not managed here.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Description: "Identifier of the branch: `repo_type/namespace/name/branch`.",
				Computed:    true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"repo_type": schema.StringAttribute{
				Description: "Kind of the repository: `model`, `dataset`, `space` or `kernel`. Defaults to `model`. " +
					"Changing it replaces the branch.",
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
					"`huggingface_repo`. Changing it replaces the branch.",
				Required: true,
				Validators: []validator.String{
					stringvalidator.RegexMatches(spaceRepoID, "must be namespace/name"),
				},
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"name": schema.StringAttribute{
				Description: "Name of the branch. Changing it replaces the branch.",
				Required:    true,
				Validators: []validator.String{
					stringvalidator.LengthAtLeast(1),
				},
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"starting_point": schema.StringAttribute{
				Description: "Revision the branch starts from: a branch, a tag or a commit. Defaults to `main`. The Hub does not keep it: changing it replaces the branch, except right after an import.",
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
			"target_commit": schema.StringAttribute{
				Description: "Commit the branch is at.",
				Computed:    true,
			},
		},
	}
}

func (r *repoBranchResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	r.client = hubClient(req.ProviderData, &resp.Diagnostics)
}

// refresh reads the branch of a model into it.
func (r *repoBranchResource) refresh(ctx context.Context, m *repoBranchModel) error {
	repo, name := gitRefRepo(m.RepoType, m.RepoID), m.Name.ValueString()
	found, err := r.client.GetBranch(ctx, repo, name)
	if err != nil {
		return err
	}
	m.ID = types.StringValue(gitRefID(repo, name))
	m.TargetCommit = types.StringValue(found.TargetCommit)
	return nil
}

func (r *repoBranchResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan repoBranchModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	repo, name := gitRefRepo(plan.RepoType, plan.RepoID), plan.Name.ValueString()
	if err := r.client.CreateBranch(ctx, repo, name, plan.StartingPoint.ValueString()); err != nil {
		addHubError(&resp.Diagnostics, "Unable to create the branch "+name+" of the "+repo.Type+" "+repo.ID(), err)
		return
	}
	if err := r.refresh(ctx, &plan); err != nil {
		addHubError(&resp.Diagnostics, "Unable to read the branch "+name+" of the "+repo.Type+" "+repo.ID(), err)
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *repoBranchResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state repoBranchModel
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
		addHubError(&resp.Diagnostics, "Unable to read the branch "+state.ID.ValueString(), err)
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

// Update only happens after an import: the state learns what the
// configuration says of the branch, and nothing changes on the Hub.
func (r *repoBranchResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan repoBranchModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if err := r.refresh(ctx, &plan); err != nil {
		addHubError(&resp.Diagnostics, "Unable to read the branch "+plan.ID.ValueString(), err)
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *repoBranchResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state repoBranchModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	err := r.client.DeleteBranch(ctx, gitRefRepo(state.RepoType, state.RepoID), state.Name.ValueString())
	if err != nil && !client.IsNotFound(err) {
		addHubError(&resp.Diagnostics, "Unable to delete the branch "+state.ID.ValueString(), err)
	}
}

func (r *repoBranchResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	repo, name, ok := parseGitRefID(req.ID)
	if !ok {
		resp.Diagnostics.AddError("Invalid import identifier",
			"\""+req.ID+"\" is not the identifier of a branch: repo_type/namespace/name/branch, such as model/alice/bert/dev.")
		return
	}
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), req.ID)...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("repo_type"), repo.Type)...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("repo_id"), repo.ID())...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("name"), name)...)
}
