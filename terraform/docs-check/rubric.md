- `/mnt/session/outputs/report.md` exists and starts with the provider version
  that was checked, which is the latest one in the provider's `CHANGELOG.md`.
- The report has a result for each of the seven checks: findings, nothing found,
  or why the check could not be done.
- Each finding gives a file and line that exist in the ruleset, and a specific
  change to make.
- Each finding quotes the docs and links to the page. The quote is on that page.
- Each finding is a real mismatch: the ruleset does not already handle it.
- If there are findings, one open GitHub issue titled `Provider docs check` has
  the final report as its body. If there are none, no issue was changed.
