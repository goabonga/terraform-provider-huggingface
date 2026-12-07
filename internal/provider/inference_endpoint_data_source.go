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
	_ datasource.DataSource              = (*inferenceEndpointDataSource)(nil)
	_ datasource.DataSourceWithConfigure = (*inferenceEndpointDataSource)(nil)
)

// inferenceEndpointDataSource is the huggingface_inference_endpoint data
// source: an endpoint that the configuration does not manage.
type inferenceEndpointDataSource struct {
	client *client.Client
}

// inferenceEndpointDataModel is the state of the data source.
type inferenceEndpointDataModel struct {
	ID                        types.String `tfsdk:"id"`
	Namespace                 types.String `tfsdk:"namespace"`
	Name                      types.String `tfsdk:"name"`
	Type                      types.String `tfsdk:"type"`
	Repository                types.String `tfsdk:"repository"`
	Revision                  types.String `tfsdk:"revision"`
	Framework                 types.String `tfsdk:"framework"`
	Task                      types.String `tfsdk:"task"`
	Image                     types.String `tfsdk:"image"`
	ImageURL                  types.String `tfsdk:"image_url"`
	ImageHealthRoute          types.String `tfsdk:"image_health_route"`
	ImagePort                 types.Int64  `tfsdk:"image_port"`
	Vendor                    types.String `tfsdk:"vendor"`
	Region                    types.String `tfsdk:"region"`
	GeoRegion                 types.String `tfsdk:"geo_region"`
	Accelerator               types.String `tfsdk:"accelerator"`
	InstanceType              types.String `tfsdk:"instance_type"`
	InstanceSize              types.String `tfsdk:"instance_size"`
	MinReplicas               types.Int64  `tfsdk:"min_replicas"`
	MaxReplicas               types.Int64  `tfsdk:"max_replicas"`
	ScaleToZeroTimeoutMinutes types.Int64  `tfsdk:"scale_to_zero_timeout_minutes"`
	Status                    types.String `tfsdk:"status"`
	URL                       types.String `tfsdk:"url"`
}

// NewInferenceEndpointDataSource returns the huggingface_inference_endpoint
// data source.
func NewInferenceEndpointDataSource() datasource.DataSource {
	return &inferenceEndpointDataSource{}
}

func (d *inferenceEndpointDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_inference_endpoint"
}

