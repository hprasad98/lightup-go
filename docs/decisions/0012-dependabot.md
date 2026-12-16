# 0012. Dependabot for dependency updates

- **Status:** Accepted
- **Date:** 2026-12-17

## Context

Nothing kept dependencies current. The repository pins versions in three
places: Go modules in `go.mod`, GitHub Actions in `.github/workflows/ci.yml`,
and hook revisions in `.pre-commit-config.yaml`. GitHub vulnerability alerts
were off. Renovate was the other option; Dependabot needs no app install and
supports all three ecosystems, including `pre-commit`.

## Decision

- Vulnerability alerts are on for the repository.
- `.github/dependabot.yml` checks `gomod`, `github-actions` and `pre-commit`
  weekly, with one grouped pull request per ecosystem.
- Commit messages use Conventional Commits: `chore(deps):` for modules and
  hooks, `ci(deps):` for actions.

## Consequences

- Updates arrive as pull requests and run the full CI before merging.
- Dependabot bumps golangci-lint's `rev:` in `.pre-commit-config.yaml` but not
  the action's `version:` in `ci.yml`. Update that line in the same pull
  request, as AGENTS.md requires the two to match.
- Dependabot security updates (automatic fix pull requests for alerts) are a
  separate repository setting and are not turned on by this record.
