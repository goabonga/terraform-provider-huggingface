# terraform-provider-huggingface

[![ci](https://github.com/goabonga/terraform-provider-huggingface/actions/workflows/ci.yml/badge.svg)](https://github.com/goabonga/terraform-provider-huggingface/actions/workflows/ci.yml)
[![Release](https://img.shields.io/github/v/release/goabonga/terraform-provider-huggingface)](https://github.com/goabonga/terraform-provider-huggingface/releases)
[![License: MIT](https://img.shields.io/badge/license-MIT-blue.svg)](LICENSE)

OpenTofu and Terraform provider for the Hugging Face Hub.

## Configuration

```hcl
provider "huggingface" {
  token = var.huggingface_token
}
```

| Attribute | Environment variable | Description |
| --- | --- | --- |
| `token` | `HF_TOKEN` | Access token of the Hugging Face Hub. |
| `endpoint` | `HF_ENDPOINT` | Address of the Hub; `https://huggingface.co` by default. |

An attribute left out of the configuration takes the value of its
environment variable. See [docs/index.md](docs/index.md).

## Resources

- [`huggingface_repo`](docs/resources/repo.md): a model, a dataset or a
  Space, with its visibility; renamed and transferred in place.
- [`huggingface_space_variable`](docs/resources/space_variable.md): a
  public environment variable of a Space.
- [`huggingface_space_secret`](docs/resources/space_secret.md): a secret
  environment variable of a Space; its value is kept in the state.
- [`huggingface_space_hardware`](docs/resources/space_hardware.md): the
  hardware a Space runs on and its sleep time.
- [`huggingface_webhook`](docs/resources/webhook.md): an address the Hub
  calls when something changes in what it watches.
- [`huggingface_collection`](docs/resources/collection.md): a collection of
  models, datasets, Spaces and papers on the page of a user or of an
  organization.
- [`huggingface_collection_item`](docs/resources/collection_item.md):
  something a collection holds, with its note.
- [`huggingface_repo_branch`](docs/resources/repo_branch.md): a branch of a
  repository.
- [`huggingface_repo_tag`](docs/resources/repo_tag.md): a tag of a
  repository: a name for one of its revisions.
- [`huggingface_repo_file`](docs/resources/repo_file.md): a text file of a
  branch of a repository; every change of its content is a commit.
-
  [`huggingface_repo_trusted_publisher`](docs/resources/repo_trusted_publisher.md):
  an OIDC issuer, such as GitHub Actions, whose tokens are exchanged for a
  short-lived token of a repository.
- [`huggingface_bucket`](docs/resources/bucket.md): a storage bucket of the
  Hub, its visibility and its description.
- [`huggingface_scheduled_job`](docs/resources/scheduled_job.md): a job the
  Hub runs on a CRON schedule, from a Docker image or a Space.
- [`huggingface_resource_group`](docs/resources/resource_group.md): a
  resource group of an organization (Team or Enterprise plan).
-
  [`huggingface_resource_group_member`](docs/resources/resource_group_member.md):
  a member of a resource group and its role in the group.
-
  [`huggingface_organization_member`](docs/resources/organization_member.md):
  the role of a member of an organization (paid plan).
- [`huggingface_service_account`](docs/resources/service_account.md): a
  service account of an organization, for pipelines and applications.
-
  [`huggingface_service_account_token`](docs/resources/service_account_token.md):
  an access token of a service account; its secret is kept in the state.
-
  [`huggingface_organization_network_security`](docs/resources/organization_network_security.md):
  the network security settings of an organization (Enterprise plan).

## Data sources

- [`huggingface_whoami`](docs/data-sources/whoami.md): the owner of the
  access token, its organizations and the role of the token.
- [`huggingface_repo`](docs/data-sources/repo.md): a model, a dataset or a
  Space that exists already.
- [`huggingface_space_variable`](docs/data-sources/space_variable.md): a
  variable of a Space that exists already.
- [`huggingface_space_hardware`](docs/data-sources/space_hardware.md): the
  hardware and the sleep time of a Space that exists already.
- [`huggingface_webhook`](docs/data-sources/webhook.md): a webhook that
  exists already.
- [`huggingface_collection`](docs/data-sources/collection.md): a collection
  that exists already, with what it holds.
- [`huggingface_collection_item`](docs/data-sources/collection_item.md):
  something a collection holds already.
- [`huggingface_repo_branch`](docs/data-sources/repo_branch.md): a branch of
  a repository that exists already, with the commit it is at.
- [`huggingface_repo_tag`](docs/data-sources/repo_tag.md): a tag of a
  repository that exists already.
- [`huggingface_repo_file`](docs/data-sources/repo_file.md): a text file of
  a repository that exists already, at a branch, a tag or a commit.
-
  [`huggingface_repo_trusted_publisher`](docs/data-sources/repo_trusted_publisher.md):
  a trusted publisher of a repository that exists already.
- [`huggingface_bucket`](docs/data-sources/bucket.md): a storage bucket of
  the Hub that exists already.
- [`huggingface_scheduled_job`](docs/data-sources/scheduled_job.md): a
  scheduled job of the Hub that exists already.
- [`huggingface_resource_group`](docs/data-sources/resource_group.md): a
  resource group of an organization that exists already.
-
  [`huggingface_resource_group_member`](docs/data-sources/resource_group_member.md):
  a member of a resource group that is in it already.
-
  [`huggingface_organization_member`](docs/data-sources/organization_member.md):
  a member of an organization and its role.
- [`huggingface_service_account`](docs/data-sources/service_account.md): a
  service account of an organization that exists already.
-
  [`huggingface_organization_network_security`](docs/data-sources/organization_network_security.md):
  the network security settings of an organization.

## Development

Requires [Go](https://go.dev/) 1.27 or later and `make`.

```bash
make build   # bin/terraform-provider-huggingface
```

`make help` lists the targets.

To run the build with [OpenTofu](https://opentofu.org/) or
[Terraform](https://developer.hashicorp.com/terraform), declare it as a
development override in the configuration file of the CLI (`~/.tofurc`
for OpenTofu, `~/.terraformrc` for Terraform):

```hcl
provider_installation {
  dev_overrides {
    "goabonga/huggingface" = "/path/to/terraform-provider-huggingface/bin"
  }
  direct {}
}
```

A configuration that requires `goabonga/huggingface` then uses the build:
`tofu plan` and `terraform plan` run it without `init`.

## Tests

```bash
make test      # unit tests
make testacc   # acceptance tests
make e2e       # end-to-end tests against the Hub
```

The unit tests need neither a CLI nor the network.

The acceptance tests (`TestAcc*`) run the provider under a real CLI:
OpenTofu when `tofu` is installed, Terraform otherwise.
`make testacc TF=/path/to/terraform` picks another one. They only run
when `TF_ACC` is set, which `make testacc` does.

The end-to-end tests (`e2e/`, with
[terratest](https://terratest.gruntwork.io/)) run the built provider against
the real Hub, under the same CLI as the acceptance tests. They only run on
your machine: the `ci` workflow has no access to the Hub. One of them runs
alone with `make build`, then `go test -count=1 -v -run
TestE2EWhoamiDataSource ./...` in `e2e/`.

| Variable | What it is for |
| --- | --- |
| `HF_TOKEN` | Access token with the write role, of the account the tests work in. Required. |
| `TF` | Path of the CLI: `make e2e TF=/path/to/terraform`. |
| `HF_E2E_ORG` | Name of an organization the token administers, with a Team or Enterprise plan. The tests of the resources of an organization are skipped without it. |
| `HF_E2E_ORG_MEMBER` | Name of a member of `HF_E2E_ORG` other than the owner of the token. The tests of the members of a resource group and of an organization are skipped without it. |
| `HF_E2E_ORG_MEMBER_ROLE` | Role `HF_E2E_ORG_MEMBER` has in the organization: the test of `huggingface_organization_member` sets that same role, so that nothing changes. It is skipped without it. |
| `HF_E2E_NETWORK_SECURITY` | `1` runs the tests of the network security settings of `HF_E2E_ORG`, which need an Enterprise plan. They write the settings of the whole organization and turn every one of them off in the end, whatever they were before. |

They work in the namespace of the token and delete what they create:

- private repositories named `tf-e2e-*`;
- Spaces among them: the Hub lets an account create 20 Spaces a day, and the
  tests that create one fail once that quota is spent;
- no paid hardware: a Space stays on `cpu-basic`;
- webhooks that send to `https://example.com/tf-e2e`;
- private collections named `tf-e2e-*`;
- private buckets named `tf-e2e-*`;
- a scheduled job on `cpu-basic` that never runs: it is suspended;
- resource groups named `tf-e2e-*` in `HF_E2E_ORG`;
- service accounts named `tf-e2e-*` in `HF_E2E_ORG`, and their tokens.

## Code quality

```bash
make format-check   # gofmt and goimports, without modifying files
make lint           # golangci-lint, go mod tidy -diff
make format         # apply gofmt and goimports
```

The tools are pinned in `tools/go.mod` and built by `go tool` the first
time they run: there is nothing else to install.

## Documentation

`docs/` is the documentation the registries publish. It is generated by
[tfplugindocs](https://github.com/hashicorp/terraform-plugin-docs) from
the schema of the provider and from `examples/`: never edit it by hand.

```bash
make docs         # generate docs/
make docs-check   # fail when docs/ is out of date
```

tfplugindocs reads the schema with the `terraform` of the `PATH`, and
downloads the latest Terraform into a temporary folder when there is
none.

## Release archives

```bash
make snapshot   # dist/: one zip per platform and their SHA-256 sums
```

[GoReleaser](https://goreleaser.com/) builds what a release ships, for
the current commit and without publishing anything.

## Contributing

See [CONTRIBUTING.md](CONTRIBUTING.md).

## License

[MIT](LICENSE)
