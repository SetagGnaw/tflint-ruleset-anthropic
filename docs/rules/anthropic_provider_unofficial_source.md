# anthropic_provider_unofficial_source

Reports an Anthropic provider whose source address is not
`anthropics/anthropic`.

This rule is enabled by default, with severity `WARNING`.

## Example

```hcl
terraform {
  required_providers {
    anthropic = {
      source = "example/anthropic"
    }
  }
}
```

```text
Warning: `example/anthropic` is not the official Anthropic provider, and could read your Anthropic credentials. The official source is `anthropics/anthropic`. (anthropic_provider_unofficial_source)
```

The rule also reports an `anthropic` entry without a `source`. Terraform then
looks for `hashicorp/anthropic`.

## Why

A provider runs with access to your Anthropic credentials.
`anthropics/anthropic` is the only official address.

The rule accepts any hostname, so a mirror such as
`registry.example.com/anthropics/anthropic` passes.

## How to fix

```hcl
terraform {
  required_providers {
    anthropic = {
      source  = "anthropics/anthropic"
      version = "~> 0.5.1"
    }
  }
}
```

If you use a community provider on purpose, turn this rule off.

See [Installation](https://registry.terraform.io/providers/anthropics/anthropic/latest/docs#installation) in the provider documentation.
