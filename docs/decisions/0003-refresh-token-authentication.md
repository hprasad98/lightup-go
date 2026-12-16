# 0003. Authenticate with refresh tokens only

- **Status:** Accepted
- **Date:** 2026-12-15

## Context

The top-level `lightup` package once offered `WithToken`, and a later local change renamed it to `WithAccessToken`.
Meanwhile `main` removed that option in favour of `WithRefreshToken`, because access tokens are short-lived and the client refreshes them itself.
The two versions conflicted when the branches were reconciled.

## Decision

- The `lightup` package authenticates through `WithRefreshToken`, a credential file (`~/.lightup/credential/*.json` or `LIGHTCTL_CREDENTIAL_PATH`), or the `LIGHTUP_REFRESH_TOKEN` environment variable.
- `NewClient` returns an error when none of these is present.
- The low-level `client.WithAccessToken` option stays for advanced use.

## Consequences

- Callers holding only an access token must use the `client` package directly.
- Reintroducing an access-token option on `lightup.NewClient` needs a new decision record.
