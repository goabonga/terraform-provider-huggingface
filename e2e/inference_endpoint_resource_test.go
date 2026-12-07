// SPDX-License-Identifier: MIT
// Copyright (c) 2026 Chris <goabonga@pm.me>

package e2e

import (
	"os"
	"strings"
	"testing"
)

// billedEndpoint skips a test that creates an inference endpoint unless
// HF_E2E_INFERENCE_ENDPOINT is set. An endpoint is billed for every minute
// a replica runs, which nothing else of these tests is: it takes more than
// a token to ask for one.
func billedEndpoint(t *testing.T) {
	t.Helper()
	if os.Getenv("HF_E2E_INFERENCE_ENDPOINT") == "" {
		t.Skip("HF_E2E_INFERENCE_ENDPOINT is not set: the test creates an inference endpoint, which is billed by the minute")
	}
}

// The endpoint serves a tiny model on the smallest CPU and scales to zero.
// The test waits for it to run, which takes a few minutes.
func TestE2EInferenceEndpointResource(t *testing.T) {
	billedEndpoint(t)
	name := uniqueName(t)
	opts := setup(t, "inference_endpoint_resource", map[string]any{"name": name, "max_replicas": 1})
	apply(t, opts)
	if id := output(t, opts, "id"); !strings.HasSuffix(id, "/"+name) {
		t.Errorf("output id: got %q", id)
	}
	expectOutputs(t, opts, map[string]string{"settled": "true", "has_url": "true", "replicas": "0 1"})

	// The replicas and the time before the endpoint scales to zero change
	// in place.
	opts.Vars["max_replicas"] = 2
	opts.Vars["scale_to_zero_timeout_minutes"] = 30
	applyInPlace(t, opts)
	expectOutputs(t, opts, map[string]string{"settled": "true", "replicas": "0 2", "scale_to_zero_timeout_minutes": "30"})
}
