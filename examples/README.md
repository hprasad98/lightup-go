# Lightup Go SDK Examples

This directory contains examples demonstrating how to use the Lightup Go SDK.

## Prerequisites

1. Set up your `.env` file with credentials (see [.env.example](../.env.example)):

   ```bash
   LIGHTUP_REFRESH_TOKEN=your-refresh-token
   LIGHTUP_CLUSTER_ID=your-cluster-id      # builds https://app.<cluster>.lightup.ai
   LIGHTCTL_WORKSPACE=your-workspace-name  # optional for basic_usage and complete_usage
   LIGHTUP_SOURCE_NAME=your-source-name    # trigger_status, column_profiling
   LIGHTUP_TABLE_NAME=your-table-name      # trigger_status, column_profiling
   LIGHTUP_USER_EMAIL=user@example.com     # app_users
   DATABRICKS_TOKEN=your-databricks-token
   DATABRICKS_WORKSPACE_URL=your-workspace-url
   DATABRICKS_HTTP_PATH=your-http-path
   ```

2. Install dependencies:

   ```bash
   go mod download
   ```

## Examples

### Basic Usage

**Location**: `basic_usage/`

Simple example showing workspace listing and basic operations.

```bash
cd basic_usage
go run main.go
```

### Complete Usage

**Location**: `complete_usage/`

Read-only tour of each service: health, workspaces, metrics, monitors, data points and incidents from the last 7 days. Uses the workspace named by `LIGHTCTL_WORKSPACE`, or the first workspace.

```bash
cd complete_usage
go run main.go
```

### Workspace CRUD

**Location**: `workspace_crud/`

Create, read, update, and delete workspace operations.

```bash
cd workspace_crud
go run main.go
```

### Data Sources

**Location**: `datasources/`

Complete datasource management including:

- Create Databricks datasource
- Update datasource configuration
- Test connection
- Delete datasource

```bash
cd datasources
go run main.go
```

### Metrics

**Location**: `metrics/`

Demonstrates metric CRUD operations:

- List metrics
- Get metric by ID/name
- Create/update/delete metrics

```bash
cd metrics
go run main.go
```

### Delete Datasource

**Location**: `delete_datasource/`

Multiple utilities for datasource deletion and inspection:

**List all datasources:**

```bash
cd delete_datasource
go run list_sources.go
```

**Check dependencies:**

```bash
go run check_dependencies.go
```

**Detailed check:**

```bash
go run detailed_check.go
```

**Delete by ID:**

```bash
go run delete_by_id.go
```

**Delete with instructions:**

```bash
go run delete_with_instructions.go
```

### List Schemas and Tables

**Location**: `list_schemas_tables/`

List schemas and tables from a datasource.

```bash
cd list_schemas_tables
go run main.go
```

### Activate Table

**Location**: `activate_table/`

Activate profiling for specific tables in a datasource.

```bash
cd activate_table
go run main.go
```

### Trigger Status

**Location**: `trigger_status/`

Trigger a source for one table, then poll until the run completes and print its incident count. This starts data collection on the source. Needs `LIGHTCTL_WORKSPACE`, `LIGHTUP_SOURCE_NAME` and `LIGHTUP_TABLE_NAME`.

```bash
cd trigger_status
go run main.go
```

### Column Profiling

**Location**: `column_profiling/`

List a table's columns and show which ones have profiling enabled. Read-only. Needs `LIGHTCTL_WORKSPACE`, `LIGHTUP_SOURCE_NAME` and `LIGHTUP_TABLE_NAME`.

```bash
cd column_profiling
go run main.go
```

### App Users

**Location**: `app_users/`

Look up an app user by email, then by numeric ID. Read-only. Needs `LIGHTUP_USER_EMAIL`.

```bash
cd app_users
go run main.go
```

## Notes

- Most examples require a valid `LIGHTUP_REFRESH_TOKEN` in your environment or `.env` file
- Update workspace IDs and datasource IDs in the examples to match your environment
- Some examples may require specific datasources or metrics to exist in your workspace
