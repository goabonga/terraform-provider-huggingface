// SPDX-License-Identifier: MIT
// Copyright (c) 2026 Chris <goabonga@pm.me>

package e2e

import (
	"os"
	"strconv"
	"testing"
)

// The test sets the monthly spending limit of the inference providers of
// the owner of the token to HF_E2E_SPENDING_LIMIT_CENTS and leaves it
// there: the Hub cannot read the limit, so the test cannot put the
// previous one back. It is skipped without the variable, which is best
// the limit the account has already.
func TestE2EInferenceProviderSettingsResource(t *testing.T) {
	wanted := os.Getenv("HF_E2E_SPENDING_LIMIT_CENTS")
	if wanted == "" {
		t.Skip("HF_E2E_SPENDING_LIMIT_CENTS is not set")
	}
	cents, err := strconv.Atoi(wanted)
	if err != nil {
		t.Fatalf("HF_E2E_SPENDING_LIMIT_CENTS: %v", err)
	}
	opts := setup(t, "inference_provider_settings_resource", map[string]any{"spending_limit_cents": cents})
	apply(t, opts)
	expectOutputs(t, opts, map[string]string{"id": "inference-provider-settings", "spending_limit_cents": wanted})
}
