// SPDX-License-Identifier: MIT
// Copyright (c) 2026 Chris <goabonga@pm.me>

// Package provider implements the huggingface provider.
package provider

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/provider"
	"github.com/hashicorp/terraform-plugin-framework/provider/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource"
)

// TypeName is the name of the provider in a configuration and the prefix of
// its resources and data sources.
const TypeName = "huggingface"

// Provider is the huggingface provider.
type Provider struct {
	version string
}

var _ provider.Provider = (*Provider)(nil)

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
	}
}

// Configure prepares what the resources and the data sources share.
func (p *Provider) Configure(_ context.Context, _ provider.ConfigureRequest, _ *provider.ConfigureResponse) {
}

// Resources lists the resources of the provider.
func (p *Provider) Resources(_ context.Context) []func() resource.Resource {
	return nil
}

// DataSources lists the data sources of the provider.
func (p *Provider) DataSources(_ context.Context) []func() datasource.DataSource {
	return nil
}
