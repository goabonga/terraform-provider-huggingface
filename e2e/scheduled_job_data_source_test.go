// SPDX-License-Identifier: MIT
// Copyright (c) 2026 Chris <goabonga@pm.me>

package e2e

import "testing"

func TestE2EScheduledJobDataSource(t *testing.T) {
	opts := setup(t, "scheduled_job_data_source", map[string]any{"name": uniqueName(t)})
	apply(t, opts)
	expectOutputs(t, opts, map[string]string{
		"same_id": "true",
		"job":     "ubuntu:24.04 cpu-basic 0 0 29 2 * true false 60 test tf-e2e TOKEN echo no-space",
	})
}
