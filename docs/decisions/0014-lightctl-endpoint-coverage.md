# 0014. Shape of the endpoints added from lightctl

- **Status:** Accepted
- **Date:** 2026-12-17

## Context

lightctl and Lightup's Airflow provider call endpoints that the Go client did
not have: trigger status, table schema and deletion, schema, table and column
listing, column profiler config, table creation, app user updates by ID, and
metric table samples. Several of them could go on more than one client, and
lightctl offers both username and user-ID versions of each user call. No live
Lightup server was available to check them.

## Decision

- Schema, table and column calls go only on `ProfilerClient`. `SourceClient`
  gets only source-level calls (trigger status, table schema, delete table).
  The methods that already exist on both clients stay, to avoid breaking
  callers.
- User calls take the user's ID, and `User` gains the numeric `ID` field.
  There are no username variants: callers look the user up with `GetAppUser`.
- `GetTriggerStatus` returns nil and no error while the server has no status
  for a run, as the Airflow sensor treats it as "not ready", so callers can
  poll.
- The service interfaces in `client/interfaces.go` are not extended, so
  existing implementations, such as test mocks, keep compiling.
- Request paths are copied from lightctl and the Airflow provider and checked
  by route tests. The changelog says they have not been run against a live
  server.

## Consequences

- Every lightctl client operation has a Go method, except the username-based
  user calls.
- The interfaces cover fewer methods than the clients; a caller who mocks a
  new method needs their own interface.
- Removing the duplicated `SourceClient` profile methods needs its own
  decision and a breaking release.
