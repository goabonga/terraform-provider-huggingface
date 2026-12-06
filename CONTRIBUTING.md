# Contributing to terraform-provider-huggingface

Thanks for taking the time to contribute. This document is the short version
of how to propose a change and what the project expects in return.

## Code of Conduct

Participation in this project is governed by the
[Code of Conduct](CODE_OF_CONDUCT.md). By contributing you agree to abide by
its terms.

## Development setup

You need [Go](https://go.dev/) 1.27 or later, `make`, and
[OpenTofu](https://opentofu.org/) or
[Terraform](https://developer.hashicorp.com/terraform) for the acceptance
tests.

```bash
git clone https://github.com/goabonga/terraform-provider-huggingface.git
cd terraform-provider-huggingface
make build
```

## Quality gates

Before pushing, make sure your code passes the same gates the `ci` workflow
runs:

```bash
make format-check lint test testacc build docs-check
uv tool run multicz validate --strict
```

A change of the provider comes with its unit tests, its acceptance tests
(`TestAcc*`, which the `ci` workflow runs with both OpenTofu and Terraform),
its end-to-end test in `e2e/` (run with `make e2e` and your own `HF_TOKEN`:
the `ci` workflow has no access to the Hub, and the readme lists the
variables of these tests), its example in `examples/` and the documentation
`make docs` generates in `docs/`.

## Commit messages

Commit messages MUST follow
[Conventional Commits](https://www.conventionalcommits.org/). They drive the
version bump and CHANGELOG computed by
[multicz](https://github.com/goabonga/multicz).

| Type | Effect on version | Use it for |
| --- | --- | --- |
| `feat` | minor | new capability |
| `fix` | patch | bug fix |
| `perf` | patch | performance improvement |
| `refactor`, `docs`, `test`, `chore`, `ci`, `build`, `style` | none | maintenance |
| `feat!` / `BREAKING CHANGE:` | major | incompatible change |

Only commits that touch the tracked paths (`main.go`, `internal/**`,
`go.mod`, `go.sum`) trigger a release. Do not append `Co-Authored-By`
trailers. Commits must be signed: add the `resign` label to a pull request
to have its commits re-signed.

## Dependencies

A module is added in the commit that first imports it, with `go get` then
`go mod tidy`, so that `go.mod` and `go.sum` change together. The
development tools (golangci-lint, tfplugindocs, GoReleaser) are the tools of
the separate `tools/go.mod` module and never reach the provider.
Dependabot updates the GitHub Actions, the modules and the tools every
week; the `dependabot-rewrite` workflow turns its commits into signed
Conventional Commits: `ci` for an action, `fix(deps)` for a module compiled
into the provider (patch release) and `chore(deps-dev)` for a module only
used by the tests or for a tool (no release).

## Releasing

Releases are automated. A push to `main` starts a strictly ordered
pipeline: `resign-main` (re-signs unsigned commits), then `ci`, then
`release`, each starting when the previous one completed. The `release`
workflow runs `multicz bump` (signed commit and tag) and creates a draft
GitHub release; it then builds the archives of every platform with
GoReleaser, signs their SHA-256 sums with the GPG key, attaches them with
the registry manifest and publishes the release. This is the layout the
OpenTofu and Terraform registries read. The archives carry a build
provenance attestation, checked with
`gh attestation verify <file> --repo goabonga/terraform-provider-huggingface`. Maintainers do not
bump versions or edit the changelog by hand.

## Repository settings

The workflows need the `GH_PAT`, `GPG_PRIVATE_KEY` and `GPG_PASSPHRASE`
repository secrets. The public part of that GPG key is the one the
registries are given to check the releases of `goabonga/huggingface`. The branch
ruleset of `.github/rulesets/main.json` (signed commits, pull requests,
required checks) is applied with `scripts/apply-rulesets.sh`; the labels
used by the pipelines (`resign`, `dependencies`, `github-actions`, `go`)
are created with `scripts/apply-labels.sh`. GitHub blocks the
`pull_request_target` event in public repositories: the policy of
`.github/policies/dependabot-rewrite.json`, which allows it for the
`dependabot-rewrite` workflow alone, is applied with
`scripts/apply-policies.sh`.

## Reporting bugs and asking for features

Please open a GitHub issue. For security-sensitive reports, follow
[SECURITY.md](SECURITY.md) instead of the public tracker.
