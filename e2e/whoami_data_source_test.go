// SPDX-License-Identifier: MIT
// Copyright (c) 2026 Chris <goabonga@pm.me>

package e2e

import "testing"

func TestE2EWhoamiDataSource(t *testing.T) {
	opts := setup(t, "whoami_data_source", nil)
	apply(t, opts)
	expectOutputs(t, opts, map[string]string{"type": "user"})
	if output(t, opts, "name") == "" {
		t.Error("output name is empty")
	}
}
