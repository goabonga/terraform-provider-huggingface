#!/usr/bin/env bash
# SPDX-License-Identifier: MIT
# Copyright (c) 2026 Chris <goabonga@pm.me>
#
# Re-authors and re-signs a Dependabot commit as a Conventional Commit whose
# type says what the update affects:
#   - GitHub Actions                      -> ci               (not shipped)
#   - modules compiled into the provider  -> fix(deps)        (patch release)
#   - tests and development tools only    -> chore(deps-dev)  (no release)
#
# The modules compiled into the provider are those of the packages its
# main package imports: a module only used by the tests, or by the tools of
# tools/go.mod, is not shipped.
#
# Commands:
#   rewrite-dependabot-commit.sh          amend HEAD (run by `git rebase --exec`)
#   rewrite-dependabot-commit.sh title R  print the pull request title for the
#                                         commit range R (needs $PR_TITLE)

set -euo pipefail
shopt -s inherit_errexit

leading_type='^[a-z]+(\([^)]+\))?!?:[[:space:]]*'

# Modules compiled into the provider at commit $1, with their versions.
shipped() {
  local dir
  dir=$(mktemp -d)
  git worktree add --quiet --detach "$dir" "$1" >&2
  (cd "$dir" && go list -deps -f '{{with .Module}}{{.Path}} {{.Version}}{{end}}' . | sort -u)
  git worktree remove --force "$dir" >&2
}

# Conventional Commit prefix of commit $1.
prefix_of() {
  local files before after
  files=$(git show --name-only --pretty='' "$1")
  if grep -q '^\.github/workflows/' <<<"$files"; then
    echo "ci"
    return
  fi
  if grep -q -E '^go\.(mod|sum)$' <<<"$files"; then
    before=$(shipped "$1~1")
    after=$(shipped "$1")
    if [ "$before" != "$after" ]; then
      echo "fix(deps)"
      return
    fi
  fi
  echo "chore(deps-dev)"
}

if [ "${1:-}" = "title" ]; then
  range=${2:?commit range}
  mapfile -t subjects < <(git log --reverse --pretty=%s "$range")
  if [ "${#subjects[@]}" -eq 1 ]; then
    echo "${subjects[0]}"
  else
    # Several commits: the most significant type of the range.
    prefix="chore(deps-dev)"
    for sha in $(git rev-list "$range"); do
      case "$(git log -1 --pretty=%s "$sha")" in
        "fix(deps): "*) prefix="fix(deps)" ;;
        "ci: "*) if [ "$prefix" != "fix(deps)" ]; then prefix="ci"; fi ;;
      esac
    done
    echo "${prefix}: $(sed -E "s/${leading_type}//" <<<"${PR_TITLE:?PR_TITLE}")"
  fi
  exit 0
fi

subject=$(git log -1 --pretty=%s HEAD | sed -E "s/${leading_type}//")
body=$(git log -1 --pretty=%b HEAD | grep -viE '^co-authored-by:' || true)
prefix=$(prefix_of HEAD)
message="${prefix}: ${subject}"
if [ -n "$(tr -d '[:space:]' <<<"$body")" ]; then
  message="${message}"$'\n\n'"${body}"
fi
git commit --amend --reset-author -m "$message" --quiet
