// Command column_profiling lists the columns of a profiled table and prints
// whether profiling is enabled for each column. It reads LIGHTCTL_WORKSPACE,
// LIGHTUP_SOURCE_NAME, and LIGHTUP_TABLE_NAME from the environment. It is
// read-only and does not change anything.
package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/hprasad98/lightup-go"
)

func main() {
	if err := run(context.Background()); err != nil {
		log.Fatal(err)
	}
}

func run(ctx context.Context) error {
	ctx, cancel := context.WithTimeout(ctx, 60*time.Second)
	defer cancel()

	workspaceName, err := requireEnv("LIGHTCTL_WORKSPACE")
	if err != nil {
		return err
	}
	sourceName, err := requireEnv("LIGHTUP_SOURCE_NAME")
	if err != nil {
		return err
	}
	tableName, err := requireEnv("LIGHTUP_TABLE_NAME")
	if err != nil {
		return err
	}

	c, err := lightup.NewClient()
	if err != nil {
		return fmt.Errorf("create client: %w", err)
	}

	workspaces, err := c.Workspace.GetWorkspacesByName(ctx, workspaceName)
	if err != nil {
		return fmt.Errorf("get workspace %q: %w", workspaceName, err)
	}
	if len(workspaces) == 0 {
		return fmt.Errorf("workspace %q not found", workspaceName)
	}
	workspaceID := workspaces[0].UUID

	sources, err := c.Source.GetSourceByName(ctx, workspaceID, sourceName)
	if err != nil {
		return fmt.Errorf("get source %q: %w", sourceName, err)
	}
	if len(sources) == 0 {
		return fmt.Errorf("source %q not found", sourceName)
	}
	sourceUUID := sources[0].Metadata.UUID

	tableUUID, err := c.Profiler.GetTableUUIDFromName(ctx, workspaceID, sourceUUID, tableName, nil)
	if err != nil {
		return fmt.Errorf("get table %q: %w", tableName, err)
	}

	columns, err := c.Profiler.ListColumns(ctx, workspaceID, sourceUUID, tableUUID)
	if err != nil {
		return fmt.Errorf("list columns: %w", err)
	}

	for _, col := range columns {
		colUUID, ok := col["uuid"].(string)
		if !ok || colUUID == "" {
			continue
		}

		colName, ok := col["name"].(string)
		if !ok || colName == "" {
			colName = colUUID
		}

		cfg, err := c.Profiler.GetColumnProfilerConfig(ctx, workspaceID, sourceUUID, tableUUID, colUUID)
		if err != nil {
			return fmt.Errorf("get profiler config for column %q: %w", colName, err)
		}

		enabledText := "unknown"
		if enabled, ok := cfg["enabled"].(bool); ok {
			enabledText = strconv.FormatBool(enabled)
		}
		fmt.Printf("%s: profiling enabled = %s\n", colName, enabledText)
	}

	return nil
}

func requireEnv(name string) (string, error) {
	val := strings.TrimSpace(os.Getenv(name))
	if val == "" {
		return "", fmt.Errorf("environment variable %s is required", name)
	}
	return val, nil
}
