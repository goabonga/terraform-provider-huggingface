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
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"github.com/goabonga/terraform-provider-huggingface/internal/client"
)

var (
	_ resource.Resource                = (*collectionItemResource)(nil)
	_ resource.ResourceWithConfigure   = (*collectionItemResource)(nil)
	_ resource.ResourceWithModifyPlan  = (*collectionItemResource)(nil)
	_ resource.ResourceWithImportState = (*collectionItemResource)(nil)
)

// collectionItemResource is the huggingface_collection_item resource:
// something a collection holds.
type collectionItemResource struct {
	client *client.Client
}

// collectionItemModel is the state of the resource.
type collectionItemModel struct {
	ID         types.String `tfsdk:"id"`
	Collection types.String `tfsdk:"collection"`
	Type       types.String `tfsdk:"type"`
	ItemID     types.String `tfsdk:"item_id"`
	Note       types.String `tfsdk:"note"`
}

// sameCollection tells whether two slugs name the same collection: its
// title, the middle of its slug, may have changed.
func sameCollection(a, b string) bool {
	return client.CollectionID(a) == client.CollectionID(b) && client.CollectionNamespace(a) == client.CollectionNamespace(b)
}

// parseCollectionItemID splits the import identifier of an item:
// namespace/title-id/type/item, the item having slashes of its own.
func parseCollectionItemID(id string) (slug, itemType, itemID string, ok bool) {
	parts := strings.SplitN(id, "/", 4)
	if len(parts) != 4 || parts[3] == "" {
		return "", "", "", false
	}
	slug = parts[0] + "/" + parts[1]
	if !collectionSlug.MatchString(slug) {
		return "", "", "", false
	}
	for _, known := range client.CollectionItemTypes {
		if parts[2] == known {
			return slug, parts[2], parts[3], true
		}
	}
	return "", "", "", false
}

// NewCollectionItemResource returns the huggingface_collection_item
// resource.
func NewCollectionItemResource() resource.Resource {
	return &collectionItemResource{}
}

func (r *collectionItemResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_collection_item"
}

func (r *collectionItemResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Something a collection holds: a model, a dataset, a Space, a paper, another " +
			"collection or a bucket, with a note. The order of the items of a collection is not managed.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Description: "Identifier of the item in its collection.",
				Computed:    true,
			},
			"collection": schema.StringAttribute{
				Description: "Slug of the collection: the `slug` of a `huggingface_collection`. The item " +
					"stays where it is when the collection is renamed, and moves to another collection " +
					"when the slug names another one.",
				Required: true,
				Validators: []validator.String{
					stringvalidator.RegexMatches(collectionSlug, "must be namespace/title-id"),
				},
			},
			"type": schema.StringAttribute{
				Description: "Kind of the item: `model`, `dataset`, `space`, `paper`, `collection` or " +
					"`bucket`. Changing it replaces the item.",
				Required: true,
				Validators: []validator.String{
					stringvalidator.OneOf(client.CollectionItemTypes...),
				},
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"item_id": schema.StringAttribute{
				Description: "What the item is: `namespace/name` for a repository, the arXiv identifier " +
					"of a paper, the slug of a collection. Changing it replaces the item.",
				Required: true,
				Validators: []validator.String{
					stringvalidator.LengthAtLeast(1),
				},
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"note": schema.StringAttribute{
				Description: "Note shown with the item on the page of the collection.",
				Optional:    true,
				Validators: []validator.String{
					stringvalidator.LengthAtLeast(1),
				},
			},
		},
	}
}

func (r *collectionItemResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	r.client = hubClient(req.ProviderData, &resp.Diagnostics)
}

// ModifyPlan keeps the identifier of an item that stays in its collection:
// it only gets another one when it moves.
func (r *collectionItemResource) ModifyPlan(ctx context.Context, req resource.ModifyPlanRequest, resp *resource.ModifyPlanResponse) {
	if req.Plan.Raw.IsNull() || req.State.Raw.IsNull() {
		return
	}
	var plan, state collectionItemModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if plan.Collection.IsUnknown() || !sameCollection(plan.Collection.ValueString(), state.Collection.ValueString()) {
		return
	}
	if !plan.Type.Equal(state.Type) || !plan.ItemID.Equal(state.ItemID) {
		return
	}
	resp.Diagnostics.Append(resp.Plan.SetAttribute(ctx, path.Root("id"), state.ID)...)
}

