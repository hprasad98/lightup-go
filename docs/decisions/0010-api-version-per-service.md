# 0010. API version per service

- **Status:** Accepted
- **Date:** 2026-12-16

## Context

The client sent every request to `/api/v1`. Lightup's API reference and the
lightctl Python library serve health, incidents and users under `/api/v0`, so
those three services could not work. Paths also differed from the reference in
small ways: missing trailing slashes on list and create requests, and a double
slash in workspace paths. No test checked a request path, so none of this was
caught.

Options considered:

1. Change `DefaultAPIVersion` to `v0`. This breaks every other service.
2. Let callers set a version per service. This pushes a server detail onto users.
3. Pin `v0` inside the three services and keep `WithAPIVersion` for the rest.

Four legacy methods (`EnableSchema`, `EnableTable`, `GetMetrics`,
`CreateMetricRaw`) called paths that are not in the reference, ignored the
caller's context and did not escape their inputs. Nothing used them.

## Decision

- Health, incidents and users always use `/api/v0`, through an internal
  `doV0Request`. `WithAPIVersion` applies to the other services only.
- Request paths follow Lightup's API reference and lightctl exactly, including
  trailing slashes and the `force` action header on deletes.
- Every route is covered by a table-driven `httptest` test that asserts the
  method, path, query and headers.
- The four legacy methods are removed rather than fixed. The library has not
  had a public release, so no deprecation period is needed.

## Consequences

- A route change needs a matching case in `client/<service>_routes_test.go`
  (the first cases were in `client/routes_test.go`).
- If Lightup moves these services to `v1`, only the three services change.
- Paths are checked against the reference and lightctl, not a live server; a
  live check with a working token is still worth doing before release.