func (d *inferenceEndpointDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "An inference endpoint that exists already. It is read as it is: the data " +
			"source does not wait for an endpoint that starts.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Description: "Identifier of the endpoint as a resource: `namespace/name`.",
				Computed:    true,
			},
			"namespace": schema.StringAttribute{
				Description: "User or organization that owns the endpoint.",
				Required:    true,
				Validators:  []validator.String{stringvalidator.LengthAtLeast(1)},
			},
			"name": schema.StringAttribute{
				Description: "Name of the endpoint in its namespace.",
				Required:    true,
				Validators:  []validator.String{stringvalidator.LengthAtLeast(1)},
			},
			"type": schema.StringAttribute{
				Description: "Who may call the endpoint: `authenticated`, `public` or `private`.",
				Computed:    true,
			},
			"repository": schema.StringAttribute{
				Description: "Model repository of the Hub the endpoint serves.",
				Computed:    true,
			},
			"revision": schema.StringAttribute{
				Description: "Commit of the repository the endpoint serves.",
				Computed:    true,
			},
			"framework": schema.StringAttribute{
				Description: "Framework of the model: `pytorch`, `llamacpp` or `custom`.",
				Computed:    true,
			},
			"task": schema.StringAttribute{
				Description: "Task of the model, which sets the API of the endpoint, when it has one.",
				Computed:    true,
			},
			"image": schema.StringAttribute{
				Description: "Container that serves the model, as the API names it: `huggingface`, " +
					"`tgi`, `tei`, `llamacpp`, `vLLM`, `custom`...",
				Computed: true,
			},
			"image_url": schema.StringAttribute{
				Description: "Image the container runs, when it is not a container of Hugging Face.",
				Computed:    true,
			},
			"image_health_route": schema.StringAttribute{
				Description: "Path the API calls to know whether the container is ready, when the endpoint sets one.",
				Computed:    true,
			},
			"image_port": schema.Int64Attribute{
				Description: "Port the container listens on, when the endpoint sets one.",
				Computed:    true,
			},
			"vendor": schema.StringAttribute{
				Description: "Cloud vendor the endpoint runs at.",
				Computed:    true,
			},
			"region": schema.StringAttribute{
				Description: "Region of the vendor the endpoint runs in.",
				Computed:    true,
			},
			"geo_region": schema.StringAttribute{
				Description: "Broad region the endpoint runs in, when the API tells it: `us`, `eu` or `asia`.",
				Computed:    true,
			},
			"accelerator": schema.StringAttribute{
				Description: "Kind of hardware of a replica: `cpu`, `gpu`, `neuron` or `zero_gpu`.",
				Computed:    true,
			},
			"instance_type": schema.StringAttribute{
				Description: "Hardware of a replica.",
				Computed:    true,
			},
			"instance_size": schema.StringAttribute{
				Description: "Size of the hardware of a replica.",
				Computed:    true,
			},
			"min_replicas": schema.Int64Attribute{
				Description: "Number of replicas the endpoint keeps at least; `0` for an endpoint that scales to zero.",
				Computed:    true,
			},
			"max_replicas": schema.Int64Attribute{
				Description: "Number of replicas the endpoint grows to at most.",
				Computed:    true,
			},
			"scale_to_zero_timeout_minutes": schema.Int64Attribute{
				Description: "Minutes without a call after which the endpoint scales to zero, when it does.",
				Computed:    true,
			},
			"status": schema.StringAttribute{
				Description: "State of the endpoint: `pending`, `initializing`, `updating`, `updateFailed`, " +
					"`running`, `paused`, `failed` or `scaledToZero`.",
				Computed: true,
			},
			"url": schema.StringAttribute{
				Description: "Address the endpoint is called at, once it has one.",
				Computed:    true,
			},
		},
	}
}

func (d *inferenceEndpointDataSource) Configure(_ context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	d.client = hubClient(req.ProviderData, &resp.Diagnostics)
}

func (d *inferenceEndpointDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var config inferenceEndpointDataModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	if resp.Diagnostics.HasError() {
		return
	}
	namespace, name := config.Namespace.ValueString(), config.Name.ValueString()
	endpoint, err := d.client.GetInferenceEndpoint(ctx, namespace, name)
	if err != nil {
		addHubError(&resp.Diagnostics, "Unable to read the inference endpoint "+inferenceEndpointID(namespace, name), err)
		return
	}
	// The resource knows how the API describes an endpoint.
	var described inferenceEndpointModel
	described.set(namespace, endpoint)
	resp.Diagnostics.Append(resp.State.Set(ctx, &inferenceEndpointDataModel{
		ID: described.ID, Namespace: described.Namespace, Name: described.Name, Type: described.Type,
		Repository: described.Repository, Revision: described.Revision, Framework: described.Framework,
		Task: described.Task, Image: described.Image, ImageURL: described.ImageURL,
		ImageHealthRoute: described.ImageHealthRoute, ImagePort: described.ImagePort,
		Vendor: described.Vendor, Region: described.Region, GeoRegion: described.GeoRegion,
		Accelerator: described.Accelerator, InstanceType: described.InstanceType, InstanceSize: described.InstanceSize,
		MinReplicas: described.MinReplicas, MaxReplicas: described.MaxReplicas,
		ScaleToZeroTimeoutMinutes: described.ScaleToZeroTimeoutMinutes, Status: described.Status, URL: described.URL,
	})...)
}
