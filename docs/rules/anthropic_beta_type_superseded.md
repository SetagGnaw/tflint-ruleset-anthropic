# anthropic_beta_type_superseded

Reports beta resources and data sources that have an equivalent type without
`beta_` in its name.

This rule is enabled by default, with severity `NOTICE`.

## Example

```hcl
resource "anthropic_beta_rbac_group" "research" {
  name = "Research"
}
```

```text
Notice: `anthropic_beta_rbac_group` is superseded by `anthropic_rbac_group`. Add a `moved` block when you switch, or Terraform plans to destroy and recreate the resource. (anthropic_beta_type_superseded)
```

## Why

The type without `beta_` is the generally available version. The beta type still
works, so this is a suggestion.

The rule does not report `anthropic_beta_workspace` or its data sources. The
newer type lacks `inference_data_privacy`.

## How to fix

For a resource, change the type and every reference to it. Remove `betas` if the
block sets it, then add a `moved` block (Terraform 1.8 or later):

```hcl
resource "anthropic_rbac_group" "research" {
  name = "Research"
}

moved {
  from = anthropic_beta_rbac_group.research
  to   = anthropic_rbac_group.research
}
```

Check that the plan does not destroy anything before you apply it. A data source
needs only the new type, without `betas`.

See [Move a resource out of beta](https://registry.terraform.io/providers/anthropics/anthropic/latest/docs#move-a-resource-out-of-beta).
