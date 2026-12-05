// SPDX-License-Identifier: MIT
// Copyright (c) 2026 Chris <goabonga@pm.me>

package e2e

import (
	"strconv"
	"strings"
	"testing"
)

// Only the free hardware is asked for: a paid flavor is billed.
func TestE2ESpaceHardwareResource(t *testing.T) {
	name := uniqueName(t)
	opts := setup(t, "space_hardware_resource", map[string]any{"name": name})
	apply(t, opts)
	if id := output(t, opts, "id"); !strings.HasSuffix(id, "/"+name) {
		t.Errorf("output id: got %q", id)
	}
	expectOutputs(t, opts, map[string]string{"flavor": "cpu-basic"})
	// The free hardware goes to sleep: the Hub decides after how long.
	if seconds, err := strconv.Atoi(output(t, opts, "sleep_time")); err != nil || seconds <= 0 {
		t.Errorf("output sleep_time: got %d (%v), want a number of seconds", seconds, err)
	}
}
