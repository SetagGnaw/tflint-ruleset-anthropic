Find what is out of date in the TFLint ruleset for the Anthropic Terraform
provider, and report it as a GitHub issue.

## Sources

- `/workspace/tflint-ruleset-anthropic`: the ruleset to check
- `/workspace/terraform-provider-anthropic`: the provider. `docs/` holds its
  Terraform Registry pages, `examples/` has working configurations, and
  `CHANGELOG.md` starts with the latest version.
- `https://platform.claude.com/llms.txt`: the index of the Claude docs. Download
  these pages with `curl`, then any page they link to that you need:
  - every page with `terraform` in its address
  - `managed-agents/environments.md` and `managed-agents/vaults.md`
  - `manage-claude/wif-reference.md`

Use absolute paths in every command. A `cd` or `export` does not carry over to
the next one.

## Checks

1. Each rule in `rules/`, its message, and its page in `docs/rules/` agree with
   the docs: behavior, defaults, requirements, fixes, and links.
2. `rules/write_only_arguments.go` lists every write-only argument.
3. `supersededTypes` in `rules/anthropic_beta_type_superseded.go` lists each
   `anthropic_beta_` type that has an equivalent without `beta_`, unless the
   newer type lacks an argument other than `betas`.
4. `packageManagers` in `rules/anthropic_environment_packages_blocked.go` matches
   the arguments under `config.cloud.packages`.
5. `networkPolicies` in `rules/anthropic_unrestricted_networking.go` covers every
   `unrestricted` argument of a resource.
6. `README.md`, the examples in `docs/rules/`, and `integration/testdata/` are
   valid for the latest provider version. Bad examples are bad on purpose, but
   only in the way that their rule reports.
7. The docs warn about no other costly or insecure mistake that
   `terraform validate` accepts and a new rule could find.

Check each finding against the sources again before you report it.

## Report

Write the report to `/mnt/session/outputs/report.md` in GitHub Markdown:

- Start with the provider version that you checked.
- List the findings, most important first. For each one, give the file and line,
  the change to make, and a short quote from the docs with its link.
- End with the checks that found nothing, and any that you could not do.
- Do not write `@` before a name.

Then post it to `SetagGnaw/tflint-ruleset-anthropic` with the GitHub API. Send
the header `Authorization: Bearer $GITHUB_TOKEN`.

- If there are findings, use the title `Provider docs check`. First look for an
  open issue with that title that `SetagGnaw` created. Update its body if there
  is one, and create an issue if not.
- If there are no findings, do not create or change an issue.
- Change nothing else on GitHub.
