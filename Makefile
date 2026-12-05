# SPDX-License-Identifier: MIT
# Copyright (c) 2026 Chris <goabonga@pm.me>

GO ?= go
# CLI that runs the acceptance tests: OpenTofu when it is installed,
# Terraform otherwise.
TF ?= $(shell command -v tofu || command -v terraform)
ACC_ENV = TF_ACC=1 TF_ACC_TERRAFORM_PATH=$(TF)

.PHONY: help build test testacc
.DEFAULT_GOAL := help

help: ## Show the targets.
	@awk 'BEGIN {FS = ":.*## "} /^[a-zA-Z_-]+:.*## / {printf "  %-14s %s\n", $$1, $$2}' $(MAKEFILE_LIST)

build: ## Build the provider into bin/terraform-provider-huggingface.
	$(GO) build -trimpath -o bin/terraform-provider-huggingface .

test: ## Run the unit tests.
	$(GO) test -race -count=1 ./...

testacc: ## Run the acceptance tests with OpenTofu or Terraform (TF=path).
	@test -n "$(TF)" || { echo "tofu or terraform is required (TF=path)"; exit 1; }
	$(ACC_ENV) $(GO) test -count=1 -timeout 30m -run '^TestAcc' -v ./...
