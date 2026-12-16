// Package main demonstrates how to enable/activate a table and its columns for profiling
// using the Lightup Go SDK.
//
// This example shows:
// 1. Loading credentials from the credential file
// 2. Getting a workspace and data source
// 3. Finding a specific table by name
// 4. Listing columns in that table
// 5. Activating (enabling) columns for profiling
package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"time"

	"github.com/hprasad98/lightup-go"
)

func main() {
	fmt.Println("Lightup Go SDK - Activate/Enable Table Example")
	fmt.Println("==============================================")
	fmt.Println()

	// Set up credential file path from the workspace root
	credFile := "../../lightup-api-credential.json"
	absCredFile, err := filepath.Abs(credFile)
	if err == nil {
		if _, err := os.Stat(absCredFile); err == nil {
			fmt.Printf("✓ Using credential file: %s\n", absCredFile)
			if err := os.Setenv("LIGHTCTL_CREDENTIAL_PATH", absCredFile); err != nil {
				log.Printf("Warning: could not set LIGHTCTL_CREDENTIAL_PATH: %v", err)
			}
		}
	}

	// Create a new Lightup client
	client, err := lightup.NewClient()
	if err != nil {
		log.Fatalf("Failed to create client: %v", err)
	}

	// Set up context with timeout
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()

	// Get workspace ID
	workspaceID, err := getWorkspaceID(ctx, client)
	if err != nil {
		log.Fatalf("Failed to get workspace: %v", err)
	}
	fmt.Printf("✓ Using workspace ID: %s\n", workspaceID)

	// Get source ID (first available source)
	sourceID, err := getSourceID(ctx, client, workspaceID)
	if err != nil {
		log.Fatalf("Failed to get source: %v", err)
	}
	fmt.Printf("✓ Using source ID: %s\n", sourceID)

	// Get table ID by name
	tableName := "brand_customer_sales_daily"
	tableID, tableData, err := getTableByName(ctx, client, workspaceID, sourceID, tableName)
	if err != nil {
		log.Fatalf("Failed to get table: %v", err)
	}
	fmt.Printf("✓ Found table: %s\n", tableName)
	fmt.Printf("  Table ID: %s\n", tableID)
	fmt.Println()

	// Print table information BEFORE activation
	fmt.Println("Table Status BEFORE activation:")
	printTableInfo(tableData)
	fmt.Println()

	// Check current enabled status
	isCurrentlyEnabled := isTableEnabled(tableData)
	fmt.Printf("Current Status: %v\n\n", isCurrentlyEnabled)

	// Activate profiling for the table using the SDK method
	fmt.Println("Enabling profiler for table...")
	result, err := client.Source.ActivateTable(ctx, workspaceID, sourceID, tableID, true)
	if err != nil {
		fmt.Printf("⚠ Warning: Failed to activate table: %v\n", err)
	} else {
		fmt.Println("✓ Table profiler activated successfully!")
		fmt.Printf("  Result: %+v\n", result)
	}
	fmt.Println()

	// Get updated table information AFTER activation
	fmt.Println("Fetching updated table status...")
	_, updatedTableData, err := getTableByName(ctx, client, workspaceID, sourceID, tableName)
	isNowEnabled := false
	if err != nil {
		fmt.Printf("⚠ Warning: Failed to fetch updated table data: %v\n", err)
	} else {
		fmt.Println("Table Status AFTER enabling profiler:")
		printTableInfo(updatedTableData)

		isNowEnabled = isTableEnabled(updatedTableData)
		fmt.Printf("Updated Status: %v\n", isNowEnabled)

		if isNowEnabled && !isCurrentlyEnabled {
			fmt.Println("\n✓ SUCCESS: Table profiling is now ENABLED!")
		} else if isNowEnabled {
			fmt.Println("\n✓ Table profiling is already ENABLED")
		} else {
			fmt.Println("\n⚠ Table profiling is still DISABLED")
		}
	}
	fmt.Println()

	// Disable profiling for the table using the SDK method
	fmt.Println("===== DISABLING TABLE PROFILER =====")
	fmt.Println()
	fmt.Println("Disabling profiler for table...")
	result, err = client.Source.ActivateTable(ctx, workspaceID, sourceID, tableID, false)
	if err != nil {
		fmt.Printf("⚠ Warning: Failed to disable table: %v\n", err)
	} else {
		fmt.Println("✓ Table profiler disabled successfully!")
		fmt.Printf("  Result: %+v\n", result)
	}
	fmt.Println()

	// Get updated table information AFTER disabling
	fmt.Println("Fetching updated table status...")
	_, finalTableData, err := getTableByName(ctx, client, workspaceID, sourceID, tableName)
	if err != nil {
		fmt.Printf("⚠ Warning: Failed to fetch updated table data: %v\n", err)
	} else {
		fmt.Println("Table Status AFTER disabling profiler:")
		printTableInfo(finalTableData)

		isFinallyDisabled := !isTableEnabled(finalTableData)
		fmt.Printf("Final Status: %v\n", isFinallyDisabled)

		if isFinallyDisabled && isNowEnabled {
			fmt.Println("\n✓ SUCCESS: Table profiling is now DISABLED!")
		} else if isFinallyDisabled {
			fmt.Println("\n✓ Table profiling is already DISABLED")
		} else {
			fmt.Println("\n⚠ Table profiling is still ENABLED")
		}
	}
}
func getWorkspaceID(ctx context.Context, client *lightup.Client) (string, error) {
	// Check for environment variable
	if workspaceID := os.Getenv("LIGHTUP_WORKSPACE_ID"); workspaceID != "" {
		return workspaceID, nil
	}

	// Check for workspace name in environment
	if workspaceName := os.Getenv("LIGHTCTL_WORKSPACE"); workspaceName != "" {
		workspaces, err := client.Workspace.GetWorkspacesByName(ctx, workspaceName)
		if err != nil {
			return "", fmt.Errorf("failed to get workspace by name: %w", err)
		}
		if len(workspaces) == 0 {
			return "", fmt.Errorf("workspace '%s' not found", workspaceName)
		}
		return workspaces[0].UUID, nil
	}

	// Fall back to first available workspace
	workspaces, err := client.Workspace.ListWorkspaces(ctx)
	if err != nil {
		return "", fmt.Errorf("failed to list workspaces: %w", err)
	}
	if len(workspaces) == 0 {
		return "", fmt.Errorf("no workspaces found")
	}
	return workspaces[0].UUID, nil
}

