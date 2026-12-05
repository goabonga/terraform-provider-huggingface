// SPDX-License-Identifier: MIT
// Copyright (c) 2026 Chris <goabonga@pm.me>

package provider

import (
	"context"
	"regexp"
	"sync"

	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/booldefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"github.com/goabonga/terraform-provider-huggingface/internal/client"
)

var (
	_ resource.Resource                = (*collectionResource)(nil)
	_ resource.ResourceWithConfigure   = (*collectionResource)(nil)
	_ resource.ResourceWithModifyPlan  = (*collectionResource)(nil)
	_ resource.ResourceWithImportState = (*collectionResource)(nil)
)

// collectionSlug is the slug of a collection: namespace/title-id.
var collectionSlug = regexp.MustCompile(`^[^/\s]+/[^/\s]*-?[0-9a-f]{24}$`)

// collectionLocks holds one lock per collection, by its identifier: the Hub
// refuses a change of a collection made while another one is in progress,
// and the CLI changes the items of a collection in parallel.
var collectionLocks sync.Map

// lockCollection waits for the other changes of the collection of a slug
// and returns what releases it.
func lockCollection(slug string) func() {
	lock, _ := collectionLocks.LoadOrStore(client.CollectionID(slug), &sync.Mutex{})
	mutex := lock.(*sync.Mutex)
	mutex.Lock()
	return mutex.Unlock
}

// collectionResource is the huggingface_collection resource: a list of
// repositories, papers and collections under a title.
type collectionResource struct {
	client *client.Client
}

// collectionModel is the state of the resource.
type collectionModel struct {
	ID          types.String `tfsdk:"id"`
	Namespace   types.String `tfsdk:"namespace"`
	Title       types.String `tfsdk:"title"`
	Description types.String `tfsdk:"description"`
	Private     types.Bool   `tfsdk:"private"`
	Theme       types.String `tfsdk:"theme"`
	Slug        types.String `tfsdk:"slug"`
	URL         types.String `tfsdk:"url"`
}

// set writes what the Hub says of a collection into the model.
func (m *collectionModel) set(hub *client.Client, collection *client.Collection) {
	m.ID = types.StringValue(client.CollectionID(collection.Slug))
	m.Namespace = types.StringValue(client.CollectionNamespace(collection.Slug))
	m.Title = types.StringValue(collection.Title)
	m.Description = types.StringNull()
	if collection.Description != "" {
		m.Description = types.StringValue(collection.Description)
	}
	m.Private = types.BoolValue(collection.Private)
	m.Theme = types.StringValue(collection.Theme)
	m.Slug = types.StringValue(collection.Slug)
	m.URL = types.StringValue(hub.CollectionURL(collection.Slug))
}

// NewCollectionResource returns the huggingface_collection resource.
func NewCollectionResource() resource.Resource {
	return &collectionResource{}
}

func (r *collectionResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_collection"
}

func (r *collectionResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "A collection: models, datasets, Spaces, papers and other collections gathered " +
			"under a title on the page of a user or of an organization. What it holds is managed " +
			"with `huggingface_collection_item`.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Description: "Identifier of the collection: the end of its slug, which never changes.",
				Computed:    true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"namespace": schema.StringAttribute{
				Description: "User or organization that owns the collection. Defaults to the owner of " +
					"the token. Changing it replaces the collection.",
				Optional: true,
				Computed: true,
				Validators: []validator.String{
					stringvalidator.LengthAtLeast(1),
				},
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
					stringplanmodifier.RequiresReplace(),
				},
			},
			"title": schema.StringAttribute{
				Description: "Title of the collection, unique in its namespace. Changing it changes the slug.",
				Required:    true,
				Validators: []validator.String{
					stringvalidator.LengthAtLeast(1),
				},
			},
			"description": schema.StringAttribute{
				Description: "What the collection is about.",
				Optional:    true,
				Validators: []validator.String{
					stringvalidator.LengthAtLeast(1),
				},
			},
			"private": schema.BoolAttribute{
				Description: "Whether only its owner sees the collection. Defaults to `false`.",
				Optional:    true,
				Computed:    true,
				Default:     booldefault.StaticBool(false),
			},
			"theme": schema.StringAttribute{
				Description: "Color of the collection: `orange`, `blue`, `green`, `purple`, `pink` or " +
					"`indigo`. Defaults to the one the Hub gives it.",
				Optional: true,
				Computed: true,
				Validators: []validator.String{
					stringvalidator.OneOf(client.CollectionThemes...),
				},
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"slug": schema.StringAttribute{
				Description: "Slug of the collection: `namespace/title-id`. It follows the title; the " +
					"Hub redirects an older slug to the current one.",
				Computed: true,
			},
			"url": schema.StringAttribute{
				Description: "Address of the page of the collection.",
				Computed:    true,
			},
		},
	}
}

