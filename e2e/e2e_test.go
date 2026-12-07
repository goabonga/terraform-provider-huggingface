// SPDX-License-Identifier: MIT
// Copyright (c) 2026 Chris <goabonga@pm.me>

// Package e2e runs the built provider against the real Hub with terratest.
// Every test applies one configuration of testdata/, checks its outputs,
// checks that a second plan is empty and destroys what it created.
package e2e

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/gruntwork-io/terratest/modules/terraform"
)

// setup copies the configuration testdata/<fixture> to a temporary folder
// and returns the options that run it with the provider of bin/. The test
// is skipped without HF_TOKEN.
func setup(t *testing.T, fixture string, vars map[string]any) *terraform.Options {
	t.Helper()
	if os.Getenv("HF_TOKEN") == "" {
		t.Skip("HF_TOKEN is not set")
	}
	bin, err := filepath.Abs(filepath.Join("..", "bin"))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(bin, "terraform-provider-huggingface")); err != nil {
		t.Fatalf("the provider is not built (make build): %v", err)
	}
	cli := os.Getenv("TF")
	if cli == "" {
		for _, name := range []string{"tofu", "terraform"} {
			if found, err := exec.LookPath(name); err == nil {
				cli = found
				break
			}
		}
	}
	if cli == "" {
		t.Fatal("tofu or terraform is required (TF=path)")
	}
	dir := t.TempDir()
	if err := os.CopyFS(dir, os.DirFS(filepath.Join("testdata", fixture))); err != nil {
		t.Fatal(err)
	}
	// A development override: the CLI runs the binary of bin/ and needs no
	// init, the provider being the only one of the configurations.
	rc := filepath.Join(t.TempDir(), "cli.tfrc")
	config := "provider_installation {\n  dev_overrides {\n    \"goabonga/huggingface\" = \"" + bin + "\"\n  }\n  direct {}\n}\n"
	if err := os.WriteFile(rc, []byte(config), 0o600); err != nil {
		t.Fatal(err)
	}
	return terraform.WithDefaultRetryableErrors(t, &terraform.Options{
		TerraformBinary: cli,
		TerraformDir:    dir,
		Vars:            vars,
		EnvVars:         map[string]string{"TF_CLI_CONFIG_FILE": rc},
		NoColor:         true,
	})
}

// apply applies the configuration, registers its destruction and checks
// that the provider reads back what it wrote: a second plan is empty.
func apply(t *testing.T, opts *terraform.Options) {
	t.Helper()
	// The context of the test is done when its cleanups run.
	t.Cleanup(func() { terraform.DestroyContext(t, context.Background(), opts) })
	terraform.ApplyContext(t, t.Context(), opts)
	expectNoChange(t, opts)
}

// applyInPlace applies new values of the variables and checks that they
// update one resource without creating or destroying anything.
func applyInPlace(t *testing.T, opts *terraform.Options) {
	t.Helper()
	plan := terraformPlan(t, opts)
	if !strings.Contains(plan, "0 to add, 1 to change, 0 to destroy") {
		t.Errorf("the change is not an update in place:\n%s", plan)
	}
	terraformApply(t, opts)
	expectNoChange(t, opts)
}

// terraformPlan returns the plan of the configuration as the CLI prints it.
func terraformPlan(t *testing.T, opts *terraform.Options) string {
	t.Helper()
	return terraform.PlanContext(t, t.Context(), opts)
}

// terraformApply applies the configuration.
func terraformApply(t *testing.T, opts *terraform.Options) {
	t.Helper()
	terraform.ApplyContext(t, t.Context(), opts)
}

// output reads an output of the configuration.
func output(t *testing.T, opts *terraform.Options, name string) string {
	t.Helper()
	return terraform.OutputContext(t, t.Context(), opts, name)
}

// outputNames lists the outputs of the configuration that have a value.
func outputNames(t *testing.T, opts *terraform.Options) []string {
	t.Helper()
	all := terraform.OutputAllContext(t, t.Context(), opts)
	return slices.Collect(maps.Keys(all))
}

// expectNoChange fails when a plan of the configuration has changes.
func expectNoChange(t *testing.T, opts *terraform.Options) {
	t.Helper()
	if code := terraform.PlanExitCodeContext(t, t.Context(), opts); code != 0 {
		t.Errorf("the plan after the apply is not empty (exit code %d)", code)
	}
}

// expectOutputs compares outputs of the configuration with what is wanted.
func expectOutputs(t *testing.T, opts *terraform.Options, want map[string]string) {
	t.Helper()
	for name, value := range want {
		if got := output(t, opts, name); got != value {
			t.Errorf("output %s: got %q, want %q", name, got, value)
		}
	}
}

// uniqueName returns the name of a repository no other run uses.
func uniqueName(t *testing.T) string {
	t.Helper()
	raw := make([]byte, 4)
	if _, err := rand.Read(raw); err != nil {
		t.Fatal(err)
	}
	return "tf-e2e-" + hex.EncodeToString(raw)
}
