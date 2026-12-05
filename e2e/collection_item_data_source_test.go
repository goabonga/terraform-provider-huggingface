// SPDX-License-Identifier: MIT
// Copyright (c) 2026 Chris <goabonga@pm.me>

package e2e

import "testing"

func TestE2ECollectionItemDataSource(t *testing.T) {
	opts := setup(t, "collection_item_data_source", map[string]any{"title": uniqueName(t)})
	apply(t, opts)
	expectOutputs(t, opts, map[string]string{
		"same_id":  "true",
		"note":     "A benchmark",
		"position": "0",
		"items":    "dataset:nyu-mll/glue:A benchmark",
	})
}
