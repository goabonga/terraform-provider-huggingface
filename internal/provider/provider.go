// SPDX-License-Identifier: MIT
// Copyright (c) 2026 Chris <goabonga@pm.me>

// Package provider implements the huggingface provider.
package provider

import (
	"context"
	"os"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/provider"
	"github.com/hashicorp/terraform-plugin-framework/provider/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"github.com/goabonga/terraform-provider-huggingface/internal/client"
)

// TypeName is the name of the provider in a configuration and the prefix of
// its resources and data sources.
const TypeName = "huggingface"

// Provider is the huggingface provider.
type Provider struct {
	version string
}

var _ provider.Provider = (*Provider)(nil)

// Environment variables read when the configuration leaves an attribute
// out. They are those of the Hugging Face tools.
const (
	envToken    = "HF_TOKEN"
	envEndpoint = "HF_ENDPOINT"
)

// envInferenceEndpointsEndpoint is read like the others; it is a variable
// of this provider only.
const envInferenceEndpointsEndpoint = "HF_INFERENCE_ENDPOINTS_ENDPOINT"

// model is the configuration of the provider.
type model struct {
	Token                      types.String `tfsdk:"token"`
	Endpoint                   types.String `tfsdk:"endpoint"`
	InferenceEndpointsEndpoint types.String `tfsdk:"inference_endpoints_endpoint"`
}

// New returns the factory of the provider reporting the given version.
func New(version string) func() provider.Provider {
	return func() provider.Provider {
		return &Provider{version: version}
	}
}

// Metadata reports the type name and the version of the provider.
func (p *Provider) Metadata(_ context.Context, _ provider.MetadataRequest, resp *provider.MetadataResponse) {
	resp.TypeName = TypeName
	resp.Version = p.version
}

// Schema describes the configuration of the provider.
func (p *Provider) Schema(_ context.Context, _ provider.SchemaRequest, resp *provider.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "OpenTofu and Terraform provider for the Hugging Face Hub.",
		Attributes: map[string]schema.Attribute{
			"token": schema.StringAttribute{
				Description: "Access token of the Hugging Face Hub. Defaults to the `" + envToken +
					"` environment variable.",
				Optional:  true,
				Sensitive: true,
			},
			"endpoint": schema.StringAttribute{
				Description: "Address of the Hugging Face Hub. Defaults to the `" + envEndpoint +
					"` environment variable, then to `" + client.DefaultEndpoint + "`.",
				Optional: true,
			},
			"inference_endpoints_endpoint": schema.StringAttribute{
				Description: "Address of the Inference Endpoints API, which is not part of the Hub. " +
					"Defaults to the `" + envInferenceEndpointsEndpoint + "` environment variable, then to `" +
					client.DefaultInferenceEndpointsEndpoint + "`.",
				Optional: true,
			},
		},
	}
}

// Configure builds the client of the Hub the resources and the data sources
// share, from the configuration and, for what it leaves out, from the
// environment.
func (p *Provider) Configure(ctx context.Context, req provider.ConfigureRequest, resp *provider.ConfigureResponse) {
	var config model
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if config.Token.IsUnknown() {
		resp.Diagnostics.AddAttributeError(path.Root("token"), "Unknown token",
			"The token of the provider depends on a value that is only known after apply. "+
				"Set it to a known value or use the "+envToken+" environment variable.")
	}
	if config.Endpoint.IsUnknown() {
		resp.Diagnostics.AddAttributeError(path.Root("endpoint"), "Unknown endpoint",
			"The endpoint of the provider depends on a value that is only known after apply. "+
				"Set it to a known value or use the "+envEndpoint+" environment variable.")
	}
	if config.InferenceEndpointsEndpoint.IsUnknown() {
		resp.Diagnostics.AddAttributeError(path.Root("inference_endpoints_endpoint"), "Unknown inference endpoints endpoint",
			"The inference endpoints endpoint of the provider depends on a value that is only known after apply. "+
				"Set it to a known value or use the "+envInferenceEndpointsEndpoint+" environment variable.")
	}
	if resp.Diagnostics.HasError() {
		return
	}

	token := os.Getenv(envToken)
	if !config.Token.IsNull() {
		token = config.Token.ValueString()
	}
	endpoint := os.Getenv(envEndpoint)
	if !config.Endpoint.IsNull() {
		endpoint = config.Endpoint.ValueString()
	}
	if endpoint == "" {
		endpoint = client.DefaultEndpoint
	}

	hub, err := client.New(endpoint, token, "terraform-provider-"+TypeName+"/"+p.version)
	if err != nil {
		resp.Diagnostics.AddAttributeError(path.Root("endpoint"), "Invalid endpoint",
			err.Error()+". Set the endpoint to the address of a Hub, such as "+client.DefaultEndpoint+".")
		return
	}
	inferenceEndpoints := os.Getenv(envInferenceEndpointsEndpoint)
	if !config.InferenceEndpointsEndpoint.IsNull() {
		inferenceEndpoints = config.InferenceEndpointsEndpoint.ValueString()
	}
	if inferenceEndpoints != "" {
		if err := hub.SetInferenceEndpointsEndpoint(inferenceEndpoints); err != nil {
			resp.Diagnostics.AddAttributeError(path.Root("inference_endpoints_endpoint"), "Invalid inference endpoints endpoint",
				err.Error()+". Set it to the address of an Inference Endpoints API, such as "+
					client.DefaultInferenceEndpointsEndpoint+".")
			return
		}
	}
	resp.DataSourceData = hub
	resp.ResourceData = hub
}

// Resources lists the resources of the provider.
func (p *Provider) Resources(_ context.Context) []func() resource.Resource {
	return []func() resource.Resource{
		NewBucketResource,
		NewCollectionItemResource,
		NewCollectionResource,
		NewInferenceEndpointResource,
		NewRepoBranchResource,
		NewRepoFileResource,
		NewRepoResource,
		NewRepoTagResource,
		NewRepoTrustedPublisherResource,
		NewScheduledJobResource,
		NewSpaceHardwareResource,
		NewSpaceSecretResource,
		NewSpaceVariableResource,
		NewWebhookResource,
	}
}

// DataSources lists the data sources of the provider.
func (p *Provider) DataSources(_ context.Context) []func() datasource.DataSource {
	return []func() datasource.DataSource{
		NewBucketDataSource,
		NewCollectionDataSource,
		NewCollectionItemDataSource,
		NewInferenceEndpointDataSource,
		NewRepoBranchDataSource,
		NewRepoFileDataSource,
		NewRepoDataSource,
		NewRepoTagDataSource,
		NewRepoTrustedPublisherDataSource,
		NewScheduledJobDataSource,
		NewSpaceHardwareDataSource,
		NewSpaceVariableDataSource,
		NewWebhookDataSource,
		NewWhoamiDataSource,
	}
}
