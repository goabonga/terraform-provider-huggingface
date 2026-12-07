// SPDX-License-Identifier: MIT
// Copyright (c) 2026 Chris <goabonga@pm.me>

package provider

import (
	"context"
	"fmt"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/hashicorp/terraform-plugin-framework-validators/int64validator"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/int64default"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringdefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"github.com/goabonga/terraform-provider-huggingface/internal/client"
)

var (
	_ resource.Resource                   = (*inferenceEndpointResource)(nil)
	_ resource.ResourceWithConfigure      = (*inferenceEndpointResource)(nil)
	_ resource.ResourceWithImportState    = (*inferenceEndpointResource)(nil)
	_ resource.ResourceWithValidateConfig = (*inferenceEndpointResource)(nil)
)

// inferenceEndpointName is the name the API accepts for an endpoint.
var inferenceEndpointName = regexp.MustCompile(`^[a-z0-9-]{1,32}$`)

// inferenceEndpointRevision is the full hash of a commit. The API also
// takes the name of a branch, without telling what it answers then: a
// branch it answers as a commit could never be what the configuration says.
var inferenceEndpointRevision = regexp.MustCompile(`^[0-9a-f]{40}$`)

// The containers of an endpoint, as the API names them. Those of Hugging
// Face are chosen by the API from the model; the others run the image the
// endpoint names. llamacpp is left out: it needs the path of a model file,
// which the resource does not describe.
var (
	inferenceEndpointOwnImages   = []string{"huggingface", "huggingfaceNeuron"}
	inferenceEndpointNamedImages = []string{"tgi", "tgiNeuron", "tei", "vLLM", "vLLMOmni", "vLLMNeuron", "sGLang", "hfServe", "custom"}
)

const (
	// inferenceEndpointDefaultType is the type of an endpoint that only
	// answers the calls made with a token of its namespace.
	inferenceEndpointDefaultType = "authenticated"
	// inferenceEndpointDefaultImage is the container of Hugging Face.
	inferenceEndpointDefaultImage = "huggingface"
	// inferenceEndpointDefaultWait is how long the resource waits for an
	// endpoint by default, in seconds.
	inferenceEndpointDefaultWait = 1800
)

// inferenceEndpointPollInterval is the time between two reads of an
// endpoint that is awaited. The tests shorten it.
var inferenceEndpointPollInterval = 5 * time.Second

// inferenceEndpointResource is the huggingface_inference_endpoint resource:
// a model deployed on dedicated hardware by Inference Endpoints.
type inferenceEndpointResource struct {
	client *client.Client
}

// inferenceEndpointModel is the state of the resource.
type inferenceEndpointModel struct {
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
	WaitTimeoutSeconds        types.Int64  `tfsdk:"wait_timeout_seconds"`
	Status                    types.String `tfsdk:"status"`
	URL                       types.String `tfsdk:"url"`
}

// inferenceEndpointID is the identifier of an endpoint as a resource:
// namespace/name.
func inferenceEndpointID(namespace, name string) string {
	return namespace + "/" + name
}

// parseInferenceEndpointID splits the identifier of an endpoint.
func parseInferenceEndpointID(id string) (namespace, name string, ok bool) {
	namespace, name, found := strings.Cut(id, "/")
	if !found || namespace == "" || name == "" || strings.Contains(name, "/") {
		return "", "", false
	}
	return namespace, name, true
}

// int64OrNull is a number of the API, null when it is zero.
func int64OrNull(n int64) types.Int64 {
	if n == 0 {
		return types.Int64Null()
	}
	return types.Int64Value(n)
}

