// SPDX-License-Identifier: MIT
// Copyright (c) 2026 Chris <goabonga@pm.me>

package provider

import "testing"

func TestParseScheduledJobID(t *testing.T) {
	namespace, job, ok := parseScheduledJobID("alice/6b1489e35f905d98005d0042")
	if !ok || namespace != "alice" || job != "6b1489e35f905d98005d0042" {
		t.Errorf("got %q %q %v", namespace, job, ok)
	}
	if got := scheduledJobID(namespace, job); got != "alice/6b1489e35f905d98005d0042" {
		t.Errorf("written back as %q", got)
	}
	for _, id := range []string{"", "alice", "/1", "alice/", "alice/1/2"} {
		if _, _, ok := parseScheduledJobID(id); ok {
			t.Errorf("%q: accepted", id)
		}
	}
}