// describe names the item of a model for the diagnostics.
func (m *collectionItemModel) describe() string {
	return "the " + m.Type.ValueString() + " " + m.ItemID.ValueString() + " of the collection " + m.Collection.ValueString()
}

// remove takes the item of a state out of its collection.
func (r *collectionItemResource) remove(ctx context.Context, state *collectionItemModel) error {
	defer lockCollection(state.Collection.ValueString())()
	err := r.client.RemoveCollectionItem(ctx, state.Collection.ValueString(), state.ID.ValueString())
	if client.IsNotFound(err) {
		return nil
	}
	return err
}

// add puts the item of the plan in its collection.
func (r *collectionItemResource) add(ctx context.Context, plan *collectionItemModel) error {
	defer lockCollection(plan.Collection.ValueString())()
	item, err := r.client.AddCollectionItem(ctx, plan.Collection.ValueString(), plan.Type.ValueString(),
		plan.ItemID.ValueString(), plan.Note.ValueString())
	if err != nil {
		return err
	}
	plan.ID = types.StringValue(item.ObjectID)
	return nil
}

func (r *collectionItemResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan collectionItemModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if err := r.add(ctx, &plan); err != nil {
		addHubError(&resp.Diagnostics, "Unable to add "+plan.describe(), err)
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *collectionItemResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state collectionItemModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	collection, err := r.client.GetCollection(ctx, state.Collection.ValueString())
	if client.IsNotFound(err) {
		resp.State.RemoveResource(ctx)
		return
	}
	if err != nil {
		addHubError(&resp.Diagnostics, "Unable to read "+state.describe(), err)
		return
	}
	// By what it is, not by its identifier: an item removed and added again
	// outside of the configuration is the same item.
	item := collection.Item(state.Type.ValueString(), state.ItemID.ValueString())
	if item == nil {
		resp.State.RemoveResource(ctx)
		return
	}
	state.ID = types.StringValue(item.ObjectID)
	state.Note = types.StringNull()
	if item.Note.Text != "" {
		state.Note = types.StringValue(item.Note.Text)
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func (r *collectionItemResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan, state collectionItemModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if sameCollection(plan.Collection.ValueString(), state.Collection.ValueString()) {
		plan.ID = state.ID
		if !plan.Note.Equal(state.Note) {
			defer lockCollection(plan.Collection.ValueString())()
			err := r.client.SetCollectionItemNote(ctx, plan.Collection.ValueString(), state.ID.ValueString(), plan.Note.ValueString())
			if err != nil {
				addHubError(&resp.Diagnostics, "Unable to change the note of "+plan.describe(), err)
				return
			}
		}
		resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
		return
	}
	// Another collection: the item is added there, then taken out of the
	// one it was in.
	if err := r.add(ctx, &plan); err != nil {
		addHubError(&resp.Diagnostics, "Unable to add "+plan.describe(), err)
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
	if err := r.remove(ctx, &state); err != nil {
		addHubError(&resp.Diagnostics, "Unable to remove "+state.describe(), err)
	}
}

func (r *collectionItemResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state collectionItemModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if err := r.remove(ctx, &state); err != nil {
		addHubError(&resp.Diagnostics, "Unable to remove "+state.describe(), err)
	}
}

func (r *collectionItemResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	slug, itemType, itemID, ok := parseCollectionItemID(req.ID)
	if !ok {
		resp.Diagnostics.AddError("Invalid import identifier",
			"\""+req.ID+"\" is not the identifier of an item: the slug of its collection, its kind and what it is, "+
				"such as alice/my-models-6b1407bd1caa2fabe345c93c/model/alice/bert.")
		return
	}
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("collection"), slug)...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("type"), itemType)...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("item_id"), itemID)...)
}
