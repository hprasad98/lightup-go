# Lightup Go SDK

> **Unofficial project.** This is an independent, community-built client library. It is not affiliated with, endorsed by, or supported by Lightup. "Lightup" is a trademark of its owner. For official tools and support, see [lightup.ai](https://lightup.ai), the official Python CLI [lightctl](https://github.com/lightup-data/lightctl), and the official AI-agent (MCP) setup [lightup-data/lightup](https://github.com/lightup-data/lightup).

An unofficial Go language SDK for interacting with [Lightup AI's](https://lightup.ai) data quality platform API. This implementation provides a Go-based client library modeled on Lightup's Python CLI and library, [lightctl](https://github.com/lightup-data/lightctl).

**About Lightup AI**: Lightup is a data quality platform that helps organizations monitor, validate, and improve their data pipelines with automated data quality checks and comprehensive observability.

Reference Python library: [lightup-data/lightctl](https://github.com/lightup-data/lightctl)

## Installation

```bash
go get github.com/hprasad98/lightup-go
```

## Quick Start

### Authentication

Generate a [Refresh Token](https://docs.lightup.ai/reference/post_api-v1-token-refresh) from your Lightup AI account.

### Basic Usage

```go
package main

import (
    "context"
    "fmt"
    "log"

    "github.com/hprasad98/lightup-go"
)

func main() {
    // Create client with refresh token
    client, err := lightup.NewClient(
        lightup.WithBaseURL("https://app.trial.lightup.ai"),
        lightup.WithRefreshToken("your-refresh-token"),
    )
    if err != nil {
        log.Fatal(err)
    }

    // List workspaces
    workspaces, err := client.Workspace.ListWorkspaces(context.Background())
    if err != nil {
        log.Fatal(err)
    }

    fmt.Printf("Found %d workspaces\n", len(workspaces))
    for _, ws := range workspaces {
        fmt.Printf("- %s (ID: %s)\n", ws.Name, ws.UUID)
    }
}
```

### Creating a Databricks Data Source

```go
package main

import (
    "context"
    "fmt"
    "log"
    "os"

    "github.com/hprasad98/lightup-go"
    "github.com/hprasad98/lightup-go/client"
)

func main() {
    // Create client
    lightupClient, err := lightup.NewClient(
        lightup.WithBaseURL("https://app.trial.lightup.ai"),
        lightup.WithRefreshToken(os.Getenv("LIGHTUP_REFRESH_TOKEN")),
    )
    if err != nil {
        log.Fatal(err)
    }

    ctx := context.Background()
    workspaceID := "your-workspace-id"

    // Create Databricks data source
    source := &client.Source{
        Type: "source",
        Config: client.Config{
            Connection: client.Connection{
                Type:         "databricks",
                HttpPath:     os.Getenv("DATABRICKS_HTTP_PATH"),
                Token:        os.Getenv("DATABRICKS_TOKEN"),
                WorkspaceUrl: os.Getenv("DATABRICKS_WORKSPACE_URL"),
                Catalog:      "your_catalog_name",
            },
            IsLive: true,
            PollingInterval: &[]int{300}[0], // 5 minutes
            Governance: &client.Governance{
                AllowRawDataSamples:                true,
                AllowRecordStorage:                 true,
                MaxBackfillDurationInSeconds:       63244800,
                MaxCategoricalDistinctCount:        50000,
                MaxCategoricalDistinctPercent:      50.0,
                MaxQueryRetries:                    3,
            },
            Profiler: &client.Profiler{
                Enabled:      true,
                ScanInterval: 3600, // 1 hour
            },
        },
    }
    source.Metadata.Name = "My Databricks Source"
    source.Metadata.WorkspaceID = workspaceID

    created, err := lightupClient.Source.CreateSource(ctx, workspaceID, source)
    if err != nil {
        log.Fatal(err)
    }

    fmt.Printf("Created data source: %s (UUID: %s)\n",
        created.Metadata.Name, created.Metadata.UUID)
}
```

## Features

- **Modeled on lightctl**: the same services and request paths as Lightup's Python library, [lightctl](https://github.com/lightup-data/lightctl)
- **Typed Go structs** for workspaces, sources, monitors, incidents and users; metrics and profiler configs are maps
- **`context.Context`** on every call, for cancellation and deadlines
- **Automatic token refresh** from a refresh token, shared safely across goroutines
- **Retries** on transient failures, with a 30-second timeout per attempt
- **Profiler control** at source, schema, table and column level

## Status

**Pre-1.0 (`v0.x`): the API may still change between minor versions.**

- Request paths are checked against Lightup's API reference and lightctl by tests, but have not been run against a live Lightup server.
- Every lightctl client operation has a Go method, except the username-based user calls: look the user up with `GetAppUser` and pass its `ID`.
- Source validation and connection tests call `/sources/validate` and `/sources/{id}/test`, while lightctl uses `/sources/inspection`. This has not been checked against a live server.
- Bug reports and pull requests are welcome.

## Project Structure

```text
lightup-go/
├── lightup.go, errors.go     # package lightup: NewClient and options
├── doc.go, example_test.go   # package overview and runnable examples
├── client/                   # one file per API service; base.go handles auth and retries;
│                             # *_routes_test.go check every request
├── examples/                 # runnable examples, one folder each (see examples/README.md)
├── scripts/                  # build and check scripts
├── docs/
│   ├── guides/               # examples and troubleshooting
│   ├── reference/            # API reference
│   ├── decisions/            # why the project is set up this way
│   └── archive/              # old reports, not maintained
├── .github/                  # CI and security workflows, Dependabot, CODEOWNERS, issue and PR templates
├── AGENTS.md, CLAUDE.md      # instructions for AI coding agents
├── CONTRIBUTING.md, CODE_OF_CONDUCT.md, CHANGELOG.md, SECURITY.md
└── LICENSE, NOTICE
```

Layout rationale: [docs/decisions/0007-repository-layout.md](docs/decisions/0007-repository-layout.md).

## Documentation

- [pkg.go.dev](https://pkg.go.dev/github.com/hprasad98/lightup-go): rendered API docs with runnable examples
- [API reference](docs/reference/api.md) and [`client` package reference](docs/reference/client.md)
- [Examples](docs/guides/examples.md), see also [examples/README.md](examples/README.md)
- [Troubleshooting](docs/guides/troubleshooting.md)
- [Decision records](docs/decisions/README.md)
- [Contributing guide](CONTRIBUTING.md) and [changelog](CHANGELOG.md)

## API Services

| Service | Description | Key Operations |
|---------|-------------|----------------|
| **Workspace** | Workspace management | Create, list, update, delete workspaces |
| **Source** | Data source operations | Connect databases, test connections, manage catalogs, activate profiling, trigger runs and read their status |
| **Metric** | Data quality metrics | Create, list, update, delete metrics with force option; preview table samples |
| **Monitor** | Monitors on metrics | Create, get, list, update, delete monitors |
| **Incident** | Data quality incidents | List incidents, update status and validation |
| **User** | Users and roles | List, add, update and remove app and workspace users; change app and workspace roles |
| **Datapoint** | Metric data points | Read data points for a metric or monitor |
| **Profiler** | Data profiling | List schemas, tables and columns; enable profiling; read or update profiler configs down to column level |
| **Healthz** | Health checks | Monitor API and service health |

## Data Sources

Source settings are sent to Lightup as given, so any source type Lightup supports can be configured with the `Source` type. The examples cover Databricks; other source types have not been tested with this library.

## Development

### Setup

```bash
go mod download
pip install pre-commit
make hooks          # install the git hooks
```

### Common tasks

```bash
make build          # build the library and examples
make test           # run tests (no credentials needed)
make lint           # golangci-lint v2
make fmt            # format code
make pre-commit     # run every pre-commit hook on all files
make vuln           # check for known vulnerabilities (govulncheck)
make test-coverage  # coverage report
```

Hooks check formatting, lint, secrets (gitleaks), Markdown, workflows and commit messages. See [CONTRIBUTING.md](CONTRIBUTING.md).

### Environment Variables

The examples read credentials from the environment. Copy `.env.example` to `.env` (git-ignored) or export them:

```bash
# Lightup API credentials
export LIGHTUP_REFRESH_TOKEN="your-refresh-token"
export LIGHTUP_CLUSTER_ID="your-cluster-id"  # optional
export LIGHTCTL_WORKSPACE="your-workspace-name"  # optional

# Database credentials (for data source examples)
export DATABRICKS_TOKEN="your-databricks-token"
export DATABRICKS_WORKSPACE_URL="your-workspace-url"
export DATABRICKS_HTTP_PATH="your-http-path"
```

## About Lightup AI

[Lightup AI](https://lightup.ai) provides a comprehensive data quality platform that helps organizations:

- **Monitor Data Quality** - Continuous monitoring across all data pipelines
- **Detect Anomalies** - AI-powered detection of data quality issues
- **Validate Integrity** - Ensure data accuracy and completeness
- **Governance & Compliance** - Meet regulatory and business requirements
- **Improve Reliability** - Build trust in your data infrastructure

Learn more at [lightup.ai](https://lightup.ai)

## Contributing

Contributions are welcome! Please see [CONTRIBUTING.md](CONTRIBUTING.md) for guidelines.

## License

Licensed under the [Apache License 2.0](LICENSE). See [NOTICE](NOTICE) for the copyright notice.
