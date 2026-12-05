// SPDX-License-Identifier: MIT
// Copyright (c) 2026 Chris <goabonga@pm.me>

package provider

import (
	"context"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/provider"
	"github.com/hashicorp/terraform-plugin-framework/providerserver"
	"github.com/hashicorp/terraform-plugin-go/tfprotov6"
)

func TestMetadata(t *testing.T) {
	var resp provider.MetadataResponse
	New("1.2.3")().Metadata(context.Background(), provider.MetadataRequest{}, &resp)
	if resp.TypeName != "huggingface" {
		t.Errorf("type name: got %q, want %q", resp.TypeName, "huggingface")
	}
	if resp.Version != "1.2.3" {
		t.Errorf("version: got %q, want %q", resp.Version, "1.2.3")
	}
}

// The server validates the provider as the CLI sees it: its schema and
// those of its resources and data sources.
func TestSchema(t *testing.T) {
	server, err := providerserver.NewProtocol6WithError(New(Version)())()
	if err != nil {
		t.Fatalf("server: %v", err)
	}
	resp, err := server.GetProviderSchema(context.Background(), &tfprotov6.GetProviderSchemaRequest{})
	if err != nil {
		t.Fatalf("schema: %v", err)
	}
	for _, d := range resp.Diagnostics {
		t.Errorf("%s: %s", d.Summary, d.Detail)
	}
	if resp.Provider == nil {
		t.Fatal("the provider has no schema")
	}
}
