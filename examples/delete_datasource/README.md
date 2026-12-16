# Delete Datasource Utilities

This folder contains multiple standalone utilities for datasource management. Each file is a separate program with its own `main` function.

## Usage

Run each utility individually:

### List All Datasources

```bash
go run list_sources.go
```

### Check Dependencies

Check what resources depend on a datasource:

```bash
go run check_dependencies.go
```

### Detailed Check

View all tables and schemas in a datasource:

```bash
go run detailed_check.go
```

### Delete by ID

Attempt to delete a specific datasource by ID:

```bash
go run delete_by_id.go
```

### Delete with Instructions

Try deletion and show UI instructions if it fails:

```bash
go run delete_with_instructions.go
```

## Note

These utilities cannot be compiled together with `go build .` because each has its own `main` function. Run them individually with `go run <filename>.go`.
