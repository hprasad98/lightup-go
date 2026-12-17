# Contributing Guide

Everyone taking part follows the [code of conduct](CODE_OF_CONDUCT.md).

## Development setup

Requirements: Go (the library supports the version in [go.mod](go.mod); the hooks need 1.24.11 or newer), Python 3 for pre-commit, and Node.js for the Markdown linter.
The [devcontainer](.devcontainer/README.md) has everything installed.

```bash
git clone https://github.com/hprasad98/lightup-go
cd lightup-go
go mod download
pip install pre-commit
make hooks          # installs pre-commit, commit-msg and pre-push hooks
```

To run examples against a real account, copy `.env.example` to `.env` and fill in your values. `.env` is git-ignored.

## Checks

| Command | What it does |
|---|---|
| `make pre-commit` | runs every hook on all files |
| `make test` | `go test ./...` |
| `make lint` | golangci-lint v2 |
| `make fmt` | gofmt and goimports through golangci-lint |
| `make vuln` | govulncheck: known vulnerabilities in code paths you call |

The hooks run automatically: on commit (formatting, lint, secrets, Markdown, workflows), on the commit message, and on push (tests).
CI runs the same checks. See [decision 0006](docs/decisions/0006-pre-commit-hooks.md).

## Dependency updates

Dependabot opens one grouped pull request a week for Go modules, GitHub Actions and pre-commit hooks ([decision 0012](docs/decisions/0012-dependabot.md)).
When it bumps golangci-lint in `.pre-commit-config.yaml`, update `version:` in `.github/workflows/ci.yml` in the same pull request.

## Security

Report vulnerabilities privately as described in [SECURITY.md](SECURITY.md), not in a public issue.
Run `make vuln` to check for known vulnerabilities; CI runs govulncheck on every pull request and weekly. govulncheck and CodeQL must pass before a merge; see [decision 0015](docs/decisions/0015-required-security-checks.md).

## Code standards

- Follow Go conventions and the existing functional-options pattern.
- Add or update table-driven tests. Tests must not need real credentials: call `isolateCredentials(t)` and use `httptest`.
- A new or changed client method needs a case in `client/<service>_routes_test.go` that checks the request it sends and the response it decodes.
- Write doc comments in [Go doc style](https://go.dev/doc/comment): say which request a method sends, what it returns and when it errors. Add an `Example` function for new user-facing features.
- After changing exported `client` APIs, regenerate the reference: `go doc -all ./client > docs/reference/client.md`.
- Never commit tokens, credential files, real hostnames or IDs. Examples read them from environment variables.
- Update docs in the same change. [AGENTS.md](AGENTS.md#keep-docs-up-to-date) lists which file to update for each kind of change.

## Commit messages

Use [Conventional Commits](https://www.conventionalcommits.org): `feat:`, `fix:`, `docs:`, `test:`, `refactor:`, `ci:`, `chore:`.
The commit-msg hook checks this.

## Decisions

Decisions about structure, tooling, public API, security or releases get a short record in [docs/decisions/](docs/decisions/README.md).

## Pull request process

1. Create a feature branch from `main`.
2. Make the change with tests and docs.
3. Run `make pre-commit` and `make test`.
4. Open a pull request and complete the checklist.
