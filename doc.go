// Package lightup is an unofficial Go client for the Lightup data quality API.
// It is modeled on lightctl, Lightup's Python client, and is not affiliated
// with or endorsed by Lightup.
//
// # Getting started
//
// Create a [Client] with [NewClient] and use its service clients:
//
//	c, err := lightup.NewClient(
//		lightup.WithClusterID("trial"), // https://app.trial.lightup.ai
//		lightup.WithRefreshToken(os.Getenv("LIGHTUP_REFRESH_TOKEN")),
//	)
//	if err != nil {
//		log.Fatal(err)
//	}
//	workspaces, err := c.Workspace.ListWorkspaces(ctx)
//
// # Authentication
//
// The client authenticates with a refresh token and exchanges it for access
// tokens as needed, refreshing once when a request gets a 401. It looks for
// credentials in this order:
//
//  1. The first *.json file in ~/.lightup/credential/, in the format lightctl
//     uses: {"data": {"server": "https://...", "refresh": "..."}}.
//  2. The file named by the LIGHTCTL_CREDENTIAL_PATH environment variable,
//     which must be an absolute path.
//  3. A refresh token from [WithRefreshToken] or LIGHTUP_REFRESH_TOKEN, with
//     the server from [WithBaseURL], or from [WithClusterID] or
//     LIGHTUP_CLUSTER_ID, which builds https://app.<cluster>.lightup.ai.
//
// Server URLs must use https; plain http is accepted only for localhost.
// Access tokens are cached per server under ~/.lightup.
//
// # Services
//
// [Client] exposes one client per API area: Workspace, Source, Metric,
// Monitor, Datapoint, Incident, Profiler, User and Healthz. Each method takes
// a [context.Context] for cancellation and deadlines; every HTTP attempt also
// has a 30-second limit, set with [WithTimeout]. Transient failures are retried.
//
// Health, incident and user calls use Lightup's /api/v0 endpoints; the other
// services use /api/v1.
//
// # Stability
//
// This module is pre-1.0: the API may change between minor versions. Some
// lightctl operations are not implemented yet; see the README.
package lightup
