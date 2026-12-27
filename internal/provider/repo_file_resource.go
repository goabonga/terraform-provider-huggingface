// SPDX-License-Identifier: MIT
// Copyright (c) 2026 Chris <goabonga@pm.me>

package provider

import (
	"context"
	"fmt"
	"regexp"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/diag"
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
	_ resource.Resource                = (*repoFileResource)(nil)
	_ resource.ResourceWithConfigure   = (*repoFileResource)(nil)
	_ resource.ResourceWithModifyPlan  = (*repoFileResource)(nil)
	_ resource.ResourceWithImportState = (*repoFileResource)(nil)
)

// repoFileResource is the huggingface_repo_file resource: a text file of a
// branch of a repository.
type repoFileResource struct {
	client *client.Client
}

// repoFileModel is the state of the resource.
type repoFileModel struct {
	ID            types.String `tfsdk:"id"`
	RepoType      types.String `tfsdk:"repo_type"`
	RepoID        types.String `tfsdk:"repo_id"`
	Branch        types.String `tfsdk:"branch"`
	Path          types.String `tfsdk:"path"`
	Content       types.String `tfsdk:"content"`
	CommitMessage types.String `tfsdk:"commit_message"`
	BlobID        types.String `tfsdk:"blob_id"`
}

// noColon matches a branch a file identifier can name.
var noColon = regexp.MustCompile(`^[^:]+$`)

// repoFileID is the identifier of a file as a resource:
// repo_type/namespace/name/branch:path.
func repoFileID(repo client.RepoRef, branch, file string) string {
	return gitRefID(repo, branch) + ":" + file
}

// parseRepoFileID splits the import identifier of a file. A branch has no
// colon; it may have slashes, like the path.
func parseRepoFileID(id string) (repo client.RepoRef, branch, file string, ok bool) {
	ref, file, found := strings.Cut(id, ":")
	if !found || !validRepoPath(file) {
		return client.RepoRef{}, "", "", false
	}
	repo, branch, ok = parseGitRefID(ref)
	return repo, branch, file, ok
}

// validRepoPath tells whether a path names a file of a repository: relative,
// without an empty, "." or ".." segment.
func validRepoPath(file string) bool {
	if file == "" {
		return false
	}
	for _, segment := range strings.Split(file, "/") {
		if segment == "" || segment == "." || segment == ".." {
			return false
		}
	}
	return true
}

// repoPathValidator checks the path of a file of a repository.
type repoPathValidator struct{}

func (repoPathValidator) Description(context.Context) string {
	return "must be a path relative to the root of the repository, such as docs/notes.md"
}

func (v repoPathValidator) MarkdownDescription(ctx context.Context) string {
	return v.Description(ctx)
}

func (v repoPathValidator) ValidateString(ctx context.Context, req validator.StringRequest, resp *validator.StringResponse) {
	if req.ConfigValue.IsNull() || req.ConfigValue.IsUnknown() || validRepoPath(req.ConfigValue.ValueString()) {
		return
	}
	resp.Diagnostics.AddAttributeError(req.Path, "Invalid Attribute Value",
		fmt.Sprintf("%q %s.", req.ConfigValue.ValueString(), v.Description(ctx)))
}

// NewRepoFileResource returns the huggingface_repo_file resource.
func NewRepoFileResource() resource.Resource {
	return &repoFileResource{}
}

func (r *repoFileResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_repo_file"
}