// set writes what the API says of an endpoint into the model. How long the
// resource waits is not something the API knows: it stays as it is.
func (m *inferenceEndpointModel) set(namespace string, endpoint *client.InferenceEndpoint) {
	m.ID = types.StringValue(inferenceEndpointID(namespace, endpoint.Name))
	m.Namespace = types.StringValue(namespace)
	m.Name = types.StringValue(endpoint.Name)
	m.Type = types.StringValue(endpoint.Type)
	m.Repository = types.StringValue(endpoint.Model.Repository)
	m.Revision = stringOrNull(endpoint.Model.Revision)
	m.Framework = types.StringValue(endpoint.Model.Framework)
	m.Task = stringOrNull(endpoint.Model.Task)
	m.Image = types.StringValue(endpoint.Model.Image.Kind)
	m.ImageURL = stringOrNull(endpoint.Model.Image.URL)
	m.ImageHealthRoute = stringOrNull(endpoint.Model.Image.HealthRoute)
	m.ImagePort = int64OrNull(endpoint.Model.Image.Port)
	m.Vendor, m.Region = types.StringNull(), types.StringNull()
	if endpoint.Provider != nil {
		m.Vendor, m.Region = stringOrNull(endpoint.Provider.Vendor), stringOrNull(endpoint.Provider.Region)
	}
	m.GeoRegion = stringOrNull(endpoint.Compute.GeoRegion)
	m.Accelerator = types.StringValue(endpoint.Compute.Accelerator)
	m.InstanceType = types.StringValue(endpoint.Compute.InstanceType)
	m.InstanceSize = types.StringValue(endpoint.Compute.InstanceSize)
	m.MinReplicas = types.Int64Value(endpoint.Compute.Scaling.MinReplica)
	m.MaxReplicas = types.Int64Value(endpoint.Compute.Scaling.MaxReplica)
	m.ScaleToZeroTimeoutMinutes = types.Int64PointerValue(endpoint.Compute.Scaling.ScaleToZeroTimeout)
	m.Status = stringOrNull(endpoint.Status.State)
	m.URL = stringOrNull(endpoint.Status.URL)
}

// NewInferenceEndpointResource returns the huggingface_inference_endpoint
// resource.
func NewInferenceEndpointResource() resource.Resource {
	return &inferenceEndpointResource{}
}

func (r *inferenceEndpointResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_inference_endpoint"
}

