# 0015. govulncheck and CodeQL are required to merge

- **Status:** Accepted
- **Date:** 2026-12-18

## Context

[0013](0013-security-baseline.md) left govulncheck and CodeQL out of the
**Protect main** ruleset until they had run cleanly for a while. Every run of
both has passed since then, and there are no open code scanning alerts.

## Decision

The ruleset now also needs:

- the `govulncheck` check to pass;
- CodeQL results with no errors and no security alerts of high severity or
  above. This uses GitHub's code scanning rule instead of the check names,
  which would break when a CodeQL job is renamed.

## Consequences

- A new advisory in a dependency that the code calls blocks every merge until
  it is fixed. Fix it first. Since [0016](0016-provider-aligned-rules.md)
  nobody can bypass the ruleset.
- Renaming the `govulncheck` job means updating the ruleset too.
