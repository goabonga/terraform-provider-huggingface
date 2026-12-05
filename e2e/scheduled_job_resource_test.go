// SPDX-License-Identifier: MIT
// Copyright (c) 2026 Chris <goabonga@pm.me>

package e2e

import (
	"strings"
	"testing"
)

// The job is suspended and scheduled on a 29th of February: it never runs,
// and costs nothing.
func TestE2EScheduledJobResource(t *testing.T) {
	opts := setup(t, "scheduled_job_resource", map[string]any{"name": uniqueName(t), "schedule": "0 0 29 2 *"})
	apply(t, opts)
	first := output(t, opts, "job_id")
	if id := output(t, opts, "id"); !strings.HasSuffix(id, "/"+first) {
		t.Errorf("output id: got %q", id)
	}

	// The schedule and the labels change in place.
	opts.Vars["schedule"] = "30 1 29 2 *"
	opts.Vars["labels"] = map[string]string{"purpose": "tf-e2e"}
	applyInPlace(t, opts)
	expectOutputs(t, opts, map[string]string{"schedule": "30 1 29 2 *", "job_id": first})

	// Without labels, those of the job are removed.
	delete(opts.Vars, "labels")
	applyInPlace(t, opts)
	expectOutputs(t, opts, map[string]string{"job_id": first})
}
