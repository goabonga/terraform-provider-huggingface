// SPDX-License-Identifier: MIT
// Copyright (c) 2026 Chris <goabonga@pm.me>

package e2e

import (
	"strings"
	"testing"
)

func TestE2EServiceAccountTokenResource(t *testing.T) {
	opts := orgSetup(t, "service_account_token_resource", map[string]any{
		"name": uniqueName(t), "display_name": "deploy", "permissions": []string{"repo.content.read"},
	})
	apply(t, opts)
	id, secret := output(t, opts, "token_id"), output(t, opts, "token")
	if !strings.HasPrefix(secret, "hf_") {
		t.Error("output token: not the secret of a token")
	}

	// The name and the permissions change in place: the secret stays.
	opts.Vars["display_name"] = "release"
	opts.Vars["permissions"] = []string{"repo.content.read", "repo.write"}
	applyInPlace(t, opts)
	expectOutputs(t, opts, map[string]string{"token_id": id, "permissions": "repo.content.read,repo.write"})
	if output(t, opts, "token") != secret {
		t.Error("the secret of the token changed")
	}
}
