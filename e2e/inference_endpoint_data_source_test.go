// SPDX-License-Identifier: MIT
// Copyright (c) 2026 Chris <goabonga@pm.me>

package e2e

import "testing"

// The endpoint is read while it starts, and deleted before it runs.
func TestE2EInferenceEndpointDataSource(t *testing.T) {
	billedEndpoint(t)
	opts := setup(t, "inference_endpoint_data_source", map[string]any{"name": uniqueName(t)})
	apply(t, opts)
	expectOutputs(t, opts, map[string]string{
		"same_id": "true",
		"endpoint": "authenticated hf-internal-testing/tiny-random-BertForSequenceClassification pytorch " +
			"text-classification huggingface no-image us cpu intel-spr x1 0 1",
	})
}