func (r *inferenceEndpointResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "A model deployed on dedicated hardware by Inference Endpoints, which bills every " +
			"minute a replica runs. The API takes a creation or a change at once and applies it " +
			"afterwards: the resource then waits, for `wait_timeout_seconds` at most, until the " +
			"endpoint is `running`, `scaledToZero` or `paused`. An endpoint that ends `failed` or " +
			"`updateFailed` is an error; one that is still starting when the time is over is only a " +
			"warning, and the next plan reads its `status` again. Everything but the namespace and " +
			"the name changes in place. The environment variables, the secrets, the tags and the " +
			"private link of an endpoint are not managed: they stay as they are.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Description:   "Identifier of the resource: `namespace/name`.",
				Computed:      true,
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
			"namespace": schema.StringAttribute{
				Description: "User or organization that owns the endpoint and pays for it. Defaults to " +
					"the owner of the token.",
				Optional:   true,
				Computed:   true,
				Validators: []validator.String{stringvalidator.LengthAtLeast(1)},
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
					stringplanmodifier.RequiresReplace(),
				},
			},
			"name": schema.StringAttribute{
				Description: "Name of the endpoint in its namespace: at most 32 lowercase letters, " +
					"digits and dashes.",
				Required: true,
				Validators: []validator.String{
					stringvalidator.RegexMatches(inferenceEndpointName, "must be at most 32 lowercase letters, digits and dashes"),
				},
				PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()},
			},
			"type": schema.StringAttribute{
				Description: "Who may call the endpoint: `authenticated` (a token of the namespace is " +
					"needed), `public` (anyone) or `private` (only through a private link of the cloud " +
					"vendor, which this resource does not set up). Defaults to `" + inferenceEndpointDefaultType + "`.",
				Optional:   true,
				Computed:   true,
				Default:    stringdefault.StaticString(inferenceEndpointDefaultType),
				Validators: []validator.String{stringvalidator.OneOf("authenticated", "public", "private")},
			},
			"repository": schema.StringAttribute{
				Description: "Model repository of the Hub the endpoint serves, such as " +
					"`openai-community/gpt2`.",
				Required:   true,
				Validators: []validator.String{stringvalidator.LengthAtLeast(1)},
			},
			"revision": schema.StringAttribute{
				Description: "Commit of the repository the endpoint serves: its full hash. Defaults to " +
					"the latest commit when the endpoint is created.",
				Optional: true,
				Computed: true,
				Validators: []validator.String{
					stringvalidator.RegexMatches(inferenceEndpointRevision, "must be the 40 hexadecimal digits of a commit"),
				},
			},
			"framework": schema.StringAttribute{
				Description: "Framework of the model: `pytorch`, `llamacpp` or `custom`.",
				Required:    true,
				Validators:  []validator.String{stringvalidator.OneOf("pytorch", "llamacpp", "custom")},
			},
			"task": schema.StringAttribute{
				Description: "Task of the model, which sets the API of the endpoint: `text-generation`, " +
					"`text-classification`, `sentence-embeddings`, `custom`... Defaults to the one the " +
					"API gives the endpoint.",
				Optional:   true,
				Computed:   true,
				Validators: []validator.String{stringvalidator.LengthAtLeast(1)},
			},
			"image": schema.StringAttribute{
				Description: "Container that serves the model. `huggingface` and `huggingfaceNeuron` " +
					"are the containers of Hugging Face; `tgi`, `tgiNeuron`, `tei`, `vLLM`, `vLLMOmni`, " +
					"`vLLMNeuron`, `sGLang`, `hfServe` and `custom` run the image `image_url` names. " +
					"Defaults to `" + inferenceEndpointDefaultImage + "`.",
				Optional: true,
				Computed: true,
				Default:  stringdefault.StaticString(inferenceEndpointDefaultImage),
				Validators: []validator.String{
					stringvalidator.OneOf(slices.Concat(inferenceEndpointOwnImages, inferenceEndpointNamedImages)...),
				},
			},
			"image_url": schema.StringAttribute{
				Description: "Image the container runs, such as `ghcr.io/huggingface/text-generation-inference:latest`. " +
					"Required by every `image` but `huggingface` and `huggingfaceNeuron`, which do not take one.",
				Optional:   true,
				Validators: []validator.String{stringvalidator.LengthAtLeast(1)},
			},
			"image_health_route": schema.StringAttribute{
				Description: "Path the API calls to know whether the container is ready, such as `/health`. " +
					"Only with `image_url`. Defaults to the one the API gives the endpoint.",
				Optional:   true,
				Computed:   true,
				Validators: []validator.String{stringvalidator.LengthAtLeast(1)},
			},
			"image_port": schema.Int64Attribute{
				Description: "Port the container listens on. Only with `image_url`. Defaults to the one " +
					"the API gives the endpoint.",
				Optional:   true,
				Computed:   true,
				Validators: []validator.Int64{int64validator.Between(1, 65535)},
			},
			"vendor": schema.StringAttribute{
				Description: "Cloud vendor the endpoint runs at, such as `aws`, `azure` or `gcp`, with " +
					"`region`. The API deprecates choosing a vendor and a region for `geo_region`. " +
					"Defaults to the one the API gives the endpoint.",
				Optional: true,
				Computed: true,
				Validators: []validator.String{
					stringvalidator.LengthAtLeast(1),
					stringvalidator.AlsoRequires(path.MatchRoot("region")),
					stringvalidator.ConflictsWith(path.MatchRoot("geo_region")),
				},
			},
			"region": schema.StringAttribute{
				Description: "Region of the vendor the endpoint runs in, such as `us-east-1`, with " +
					"`vendor`. Defaults to the one the API gives the endpoint.",
				Optional: true,
				Computed: true,
				Validators: []validator.String{
					stringvalidator.LengthAtLeast(1),
					stringvalidator.AlsoRequires(path.MatchRoot("vendor")),
					stringvalidator.ConflictsWith(path.MatchRoot("geo_region")),
				},
			},
			"geo_region": schema.StringAttribute{
				Description: "Broad region the endpoint runs in: `us`, `eu` or `asia`. The API picks " +
					"the vendor and its region. Not with `vendor` and `region`.",
				Optional:   true,
				Computed:   true,
				Validators: []validator.String{stringvalidator.OneOf("us", "eu", "asia")},
			},
			"accelerator": schema.StringAttribute{
				Description: "Kind of hardware of a replica: `cpu`, `gpu`, `neuron` or `zero_gpu`.",
				Required:    true,
				Validators:  []validator.String{stringvalidator.OneOf("cpu", "gpu", "neuron", "zero_gpu")},
			},
			"instance_type": schema.StringAttribute{
				Description: "Hardware of a replica, such as `intel-spr` or `nvidia-t4`. With " +
					"`instance_size`, it sets the price of a replica.",
				Required:   true,
				Validators: []validator.String{stringvalidator.LengthAtLeast(1)},
			},
			"instance_size": schema.StringAttribute{
				Description: "Size of the hardware of a replica, such as `x1` or `x4`.",
				Required:    true,
				Validators:  []validator.String{stringvalidator.LengthAtLeast(1)},
			},
			"min_replicas": schema.Int64Attribute{
				Description: "Number of replicas the endpoint keeps at least. With `0`, it scales to " +
					"zero when it is not called, and costs nothing until the next call wakes it up.",
				Required:   true,
				Validators: []validator.Int64{int64validator.AtLeast(0)},
			},
			"max_replicas": schema.Int64Attribute{
				Description: "Number of replicas the endpoint grows to at most, `min_replicas` at least.",
				Required:    true,
				Validators:  []validator.Int64{int64validator.AtLeast(0)},
			},
			"scale_to_zero_timeout_minutes": schema.Int64Attribute{
				Description: "Minutes without a call after which the endpoint scales to zero. Only when " +
					"`min_replicas` is `0`. Defaults to the one of the API, 15 minutes.",
				Optional:   true,
				Computed:   true,
				Validators: []validator.Int64{int64validator.AtLeast(1)},
			},
			"wait_timeout_seconds": schema.Int64Attribute{
				Description: "Time the resource waits for the endpoint to be `running`, `scaledToZero` " +
					"or `paused` after it is created or changed, in seconds. `0` does not wait: the " +
					"apply ends as soon as the API took the request, and `status` and `url` are those " +
					"of an endpoint that starts. Defaults to `" + fmt.Sprint(inferenceEndpointDefaultWait) + "`.",
				Optional:   true,
				Computed:   true,
				Default:    int64default.StaticInt64(inferenceEndpointDefaultWait),
				Validators: []validator.Int64{int64validator.AtLeast(0)},
			},
			"status": schema.StringAttribute{
				Description: "State of the endpoint when it was last read: `pending`, `initializing`, " +
					"`updating`, `updateFailed`, `running`, `paused`, `failed` or `scaledToZero`.",
				Computed: true,
			},
			"url": schema.StringAttribute{
				Description: "Address the endpoint is called at, once it has one.",
				Computed:    true,
			},
		},
	}
}

