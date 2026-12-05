# SPDX-License-Identifier: MIT
# Copyright (c) 2026 Chris <goabonga@pm.me>

GO ?= go
# CLI that runs the acceptance tests: OpenTofu when it is installed,
# Terraform otherwise.
TF ?= $(shell command -v tofu || command -v terraform)
ACC_ENV = TF_ACC=1 TF_ACC_TERRAFORM_PATH=$(TF)
# terraform-plugin-testing looks for the provider at the address the CLI
# gives it: the one of the OpenTofu registry under tofu.
ifeq ($(notdir $(TF)),tofu)
ACC_ENV += TF_ACC_PROVIDER_HOST=registry.opentofu.org TF_ACC_PROVIDER_NAMESPACE=hashicorp
endif
# The development tools are pinned in tools/go.mod.
TOOL = $(GO) tool -modfile=$(CURDIR)/tools/go.mod

.PHONY: help build test testacc e2e format format-check lint docs docs-check snapshot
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

e2e: build ## Run the end-to-end tests against the Hub (HF_TOKEN, TF=path).
	@test -n "$(TF)" || { echo "tofu or terraform is required (TF=path)"; exit 1; }
	@test -n "$$HF_TOKEN" || { echo "HF_TOKEN is required: the tests create and delete repositories of its owner"; exit 1; }
	cd e2e && TF=$(TF) $(GO) test -count=1 -timeout 30m -v ./...

format: ## Format the sources with gofmt and goimports.
	$(TOOL) golangci-lint fmt

format-check: ## Check the formatting without modifying files.
	$(TOOL) golangci-lint fmt --diff

lint: ## Analyse the sources with golangci-lint and check that go.mod is tidy.
	$(TOOL) golangci-lint run
	$(GO) mod tidy -diff
	cd e2e && $(TOOL) golangci-lint run && $(GO) mod tidy -diff

docs: ## Generate docs/ from the schema and examples/ with tfplugindocs.
	$(TOOL) tfplugindocs generate --provider-name huggingface

docs-check: docs ## Check that docs/ is what make docs generates.
	@test -z "$$(git status --porcelain -- docs examples)" || { git status --short -- docs examples; git diff -- docs examples; exit 1; }

snapshot: ## Build the release archives of every platform into dist/.
	$(TOOL) goreleaser release --snapshot --clean
