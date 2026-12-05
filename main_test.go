// SPDX-License-Identifier: MIT
// Copyright (c) 2026 Chris <goabonga@pm.me>

package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// providerSchemas is what `providers schema -json` prints, reduced to what
// the test reads.
type providerSchemas struct {
	Schemas map[string]json.RawMessage `json:"provider_schemas"`
}

// The CLI starts the built provider as a plugin and reads its schema: the
// binary is installed as a development override, as the readme describes.
func TestAccProviderSchema(t *testing.T) {
	if os.Getenv("TF_ACC") == "" {
		t.Skip("acceptance tests are skipped unless TF_ACC is set")
	}
	cli := os.Getenv("TF_ACC_TERRAFORM_PATH")
	if cli == "" {
		t.Fatal("TF_ACC_TERRAFORM_PATH must be the path of tofu or terraform")
	}

	dir := t.TempDir()
	run(t, "", nil, "go", "build", "-o", filepath.Join(dir, "bin", "terraform-provider-huggingface"), ".")
	write(t, filepath.Join(dir, "cli.tfrc"), fmt.Sprintf(`provider_installation {
  dev_overrides {
    "goabonga/huggingface" = %q
  }
  direct {}
}
`, filepath.Join(dir, "bin")))
	write(t, filepath.Join(dir, "main.tf"), `terraform {
  required_providers {
    huggingface = {
      source = "goabonga/huggingface"
    }
  }
}

provider "huggingface" {}
`)

	env := append(os.Environ(), "TF_CLI_CONFIG_FILE="+filepath.Join(dir, "cli.tfrc"))
	out := run(t, dir, env, cli, "providers", "schema", "-json")

	var got providerSchemas
	if err := json.Unmarshal(out, &got); err != nil {
		t.Fatalf("schema: %v\n%s", err, out)
	}
	for address := range got.Schemas {
		if strings.HasSuffix(address, "/goabonga/huggingface") {
			return
		}
	}
	t.Fatalf("no schema for goabonga/huggingface in:\n%s", out)
}

func run(t *testing.T, dir string, env []string, name string, args ...string) []byte {
	t.Helper()
	cmd := exec.Command(name, args...)
	cmd.Dir = dir
	cmd.Env = env
	out, err := cmd.Output()
	if err != nil {
		var exit *exec.ExitError
		if errors.As(err, &exit) {
			t.Fatalf("%s %s: %v\n%s%s", name, strings.Join(args, " "), err, out, exit.Stderr)
		}
		t.Fatalf("%s %s: %v", name, strings.Join(args, " "), err)
	}
	return out
}

func write(t *testing.T, path, text string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(text), 0o600); err != nil {
		t.Fatal(err)
	}
}