// getSourceID retrieves the first available source in the workspace
func getSourceID(ctx context.Context, client *lightup.Client, workspaceID string) (string, error) {
	sources, err := client.Source.ListSources(ctx, workspaceID)
	if err != nil {
		return "", fmt.Errorf("failed to list sources: %w", err)
	}

	if len(sources) == 0 {
		return "", fmt.Errorf("no sources found in workspace")
	}

	// Try to use UUID first, then fall back to Name
	sourceID := sources[0].Metadata.UUID
	if sourceID == "" {
		sourceID = sources[0].Metadata.Name
	}

	return sourceID, nil
}

// getTableIDByName searches for a table by name and returns its ID and data
func getTableByName(ctx context.Context, client *lightup.Client, workspaceID, sourceID, tableName string) (string, map[string]interface{}, error) {
	tables, err := client.Source.ListTables(ctx, workspaceID, sourceID)
	if err != nil {
		return "", nil, fmt.Errorf("failed to list tables: %w", err)
	}

	if len(tables) == 0 {
		return "", nil, fmt.Errorf("no tables found in source")
	}

	// Search for the table by name
	for _, table := range tables {
		if name, ok := table["name"].(string); ok && name == tableName {
			// Try to get the table ID
			if id, ok := table["uuid"].(string); ok {
				return id, table, nil
			}
			if id, ok := table["id"].(string); ok {
				return id, table, nil
			}
		}
	}

	// If exact match not found, return first table as fallback
	fmt.Printf("⚠ Table '%s' not found in list, using first available table\n", tableName)
	table := tables[0]

	if uuid, ok := table["uuid"].(string); ok {
		return uuid, table, nil
	}
	if id, ok := table["id"].(string); ok {
		return id, table, nil
	}

	return "", nil, fmt.Errorf("could not determine table ID from table data")
}

// printTableInfo prints information about a table
func printTableInfo(tableData map[string]interface{}) {
	fmt.Println("Table Information:")

	if name, ok := tableData["tableName"].(string); ok {
		fmt.Printf("  Name: %s\n", name)
	}

	if schema, ok := tableData["schemaName"].(string); ok {
		fmt.Printf("  Schema: %s\n", schema)
	}

	// Show profiler configuration status
	if profConfig, ok := tableData["profilerConfig"].(map[string]interface{}); ok {
		fmt.Println("  Profiler Configuration:")
		if enabled, ok := profConfig["enabled"].(bool); ok {
			statusStr := "DISABLED"
			if enabled {
				statusStr = "ENABLED"
			}
			fmt.Printf("    - Enabled: %v (%s)\n", enabled, statusStr)
		}
		if window, ok := profConfig["window"].(string); ok {
			fmt.Printf("    - Window: %s\n", window)
		}
		if pollingWindow, ok := profConfig["pollingWindow"].(string); ok {
			fmt.Printf("    - Polling Window: %s\n", pollingWindow)
		}
	}

	// Show status
	if status, ok := tableData["status"].(map[string]interface{}); ok {
		fmt.Println("  Status:")
		if dpStatus, ok := status["dataProfilerStatus"].(map[string]interface{}); ok {
			if runStatus, ok := dpStatus["runStatus"].(string); ok {
				fmt.Printf("    - Run Status: %s\n", runStatus)
			}
		}
	}
}

// isTableEnabled checks if a table's profiling is enabled
func isTableEnabled(tableData map[string]interface{}) bool {
	if profConfig, ok := tableData["profilerConfig"].(map[string]interface{}); ok {
		if enabled, ok := profConfig["enabled"].(bool); ok {
			return enabled
		}
	}
	return false
}