func (r *collectionResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	r.client = hubClient(req.ProviderData, &resp.Diagnostics)
}

// ModifyPlan keeps the slug and the address of a collection whose title
// does not change.
func (r *collectionResource) ModifyPlan(ctx context.Context, req resource.ModifyPlanRequest, resp *resource.ModifyPlanResponse) {
	if req.Plan.Raw.IsNull() || req.State.Raw.IsNull() {
		return
	}
	var plan, state collectionModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if !plan.Title.Equal(state.Title) || !plan.Namespace.Equal(state.Namespace) {
		return
	}
	plan.Slug, plan.URL = state.Slug, state.URL
	resp.Diagnostics.Append(resp.Plan.Set(ctx, &plan)...)
}

func (r *collectionResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan collectionModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	opts := client.CreateCollectionOptions{
		Namespace:   plan.Namespace.ValueString(),
		Title:       plan.Title.ValueString(),
		Description: plan.Description.ValueString(),
		Private:     plan.Private.ValueBool(),
	}
	if opts.Namespace == "" {
		who, err := r.client.WhoAmI(ctx)
		if err != nil {
			addHubError(&resp.Diagnostics, "Unable to find the owner of the token", err)
			return
		}
		opts.Namespace = who.Name
	}
	collection, err := r.client.CreateCollection(ctx, opts)
	if err != nil {
		addHubError(&resp.Diagnostics, "Unable to create the collection "+opts.Title+" of "+opts.Namespace, err)
		return
	}
	// The collection exists: it is in the state whatever happens next.
	theme := plan.Theme
	plan.set(r.client, collection)
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
	if theme.IsNull() || theme.IsUnknown() || theme.ValueString() == collection.Theme || resp.Diagnostics.HasError() {
		return
	}
	collection, err = r.client.UpdateCollection(ctx, collection.Slug, client.UpdateCollectionOptions{Theme: theme.ValueStringPointer()})
	if err != nil {
		addHubError(&resp.Diagnostics, "Unable to set the theme of the collection "+plan.Slug.ValueString(), err)
		return
	}
	plan.set(r.client, collection)
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *collectionResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state collectionModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	collection, err := r.client.GetCollection(ctx, state.Slug.ValueString())
	if client.IsNotFound(err) {
		resp.State.RemoveResource(ctx)
		return
	}
	if err != nil {
		addHubError(&resp.Diagnostics, "Unable to read the collection "+state.Slug.ValueString(), err)
		return
	}
	state.set(r.client, collection)
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func (r *collectionResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan, state collectionModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	// An empty description removes the one of the collection.
	description := plan.Description.ValueString()
	opts := client.UpdateCollectionOptions{
		Title:       plan.Title.ValueStringPointer(),
		Description: &description,
		Private:     plan.Private.ValueBoolPointer(),
	}
	if !plan.Theme.IsUnknown() {
		opts.Theme = plan.Theme.ValueStringPointer()
	}
	defer lockCollection(state.Slug.ValueString())()
	collection, err := r.client.UpdateCollection(ctx, state.Slug.ValueString(), opts)
	if err != nil {
		addHubError(&resp.Diagnostics, "Unable to update the collection "+state.Slug.ValueString(), err)
		return
	}
	plan.set(r.client, collection)
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *collectionResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state collectionModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	defer lockCollection(state.Slug.ValueString())()
	err := r.client.DeleteCollection(ctx, state.Slug.ValueString())
	if err != nil && !client.IsNotFound(err) {
		addHubError(&resp.Diagnostics, "Unable to delete the collection "+state.Slug.ValueString(), err)
	}
}

func (r *collectionResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	if !collectionSlug.MatchString(req.ID) {
		resp.Diagnostics.AddError("Invalid import identifier",
			"\""+req.ID+"\" is not the slug of a collection: namespace/title-id, the end of the address of its page, "+
				"such as alice/my-models-6b1407bd1caa2fabe345c93c.")
		return
	}
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("slug"), req.ID)...)
}