func (r *inferenceEndpointResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	r.client = hubClient(req.ProviderData, &resp.Diagnostics)
}

// ValidateConfig checks what one attribute alone cannot tell: the image a
// container needs or refuses, and the replicas.
func (r *inferenceEndpointResource) ValidateConfig(ctx context.Context, req resource.ValidateConfigRequest, resp *resource.ValidateConfigResponse) {
	var config inferenceEndpointModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if !config.Image.IsUnknown() {
		image := inferenceEndpointDefaultImage
		if !config.Image.IsNull() {
			image = config.Image.ValueString()
		}
		named := slices.Contains(inferenceEndpointNamedImages, image)
		if named && config.ImageURL.IsNull() {
			resp.Diagnostics.AddAttributeError(path.Root("image_url"), "Missing image",
				"The "+image+" container runs an image: set image_url to it.")
		}
		for name, value := range map[string]attr.Value{
			"image_url": config.ImageURL, "image_health_route": config.ImageHealthRoute, "image_port": config.ImagePort,
		} {
			if !named && !value.IsNull() && !value.IsUnknown() {
				resp.Diagnostics.AddAttributeError(path.Root(name), "Unexpected image setting",
					"The "+image+" container is the one of Hugging Face: it takes no "+name+". "+
						"Remove it, or set image to a container that runs an image, such as custom.")
			}
		}
	}
	if config.MinReplicas.IsUnknown() || config.MinReplicas.IsNull() {
		return
	}
	if !config.MaxReplicas.IsUnknown() && !config.MaxReplicas.IsNull() && config.MaxReplicas.ValueInt64() < config.MinReplicas.ValueInt64() {
		resp.Diagnostics.AddAttributeError(path.Root("max_replicas"), "Invalid number of replicas",
			"max_replicas is lower than min_replicas: set it to "+fmt.Sprint(config.MinReplicas.ValueInt64())+" at least.")
	}
	if !config.ScaleToZeroTimeoutMinutes.IsNull() && config.MinReplicas.ValueInt64() != 0 {
		resp.Diagnostics.AddAttributeError(path.Root("scale_to_zero_timeout_minutes"), "Unexpected scale to zero timeout",
			"An endpoint only scales to zero when min_replicas is 0: remove scale_to_zero_timeout_minutes or set min_replicas to 0.")
	}
}

