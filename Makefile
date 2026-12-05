# SPDX-License-Identifier: MIT
# Copyright (c) 2026 Chris <goabonga@pm.me>

GO ?= go

.PHONY: help build test
.DEFAULT_GOAL := help

help: ## Show the targets.
	@awk 'BEGIN {FS = ":.*## "} /^[a-zA-Z_-]+:.*## / {printf "  %-14s %s\n", $$1, $$2}' $(MAKEFILE_LIST)

build: ## Build the provider into bin/terraform-provider-huggingface.
	$(GO) build -trimpath -o bin/terraform-provider-huggingface .

test: ## Run the unit tests.
	$(GO) test -race -count=1 ./...
