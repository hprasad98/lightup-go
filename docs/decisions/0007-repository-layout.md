# 0007. Repository layout

- **Status:** Accepted
- **Date:** 2026-12-15

## Context

Docs were split between `docs/code/` and `docs/optimization/`, mixing user guides with one-off generated progress reports.
`CONTRIBUTING.md` and `CHANGELOG.md` were buried where GitHub does not look for them.

## Decision

```text
lightup-go/
├── lightup.go, errors.go     # package lightup: the public entry point
├── doc.go, example_test.go   # package overview and runnable examples
├── client/                   # one file per API service, plus base.go (auth, retries)
├── util/                     # shared helpers
├── examples/<name>/main.go   # runnable examples, one per folder
├── scripts/                  # build and check scripts
├── docs/
│   ├── guides/               # how-to docs for users
│   ├── reference/            # API reference (go doc output)
│   ├── decisions/            # decision records (this folder)
│   └── archive/              # old reports, kept for history, not maintained
├── .github/                  # CI and security workflows, Dependabot, CODEOWNERS, PR template
├── AGENTS.md, CLAUDE.md      # instructions for AI coding agents
└── README.md, CONTRIBUTING.md, CHANGELOG.md, SECURITY.md, LICENSE, NOTICE
```

- Go packages stay where they are. Moving them (for example into `internal/` or `pkg/`) would change public import paths.
- Files were moved with `git mv`, so their history follows them. Nothing was deleted.

## Consequences

- New user docs go in `docs/guides/`, never in `docs/archive/`.
- `docs/archive/` is excluded from markdownlint and may be deleted later.
- The tree in [README.md](../../README.md) must match this layout.
