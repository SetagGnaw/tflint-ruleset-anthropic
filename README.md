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

  signing_key = <<-KEY
-----BEGIN PGP PUBLIC KEY BLOCK-----

mQINBGs1hoEBEAC6+tT3nMdHZVUKGQK3TY51a4ihI4cGyqp68wI722yVodhZrk/0
V3rJRNjiqci9Btde4uLzuFkuXGOFFvBBEGO4tn51ZLo+umXL4FZ6QfzQ2e7UB8hx
0zx3GwpJAfPr48barvYBqMs8mHfkfmUl/NVBgHYVVIhmNQCh2O0dkEVhFz9E3VDR
BZbIbdUATEK6I2OQNYJM+Yw6iE4VY6M6TQvPRm41oGcmtMW1WIMiGdoQ+1lidXNS
SkozQyJfcs6B/YLDgV1LJGO+YY6/X9fxoprcSlZ6wDRUw8Frm46+mKJ7yV9AKS1k
qojumu44fxygXancHjztc01IEnM9TMWRamW11Qyv5pZhAQIitP5iCvgtVK45fw2H
SMGyzON/krZOLBiUqfAwaEVubGCyXvHKXYKPfQS32NHg6msS9e0LAk0vQPjN4xvT
XPxQELulCQf+s8mCn7d5DdAodEXLGnIBhvzBIhVWxGX2P9L9U+xfAi1PmsoGRr06
x6ikhm2nGxIrw0tLwdU9NMoDEwumEh3hNKvBhE4i7SFOLN2ZYvaKuSPpR9pKsWNH
YeYNZRbt4ADFHANlQdIbz+huu3SAGlJOvUAW0q7KCQvhcfwhEQ77q1XWUh8EZknp
Fjus2mHiVoBZ1VA6mq5xPNmrTqmZCfqJZUbNwt/XHdQN+Z9zqhB75L4orwARAQAB
tCF0ZmxpbnQtcnVsZXNldC1hbnRocm9waWMgcmVsZWFzZXOJAlEEEwEIADsWIQQ4
QRz4QwG/mu5kkeAMwEUc/ajnjQUCazWGgQIbAwULCQgHAgIiAgYVCgkICwIEFgID
AQIeBwIXgAAKCRAMwEUc/ajnjR7tD/9jpFgy8ETY26MwMEy1EXqQmrNK8GqxhTvS
I4LDkf+n2G+fERej7UaYPFZQ9wZXZazJn1n9jFRpIxlYFh4NpojJh5zwPI4E09Zy
37vcFLFEKOfJ2GqpovZiydyk0kvz7NWbFcWA41Rh/0dXCe3usSMspnE9ki/2lbj0
vKXn1teUMCxQYgchZ7wE3iEDG337PCYzFOZPd2a1gBHqwYtd/GXtRbZzDOD29L/T
QnIJY2WpU6FUAlUd7S/X2UbXhENLNa3xtjH8V29OE0agmafyGB6UKgxxiJQe/xbm
BS0DZITxJ8M79kiy6vfXCJYZSOpqD+UrTvSEWivPVV38n2SJyFuxI5IRCS593O/M
VaNw9HcIgnFQ1Er+Mp8b1dDsZpbNENtcYL2ytgVRynN0Z7NOYG4oMDxRz25Ewb3i
dxZr4+pXstV1a18ftLauSGTRz1DZsI82fWPzAAi+M9BwFoUsF+ddBlNSULWb/dbf
4qpo01buvxDnVvl598bmbyZNqArwUodQCMc8jT33JBt8vPWC6gdXhhlD8sFkgHfB
g5+qMHB5y6t+z04SmB+oKMWWxAzk0mIpeTICzKlllNevlWYOrVA3fVUIcTqLK+Yd
WqmPxTaEe1eOR+rsmQdRUaoIy5tt63bchwgGAxdAL+mae+pII8gXvYcR94rj9+ja
xwWJ7O9QwA==
=XFmt
-----END PGP PUBLIC KEY BLOCK-----
  KEY
}
```

Use the latest version from the
[releases page](https://github.com/SetagGnaw/tflint-ruleset-anthropic/releases).
With `signing_key`, TFLint checks that the release was signed with
[this project's key](docs/signing-key.asc).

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
