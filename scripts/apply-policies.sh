#!/usr/bin/env bash
# SPDX-License-Identifier: MIT
# Copyright (c) 2026 Chris <goabonga@pm.me>
#
# Creates or updates (by name) the GitHub Actions policies defined in
# .github/policies/*.json. Idempotent.
#
# GitHub blocks the pull_request_target event in public repositories unless
# a policy allows it: without the policy of dependabot-rewrite, that
# workflow fails at startup. A policy lists the events its workflows may be
# triggered by, so each one names the workflows it applies to.
#
# Usage: scripts/apply-policies.sh [owner/repo]

set -euo pipefail

repo=${1:-$(gh repo view --json nameWithOwner --jq .nameWithOwner)}
dir="$(dirname "$0")/../.github/policies"
api=(gh api -H "X-GitHub-Api-Version: 2026-03-10")

for file in "$dir"/*.json; do
  name=$(jq -r .name "$file")
  id=$("${api[@]}" --paginate "repos/${repo}/actions/policies" \
    --jq ".policies[] | select(.name == \"${name}\") | .id")
  if [ -n "$id" ]; then
    "${api[@]}" -X PUT "repos/${repo}/actions/policies/${id}" --input "$file" --silent
    echo "updated policy ${name} (${id})"
  else
    "${api[@]}" -X POST "repos/${repo}/actions/policies" --input "$file" --silent
    echo "created policy ${name}"
  fi
done
