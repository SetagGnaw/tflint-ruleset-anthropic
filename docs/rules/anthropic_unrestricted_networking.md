# anthropic_unrestricted_networking

Reports environments and vault credentials with `unrestricted` networking.

This rule is **disabled by default**, with severity `WARNING`. Some agents, such
as research agents, need open access. To enable it:

```hcl
rule "anthropic_unrestricted_networking" {
  enabled = true
}
```

## Example

```hcl
resource "anthropic_beta_environment" "research" {
  name   = "research"
  config = { cloud = { networking = { unrestricted = {} } } }
}
```

```text
Warning: Networking is `unrestricted`, so the agent can send data to any host. Use `limited` with `allowed_hosts`. (anthropic_unrestricted_networking)
```

## Why

An agent can be tricked by content that it reads. With open networking, it could
then send your data anywhere. For an `environment_variable` credential, the
secret itself could go to any host.

## How to fix

List the hosts that the agent needs:

```hcl
resource "anthropic_beta_environment" "research" {
  name = "research"
  config = {
    cloud = {
      networking = {
        limited = { allowed_hosts = ["api.example.com"] }
      }
    }
  }
}
```

The rule reports only an explicit `unrestricted`. It does not report an
environment that leaves out `networking`.

See [`anthropic_beta_environment`](https://registry.terraform.io/providers/anthropics/anthropic/latest/docs/resources/beta_environment)
and [`anthropic_beta_vault_credential`](https://registry.terraform.io/providers/anthropics/anthropic/latest/docs/resources/beta_vault_credential).
