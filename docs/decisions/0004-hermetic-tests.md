# 0004. Tests never read real credentials

- **Status:** Accepted
- **Date:** 2026-12-15

## Context

CI failed because several tests expected `NewClient` and `NewBaseClient` to succeed with no credentials, while the code rejects that by design ([0003](0003-refresh-token-authentication.md)).
On a developer machine the same tests could pass by reading real credentials from the home directory, so results depended on the machine.

## Decision

- Tests that build a client call `isolateCredentials(t)`. It points `HOME` and `USERPROFILE` at a temporary folder and blanks the `LIGHTUP_*` and `LIGHTCTL_*` variables.
- Tests cover both outcomes: an error without credentials, and success with a refresh token passed as an option or environment variable.
- Tests never call the real Lightup API. Use `net/http/httptest` for HTTP behaviour.

## Consequences

- `go test ./...` gives the same result on every machine and in CI, with no secrets configured.
- New credential sources need a matching blank-out in `isolateCredentials`.
