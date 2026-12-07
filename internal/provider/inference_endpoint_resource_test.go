// SPDX-License-Identifier: MIT
// Copyright (c) 2026 Chris <goabonga@pm.me>

package provider

import "testing"

func TestParseInferenceEndpointID(t *testing.T) {
	namespace, name, ok := parseInferenceEndpointID("alice/my-endpoint")
	if !ok || namespace != "alice" || name != "my-endpoint" {
		t.Errorf("got %q %q %v", namespace, name, ok)
	}
	if got := inferenceEndpointID(namespace, name); got != "alice/my-endpoint" {
		t.Errorf("written back as %q", got)
	}
	for _, id := range []string{"", "alice", "/my-endpoint", "alice/", "alice/my/endpoint"} {
		if _, _, ok := parseInferenceEndpointID(id); ok {
			t.Errorf("%q: accepted", id)
		}
	}
}