func (r *repoFileResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: fmt.Sprintf("A text file of a branch of a repository, such as a model card, a "+
			"configuration or the application of a Space. Every change of its content is a commit. It "+
			"takes the place of a file the branch has already at that path. The content is text of at "+
			"most %d bytes and is stored in the state: weights and other large or binary files are "+
			"uploaded with git or the Hub libraries.", client.MaxFileSize),
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Description: "Identifier of the file: `repo_type/namespace/name/branch:path`.",
				Computed:    true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"repo_type": schema.StringAttribute{
				Description: "Kind of the repository: `model`, `dataset`, `space` or `kernel`. Defaults to `model`. " +
					"Changing it replaces the file.",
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
					"`huggingface_repo`. Changing it replaces the file.",
				Required: true,
				Validators: []validator.String{
					stringvalidator.RegexMatches(spaceRepoID, "must be namespace/name"),
				},
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"branch": schema.StringAttribute{
				Description: "Branch the file is committed to. Defaults to `main`. Changing it replaces the file.",
				Optional:    true,
				Computed:    true,
				Default:     stringdefault.StaticString(client.DefaultBranch),
				Validators: []validator.String{
					stringvalidator.LengthAtLeast(1),
					stringvalidator.RegexMatches(noColon, "must not have a colon"),
				},
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"path": schema.StringAttribute{
				Description: "Path of the file from the root of the repository, such as `README.md` or " +
					"`docs/notes.md`. Changing it replaces the file.",
				Required: true,
				Validators: []validator.String{
					repoPathValidator{},
				},
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"content": schema.StringAttribute{
				Description: "Content of the file, as text.",
				Required:    true,
				Validators: []validator.String{
					stringvalidator.LengthAtMost(client.MaxFileSize),
				},
			},
			"commit_message": schema.StringAttribute{
				Description: "Message of the commits that add and update the file. Defaults to `Add` " +
					"or `Update` followed by the path. Changing it alone commits nothing.",
				Optional: true,
				Validators: []validator.String{
					stringvalidator.LengthAtLeast(1),
				},
			},
			"blob_id": schema.StringAttribute{
				Description: "Git identifier of the content of the file. It changes with the content.",
				Computed:    true,
			},
		},
	}
}

func (r *repoFileResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	r.client = hubClient(req.ProviderData, &resp.Diagnostics)
}

// ModifyPlan computes the git identifier of the planned content.
func (r *repoFileResource) ModifyPlan(ctx context.Context, req resource.ModifyPlanRequest, resp *resource.ModifyPlanResponse) {
	if req.Plan.Raw.IsNull() {
		return
	}
	var content types.String
	resp.Diagnostics.Append(req.Plan.GetAttribute(ctx, path.Root("content"), &content)...)
	if resp.Diagnostics.HasError() || content.IsUnknown() || content.IsNull() {
		return
	}
	resp.Diagnostics.Append(resp.Plan.SetAttribute(ctx, path.Root("blob_id"), client.BlobID(content.ValueString()))...)
}

// write commits the content of the plan and completes the plan.
func (r *repoFileResource) write(ctx context.Context, plan *repoFileModel, verb string, diags *diag.Diagnostics) {
	repo, branch, file := gitRefRepo(plan.RepoType, plan.RepoID), plan.Branch.ValueString(), plan.Path.ValueString()
	message := plan.CommitMessage.ValueString()
	if message == "" {
		message = verb + " " + file
	}
	if _, err := r.client.WriteRepoFile(ctx, repo, branch, file, plan.Content.ValueString(), message); err != nil {
		addHubError(diags, "Unable to commit "+file+" to the branch "+branch+" of the "+repo.Type+" "+repo.ID(), err)
		return
	}
	plan.ID = types.StringValue(repoFileID(repo, branch, file))
	plan.BlobID = types.StringValue(client.BlobID(plan.Content.ValueString()))
}

func (r *repoFileResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan repoFileModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	r.write(ctx, &plan, "Add", &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *repoFileResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state repoFileModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	repo, branch, file := gitRefRepo(state.RepoType, state.RepoID), state.Branch.ValueString(), state.Path.ValueString()
	summary := "Unable to read " + file + " on the branch " + branch + " of the " + repo.Type + " " + repo.ID()
	found, err := r.client.GetRepoFile(ctx, repo, branch, file)
	if client.IsNotFound(err) {
		resp.State.RemoveResource(ctx)
		return
	}
	if err != nil {
		addHubError(&resp.Diagnostics, summary, err)
		return
	}
	// The content is only read when it is not the one of the state.
	if state.Content.IsNull() || client.BlobID(state.Content.ValueString()) != found.BlobID {
		if !readableRepoFile(found, summary, &resp.Diagnostics) {
			return
		}
		content, err := r.client.ReadRepoFile(ctx, repo, branch, file)
		if err != nil {
			addHubError(&resp.Diagnostics, summary, err)
			return
		}
		state.Content = types.StringValue(content)
	}
	state.ID = types.StringValue(repoFileID(repo, branch, file))
	state.BlobID = types.StringValue(found.BlobID)
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

// readableRepoFile tells whether the content of a file can be read as
// text in memory, with a diagnostic when it cannot.
func readableRepoFile(file *client.RepoFile, summary string, diags *diag.Diagnostics) bool {
	switch {
	case file.LFS:
		diags.AddError(summary, "The file is stored with Git LFS: it is a large or binary file, which this provider does not manage.")
	case file.Size > client.MaxFileSize:
		diags.AddError(summary, fmt.Sprintf("The file is %d bytes: the limit is %d.", file.Size, client.MaxFileSize))
	default:
		return true
	}
	return false
}

func (r *repoFileResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan, state repoFileModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	// Another message alone is nothing to commit.
	if plan.Content.Equal(state.Content) {
		plan.ID, plan.BlobID = state.ID, state.BlobID
	} else {
		r.write(ctx, &plan, "Update", &resp.Diagnostics)
	}
	if resp.Diagnostics.HasError() {
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *repoFileResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state repoFileModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	repo, branch, file := gitRefRepo(state.RepoType, state.RepoID), state.Branch.ValueString(), state.Path.ValueString()
	_, err := r.client.DeleteRepoFile(ctx, repo, branch, file, "Delete "+file)
	if err != nil && !client.IsNotFound(err) {
		addHubError(&resp.Diagnostics, "Unable to delete "+file+" from the branch "+branch+" of the "+repo.Type+" "+repo.ID(), err)
	}
}

func (r *repoFileResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	repo, branch, file, ok := parseRepoFileID(req.ID)
	if !ok {
		resp.Diagnostics.AddError("Invalid import identifier",
			"\""+req.ID+"\" is not the identifier of a file: repo_type/namespace/name/branch:path, "+
				"such as model/alice/bert/main:README.md.")
		return
	}
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), req.ID)...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("repo_type"), repo.Type)...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("repo_id"), repo.ID())...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("branch"), branch)...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("path"), file)...)
}
