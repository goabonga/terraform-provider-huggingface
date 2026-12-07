// SPDX-License-Identifier: MIT
// Copyright (c) 2026 Chris <goabonga@pm.me>

package e2e

import (
	"os"
	"strings"
	"testing"
)

// The Hub only lets the accounts it gave access to create a kernel: the
// test runs with HF_E2E_KERNEL=1.
func TestE2ERepoResourceKernel(t *testing.T) {
	if os.Getenv("HF_E2E_KERNEL") == "" {
		t.Skip("HF_E2E_KERNEL is not set: the account of the token needs the access to kernels")
	}
	name := uniqueName(t)
	opts := setup(t, "repo_resource_kernel", map[string]any{"name": name})
	apply(t, opts)
	repoID := output(t, opts, "repo_id")
	namespace, _, _ := strings.Cut(repoID, "/")
	expectOutputs(t, opts, map[string]string{
		"id":      "kernel/" + namespace + "/" + name,
		"url":     "https://huggingface.co/kernels/" + namespace + "/" + name,
		"private": "true",
	})

	// Renamed in place: the kernel is not created again.
	opts.Vars = map[string]any{"name": name + "-renamed"}
	terraformApply(t, opts)
	expectNoChange(t, opts)
	expectOutputs(t, opts, map[string]string{"repo_id": namespace + "/" + name + "-renamed"})
}
