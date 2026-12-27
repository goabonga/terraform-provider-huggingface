// SPDX-License-Identifier: MIT
// Copyright (c) 2026 Chris <goabonga@pm.me>

package provider

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework-validators/mapvalidator"
	"github.com/hashicorp/terraform-plugin-framework-validators/setvalidator"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/mapplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/setdefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/setplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringdefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"github.com/goabonga/terraform-provider-huggingface/internal/client"
)

var (
	_ resource.Resource                = (*repoTrustedPublisherResource)(nil)
	_ resource.ResourceWithConfigure   = (*repoTrustedPublisherResource)(nil)
	_ resource.ResourceWithImportState = (*repoTrustedPublisherResource)(nil)
)

// repoTrustedPublisherResource is the huggingface_repo_trusted_publisher
// resource: an OIDC issuer whose tokens are exchanged for a token of a
// repository.
type repoTrustedPublisherResource struct {
	client *client.Client
}

// repoTrustedPublisherModel is the state of the resource and of the data
// source.
type repoTrustedPublisherModel struct {
	ID          types.String `tfsdk:"id"`
	RepoType    types.String `tfsdk:"repo_type"`
	RepoID      types.String `tfsdk:"repo_id"`
	PublisherID types.String `tfsdk:"publisher_id"`
	IssuerURL   types.String `tfsdk:"issuer_url"`
	Claims      types.Map    `tfsdk:"claims"`
	Permissions types.Set    `tfsdk:"permissions"`
}

// claimModel is what a claim must be.
type claimModel struct {
	Kind  types.String `tfsdk:"kind"`
	Value types.String `tfsdk:"value"`
}

var claimType = types.ObjectType{AttrTypes: map[string]attr.Type{
	"kind":  types.StringType,
	"value": types.StringType,
}}

// set writes what the Hub says of a trusted publisher into the model.
func (m *repoTrustedPublisherModel) set(ctx context.Context, repo client.RepoRef, publisher *client.TrustedPublisher, diags *diag.Diagnostics) {
	m.ID = types.StringValue(gitRefID(repo, publisher.ID))
	m.PublisherID = types.StringValue(publisher.ID)
	m.IssuerURL = types.StringValue(publisher.IssuerURL)
	claims := map[string]claimModel{}
	for name, claim := range publisher.Claims {
		claims[name] = claimModel{Kind: types.StringValue(claim.Kind), Value: types.StringValue(claim.Value)}
	}
	var d diag.Diagnostics
	m.Claims, d = types.MapValueFrom(ctx, claimType, claims)
	diags.Append(d...)
	m.Permissions, d = types.SetValueFrom(ctx, types.StringType, publisher.Permissions)
	diags.Append(d...)
}

// NewRepoTrustedPublisherResource returns the
// huggingface_repo_trusted_publisher resource.
func NewRepoTrustedPublisherResource() resource.Resource {
	return &repoTrustedPublisherResource{}
}

func (r *repoTrustedPublisherResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_repo_trusted_publisher"
}

