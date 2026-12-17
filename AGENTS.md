# AGENTS.md

Instructions for AI coding agents (Claude Code, Codex, Copilot and others) working in this repository.
Humans should read [CONTRIBUTING.md](CONTRIBUTING.md); this file adds what agents need.

## Project

`lightup-go` is an unofficial Go client library for the Lightup data quality API.
Module: `github.com/hprasad98/lightup-go`. Minimum Go: the `go` line in [go.mod](go.mod).

## Layout

| Path | What lives there |
|---|---|
| `lightup.go`, `errors.go`, `doc.go` | package `lightup`: `NewClient`, functional options and the package overview |
| `SECURITY.md` | how to report a vulnerability |
| `CODE_OF_CONDUCT.md`, `.github/ISSUE_TEMPLATE/` | community rules and issue forms |
| `client/` | one file per API service; `base.go` handles auth, retries and requests; `doc.go` is the package overview; `<service>_routes_test.go` checks every request |
| `example_test.go`, `client/example_test.go` | runnable `Example` functions shown on pkg.go.dev |
| `examples/<name>/main.go` | runnable examples, one per folder |
| `docs/guides/`, `docs/reference/` | user docs |
| `docs/decisions/` | decision records: **read before changing anything they cover** |
| `docs/archive/` | old reports; do not edit or link to them from new docs |

Full rationale: [docs/decisions/0007-repository-layout.md](docs/decisions/0007-repository-layout.md).

## Commands

| Task | Command |
|---|---|
| Build | `go build ./...` |
| Test | `go test ./...` |
| Lint and format | `golangci-lint run` and `golangci-lint fmt` |
| All hooks | `pre-commit run --all-files` |
| Vulnerability check | `make vuln` (govulncheck) |
| Tidy modules | `go mod tidy` |
| Regenerate the client reference | `go doc -all ./client > docs/reference/client.md` |

Run tests and lint before saying a change is done. Report failures with their output.

## Code rules

- Follow the existing functional-options pattern (`With...` options) and pass `context.Context` to API calls.
- Error strings start lowercase and wrap causes with `%w`.
- Tests are table-driven and hermetic: call `isolateCredentials(t)` before building a client, and use `httptest` instead of the real API. See [0004](docs/decisions/0004-hermetic-tests.md).
- Authentication goes through refresh tokens. Do not add access-token options to `lightup.NewClient` without a new decision record. See [0003](docs/decisions/0003-refresh-token-authentication.md).
- Do not move Go packages: that changes public import paths.
- Every client method has a case in `client/<service>_routes_test.go` that checks the HTTP method, path, query, body, force header and response decoding. Take expected paths from Lightup's API reference or lightctl. If the code disagrees and you cannot fix it, add the case with `skip:` and a reason.
- Doc comments follow [Go doc style](https://go.dev/doc/comment): start with the name, then say in plain sentences which request the method sends, what it returns and when it errors. No "Parameters:"/"Returns:" blocks.
- Add an `Example` function in an `example_test.go` file for new user-facing features. Examples compile under `go test` but do not call the API.

## Security

- Never commit tokens, credential files (`lightup-api-credential.json`, `.env`), real hostnames, workspace or source IDs, or customer names. Examples read them from environment variables; document new ones in [.env.example](.env.example) with placeholder values.
- Use `app.example.com`, `REDACTED_TOKEN` and zero UUIDs in examples and tests.
- gitleaks runs on every commit. If it flags something, remove the secret; do not add an allowlist entry without asking.
- govulncheck runs in CI and weekly. If it reports a vulnerability that the code calls, fix or update the dependency before other work.
- Security reports go through GitHub private vulnerability reporting ([SECURITY.md](SECURITY.md)); never discuss an unfixed issue in a public issue or pull request.
- `main` is protected: changes go through a pull request with green CI. See [0013](docs/decisions/0013-security-baseline.md).

## Tooling versions to keep in step

- golangci-lint: `version:` in [.github/workflows/ci.yml](.github/workflows/ci.yml) and `rev:` in [.pre-commit-config.yaml](.pre-commit-config.yaml). Dependabot bumps only the `rev:`; update `version:` in the same pull request.
- Go minimum: `go.mod`, the CI test matrix and the devcontainer image.

## Commits and pull requests

- Conventional Commits: `feat:`, `fix:`, `docs:`, `test:`, `refactor:`, `ci:`, `chore:`. The commit-msg hook enforces this.
- Never use `--no-verify`, force-push or rewrite history unless the owner asks.
- Do not commit, push or open pull requests unless the owner asks.

## Keep docs up to date

Update docs in the same change as the code. Use this table:

| When you change | Also update |
|---|---|
| Public API (`lightup.go`, `client/*.go` exports) | doc comments, `docs/reference/` (regenerate `client.md`), README examples, `CHANGELOG.md` |
| Behaviour users notice | `CHANGELOG.md` under `## [Unreleased]` |
| Examples or env variables | `examples/README.md`, `.env.example`, `docs/guides/examples.md` |
| Folders or files at the top level | README "Project Structure", this file's Layout table, [0007](docs/decisions/0007-repository-layout.md) |
| Tooling, CI, hooks | `CONTRIBUTING.md`, the Commands table above, the relevant decision record |
| A decision about structure, tooling, API, security or release | add a record in `docs/decisions/` and its index row |

Decision records and all repository docs are public: no personal details, employer or customer names, hostnames, IDs or credentials.

## Gotchas

- Windows: `.gitattributes` keeps LF. If `gofmt -l` lists many files, check line endings before reformatting.
- `go test -race` needs cgo, so it may not run on Windows; CI runs it on Linux.
- `NewBaseClient` reads `~/.lightup/credential/*.json` first, so a test that forgets `isolateCredentials` can pass on a laptop and fail in CI.
