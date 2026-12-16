// Package client holds the service clients behind [lightup.Client]: one type
// per Lightup API area, such as [WorkspaceClient], [MetricClient] and
// [IncidentClient]. Most programs create them through lightup.NewClient
// rather than directly.
//
// All service clients share one [BaseClient], which handles authentication,
// retries and timeouts. Build one with [NewBaseClient] and the With... options
// when you need settings that lightup.NewClient does not expose, such as
// [WithTokenCachePath] or [WithAPIVersion].
//
// Each method comment names the request it sends. Paths are shown with the
// default API version, v1; [WithAPIVersion] changes it for every service
// except health, incidents and users, which always use /api/v0.
//
// Results that follow a fixed shape use Go types, such as [Workspace],
// [Source], [Monitor] and [Incident]. Metrics and profiler configurations are
// returned as map[string]interface{}, because their fields vary by type.
//
// Errors from non-2xx responses include the status code and up to 64 KB of
// the response body.
//
// [lightup.Client]: https://pkg.go.dev/github.com/hprasad98/lightup-go#Client
package client
