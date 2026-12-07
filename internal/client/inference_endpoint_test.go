// SPDX-License-Identifier: MIT
// Copyright (c) 2026 Chris <goabonga@pm.me>

package client

import "testing"

func TestInferenceEndpointsEndpoint(t *testing.T) {
	c, err := New(DefaultEndpoint, "", "")
	if err != nil {
		t.Fatal(err)
	}
	if got := c.InferenceEndpointsEndpoint(); got != DefaultInferenceEndpointsEndpoint {
		t.Errorf("default: got %q, want %q", got, DefaultInferenceEndpointsEndpoint)
	}
	if err := c.SetInferenceEndpointsEndpoint("http://127.0.0.1:8080/"); err != nil {
		t.Fatal(err)
	}
	if got := c.InferenceEndpointsEndpoint(); got != "http://127.0.0.1:8080" {
		t.Errorf("got %q", got)
	}
	if got := c.Endpoint(); got != DefaultEndpoint {
		t.Errorf("the address of the Hub changed: got %q", got)
	}
	for _, endpoint := range []string{"", "api.endpoints.huggingface.cloud", "ftp://127.0.0.1", "https://"} {
		if err := c.SetInferenceEndpointsEndpoint(endpoint); err == nil {
			t.Errorf("SetInferenceEndpointsEndpoint(%q): no error", endpoint)
		}
	}
	if got := c.InferenceEndpointsEndpoint(); got != "http://127.0.0.1:8080" {
		t.Errorf("a rejected address replaced the one of the client: got %q", got)
	}
}
