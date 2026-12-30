# TFLint Ruleset for Anthropic

[![CI](https://github.com/SetagGnaw/tflint-ruleset-anthropic/actions/workflows/ci.yml/badge.svg?branch=main)](https://github.com/SetagGnaw/tflint-ruleset-anthropic/actions/workflows/ci.yml)
[![License: MPL 2.0](https://img.shields.io/badge/License-MPL_2.0-blue.svg)](LICENSE)

A [TFLint](https://github.com/terraform-linters/tflint) plugin for the
[Anthropic Terraform provider](https://github.com/anthropics/terraform-provider-anthropic).
It finds mistakes that `terraform validate` accepts, such as hardcoded secrets
and settings that the API refuses. It needs no Anthropic credentials.

> [!NOTE]
> This is a community project. It is not made, endorsed, or supported by
> Anthropic.

## Requirements

- TFLint v0.46 or later
- Go 1.26 or later, only to build from source

## Installation

Add the plugin to `.tflint.hcl`, then run `tflint --init`:

```hcl
plugin "anthropic" {
  enabled = true
  version = "0.1.0"
  source  = "github.com/SetagGnaw/tflint-ruleset-anthropic"
}
```

Use the latest version from the
[releases page](https://github.com/SetagGnaw/tflint-ruleset-anthropic/releases).
If there is no release yet, [build from source](#building-from-source).

## Rules

| Name | Description | Severity | Enabled |
| --- | --- | --- | --- |
| [anthropic_beta_type_superseded](docs/rules/anthropic_beta_type_superseded.md) | Beta types that have an equivalent type without `beta_` | NOTICE | ✔ |
| [anthropic_environment_packages_blocked](docs/rules/anthropic_environment_packages_blocked.md) | Environments that install packages but block the package registries | ERROR | ✔ |
| [anthropic_federation_rule_missing_condition](docs/rules/anthropic_federation_rule_missing_condition.md) | Federation rules that do not restrict the external identity | ERROR | ✔ |
| [anthropic_hardcoded_secret](docs/rules/anthropic_hardcoded_secret.md) | Credentials written as plain text | ERROR | ✔ |
| [anthropic_provider_unofficial_source](docs/rules/anthropic_provider_unofficial_source.md) | Anthropic providers from an unofficial source address | WARNING | ✔ |
| [anthropic_unrestricted_networking](docs/rules/anthropic_unrestricted_networking.md) | Environments and vault credentials that can reach any host | WARNING | |
| [anthropic_write_only_version_missing](docs/rules/anthropic_write_only_version_missing.md) | Write-only arguments without their `_version` companion | WARNING | ✔ |

To turn a rule on or off, add a `rule` block to `.tflint.hcl`:

```hcl
rule "anthropic_unrestricted_networking" {
  enabled = true
}
```

## Building from source

`make install` builds the plugin and copies it to `~/.tflint.d/plugins`:

```sh
git clone \
  https://github.com/SetagGnaw/tflint-ruleset-anthropic.git
cd tflint-ruleset-anthropic
make install
```

Then enable it in `.tflint.hcl`, without `version` or `source`:

```hcl
plugin "anthropic" {
  enabled = true
}
```

## Contributing

Contributions are welcome, from typo fixes to new rules. Start with
[CONTRIBUTING.md](CONTRIBUTING.md), or
[suggest a rule](https://github.com/SetagGnaw/tflint-ruleset-anthropic/issues/new?template=rule_request.yml).

## License

[Mozilla Public License 2.0](LICENSE)
