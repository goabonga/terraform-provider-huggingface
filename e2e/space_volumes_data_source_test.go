// SPDX-License-Identifier: MIT
// Copyright (c) 2026 Chris <goabonga@pm.me>

package e2e

import "testing"

func TestE2ESpaceVolumesDataSource(t *testing.T) {
	opts := setup(t, "space_volumes_data_source", map[string]any{"name": uniqueName(t)})
	apply(t, opts)
	expectOutputs(t, opts, map[string]string{
		"same_source": "true",
		"count":       "1",
		"mount_path":  "/data",
		"path":        "cache",
		"read_only":   "false",
	})
}
