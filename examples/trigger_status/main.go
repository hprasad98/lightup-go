// Package main shows how to trigger a table and poll for completion.
// It reads LIGHTCTL_WORKSPACE, LIGHTUP_SOURCE_NAME and LIGHTUP_TABLE_NAME.
// Running it starts data collection on the source.
package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/hprasad98/lightup-go"
	"github.com/hprasad98/lightup-go/client"
)

func main() {
	if err := run(context.Background()); err != nil {
		log.Fatal(err)
	}
}

func run(ctx context.Context) error {
	workspaceName := os.Getenv("LIGHTCTL_WORKSPACE")
	sourceName := os.Getenv("LIGHTUP_SOURCE_NAME")
	tableName := os.Getenv("LIGHTUP_TABLE_NAME")
	for _, setting := range []struct{ name, value string }{
		{"LIGHTCTL_WORKSPACE", workspaceName},
		{"LIGHTUP_SOURCE_NAME", sourceName},
		{"LIGHTUP_TABLE_NAME", tableName},
	} {
		if setting.value == "" {
			return fmt.Errorf("required environment variable %s is empty", setting.name)
		}
	}

	c, err := lightup.NewClient()
	if err != nil {
		return fmt.Errorf("create client: %w", err)
	}
	workspaces, err := c.Workspace.GetWorkspacesByName(ctx, workspaceName)
	if err != nil {
		return fmt.Errorf("find workspace: %w", err)
	}
	if len(workspaces) == 0 {
		return fmt.Errorf("workspace %q not found", workspaceName)
	}
	workspaceID := workspaces[0].UUID
	sources, err := c.Source.GetSourceByName(ctx, workspaceID, sourceName)
	if err != nil {
		return fmt.Errorf("find source: %w", err)
	}
	if len(sources) == 0 {
		return fmt.Errorf("source %q not found", sourceName)
	}
	sourceID := sources[0].Metadata.UUID
	tableID, err := c.Profiler.GetTableUUIDFromName(ctx, workspaceID, sourceID, tableName, nil)
	if err != nil {
		return fmt.Errorf("find table: %w", err)
	}
	id := "lightup-go-" + time.Now().UTC().Format("20060102T150405.000000000")
	if _, err := c.Source.TriggerSource(ctx, workspaceID, sourceID, map[string]interface{}{
		"tableUuids": []string{tableID}, "userDefinedId": id,
	}); err != nil {
		return fmt.Errorf("trigger source: %w", err)
	}

	ctx, cancel := context.WithTimeout(ctx, 10*time.Minute)
	defer cancel()
	ticker := time.NewTicker(5 * time.Second)
	defer ticker.Stop()
	var previous string
	printed := false
	for {
		status, err := c.Source.GetTriggerStatus(ctx, workspaceID, sourceID, id)
		if ctx.Err() != nil {
			return fmt.Errorf("wait for trigger %s: %w", id, ctx.Err())
		}
		if err != nil {
			return fmt.Errorf("get trigger status: %w", err)
		}
		if status != nil {
			if !printed || status.Status != previous {
				fmt.Printf("status: %s\n", status.Status)
				previous, printed = status.Status, true
			}
			if status.Status == client.TriggerStatusCompleted {
				fmt.Printf("incidents: %d\n", status.IncidentsCount)
				return nil
			}
		}
		select {
		case <-ctx.Done():
			return fmt.Errorf("wait for trigger %s: %w", id, ctx.Err())
		case <-ticker.C:
		}
	}
}