func (r *repoTrustedPublisherResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "A trusted publisher of a repository: the OIDC tokens of an issuer, such as " +
			"the workflows of a GitHub repository, that match its claims are exchanged for a " +
			"short-lived token of the repository, without a secret to store. The Hub cannot change a " +
			"trusted publisher: every change replaces it.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Description: "Identifier of the resource: `repo_type/namespace/name/publisher_id`.",
				Computed:    true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"publisher_id": schema.StringAttribute{
				Description: "Identifier of the trusted publisher in its repository.",
				Computed:    true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"repo_type": schema.StringAttribute{
				Description: "Kind of the repository: `model`, `dataset`, `space` or `kernel`. Defaults to `model`.",
				Optional:    true,
				Computed:    true,
				Default:     stringdefault.StaticString(client.RepoTypeModel),
				Validators: []validator.String{
					stringvalidator.OneOf(client.RepoTypes...),
				},
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"repo_id": schema.StringAttribute{
				Description: "Identifier of the repository: `namespace/name`, the `repo_id` of a `huggingface_repo`.",
				Required:    true,
				Validators: []validator.String{
					stringvalidator.RegexMatches(spaceRepoID, "must be namespace/name"),
				},
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"issuer_url": schema.StringAttribute{
				Description: "Address of the OIDC issuer, such as `https://token.actions.githubusercontent.com` " +
					"for GitHub Actions.",
				Required: true,
				Validators: []validator.String{
					stringvalidator.LengthAtLeast(1),
				},
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"claims": schema.MapNestedAttribute{
				Description: "Claims a token must match, by the name of the claim: at least one. For " +
					"GitHub Actions, `repository` is the repository of the workflow and `ref` its branch or tag.",
				Required: true,
				Validators: []validator.Map{
					mapvalidator.SizeAtLeast(1),
				},
				PlanModifiers: []planmodifier.Map{
					mapplanmodifier.RequiresReplace(),
				},
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"kind": schema.StringAttribute{
							Description: "How the claim is matched: `eq`, it is the value, or `prefix`, it " +
								"starts with the value. Defaults to `eq`.",
							Optional: true,
							Computed: true,
							Default:  stringdefault.StaticString(client.ClaimEquals),
							Validators: []validator.String{
								stringvalidator.OneOf(client.ClaimKinds...),
							},
						},
						"value": schema.StringAttribute{
							Description: "Value the claim is matched with.",
							Required:    true,
							Validators: []validator.String{
								stringvalidator.LengthAtLeast(1),
							},
						},
					},
				},
			},
			"permissions": schema.SetAttribute{
				Description: "What the exchanged token may do on the repository: `repo.content.read`, " +
					"`repo.content.write`. Defaults to `repo.content.write`.",
				Optional:    true,
				Computed:    true,
				ElementType: types.StringType,
				Default: setdefault.StaticValue(types.SetValueMust(types.StringType, []attr.Value{
					types.StringValue(client.PermissionRepoWrite),
				})),
				Validators: []validator.Set{
					setvalidator.SizeAtLeast(1),
					setvalidator.ValueStringsAre(stringvalidator.OneOf(client.RepoPermissions...)),
				},
				PlanModifiers: []planmodifier.Set{
					setplanmodifier.RequiresReplace(),
				},
			},
		},
	}
}

func (r *repoTrustedPublisherResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	r.client = hubClient(req.ProviderData, &resp.Diagnostics)
}

func (r *repoTrustedPublisherResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan repoTrustedPublisherModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	repo := gitRefRepo(plan.RepoType, plan.RepoID)
	wanted := client.TrustedPublisher{IssuerURL: plan.IssuerURL.ValueString(), Claims: map[string]client.Claim{}}
	var claims map[string]claimModel
	resp.Diagnostics.Append(plan.Claims.ElementsAs(ctx, &claims, false)...)
	for name, claim := range claims {
		wanted.Claims[name] = client.Claim{Kind: claim.Kind.ValueString(), Value: claim.Value.ValueString()}
	}
	resp.Diagnostics.Append(plan.Permissions.ElementsAs(ctx, &wanted.Permissions, false)...)
	if resp.Diagnostics.HasError() {
		return
	}
	created, err := r.client.CreateTrustedPublisher(ctx, repo, wanted)
	if err != nil {
		addHubError(&resp.Diagnostics, "Unable to add the trusted publisher "+wanted.IssuerURL+" to the "+repo.Type+" "+repo.ID(), err)
		return
	}
	plan.set(ctx, repo, created, &resp.Diagnostics)
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *repoTrustedPublisherResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state repoTrustedPublisherModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	repo := gitRefRepo(state.RepoType, state.RepoID)
	found, err := r.client.GetTrustedPublisher(ctx, repo, state.PublisherID.ValueString())
	if client.IsNotFound(err) {
		resp.State.RemoveResource(ctx)
		return
	}
	if err != nil {
		addHubError(&resp.Diagnostics, "Unable to read the trusted publisher "+state.ID.ValueString(), err)
		return
	}
	state.set(ctx, repo, found, &resp.Diagnostics)
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

// Update is never called: every attribute replaces the resource.
func (r *repoTrustedPublisherResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan repoTrustedPublisherModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *repoTrustedPublisherResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state repoTrustedPublisherModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	err := r.client.DeleteTrustedPublisher(ctx, gitRefRepo(state.RepoType, state.RepoID), state.PublisherID.ValueString())
	if err != nil && !client.IsNotFound(err) {
		addHubError(&resp.Diagnostics, "Unable to remove the trusted publisher "+state.ID.ValueString(), err)
	}
}

func (r *repoTrustedPublisherResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	repo, id, ok := parseGitRefID(req.ID)
	if !ok {
		resp.Diagnostics.AddError("Invalid import identifier",
			"\""+req.ID+"\" is not the identifier of a trusted publisher: repo_type/namespace/name/publisher_id, "+
				"such as model/alice/bert/6b14217c5951b1600694e310.")
		return
	}
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), req.ID)...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("repo_type"), repo.Type)...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("repo_id"), repo.ID())...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("publisher_id"), id)...)
}