// settle waits until the endpoint is neither starting nor being updated,
// for the given seconds at most, and returns what the API said of it last.
// An endpoint that failed is an error; one that is not there yet when the
// time is over is a warning, since it may well get there.
func (r *inferenceEndpointResource) settle(ctx context.Context, namespace string, endpoint *client.InferenceEndpoint, seconds int64, diags *diag.Diagnostics) *client.InferenceEndpoint {
	id := inferenceEndpointID(namespace, endpoint.Name)
	deadline := time.Now().Add(time.Duration(seconds) * time.Second)
	for {
		switch endpoint.Status.State {
		case "failed", "updateFailed":
			detail := strings.TrimSpace(endpoint.Status.Message + " " + endpoint.Status.ErrorMessage)
			if detail == "" {
				detail = "The API gives no reason."
			}
			diags.AddError("The inference endpoint "+id+" is "+endpoint.Status.State,
				detail+" The endpoint exists: see its logs on the page of Inference Endpoints, then change it or delete it.")
			return endpoint
		case "pending", "initializing", "updating":
		default:
			return endpoint
		}
		if seconds == 0 {
			return endpoint
		}
		if !time.Now().Before(deadline) {
			diags.AddWarning("The inference endpoint "+id+" is not ready yet",
				fmt.Sprintf("It is still %s after %d seconds. It keeps starting: the next plan reads its status again. "+
					"Raise wait_timeout_seconds to wait longer.", endpoint.Status.State, seconds))
			return endpoint
		}
		select {
		case <-ctx.Done():
			diags.AddError("Interrupted while waiting for the inference endpoint "+id, ctx.Err().Error())
			return endpoint
		case <-time.After(inferenceEndpointPollInterval):
		}
		latest, err := r.client.GetInferenceEndpoint(ctx, namespace, endpoint.Name)
		if err != nil {
			addHubError(diags, "Unable to read the inference endpoint "+id, err)
			return endpoint
		}
		endpoint = latest
	}
}

