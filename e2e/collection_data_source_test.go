// SPDX-License-Identifier: MIT
// Copyright (c) 2026 Chris <goabonga@pm.me>

package e2e

import "testing"

func TestE2ECollectionDataSource(t *testing.T) {
	name := uniqueName(t)
	opts := setup(t, "collection_data_source", map[string]any{"title": name})
	apply(t, opts)
	expectOutputs(t, opts, map[string]string{
		"same_id":     "true",
		"same_url":    "true",
		"title":       name,
		"description": "Made by an end-to-end test",
		"private":     "true",
		"items":       "0",
	})
}
