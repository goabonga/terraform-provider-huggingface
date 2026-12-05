# terraform-provider-huggingface

OpenTofu and Terraform provider for the Hugging Face Hub.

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
```

The unit tests need neither a CLI nor the network.

The acceptance tests (`TestAcc*`) run the provider under a real CLI:
OpenTofu when `tofu` is installed, Terraform otherwise.
`make testacc TF=/path/to/terraform` picks another one. They only run
when `TF_ACC` is set, which `make testacc` does.

## Code quality

```bash
make format-check   # gofmt and goimports, without modifying files
make lint           # golangci-lint, go mod tidy -diff
make format         # apply gofmt and goimports
```

The tools are pinned in `tools/go.mod` and built by `go tool` the first
time they run: there is nothing else to install.
