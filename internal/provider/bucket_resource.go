// SPDX-License-Identifier: MIT
// Copyright (c) 2026 Chris <goabonga@pm.me>

package provider

import (
	"context"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/booldefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/setplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"github.com/goabonga/terraform-provider-huggingface/internal/client"
)

var (
	_ resource.Resource                = (*bucketResource)(nil)
	_ resource.ResourceWithConfigure   = (*bucketResource)(nil)
	_ resource.ResourceWithImportState = (*bucketResource)(nil)
)

// bucketResource is the huggingface_bucket resource: a storage bucket of
// the Hub.
type bucketResource struct {
	client *client.Client
}

// bucketModel is the state of the resource and of the data source.
type bucketModel struct {
	ID          types.String `tfsdk:"id"`
	Namespace   types.String `tfsdk:"namespace"`
	Name        types.String `tfsdk:"name"`
	Private     types.Bool   `tfsdk:"private"`
	Description types.String `tfsdk:"description"`
	CDNRegions  types.Set    `tfsdk:"cdn_regions"`
	URL         types.String `tfsdk:"url"`
}

// cdnRegionModel is an element of cdn_regions.
type cdnRegionModel struct {
	Provider types.String `tfsdk:"provider"`
	Region   types.String `tfsdk:"region"`
}

// cdnRegionType is the type of an element of cdn_regions.
var cdnRegionType = types.ObjectType{AttrTypes: map[string]attr.Type{
	"provider": types.StringType,
	"region":   types.StringType,
}}

// cdnRegionsValue is cdn_regions for the regions the Hub gives, an empty
// set when there is none.
func cdnRegionsValue(regions []client.CDNRegion) types.Set {
	elements := make([]attr.Value, 0, len(regions))
	for _, region := range regions {
		elements = append(elements, types.ObjectValueMust(cdnRegionType.AttrTypes, map[string]attr.Value{
			"provider": types.StringValue(region.Provider),
			"region":   types.StringValue(region.Region),
		}))
	}
	return types.SetValueMust(cdnRegionType, elements)
}

// cdnRegions is what cdn_regions asks the Hub for: nil when it says
// nothing.
func cdnRegions(ctx context.Context, set types.Set, diags *diag.Diagnostics) []client.CDNRegion {
	if set.IsNull() || set.IsUnknown() {
		return nil
	}
	var elements []cdnRegionModel
	diags.Append(set.ElementsAs(ctx, &elements, false)...)
	regions := make([]client.CDNRegion, 0, len(elements))
	for _, element := range elements {
		regions = append(regions, client.CDNRegion{
			Provider: element.Provider.ValueString(),
			Region:   element.Region.ValueString(),
		})
	}
	return regions
}

func (m *bucketModel) ref() client.BucketRef {
	return client.BucketRef{Namespace: m.Namespace.ValueString(), Name: m.Name.ValueString()}
}

func (m *bucketModel) settings(ctx context.Context, diags *diag.Diagnostics) client.BucketSettings {
	return client.BucketSettings{
		Private:     m.Private.ValueBool(),
		Description: m.Description.ValueString(),
		CDNRegions:  cdnRegions(ctx, m.CDNRegions, diags),
	}
}

// set writes what the Hub says of a bucket into the model.
func (m *bucketModel) set(hub *client.Client, ref client.BucketRef, bucket *client.Bucket) {
	m.ID = types.StringValue(ref.ID())
	m.Namespace = types.StringValue(ref.Namespace)
	m.Name = types.StringValue(ref.Name)
	m.URL = types.StringValue(hub.BucketURL(ref))
	m.Private = types.BoolValue(bucket.Private)
	m.Description = types.StringNull()
	if bucket.Description != "" {
		m.Description = types.StringValue(bucket.Description)
	}
	m.CDNRegions = cdnRegionsValue(bucket.CDNRegions)
}

// parseBucketID splits the identifier of a bucket: namespace/name.
func parseBucketID(id string) (client.BucketRef, bool) {
	namespace, name, found := strings.Cut(id, "/")
	if !found || namespace == "" || name == "" || strings.Contains(name, "/") {
		return client.BucketRef{}, false
	}
	return client.BucketRef{Namespace: namespace, Name: name}, true
}

// NewBucketResource returns the huggingface_bucket resource.
func NewBucketResource() resource.Resource {
	return &bucketResource{}
}

func (r *bucketResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_bucket"
}

