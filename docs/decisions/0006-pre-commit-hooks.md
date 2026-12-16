# 0006. Pre-commit hooks and Conventional Commits

- **Status:** Accepted
- **Date:** 2026-12-15

## Context

Problems reached CI or history that a local check would have caught: credentials committed in examples, formatting drift, an invalid lint config and line-ending noise.
The repository mixes several stacks: Go, Markdown, YAML, JSON, GitHub Actions and shell.

## Decision

Use the [pre-commit](https://pre-commit.com) framework, configured in [.pre-commit-config.yaml](../../.pre-commit-config.yaml).

| Stage | Checks |
|---|---|
| pre-commit | file hygiene, YAML and JSON syntax, merge markers, large files, private keys, **gitleaks**, golangci-lint (config, format, lint), `go mod tidy`, actionlint, shellcheck, markdownlint |
| commit-msg | Conventional Commits (`feat:`, `fix:`, `docs:`, `test:`, `chore:`, `ci:`, `refactor:` ...) |
| pre-push | `go test ./...` |

- CI runs the same hooks in a `pre-commit` job, so skipping them locally does not skip them.
- Hooks pin exact versions. `pre-commit autoupdate` updates them.
- PowerShell scripts are not linted yet, because that needs PSScriptAnalyzer.

## Consequences

- Contributors need Python, a recent Go (1.24.11 or newer, to build the hook tools; the library itself supports the `go.mod` minimum) and Node.js; pre-commit installs the hook tools itself.
- Commit messages must follow Conventional Commits. Older history does not.
- `--no-verify` is not used to get around a failing hook; fix the cause instead.
