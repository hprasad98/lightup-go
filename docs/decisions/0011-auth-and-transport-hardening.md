# 0011. Auth and transport hardening

- **Status:** Accepted
- **Date:** 2026-12-16

## Context

A review of `client/base.go` found these problems:

- Token refresh held the token lock during its HTTP call and ignored the
  caller's context, so one slow refresh blocked every request.
- Requests that got a 401 at the same time each started their own refresh.
- The access token cache was one file, `~/.lightup/.access-token-cache`, read
  for any server. A token issued by one server could be sent to another.
- Any base URL was accepted, including plain `http://` and a server from the
  credential file. Cluster IDs were placed into a hostname unchecked.
- There was no HTTP timeout. Error bodies were read without a limit. The retry
  library logged every request to stderr.

lightctl uses the same shared cache file and stores a plain token in it.
Changing that file's format would break lightctl, so the options for the cache
were a new file format, a per-server file, or checking the token's claims.
Claims differ between deployments, so they were ruled out.

## Decision

- Refresh is single-flight: one refresh runs at a time, and it is skipped when
  another request has already replaced the rejected token. The HTTP call uses
  the caller's context and does not hold the token lock.
- The default cache file is per server:
  `~/.lightup/.access-token-cache-<first 16 hex chars of sha256(baseURL)>`,
  holding a plain token as lightctl does. `WithTokenCachePath` still overrides
  it.
- Base URLs from options and credential files must be `https://`, with no user
  info, query or fragment. `http://` is allowed only for `localhost` and
  loopback IPs, which local test servers need. Cluster IDs must be one DNS
  label.
- Each HTTP attempt times out after 30 seconds by default, set with
  `WithTimeout`. The retry library's logger is off. Error bodies are read up to
  64 KB.
- `LIGHTCTL_CREDENTIAL_PATH` must be absolute.

## Consequences

- The Go client and lightctl no longer share a cached token, so each refreshes
  on its own. That costs one extra refresh, not a failure.
- Users of a plain-http server other than localhost must put TLS in front of it.
- There is no logger option yet. Add one, rather than re-enabling the default
  logger, if users need request logs.