func (r *bucketResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "A storage bucket of the Hub: files without the history of a repository, such as " +
			"checkpoints or raw data. Deleting the resource deletes the bucket and the files it holds.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Description: "Identifier of the bucket: `namespace/name`.",
				Computed:    true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"namespace": schema.StringAttribute{
				Description: "User or organization that owns the bucket. Defaults to the owner of the " +
					"token. Changing it replaces the bucket.",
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
			"name": schema.StringAttribute{
				Description: "Name of the bucket in its namespace. Changing it replaces the bucket.",
				Required:    true,
				Validators: []validator.String{
					stringvalidator.LengthAtLeast(1),
				},
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"private": schema.BoolAttribute{
				Description: "Whether the bucket is private. Defaults to `false`.",
				Optional:    true,
				Computed:    true,
				Default:     booldefault.StaticBool(false),
			},
			"description": schema.StringAttribute{
				Description: "Description of the bucket.",
				Optional:    true,
				Validators: []validator.String{
					stringvalidator.LengthAtLeast(1),
				},
			},
			"cdn_regions": schema.SetNestedAttribute{
				Description: "Regions of the cloud providers where the CDN of the Hub is warmed up with " +
					"the content of the bucket; `[]` for none. The regions of the Hub are left as they are when unset.",
				Optional: true,
				Computed: true,
				PlanModifiers: []planmodifier.Set{
					setplanmodifier.UseStateForUnknown(),
				},
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"provider": schema.StringAttribute{
							Description: "Cloud provider: `gcp` or `aws`.",
							Required:    true,
							Validators: []validator.String{
								stringvalidator.OneOf(client.CDNProviders...),
							},
						},
						"region": schema.StringAttribute{
							Description: "Region of the cloud provider: `us` or `eu`.",
							Required:    true,
							Validators: []validator.String{
								stringvalidator.OneOf(client.CDNRegionNames...),
							},
						},
					},
				},
			},
			"url": schema.StringAttribute{
				Description: "Address of the page of the bucket.",
				Computed:    true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
		},
	}
}

func (r *bucketResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	r.client = hubClient(req.ProviderData, &resp.Diagnostics)
}

func (r *bucketResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan bucketModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	ref := plan.ref()
	if plan.Namespace.IsUnknown() || plan.Namespace.IsNull() {
		who, err := r.client.WhoAmI(ctx)
		if err != nil {
			addHubError(&resp.Diagnostics, "Unable to read the owner of the token", err)
			return
		}
		ref.Namespace = who.Name
	}
	settings := plan.settings(ctx, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}
	if err := r.client.CreateBucket(ctx, ref, settings); err != nil {
		addHubError(&resp.Diagnostics, "Unable to create the bucket "+ref.ID(), err)
		return
	}
	plan.set(r.client, ref, &client.Bucket{
		Private: settings.Private, Description: settings.Description, CDNRegions: settings.CDNRegions,
	})
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *bucketResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state bucketModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	ref := state.ref()
	bucket, err := r.client.GetBucket(ctx, ref)
	if client.IsNotFound(err) {
		resp.State.RemoveResource(ctx)
		return
	}
	if err != nil {
		addHubError(&resp.Diagnostics, "Unable to read the bucket "+ref.ID(), err)
		return
	}
	state.set(r.client, ref, bucket)
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func (r *bucketResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan, state bucketModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if plan.CDNRegions.IsUnknown() || plan.CDNRegions.IsNull() {
		// The configuration says nothing of the regions: they stay.
		plan.CDNRegions = state.CDNRegions
	}
	ref, regions, settings := plan.ref(), plan.CDNRegions, plan.settings(ctx, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}
	if regions.Equal(state.CDNRegions) {
		settings.CDNRegions = nil
	}
	if err := r.client.UpdateBucket(ctx, ref, settings); err != nil {
		addHubError(&resp.Diagnostics, "Unable to update the bucket "+ref.ID(), err)
		return
	}
	plan.set(r.client, ref, &client.Bucket{Private: settings.Private, Description: settings.Description})
	plan.CDNRegions = regions
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *bucketResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state bucketModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	ref := state.ref()
	if err := r.client.DeleteBucket(ctx, ref); err != nil && !client.IsNotFound(err) {
		addHubError(&resp.Diagnostics, "Unable to delete the bucket "+ref.ID(), err)
	}
}

func (r *bucketResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	ref, ok := parseBucketID(req.ID)
	if !ok {
		resp.Diagnostics.AddError("Invalid import identifier",
			"\""+req.ID+"\" is not the identifier of a bucket: namespace/name, such as alice/data.")
		return
	}
	state := bucketModel{
		ID:          types.StringValue(ref.ID()),
		Namespace:   types.StringValue(ref.Namespace),
		Name:        types.StringValue(ref.Name),
		Private:     types.BoolNull(),
		Description: types.StringNull(),
		CDNRegions:  types.SetNull(cdnRegionType),
		URL:         types.StringValue(r.client.BucketURL(ref)),
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}