func (r *inferenceEndpointResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan inferenceEndpointModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	namespace := plan.Namespace.ValueString()
	if plan.Namespace.IsUnknown() || plan.Namespace.IsNull() {
		who, err := r.client.WhoAmI(ctx)
		if err != nil {
			addHubError(&resp.Diagnostics, "Unable to read the owner of the token", err)
			return
		}
		namespace = who.Name
	}
	// What the configuration leaves to the API is unknown in the plan, and
	// reads as a zero value: it is not sent.
	wanted := client.InferenceEndpoint{
		Name: plan.Name.ValueString(), Type: plan.Type.ValueString(),
		Compute: client.InferenceEndpointCompute{
			Accelerator: plan.Accelerator.ValueString(), InstanceType: plan.InstanceType.ValueString(),
			InstanceSize: plan.InstanceSize.ValueString(), GeoRegion: plan.GeoRegion.ValueString(),
			Scaling: client.InferenceEndpointScaling{
				MinReplica: plan.MinReplicas.ValueInt64(), MaxReplica: plan.MaxReplicas.ValueInt64(),
			},
		},
		Model: client.InferenceEndpointModel{
			Repository: plan.Repository.ValueString(), Revision: plan.Revision.ValueString(),
			Framework: plan.Framework.ValueString(), Task: plan.Task.ValueString(), Image: plan.image(),
		},
	}
	if !plan.ScaleToZeroTimeoutMinutes.IsUnknown() {
		wanted.Compute.Scaling.ScaleToZeroTimeout = plan.ScaleToZeroTimeoutMinutes.ValueInt64Pointer()
	}
	if vendor := plan.Vendor.ValueString(); vendor != "" {
		wanted.Provider = &client.InferenceEndpointProvider{Vendor: vendor, Region: plan.Region.ValueString()}
	}
	created, err := r.client.CreateInferenceEndpoint(ctx, namespace, wanted)
	if err != nil {
		addHubError(&resp.Diagnostics, "Unable to create the inference endpoint "+inferenceEndpointID(namespace, wanted.Name), err)
		return
	}
	// The endpoint exists from here on: it goes to the state whatever
	// becomes of it.
	created = r.settle(ctx, namespace, created, plan.WaitTimeoutSeconds.ValueInt64(), &resp.Diagnostics)
	plan.set(namespace, created)
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

// image returns the container of the model.
func (m *inferenceEndpointModel) image() client.InferenceEndpointImage {
	return client.InferenceEndpointImage{
		Kind: m.Image.ValueString(), URL: m.ImageURL.ValueString(),
		HealthRoute: m.ImageHealthRoute.ValueString(), Port: m.ImagePort.ValueInt64(),
	}
}

func (r *inferenceEndpointResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state inferenceEndpointModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	namespace := state.Namespace.ValueString()
	endpoint, err := r.client.GetInferenceEndpoint(ctx, namespace, state.Name.ValueString())
	if client.IsNotFound(err) {
		resp.State.RemoveResource(ctx)
		return
	}
	if err != nil {
		addHubError(&resp.Diagnostics, "Unable to read the inference endpoint "+state.ID.ValueString(), err)
		return
	}
	state.set(namespace, endpoint)
	if state.WaitTimeoutSeconds.IsNull() {
		// An imported endpoint: the API does not know how long to wait.
		state.WaitTimeoutSeconds = types.Int64Value(inferenceEndpointDefaultWait)
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

// changed tells whether the plan sets an attribute to another value than
// the one of the state. What the plan leaves to the API is unknown: it is
// not a change.
func changed(plan, state attr.Value) bool {
	return !plan.IsUnknown() && !plan.Equal(state)
}

// update returns the change that brings an endpoint from the state to the
// plan: only what differs, the API keeping the rest.
func (m *inferenceEndpointModel) update(state *inferenceEndpointModel) client.InferenceEndpointUpdate {
	var update client.InferenceEndpointUpdate
	if changed(m.Type, state.Type) {
		update.Type = m.Type.ValueString()
	}
	if changed(m.Vendor, state.Vendor) || changed(m.Region, state.Region) {
		update.Provider = &client.InferenceEndpointProvider{Vendor: m.Vendor.ValueString(), Region: m.Region.ValueString()}
	}
	if changed(m.Accelerator, state.Accelerator) {
		update.Compute.Accelerator = m.Accelerator.ValueString()
	}
	if changed(m.InstanceType, state.InstanceType) {
		update.Compute.InstanceType = m.InstanceType.ValueString()
	}
	if changed(m.InstanceSize, state.InstanceSize) {
		update.Compute.InstanceSize = m.InstanceSize.ValueString()
	}
	if changed(m.GeoRegion, state.GeoRegion) {
		update.Compute.GeoRegion = m.GeoRegion.ValueString()
	}
	if changed(m.MinReplicas, state.MinReplicas) {
		update.Compute.Scaling.MinReplica = m.MinReplicas.ValueInt64Pointer()
	}
	if changed(m.MaxReplicas, state.MaxReplicas) {
		update.Compute.Scaling.MaxReplica = m.MaxReplicas.ValueInt64Pointer()
	}
	if changed(m.ScaleToZeroTimeoutMinutes, state.ScaleToZeroTimeoutMinutes) {
		update.Compute.Scaling.ScaleToZeroTimeout = m.ScaleToZeroTimeoutMinutes.ValueInt64Pointer()
	}
	if changed(m.Repository, state.Repository) {
		update.Model.Repository = m.Repository.ValueString()
	}
	if changed(m.Revision, state.Revision) {
		update.Model.Revision = m.Revision.ValueString()
	}
	if changed(m.Framework, state.Framework) {
		update.Model.Framework = m.Framework.ValueString()
	}
	if changed(m.Task, state.Task) {
		update.Model.Task = m.Task.ValueString()
	}
	if changed(m.Image, state.Image) || changed(m.ImageURL, state.ImageURL) ||
		changed(m.ImageHealthRoute, state.ImageHealthRoute) || changed(m.ImagePort, state.ImagePort) {
		// A container is replaced as a whole.
		image := m.image()
		update.Model.Image = &image
	}
	return update
}

func (r *inferenceEndpointResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan, state inferenceEndpointModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	namespace, name := state.Namespace.ValueString(), state.Name.ValueString()
	summary := "Unable to update the inference endpoint " + state.ID.ValueString()
	var endpoint *client.InferenceEndpoint
	var err error
	if update := plan.update(&state); update != (client.InferenceEndpointUpdate{}) {
		endpoint, err = r.client.UpdateInferenceEndpoint(ctx, namespace, name, update)
	} else {
		// Only how long to wait changes: nothing to ask the API for.
		endpoint, err = r.client.GetInferenceEndpoint(ctx, namespace, name)
	}
	if err != nil {
		addHubError(&resp.Diagnostics, summary, err)
		return
	}
	endpoint = r.settle(ctx, namespace, endpoint, plan.WaitTimeoutSeconds.ValueInt64(), &resp.Diagnostics)
	plan.set(namespace, endpoint)
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *inferenceEndpointResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state inferenceEndpointModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	err := r.client.DeleteInferenceEndpoint(ctx, state.Namespace.ValueString(), state.Name.ValueString())
	if err != nil && !client.IsNotFound(err) {
		addHubError(&resp.Diagnostics, "Unable to delete the inference endpoint "+state.ID.ValueString(), err)
	}
}

func (r *inferenceEndpointResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	namespace, name, ok := parseInferenceEndpointID(req.ID)
	if !ok {
		resp.Diagnostics.AddError("Invalid import identifier",
			"\""+req.ID+"\" is not the identifier of an inference endpoint: namespace/name, "+
				"such as alice/my-endpoint.")
		return
	}
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), req.ID)...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("namespace"), namespace)...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("name"), name)...)
}
