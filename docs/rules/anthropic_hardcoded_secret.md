# anthropic_hardcoded_secret

Reports credentials that are written as plain text.

This rule is enabled by default, with severity `ERROR`.

## Example

```hcl
provider "anthropic" {
  api_key = "example-key"
}
```

```text
Error: `api_key` is hardcoded. Pass it through a variable declared with `ephemeral = true`, or an environment variable. (anthropic_hardcoded_secret)
```

The rule checks:

- `api_key` and `auth_token` in the `provider` block
- The write-only secrets of `anthropic_beta_vault_credential` and
  `anthropic_beta_deployment`
- The `authorization` header in `headers_wo` of a telemetry destination

It does not check the default values of variables, or other headers.

## Why

Anyone who can read the repository can read the secret, including in its Git
history. A saved plan also contains secrets that are written in the
configuration, even in write-only arguments.

## How to fix

Replace the secret at its source first, because the old one is exposed. Then
remove it from the configuration.

For the provider, use a profile or set `ANTHROPIC_API_KEY`. For other arguments,
use an ephemeral variable (Terraform 1.10 or later):

```hcl
variable "mcp_token" {
  type      = string
  ephemeral = true
}

resource "anthropic_beta_vault_credential" "example" {
  vault_id = anthropic_beta_vault.example.id
  auth = {
    static_bearer = {
      token_wo         = var.mcp_token
      token_wo_version = 1
      mcp_server_url   = "https://mcp.example.com/sse"
    }
  }
}
```

See [Security](https://registry.terraform.io/providers/anthropics/anthropic/latest/docs#security) in the provider documentation.
