# 0005. golangci-lint v2, pinned, with LF line endings

- **Status:** Accepted
- **Date:** 2026-12-15

## Context

`.golangci.yml` declared `version: "2"` but used v1 setting names, so `golangci-lint config verify` rejected it.
CI used `golangci-lint-action@v3` with `version: latest`, which installed v1, while developers ran v2 locally.
On Windows, Git converted files to CRLF on checkout, so `gofmt` reported most Go files as unformatted.

## Decision

- Use golangci-lint v2 with a valid v2 config, including the `gofmt` and `goimports` formatters.
- Pin one version, currently **v2.16.0**, in two places that must stay in step: the `lint` job in [ci.yml](../../.github/workflows/ci.yml) and the `golangci-lint` rev in [.pre-commit-config.yaml](../../.pre-commit-config.yaml).
- CI uses `golangci-lint-action@v9`, `actions/checkout@v7` and `actions/setup-go@v7`, and tests on the `go.mod` minimum (1.23) and the latest stable Go.
- [.gitattributes](../../.gitattributes) keeps LF in the working tree on every OS, except Windows scripts. [.editorconfig](../../.editorconfig) matches it.
- The 9 findings v2 reported were fixed in code, not suppressed.

## Consequences

- Lint results match between laptops, pre-commit and CI.
- Upgrading golangci-lint means changing both pinned versions in one commit.
- The old v1 sample config is kept at [docs/archive/example.golangci.v1.yml](../archive/example.golangci.v1.yml) for reference only.
