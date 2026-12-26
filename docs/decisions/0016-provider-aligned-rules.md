# 0016. Same repository rules as the Terraform provider

- **Status:** Accepted
- **Date:** 2026-12-26

## Context

The Terraform provider that uses this library went public with stricter
repository rules than [0013](0013-security-baseline.md) set here. The owner
wants both repositories to follow the same rules.

## Decision

- **Protect main** has no bypass: repository admins merge through pull
  requests with green CI like everyone else.
- Workflows pin every action to a full commit SHA, with the version in a
  comment, and the repository only runs actions pinned that way. Dependabot
  updates the SHA and the comment.
- Dependabot security updates are on, next to the alerts.
- Actions runs from every outside contributor wait for approval, not only
  their first one.
- A tag ruleset stops `v*` tags from being moved or deleted, and a second one
  lets only repository admins create them.

## Consequences

- In an emergency, an admin has to turn the ruleset off in the repository
  settings, merge, and turn it on again; there is no quiet bypass.
- A new action must be added pinned to a SHA, or its workflow will not run.
- A release tag is permanent: a broken release is fixed with a new version.
