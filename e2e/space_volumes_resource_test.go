// SPDX-License-Identifier: MIT
// Copyright (c) 2026 Chris <goabonga@pm.me>

package e2e

import (
	"strings"
	"testing"
)

func TestE2ESpaceVolumesResource(t *testing.T) {
	name := uniqueName(t)
	opts := setup(t, "space_volumes_resource", map[string]any{"name": name, "mount_path": "/data"})
	apply(t, opts)
	if id := output(t, opts, "id"); !strings.HasSuffix(id, "/"+name) {
		t.Errorf("output id: got %q", id)
	}
	// The Hub decides what the configuration leaves out: a bucket can be
	// written to, a repository cannot.
	expectOutputs(t, opts, map[string]string{
		"mount_path":       "/data",
		"bucket_read_only": "false",
		"model_read_only":  "true",
	})

	// Mounted elsewhere in place: the volumes are set again.
	opts.Vars = map[string]any{"name": name, "mount_path": "/storage"}
	applyInPlace(t, opts)
	expectOutputs(t, opts, map[string]string{"mount_path": "/storage"})
}
