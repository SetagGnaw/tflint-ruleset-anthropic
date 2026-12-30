# anthropic_provider_unofficial_source

Reports an Anthropic provider whose source address is not the official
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

The rule accepts these sources:

- `anthropics/anthropic`
- `registry.terraform.io/anthropics/anthropic`
- `registry.opentofu.org/anthropics/anthropic`

Any other hostname is reported, such as
`registry.example.com/anthropics/anthropic`. That address points to a different
registry, which could serve a different provider under the same name.

A [provider mirror](https://developer.hashicorp.com/terraform/cli/config/config-file#provider-installation)
does not need another source. You set it in the Terraform CLI configuration, and
`source` stays `anthropics/anthropic`.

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

If you trust a private registry that hosts the official provider, ignore the
rule on that line:

```hcl
terraform {
  required_providers {
    anthropic = {
      # tflint-ignore: anthropic_provider_unofficial_source
      source  = "registry.example.com/anthropics/anthropic"
      version = "~> 0.5.1"
    }
  }
}
```

See [Installation](https://registry.terraform.io/providers/anthropics/anthropic/latest/docs#installation) in the provider documentation.
