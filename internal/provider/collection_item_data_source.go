// SPDX-License-Identifier: MIT
// Copyright (c) 2026 Chris <goabonga@pm.me>

package provider

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"github.com/goabonga/terraform-provider-huggingface/internal/client"
)

var (
	_ datasource.DataSource              = (*collectionItemDataSource)(nil)
	_ datasource.DataSourceWithConfigure = (*collectionItemDataSource)(nil)
)

// collectionItemDataSource is the huggingface_collection_item data source:
// something a collection holds, that the configuration does not manage.
type collectionItemDataSource struct {
	client *client.Client
}

// collectionItemDataModel is the state of the data source.
type collectionItemDataModel struct {
	ID         types.String `tfsdk:"id"`
	Collection types.String `tfsdk:"collection"`
	Type       types.String `tfsdk:"type"`
	ItemID     types.String `tfsdk:"item_id"`
	Note       types.String `tfsdk:"note"`
	Position   types.Int64  `tfsdk:"position"`
}

// NewCollectionItemDataSource returns the huggingface_collection_item data
// source.
func NewCollectionItemDataSource() datasource.DataSource {
	return &collectionItemDataSource{}
}

func (d *collectionItemDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_collection_item"
}

func (d *collectionItemDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Something a collection holds already. Reading it fails when the collection " +
			"does not hold it: the `items` of the `huggingface_collection` data source list what it holds.",
		Attributes: map[string]schema.Attribute{
			"collection": schema.StringAttribute{
				Description: "Slug of the collection: `namespace/title-id`.",
				Required:    true,
				Validators: []validator.String{
					stringvalidator.RegexMatches(collectionSlug, "must be namespace/title-id"),
				},
			},
			"type": schema.StringAttribute{
				Description: "Kind of the item: `model`, `dataset`, `space`, `paper`, `collection` or `bucket`.",
				Required:    true,
				Validators: []validator.String{
					stringvalidator.OneOf(client.CollectionItemTypes...),
				},
			},
			"item_id": schema.StringAttribute{
				Description: "What the item is: `namespace/name` for a repository, the arXiv identifier " +
					"of a paper, the slug of a collection.",
				Required: true,
				Validators: []validator.String{
					stringvalidator.LengthAtLeast(1),
				},
			},
			"id": schema.StringAttribute{
				Description: "Identifier of the item in its collection.",
				Computed:    true,
			},
			"note": schema.StringAttribute{
				Description: "Note shown with the item. Null when it has none.",
				Computed:    true,
			},
			"position": schema.Int64Attribute{
				Description: "Rank of the item on the page of the collection, from 0.",
				Computed:    true,
			},
		},
	}
}

func (d *collectionItemDataSource) Configure(_ context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	d.client = hubClient(req.ProviderData, &resp.Diagnostics)
}

func (d *collectionItemDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var config collectionItemDataModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	if resp.Diagnostics.HasError() {
		return
	}
	slug, itemType, itemID := config.Collection.ValueString(), config.Type.ValueString(), config.ItemID.ValueString()
	summary := "Unable to read the " + itemType + " " + itemID + " of the collection " + slug
	collection, err := d.client.GetCollection(ctx, slug)
	if err != nil {
		addHubError(&resp.Diagnostics, summary, err)
		return
	}
	position := -1
	for i := range collection.Items {
		if collection.Items[i].Type == itemType && collection.Items[i].ID == itemID {
			position = i
		}
	}
	if position < 0 {
		resp.Diagnostics.AddError(summary, "The collection does not hold it. Check its kind and its identifier, "+
			"or list what the collection holds with the items of the huggingface_collection data source.")
		return
	}
	item := collection.Items[position]
	config.ID = types.StringValue(item.ObjectID)
	config.Position = types.Int64Value(int64(position))
	config.Note = types.StringNull()
	if item.Note.Text != "" {
		config.Note = types.StringValue(item.Note.Text)
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &config)...)
}
