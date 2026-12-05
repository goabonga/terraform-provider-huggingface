// SPDX-License-Identifier: MIT
// Copyright (c) 2026 Chris <goabonga@pm.me>

package e2e

import (
	"regexp"
	"testing"
)

func TestE2EWebhookResource(t *testing.T) {
	opts := setup(t, "webhook_resource", map[string]any{
		"url": "https://example.com/tf-e2e", "domains": []string{"repo"}, "secret": "first", "disabled": false,
	})
	apply(t, opts)
	if id := output(t, opts, "id"); !regexp.MustCompile(`^[0-9a-f]{24}$`).MatchString(id) {
		t.Errorf("output id: got %q", id)
	}
	expectOutputs(t, opts, map[string]string{"url": "https://example.com/tf-e2e", "disabled": "false"})

	// Another address, more domains, another secret, disabled: in place.
	opts.Vars = map[string]any{
		"url": "https://example.com/tf-e2e-2", "domains": []string{"repo", "discussion"}, "secret": "second", "disabled": true,
	}
	applyInPlace(t, opts)
	expectOutputs(t, opts, map[string]string{"url": "https://example.com/tf-e2e-2", "disabled": "true"})

	// Without a secret and enabled again: in place too.
	opts.Vars = map[string]any{
		"url": "https://example.com/tf-e2e-2", "domains": []string{"repo", "discussion"}, "disabled": false,
	}
	applyInPlace(t, opts)
	expectOutputs(t, opts, map[string]string{"disabled": "false"})
}
