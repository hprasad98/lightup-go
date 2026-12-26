# 0013. Security baseline

- **Status:** Accepted
- **Date:** 2026-12-17

## Context

The repository became public with `v0.1.0`. Secret scanning, push protection,
gitleaks and vulnerability alerts were on, but:

- `main` had no protection: it could be force-pushed or deleted, and nothing
  required CI to pass before a merge.
- There was no way to report a vulnerability privately.
- govulncheck was run only by hand.
- No static analysis looked for security bugs in the code.

The project has one maintainer, so rules that need a second reviewer would
block every change.

## Decision

- A repository ruleset, **Protect main**, applies to the default branch:
  - no force pushes and no deletion;
  - changes only through a pull request, with 0 required approvals;
  - the CI checks `Compile Check`, `Lint`, `Pre-commit hooks`,
    `Test (1.23)` and `Test (stable)` must pass; branches need not be up to date;
  - repository admins could bypass it in an emergency (removed by
    [0016](0016-provider-aligned-rules.md)).
- `SECURITY.md` asks for reports through GitHub private vulnerability
  reporting, which is turned on.
- `.github/workflows/security.yml` runs govulncheck on pushes to `main`, on
  pull requests, weekly and on demand. `make vuln` runs it locally.
- CodeQL code scanning uses GitHub's default setup.

## Consequences

- Even the maintainer merges through pull requests, and Dependabot updates
  merge only with green CI.
- When a CI job is renamed, update the ruleset's required checks too, or merges
  will wait for a check that never runs.
- govulncheck and CodeQL were not required at first. They are since
  [0015](0015-required-security-checks.md).
- The weekly govulncheck run can fail without a code change when a new
  advisory affects a dependency; that is its purpose.
