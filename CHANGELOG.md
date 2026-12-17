# Changelog

All notable changes to this project are recorded here.
The format follows [Keep a Changelog](https://keepachangelog.com/en/1.1.0/).

## [Unreleased]

### Added

- Runnable examples: `trigger_status` (trigger a source and poll for the result), `column_profiling` and `app_users`.
- Code of conduct, and issue forms for bugs and feature requests.

## [0.3.0] - 2026-12-17

### Added

- `SourceClient.GetTriggerStatus` reads the result of a trigger run started with a `userDefinedId`, so you can poll until it completes. It returns nil while the server has no status yet. New `TriggerStatus` type and `TriggerStatusCompleted` constant.
- `SourceClient.GetTableSchema` and `SourceClient.DeleteTable`.
- `ProfilerClient.ListSchemas`, `ListTables` (optionally filtered by schema), `ListColumns`, `GetColumnUUIDFromName`, `GetColumnProfilerConfig`, `UpdateColumnProfilerConfig` and `CreateTable`.
- `UserClient.GetAppUserByID`, `UpdateAppUser` and `UpdateAppUserRole`, and the numeric `User.ID` field they take.
- `MetricClient.GetTableSamples` previews the rows a metric definition would read.
- An example for polling a trigger with `GetTriggerStatus`.

These follow the request paths of lightctl and Lightup's Airflow provider and are covered by route tests, but have not been run against a live Lightup server.

## [0.2.0] - 2026-12-17

Breaking changes are listed under **Changed** and **Removed**.

### Added

- Route tests for every client method: HTTP method, path, query, body, force header and response decoding.
- Package overviews for `lightup` and `client`, doc comments on every exported method that name the endpoint, result and errors, and runnable examples shown on pkg.go.dev.
- `SECURITY.md`: report vulnerabilities through GitHub private vulnerability reporting.
- govulncheck in CI and weekly, and Dependabot updates for Go modules, GitHub Actions and pre-commit hooks.

### Changed

- `Monitor` has new `Metadata.UUID` and `Status` fields.
- `ProfilerClient.GetTableUUIDFromName` asks the server for the table with `?table_names=` and `&schema_names=` instead of listing every table.

### Removed

- **Breaking:** unused `util` package (`LightupError`, `CliPrinter`, `FileLoader`, `CheckStatusCode`, `CheckResponse`, `IsRetryableError`). Nothing in the library used it. Copy the code from `v0.1.0` if you relied on it. This also drops the `gopkg.in/yaml.v3` dependency.

### Fixed

- `MetricClient.UpdateMetric` and `DeleteMetric` with `force` send the `X-Lup-Action-Type: force` header, as lightctl does, instead of a `?force=true` query.
- `Monitor` decodes its identifier from `metadata.uuid`, so `UpdateMonitor` no longer sends `PUT /monitors/` without an ID; it now returns an error when the monitor has no UUID.
- `MonitorClient.LastProcessedTimestamp` reads `status.lastSampleTs` from the top level of the monitor, where the API returns it.

## [0.1.0] - 2026-12-17

First public release. Earlier versions were never tagged; the changes below are relative to the unreleased code this release started from.

### Changed

- License changed from MIT to the Apache License 2.0, with a `NOTICE` file.
- Module path is now `github.com/hprasad98/lightup-go`. Update imports from the previous path.
- `lightup.NewClient` authenticates with refresh tokens only; `WithToken` was removed in favour of `WithRefreshToken`.
- Error message for missing credentials now starts lowercase.
- Examples read tokens and workspace names from environment variables instead of hard-coded values.
- Docs moved: guides to `docs/guides/`, API reference to `docs/reference/`, old reports to `docs/archive/`; `CONTRIBUTING.md` and `CHANGELOG.md` to the repository root.
- Health, incident and user calls now use `/api/v0`, where Lightup serves them, whatever `WithAPIVersion` is set to.
- List and create requests end with a trailing slash, matching Lightup's API reference.
- Deleting an app user or removing a workspace user sends the `force` action header, as lightctl does.
- Access tokens are cached per server (`~/.lightup/.access-token-cache-<hash>`), so a cached token is never sent to a different server. An existing shared cache file is no longer read; the client refreshes once.
- Base URLs, including the server in a credential file, must use `https://`; `http://` is accepted only for loopback hosts. Cluster IDs may contain only letters, digits and hyphens.
- `LIGHTCTL_CREDENTIAL_PATH` must be an absolute path.
- HTTP attempts time out after 30 seconds by default.
- The retry library no longer writes a debug line to stderr for every request.
- Error messages include at most 64 KB of the response body.
- README describes what the library covers and its pre-1.0 status, instead of claiming complete API coverage.
- `complete_usage` example reads credentials from the environment and also shows health and incidents.

### Removed

- Unused legacy methods `SourceClient.EnableSchema`, `SourceClient.EnableTable`, `MetricClient.GetMetrics` and `MetricClient.CreateMetricRaw`. They called paths the API does not document. Use `ActivateSchema`, `ActivateTable`, `ListMetrics` and `CreateMetric` instead.
- Unused `github.com/google/uuid` dependency.
- Unused `config` package. Its `DefaultBaseURL` disagreed with the client's; use `client.DefaultBaseURL` and the other `client.Default*` constants.

### Added

- `WithTimeout` option on `lightup.NewClient` and `client.NewBaseClient`.
- README notice that this is an unofficial library, not affiliated with or endorsed by Lightup.
- `NOTICE` credit to lightctl, the Python library this SDK is modeled on.
- Decision records in `docs/decisions/`.
- `AGENTS.md` and `CLAUDE.md` for AI coding agents.
- Pre-commit hooks (gitleaks, golangci-lint, markdownlint, actionlint, shellcheck, Conventional Commits) and a matching CI job.
- `.gitattributes` and `.editorconfig` to keep LF line endings on every OS.
- Pull request template.

### Fixed

- README pointed to a removed `lightup-ai/lightup_ctl` repository; it now links to `lightup-data/lightctl`.
- Tests no longer depend on local credentials, so CI passes.
- `GetIncidents` failed to decode the API's `{"data": [...]}` response; it now returns the incidents.
- Workspace get and update requests no longer contain a double slash.
- `WithAccessToken` was overwritten by the token cache when the client was created.
- Token refresh no longer blocks every other request while it waits on the server, and it now stops when the caller's context is cancelled.
- Requests that got a 401 at the same time refreshed the token once each; they now share one refresh.
- Library code no longer prints debug output (table names, IDs and configs) to stdout.
- `examples/delete_datasource/list_sources.go.txt` compiles again.
- The metrics example writes its JSON export with mode 0600.
- `.env.example` uses placeholders only.
- `.golangci.yml` is a valid golangci-lint v2 config; CI now runs v2.

[Unreleased]: https://github.com/hprasad98/lightup-go/compare/v0.3.0...HEAD
[0.3.0]: https://github.com/hprasad98/lightup-go/compare/v0.2.0...v0.3.0
[0.2.0]: https://github.com/hprasad98/lightup-go/compare/v0.1.0...v0.2.0
[0.1.0]: https://github.com/hprasad98/lightup-go/releases/tag/v0.1.0
