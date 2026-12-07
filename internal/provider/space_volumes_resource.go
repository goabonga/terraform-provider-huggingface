// SPDX-License-Identifier: MIT
// Copyright (c) 2026 Chris <goabonga@pm.me>

package provider

import (
	"context"
	"regexp"

	"github.com/hashicorp/terraform-plugin-framework-validators/listvalidator"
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
	_ resource.Resource                = (*spaceVolumesResource)(nil)
	_ resource.ResourceWithConfigure   = (*spaceVolumesResource)(nil)
	_ resource.ResourceWithImportState = (*spaceVolumesResource)(nil)
)

// absolutePath is a path in the container of a Space.
var absolutePath = regexp.MustCompile(`^/`)

// spaceVolumesResource is the huggingface_space_volumes resource: the
// buckets and the repositories a Space mounts.
type spaceVolumesResource struct {
	client *client.Client
}

// spaceVolumesModel is the state of the resource and of the data source.
type spaceVolumesModel struct {
	ID      types.String       `tfsdk:"id"`
	RepoID  types.String       `tfsdk:"repo_id"`
	Volumes []spaceVolumeModel `tfsdk:"volumes"`
}

// spaceVolumeModel is one volume.
type spaceVolumeModel struct {
	Type      types.String `tfsdk:"type"`
	Source    types.String `tfsdk:"source"`
	MountPath types.String `tfsdk:"mount_path"`
	Revision  types.String `tfsdk:"revision"`
	Path      types.String `tfsdk:"path"`
	ReadOnly  types.Bool   `tfsdk:"read_only"`
}

// spaceVolumesOf is what the Hub is asked to mount.
func (m *spaceVolumesModel) spaceVolumesOf() []client.SpaceVolume {
	volumes := make([]client.SpaceVolume, 0, len(m.Volumes))
	for _, v := range m.Volumes {
		volume := client.SpaceVolume{
			Type:      v.Type.ValueString(),
			Source:    v.Source.ValueString(),
			MountPath: v.MountPath.ValueString(),
			Revision:  v.Revision.ValueString(),
			Path:      v.Path.ValueString(),
		}
		if !v.ReadOnly.IsNull() && !v.ReadOnly.IsUnknown() {
			volume.ReadOnly = v.ReadOnly.ValueBoolPointer()
		}
		volumes = append(volumes, volume)
	}
	return volumes
}

// set fills the model with the volumes the Hub keeps.
func (m *spaceVolumesModel) set(volumes []client.SpaceVolume) {
	m.ID = m.RepoID
	m.Volumes = make([]spaceVolumeModel, 0, len(volumes))
	for _, v := range volumes {
		volume := spaceVolumeModel{
			Type:      types.StringValue(v.Type),
			Source:    types.StringValue(v.Source),
			MountPath: types.StringValue(v.MountPath),
			Revision:  types.StringNull(),
			Path:      types.StringNull(),
			ReadOnly:  types.BoolValue(v.ReadOnly != nil && *v.ReadOnly),
		}
		if v.Revision != "" {
			volume.Revision = types.StringValue(v.Revision)
		}
		if v.Path != "" {
			volume.Path = types.StringValue(v.Path)
		}
		m.Volumes = append(m.Volumes, volume)
	}
}

// NewSpaceVolumesResource returns the huggingface_space_volumes resource.
func NewSpaceVolumesResource() resource.Resource {
	return &spaceVolumesResource{}
}

func (r *spaceVolumesResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_space_volumes"
}

func (r *spaceVolumesResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "The buckets and the repositories a Space mounts in its container. Changing them " +
			"restarts the Space. Deleting the resource unmounts them all. Use one resource per Space.",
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
			"volumes": schema.ListNestedAttribute{
				Description: "Volumes of the Space, at least one.",
				Required:    true,
				Validators: []validator.List{
					listvalidator.SizeAtLeast(1),
				},
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"type": schema.StringAttribute{
							Description: "Kind of source: `bucket`, `model`, `dataset` or `space`.",
							Required:    true,
							Validators: []validator.String{
								stringvalidator.OneOf(client.SpaceVolumeTypes...),
							},
						},
						"source": schema.StringAttribute{
							Description: "Identifier of the bucket or of the repository: `namespace/name`.",
							Required:    true,
							Validators: []validator.String{
								stringvalidator.RegexMatches(spaceRepoID, "must be namespace/name"),
							},
						},
						"mount_path": schema.StringAttribute{
							Description: "Where the source is mounted in the container, such as `/data`.",
							Required:    true,
							Validators: []validator.String{
								stringvalidator.RegexMatches(absolutePath, "must start with /"),
							},
						},
						"revision": schema.StringAttribute{
							Description: "Revision of a repository to mount. The Hub mounts `main` when unset.",
							Optional:    true,
							Validators: []validator.String{
								stringvalidator.LengthAtLeast(1),
							},
						},
						"path": schema.StringAttribute{
							Description: "Folder of the source to mount, such as `path/to/dir`. All of it when unset.",
							Optional:    true,
							Validators: []validator.String{
								stringvalidator.LengthAtLeast(1),
							},
						},
						"read_only": schema.BoolAttribute{
							Description: "Whether the Space cannot write to the volume. Defaults to what the " +
								"Hub decides: a repository is read-only, a bucket is not.",
							Optional: true,
							Computed: true,
						},
					},
				},
			},
		},
	}
}

func (r *spaceVolumesResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	r.client = hubClient(req.ProviderData, &resp.Diagnostics)
}

func (r *spaceVolumesResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan spaceVolumesModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	repoID := plan.RepoID.ValueString()
	volumes, err := r.client.SetSpaceVolumes(ctx, repoID, plan.spaceVolumesOf())
	if err != nil {
		addHubError(&resp.Diagnostics, "Unable to set the volumes of the Space "+repoID, err)
		return
	}
	plan.set(volumes)
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *spaceVolumesResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state spaceVolumesModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	repoID := state.RepoID.ValueString()
	volumes, err := r.client.GetSpaceVolumes(ctx, repoID)
	// A Space without a volume is a Space the resource does not exist on.
	if client.IsNotFound(err) || (err == nil && len(volumes) == 0) {
		resp.State.RemoveResource(ctx)
		return
	}
	if err != nil {
		addHubError(&resp.Diagnostics, "Unable to read the volumes of the Space "+repoID, err)
		return
	}
	state.set(volumes)
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func (r *spaceVolumesResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan spaceVolumesModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	repoID := plan.RepoID.ValueString()
	volumes, err := r.client.SetSpaceVolumes(ctx, repoID, plan.spaceVolumesOf())
	if err != nil {
		addHubError(&resp.Diagnostics, "Unable to set the volumes of the Space "+repoID, err)
		return
	}
	plan.set(volumes)
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *spaceVolumesResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state spaceVolumesModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	repoID := state.RepoID.ValueString()
	if err := r.client.DeleteSpaceVolumes(ctx, repoID); err != nil && !client.IsNotFound(err) {
		addHubError(&resp.Diagnostics, "Unable to remove the volumes of the Space "+repoID, err)
	}
}

func (r *spaceVolumesResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	if !spaceRepoID.MatchString(req.ID) {
		resp.Diagnostics.AddError("Invalid import identifier",
			"\""+req.ID+"\" is not the identifier of a Space: namespace/name, such as alice/demo.")
		return
	}
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), req.ID)...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("repo_id"), req.ID)...)
}
