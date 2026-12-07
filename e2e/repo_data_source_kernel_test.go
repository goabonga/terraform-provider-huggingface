// SPDX-License-Identifier: MIT
// Copyright (c) 2026 Chris <goabonga@pm.me>

package e2e

import "testing"

// A kernel is read as any repository, with its branches and its files.
func TestE2ERepoDataSourceKernel(t *testing.T) {
	opts := setup(t, "repo_data_source_kernel", nil)
	apply(t, opts)
	expectOutputs(t, opts, map[string]string{
		"id":         "kernel/kernels-community/flash-attn3",
		"url":        "https://huggingface.co/kernels/kernels-community/flash-attn3",
		"private":    "false",
		"has_commit": "true",
		"has_readme": "true",
	})
}
