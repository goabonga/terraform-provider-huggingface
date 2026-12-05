// SPDX-License-Identifier: MIT
// Copyright (c) 2026 Chris <goabonga@pm.me>

// Command terraform-provider-huggingface is the huggingface provider for OpenTofu and Terraform, which
// start it as a plugin.
package main

import (
	"context"
	"log"

	"github.com/hashicorp/terraform-plugin-framework/providerserver"

	"github.com/goabonga/terraform-provider-huggingface/internal/provider"
)

func main() {
	opts := providerserver.ServeOpts{
		Address: "registry.terraform.io/goabonga/huggingface",
	}
	if err := providerserver.Serve(context.Background(), provider.New(provider.Version), opts); err != nil {
		log.Fatal(err)
	}
}
