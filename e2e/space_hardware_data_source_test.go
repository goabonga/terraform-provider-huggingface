// SPDX-License-Identifier: MIT
// Copyright (c) 2026 Chris <goabonga@pm.me>

package e2e

import "testing"

func TestE2ESpaceHardwareDataSource(t *testing.T) {
	opts := setup(t, "space_hardware_data_source", map[string]any{"name": uniqueName(t)})
	apply(t, opts)
	expectOutputs(t, opts, map[string]string{"flavor": "cpu-basic"})
}
