// SPDX-License-Identifier: MIT
// Copyright (c) 2026 Chris <goabonga@pm.me>

package provider

import (
	"context"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework-validators/setvalidator"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/diag"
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
	_ resource.Resource                = (*mcpSettingsResource)(nil)
	_ resource.ResourceWithConfigure   = (*mcpSettingsResource)(nil)
	_ resource.ResourceWithImportState = (*mcpSettingsResource)(nil)
)

// mcpSettingsID is the identifier of the MCP settings: an account has one
// set of them.
const mcpSettingsID = "mcp"

// mcpSettingsResource is the huggingface_mcp_settings resource: the Spaces
// the MCP server of the Hub offers as tools to the agents of the owner of
// the token.
type mcpSettingsResource struct {
	client *client.Client
}

// mcpSettingsModel is the state of the resource and of the data source.
type mcpSettingsModel struct {
	ID     types.String `tfsdk:"id"`
	Spaces types.Set    `tfsdk:"spaces"`
}

// set writes what the Hub says of the MCP settings into the model.
func (m *mcpSettingsModel) set(settings *client.MCPSettings) {
	m.ID = types.StringValue(mcpSettingsID)
	names := make([]attr.Value, 0, len(settings.SpaceTools))
	for _, tool := range settings.SpaceTools {
		names = append(names, types.StringValue(tool.Name))
	}
	m.Spaces = types.SetValueMust(types.StringType, names)
}

// NewMCPSettingsResource returns the huggingface_mcp_settings resource.
func NewMCPSettingsResource() resource.Resource {
	return &mcpSettingsResource{}
}

func (r *mcpSettingsResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_mcp_settings"
}

func (r *mcpSettingsResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "The MCP settings of the owner of the token: the Spaces the MCP server of the Hub " +
			"offers as tools to their agents. An account has one set of them: the resource replaces " +
			"the Spaces chosen on the Hub, and deleting it leaves none.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Description: "Identifier of the settings: `" + mcpSettingsID + "`.",
				Computed:    true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"spaces": schema.SetAttribute{
				Description: "Spaces offered as tools: `namespace/name`, the `repo_id` of a " +
					"`huggingface_repo` of type `space`.",
				Required:    true,
				ElementType: types.StringType,
				Validators: []validator.Set{
					setvalidator.ValueStringsAre(stringvalidator.RegexMatches(spaceRepoID, "must be namespace/name")),
				},
			},
		},
	}
}

func (r *mcpSettingsResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	r.client = hubClient(req.ProviderData, &resp.Diagnostics)
}

// apply makes the Spaces of a plan the tools of the MCP server.
func (r *mcpSettingsResource) apply(ctx context.Context, plan *mcpSettingsModel, diags *diag.Diagnostics) {
	var names []string
	diags.Append(plan.Spaces.ElementsAs(ctx, &names, false)...)
	if diags.HasError() {
		return
	}
	// The Hub takes the identifier of the object of a Space, not its name.
	ids := make([]string, 0, len(names))
	for _, name := range names {
		namespace, repo, _ := strings.Cut(name, "/")
		ref := client.RepoRef{Type: client.RepoTypeSpace, Namespace: namespace, Name: repo}
		id, err := r.client.GetRepoObjectID(ctx, ref)
		if err != nil {
			addHubError(diags, "Unable to read the Space "+name, err)
			return
		}
		ids = append(ids, id)
	}
	if err := r.client.SetMCPSpaceTools(ctx, ids); err != nil {
		addHubError(diags, "Unable to update the MCP settings", err)
		return
	}
	plan.ID = types.StringValue(mcpSettingsID)
}

func (r *mcpSettingsResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan mcpSettingsModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	r.apply(ctx, &plan, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *mcpSettingsResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state mcpSettingsModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	settings, err := r.client.GetMCPSettings(ctx)
	if err != nil {
		addHubError(&resp.Diagnostics, "Unable to read the MCP settings", err)
		return
	}
	state.set(settings)
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func (r *mcpSettingsResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan mcpSettingsModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	r.apply(ctx, &plan, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *mcpSettingsResource) Delete(ctx context.Context, _ resource.DeleteRequest, resp *resource.DeleteResponse) {
	if err := r.client.SetMCPSpaceTools(ctx, nil); err != nil {
		addHubError(&resp.Diagnostics, "Unable to remove the Spaces of the MCP settings", err)
	}
}

func (r *mcpSettingsResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	if req.ID != mcpSettingsID {
		resp.Diagnostics.AddError("Invalid import identifier",
			"\""+req.ID+"\" is not the identifier of the MCP settings: "+mcpSettingsID+".")
		return
	}
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), mcpSettingsID)...)
}
