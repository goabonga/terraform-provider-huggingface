// SPDX-License-Identifier: MIT
// Copyright (c) 2026 Chris <goabonga@pm.me>

package e2e

import "testing"

func TestE2ERepoTrustedPublisherDataSource(t *testing.T) {
	opts := setup(t, "repo_trusted_publisher_data_source", map[string]any{"name": uniqueName(t)})
	apply(t, opts)
	expectOutputs(t, opts, map[string]string{
		"same_id":     "true",
		"issuer_url":  "https://token.actions.githubusercontent.com",
		"ref":         "prefix:refs/tags/v",
		"repository":  "eq:tf-e2e/example",
		"permissions": "repo.content.read",
	})
}
