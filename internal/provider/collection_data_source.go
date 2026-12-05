// SPDX-License-Identifier: MIT
// Copyright (c) 2026 Chris <goabonga@pm.me>

package provider

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"github.com/goabonga/terraform-provider-huggingface/internal/client"
)

var (
	_ datasource.DataSource              = (*collectionDataSource)(nil)
	_ datasource.DataSourceWithConfigure = (*collectionDataSource)(nil)
)

// collectionDataSource is the huggingface_collection data source: a
// collection that the configuration does not manage, with what it holds.
type collectionDataSource struct {
	client *client.Client
}

// collectionDataModel is the state of the data source.
type collectionDataModel struct {
	ID          types.String `tfsdk:"id"`
	Namespace   types.String `tfsdk:"namespace"`
	Title       types.String `tfsdk:"title"`
	Description types.String `tfsdk:"description"`
	Private     types.Bool   `tfsdk:"private"`
	Theme       types.String `tfsdk:"theme"`
	Slug        types.String `tfsdk:"slug"`
	URL         types.String `tfsdk:"url"`
	Items       types.List   `tfsdk:"items"`
}

// collectionItemsModel is an item of the list of the data source.
type collectionItemsModel struct {
	ID     types.String `tfsdk:"id"`
	Type   types.String `tfsdk:"type"`
	ItemID types.String `tfsdk:"item_id"`
	Note   types.String `tfsdk:"note"`
}

var collectionItemsType = types.ObjectType{AttrTypes: map[string]attr.Type{
	"id":      types.StringType,
	"type":    types.StringType,
	"item_id": types.StringType,
	"note":    types.StringType,
}}

// NewCollectionDataSource returns the huggingface_collection data source.
func NewCollectionDataSource() datasource.DataSource {
	return &collectionDataSource{}
}

func (d *collectionDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_collection"
}

func (d *collectionDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "A collection that exists already, with what it holds.",
		Attributes: map[string]schema.Attribute{
			"slug": schema.StringAttribute{
				Description: "Slug of the collection: `namespace/title-id`, the end of the address of its " +
					"page. An older slug of a renamed collection is accepted.",
				Required: true,
				Validators: []validator.String{
					stringvalidator.RegexMatches(collectionSlug, "must be namespace/title-id"),
				},
			},
			"id": schema.StringAttribute{
				Description: "Identifier of the collection: the end of its slug, which never changes.",
				Computed:    true,
			},
			"namespace": schema.StringAttribute{
				Description: "User or organization that owns the collection.",
				Computed:    true,
			},
			"title": schema.StringAttribute{
				Description: "Title of the collection.",
				Computed:    true,
			},
			"description": schema.StringAttribute{
				Description: "What the collection is about. Null when it has no description.",
				Computed:    true,
			},
			"private": schema.BoolAttribute{
				Description: "Whether only its owner sees the collection.",
				Computed:    true,
			},
			"theme": schema.StringAttribute{
				Description: "Color of the collection.",
				Computed:    true,
			},
			"url": schema.StringAttribute{
				Description: "Address of the page of the collection, with its current slug.",
				Computed:    true,
			},
			"items": schema.ListNestedAttribute{
				Description: "What the collection holds, in the order of its page.",
				Computed:    true,
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"id": schema.StringAttribute{
							Description: "Identifier of the item in the collection.",
							Computed:    true,
						},
						"type": schema.StringAttribute{
							Description: "Kind of the item: `model`, `dataset`, `space`, `paper`, `collection` or `bucket`.",
							Computed:    true,
						},
						"item_id": schema.StringAttribute{
							Description: "What the item is: `namespace/name` for a repository, the arXiv " +
								"identifier of a paper, the slug of a collection.",
							Computed: true,
						},
						"note": schema.StringAttribute{
							Description: "Note shown with the item. Null when it has none.",
							Computed:    true,
						},
					},
				},
			},
		},
	}
}

func (d *collectionDataSource) Configure(_ context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	d.client = hubClient(req.ProviderData, &resp.Diagnostics)
}

func (d *collectionDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var config collectionDataModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	if resp.Diagnostics.HasError() {
		return
	}
	collection, err := d.client.GetCollection(ctx, config.Slug.ValueString())
	if err != nil {
		addHubError(&resp.Diagnostics, "Unable to read the collection "+config.Slug.ValueString(), err)
		return
	}
	var read collectionModel
	read.set(d.client, collection)
	items := make([]collectionItemsModel, 0, len(collection.Items))
	for _, item := range collection.Items {
		described := collectionItemsModel{
			ID:     types.StringValue(item.ObjectID),
			Type:   types.StringValue(item.Type),
			ItemID: types.StringValue(item.ID),
			Note:   types.StringNull(),
		}
		if item.Note.Text != "" {
			described.Note = types.StringValue(item.Note.Text)
		}
		items = append(items, described)
	}
	list, diags := types.ListValueFrom(ctx, collectionItemsType, items)
	resp.Diagnostics.Append(diags...)
	// The slug stays the one of the configuration, even an older one.
	state := collectionDataModel{
		ID: read.ID, Namespace: read.Namespace, Title: read.Title, Description: read.Description,
		Private: read.Private, Theme: read.Theme, Slug: config.Slug, URL: read.URL, Items: list,
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}
