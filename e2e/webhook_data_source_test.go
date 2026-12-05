// SPDX-License-Identifier: MIT
// Copyright (c) 2026 Chris <goabonga@pm.me>

package e2e

import "testing"

func TestE2EWebhookDataSource(t *testing.T) {
	opts := setup(t, "webhook_data_source", nil)
	apply(t, opts)
	expectOutputs(t, opts, map[string]string{
		"url":        "https://example.com/tf-e2e",
		"watched":    "dataset:nyu-mll/glue,model:openai-community/gpt2",
		"domains":    "discussion,repo",
		"has_secret": "true",
		"disabled":   "true",
	})
}
