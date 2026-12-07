// SPDX-License-Identifier: MIT
// Copyright (c) 2026 Chris <goabonga@pm.me>

package provider

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/provider"
	"github.com/hashicorp/terraform-plugin-framework/providerserver"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-go/tfprotov6"
	"github.com/hashicorp/terraform-plugin-go/tftypes"

	"github.com/goabonga/terraform-provider-huggingface/internal/client"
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

// hub is a Hub that records the last request it received.
type hub struct {
	*httptest.Server
	authorization string
	userAgent     string
}

func newHub(t *testing.T) *hub {
	t.Helper()
	h := &hub{}
	h.Server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h.authorization = r.Header.Get("Authorization")
		h.userAgent = r.Header.Get("User-Agent")
		_, _ = w.Write([]byte(`{"type": "user", "id": "42", "name": "alice"}`))
	}))
	t.Cleanup(h.Close)
	return h
}

// configure runs Configure with the given attributes; nil leaves one out.
func configure(t *testing.T, token, endpoint any) provider.ConfigureResponse {
	t.Helper()
	ctx := context.Background()
	p := New("1.2.3")()
	var schema provider.SchemaResponse
	p.Schema(ctx, provider.SchemaRequest{}, &schema)
	raw := tftypes.NewValue(schema.Schema.Type().TerraformType(ctx), map[string]tftypes.Value{
		"token":                        tftypes.NewValue(tftypes.String, token),
		"endpoint":                     tftypes.NewValue(tftypes.String, endpoint),
		"inference_endpoints_endpoint": tftypes.NewValue(tftypes.String, nil),
	})
	var resp provider.ConfigureResponse
	p.Configure(ctx, provider.ConfigureRequest{Config: tfsdk.Config{Schema: schema.Schema, Raw: raw}}, &resp)
	return resp
}

// whoami calls the Hub with the client Configure built.
func whoami(t *testing.T, resp provider.ConfigureResponse) error {
	t.Helper()
	if resp.Diagnostics.HasError() {
		t.Fatalf("configure: %v", resp.Diagnostics)
	}
	c, ok := resp.DataSourceData.(*client.Client)
	if !ok {
		t.Fatalf("data source data: got %T, want a *client.Client", resp.DataSourceData)
	}
	if resp.ResourceData != resp.DataSourceData {
		t.Error("the resources and the data sources do not share the client")
	}
	_, err := c.WhoAmI(context.Background())
	return err
}

func TestConfigureFromConfiguration(t *testing.T) {
	h := newHub(t)
	t.Setenv("HF_TOKEN", "hf_env")
	t.Setenv("HF_ENDPOINT", "http://127.0.0.1:1")
	if err := whoami(t, configure(t, "hf_config", h.URL)); err != nil {
		t.Fatal(err)
	}
	if h.authorization != "Bearer hf_config" {
		t.Errorf("authorization: got %q", h.authorization)
	}
	if h.userAgent != "terraform-provider-huggingface/1.2.3" {
		t.Errorf("user agent: got %q", h.userAgent)
	}
}

func TestConfigureFromEnvironment(t *testing.T) {
	h := newHub(t)
	t.Setenv("HF_TOKEN", "hf_env")
	t.Setenv("HF_ENDPOINT", h.URL)
	if err := whoami(t, configure(t, nil, nil)); err != nil {
		t.Fatal(err)
	}
	if h.authorization != "Bearer hf_env" {
		t.Errorf("authorization: got %q", h.authorization)
	}
}

func TestConfigureWithoutToken(t *testing.T) {
	t.Setenv("HF_TOKEN", "")
	t.Setenv("HF_ENDPOINT", "")
	if err := whoami(t, configure(t, nil, nil)); !errors.Is(err, client.ErrNoToken) {
		t.Errorf("got %v, want ErrNoToken", err)
	}
}

func TestConfigureRejectsInvalidEndpoint(t *testing.T) {
	t.Setenv("HF_TOKEN", "")
	resp := configure(t, nil, "huggingface.co")
	if !resp.Diagnostics.HasError() {
		t.Fatal("no error")
	}
	if got := resp.Diagnostics[0].Summary(); got != "Invalid endpoint" {
		t.Errorf("summary: got %q", got)
	}
}

func TestConfigureRejectsUnknownValues(t *testing.T) {
	resp := configure(t, tftypes.UnknownValue, tftypes.UnknownValue)
	var summaries []string
	for _, d := range resp.Diagnostics {
		summaries = append(summaries, d.Summary())
	}
	if got := strings.Join(summaries, ", "); got != "Unknown token, Unknown endpoint" {
		t.Errorf("diagnostics: got %q", got)
	}
}
