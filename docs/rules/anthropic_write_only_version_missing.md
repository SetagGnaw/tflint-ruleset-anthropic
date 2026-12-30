# anthropic_write_only_version_missing

Reports write-only arguments that are set without their `_version` companion.

This rule is enabled by default, with severity `WARNING`.

## Example

```hcl
resource "anthropic_telemetry_destination" "collector" {
  endpoint_url = "https://gateway.example.com"
  workspaces   = { all = {} }
  headers_wo   = { authorization = var.collector_token }
}
```

```text
Warning: `headers_wo` is set without `headers_wo_version`. Terraform cannot detect a new value, so it does not send a rotated secret. (anthropic_write_only_version_missing)
```

## Why

Terraform never stores a write-only argument, so it cannot see that the value
changed. After you rotate a secret, the plan shows no changes and the old secret
stays in place.

## How to fix

Set the companion to any number. Change it each time the secret changes:

```hcl
resource "anthropic_telemetry_destination" "collector" {
  endpoint_url       = "https://gateway.example.com"
  workspaces         = { all = {} }
  headers_wo         = { authorization = var.collector_token }
  headers_wo_version = 1
}
```

See [Write-only arguments](https://developer.hashicorp.com/terraform/language/resources/ephemeral#write-only-arguments) in the Terraform documentation.
