# anthropic_federation_rule_missing_condition

Reports federation rules whose `match` does not restrict which external
identities can get a token.

This rule is enabled by default, with severity `ERROR`.

## Example

```hcl
resource "anthropic_federation_rule" "deploy" {
  issuer_id    = anthropic_federation_issuer.github.id
  name         = "deploy"
  oauth_scope  = "workspace:developer"
  workspace_id = anthropic_workspace.production.id
  match        = { subject_prefix = "*" }
  target = {
    service_account = {
      service_account_id = anthropic_service_account.deploy.id
    }
  }
}
```

```text
Error: `match` does not restrict the external identity. Set `subject_prefix` to more than a wildcard, `claims` to more than `iss`, or `condition` to an expression that is not always true. (anthropic_federation_rule_missing_condition)
```

## Why

A shared issuer, such as GitHub Actions, signs tokens for everyone who uses it.
A rule needs at least one condition that identifies your own workload.

These do not count:

- `audience` on its own
- A `subject_prefix` that is only a wildcard
- `claims` with only `iss`, which repeats the issuer
- A `condition` of `true`

`terraform validate` accepts all of them.

## How to fix

Match a claim that only your workload has:

```hcl
match = {
  claims = {
    repository_id = "123456789"
    ref           = "refs/heads/main"
  }
}
```

See [`anthropic_federation_rule`](https://registry.terraform.io/providers/anthropics/anthropic/latest/docs/resources/federation_rule).
