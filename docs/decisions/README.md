# Decision records

Short records of decisions that shape this project: what was decided, why, and what follows from it.
Read these before changing anything they cover.

## How to add one

1. Copy [template.md](template.md) to `NNNN-short-title.md`, using the next number.
2. Fill in Context, Decision and Consequences. Keep it short.
3. Add a row to the index below.
4. To reverse a decision, write a new record and set the old one's status to `Superseded by NNNN`.

Records are public. Leave out personal details, employer or customer names, hostnames, IDs and credentials.

## Index

| # | Decision | Status | Date |
|---|---|---|---|
| [0001](0001-record-decisions.md) | Record decisions in `docs/decisions/` | Accepted | 2026-12-15 |
| [0002](0002-standalone-repository.md) | Standalone repository and module path `github.com/hprasad98/lightup-go` | Accepted | 2026-12-15 |
| [0003](0003-refresh-token-authentication.md) | Authenticate with refresh tokens only | Accepted | 2026-12-15 |
| [0004](0004-hermetic-tests.md) | Tests never read real credentials | Accepted | 2026-12-15 |
| [0005](0005-golangci-lint-v2.md) | golangci-lint v2, pinned, with LF line endings | Accepted | 2026-12-15 |
| [0006](0006-pre-commit-hooks.md) | Pre-commit hooks and Conventional Commits | Accepted | 2026-12-15 |
| [0007](0007-repository-layout.md) | Repository layout | Accepted | 2026-12-15 |
| [0008](0008-license.md) | Apache License 2.0 | Accepted | 2026-12-15 |
| [0009](0009-public-release.md) | Public release as a fresh repository | Accepted | 2026-12-15 |
| [0010](0010-api-version-per-service.md) | API version per service; match Lightup's published paths | Accepted | 2026-12-16 |
| [0011](0011-auth-and-transport-hardening.md) | Per-server token cache, https-only base URLs, default timeout | Accepted | 2026-12-16 |
| [0012](0012-dependabot.md) | Dependabot for Go modules, Actions and pre-commit hooks | Accepted | 2026-12-17 |
| [0013](0013-security-baseline.md) | Security baseline: branch ruleset, private reporting, govulncheck, CodeQL | Accepted | 2026-12-17 |
| [0014](0014-lightctl-endpoint-coverage.md) | Shape of the endpoints added from lightctl | Accepted | 2026-12-17 |
| [0015](0015-required-security-checks.md) | govulncheck and CodeQL required to merge | Accepted | 2026-12-18 |
| [0016](0016-provider-aligned-rules.md) | Same repository rules as the Terraform provider | Accepted | 2026-12-26 |
