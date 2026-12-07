// SPDX-License-Identifier: MIT
// Copyright (c) 2026 Chris <goabonga@pm.me>

package e2e

import (
	"strings"
	"testing"
)

func TestE2ESpaceCustomDomainResource(t *testing.T) {
	name := uniqueName(t)
	opts := setup(t, "space_custom_domain_resource", map[string]any{"name": name, "domain": name + ".example.com"})
	apply(t, opts)
	if id := output(t, opts, "id"); !strings.HasSuffix(id, "/"+name) {
		t.Errorf("output id: got %q", id)
	}
	expectOutputs(t, opts, map[string]string{"domain": name + ".example.com"})
	// The DNS of example.com never points to the Hub.
	if status := output(t, opts, "status"); status == "" || status == "READY" {
		t.Errorf("output status: got %q, want a domain that is not ready", status)
	}

	// Another domain in place: the Space keeps one custom domain.
	opts.Vars = map[string]any{"name": name, "domain": name + ".example.org"}
	applyInPlace(t, opts)
	expectOutputs(t, opts, map[string]string{"domain": name + ".example.org"})
}
