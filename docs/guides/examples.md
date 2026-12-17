# Examples

Runnable examples also appear on [pkg.go.dev](https://pkg.go.dev/github.com/hprasad98/lightup-go#pkg-examples), next to the functions they use. Their source is in `example_test.go` and `client/example_test.go`; `go test` compiles them.

## Basic Usage

```go
package main

import (
    "context"
    "fmt"
    "log"

    "github.com/hprasad98/lightup-go"
)

func main() {
    client, err := lightup.NewClient(
        lightup.WithRefreshToken("your-token"),
    )
    if err != nil {
        log.Fatal(err)
    }

    // List workspaces
    workspaces, err := client.Workspace.ListWorkspaces(context.Background())
    if err != nil {
        log.Fatal(err)
    }

    for _, ws := range workspaces {
        fmt.Printf("Workspace: %s (%s)\n", ws.Name, ws.UUID)
    }
}
```

## Workspace Operations

```go
// Create workspace
workspace, err := client.Workspace.CreateWorkspace(ctx, "My Workspace")

// Get workspace by ID
workspace, err := client.Workspace.GetWorkspace(ctx, "workspace-id")

// Update workspace
workspace.Spec.Description = "Updated description"
updated, err := client.Workspace.UpdateWorkspace(ctx, workspace)

// Delete workspace
err := client.Workspace.DeleteWorkspace(ctx, "workspace-id")
```

## Metric Operations

```go
// List metrics
metrics, err := client.Metric.ListMetrics(ctx, "workspace-id")

// Get metric by name
metrics, err := client.Metric.GetMetricByName(ctx, "workspace-id", "metric-name")

// Create metric
metric := &client.Metric{
    Name: "new-metric",
    Type: "count",
}
created, err := client.Metric.CreateMetric(ctx, "workspace-id", metric)
```

## Trigger a Source and Wait for the Result

```go
_, err := client.Source.TriggerSource(ctx, "workspace-id", "source-id", map[string]interface{}{
    "tableUuids":    []string{"table-id"},
    "userDefinedId": "run-1",
})

// Returns nil while the server has no status for the run yet, so poll it.
status, err := client.Source.GetTriggerStatus(ctx, "workspace-id", "source-id", "run-1")
```

Full programs: [trigger_status](../../examples/trigger_status/main.go), [column_profiling](../../examples/column_profiling/main.go) and [app_users](../../examples/app_users/main.go).

## Error Handling

```go
workspace, err := client.Workspace.GetWorkspace(ctx, "invalid-id")
if err != nil {
    if apiErr, ok := err.(*lightup.APIError); ok {
        fmt.Printf("API Error %d: %s\n", apiErr.StatusCode, apiErr.Message)
        if apiErr.IsRetryable() {
            // Retry logic
        }
    }
    return err
}
```
