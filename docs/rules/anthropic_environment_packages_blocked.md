# anthropic_environment_packages_blocked

Reports environments that install packages under `limited` networking without
`allow_package_managers = true`.

This rule is enabled by default, with severity `ERROR`.

## Example

```hcl
resource "anthropic_beta_environment" "python" {
  name = "python"
  config = {
    cloud = {
      networking = { limited = { allowed_hosts = ["api.example.com"] } }
      packages   = { pip = ["pandas"] }
    }
  }
}
```

```text
Error: `packages` needs `allow_package_managers = true` under `limited` networking. The API requires it. (anthropic_environment_packages_blocked)
```

## Why

`allow_package_managers` is `false` for a new environment, which blocks the
package registries. The API requires `true` when `packages` is set.
`terraform validate` does not check this.

## How to fix

```hcl
resource "anthropic_beta_environment" "python" {
  name = "python"
  config = {
    cloud = {
      networking = {
        limited = {
          allow_package_managers = true
          allowed_hosts          = ["api.example.com"]
        }
      }
      packages = { pip = ["pandas"] }
    }
  }
}
```

If you removed the argument from an existing environment, the API keeps the old
value. Set it anyway, so that the environment can be created again.

See [`anthropic_beta_environment`](https://registry.terraform.io/providers/anthropics/anthropic/latest/docs/resources/beta_environment).
