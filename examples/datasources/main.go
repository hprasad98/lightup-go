// Package main demonstrates data source operations using the Lightup Go SDK.
// This example shows how to list and manage data sources within workspaces.
package main

import (
	"bufio"
	"context"
	"fmt"
	"log"
	"os"
	"strings"
	"time"

	"github.com/hprasad98/lightup-go"
	"github.com/hprasad98/lightup-go/client"
)

func main() {
	fmt.Println("Lightup Go SDK - Data Sources Example")
	fmt.Println("=====================================")

	// Load .env file
	loadEnv(".env")

	// Debug: Show loaded environment variables
	fmt.Printf("Loaded DATABRICKS_TOKEN: %s\n", maskToken(os.Getenv("DATABRICKS_TOKEN")))
	fmt.Printf("Loaded DATABRICKS_WORKSPACE_URL: %s\n", os.Getenv("DATABRICKS_WORKSPACE_URL"))
	fmt.Printf("Loaded DATABRICKS_HTTP_PATH: %s\n", os.Getenv("DATABRICKS_HTTP_PATH"))
	fmt.Printf("Loaded LIGHTCTL_WORKSPACE: %s\n", os.Getenv("LIGHTCTL_WORKSPACE"))
	fmt.Println()

	client, err := lightup.NewClient()
	if err != nil {
		log.Fatalf("Failed to create client: %v", err)
	}

	if err := demonstrateDataSources(client); err != nil {
		log.Fatalf("Data source operations failed: %v", err)
	}
}

func demonstrateDataSources(client *lightup.Client) error {
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()

	// Read connection details from the environment (see .env.example).
	databricksToken := os.Getenv("DATABRICKS_TOKEN")
	databricksWorkspaceURL := os.Getenv("DATABRICKS_WORKSPACE_URL")
	databricksHTTPPath := os.Getenv("DATABRICKS_HTTP_PATH")
	lightctlWorkspace := os.Getenv("LIGHTCTL_WORKSPACE")

	// Get workspace ID
	var workspaceID string
	if lightctlWorkspace != "" {
		workspaces, err := client.Workspace.GetWorkspacesByName(ctx, lightctlWorkspace)
		if err != nil {
			return fmt.Errorf("failed to get workspace by name: %w", err)
		}
		if len(workspaces) == 0 {
			return fmt.Errorf("workspace '%s' not found", lightctlWorkspace)
		}
		workspaceID = workspaces[0].UUID
	} else {
		workspaces, err := client.Workspace.ListWorkspaces(ctx)
		if err != nil {
			return fmt.Errorf("failed to list workspaces: %w", err)
		}
		if len(workspaces) == 0 {
			return fmt.Errorf("no workspaces found")
		}
		workspaceID = workspaces[0].UUID
	}
	fmt.Printf("Using workspace ID: %s\n", workspaceID)

	// List existing data sources
	fmt.Println("\nFetching existing data sources...")
	sources, err := client.Source.ListSources(ctx, workspaceID)
	if err != nil {
		return fmt.Errorf("failed to list data sources: %w", err)
	}

	fmt.Printf("Found %d existing data source(s):\n", len(sources))
	for i, source := range sources {
		// Try both Name and Metadata.Name fields
		name := source.Metadata.Name
		if name == "" {
			name = source.Metadata.Name
		}
		if name == "" {
			name = "<unnamed>"
		}
		uuid := source.Metadata.UUID
		if uuid == "" {
			uuid = "<no-uuid>"
		}
		fmt.Printf("%d. %s (Type: %s, UUID: %s)\n",
			i+1, name, source.Type, uuid)
	}

	// Create new Databricks datasource if environment variables are provided
	if databricksToken != "" && databricksWorkspaceURL != "" && databricksHTTPPath != "" {
		fmt.Println("\n--- Creating Databricks Data Source ---")
		if err := createDatabricksSource(ctx, client, workspaceID, databricksToken, databricksWorkspaceURL, databricksHTTPPath); err != nil {
			fmt.Printf("Failed to create datasource: %v\n", err)
		}
	} else {
		fmt.Println("\nSkipping datasource creation - missing Databricks environment variables")
		fmt.Println("Set DATABRICKS_TOKEN, DATABRICKS_WORKSPACE_URL, DATABRICKS_HTTP_PATH to create a datasource")
	}

	return nil
}

func createDatabricksSource(ctx context.Context, lightupClient *lightup.Client, workspaceID, token, workspaceURL, httpPath string) error {
	datasourceName := "example_databricks_source1"
	catalogName := "test"

	// Check if datasource already exists
	existingSources, err := lightupClient.Source.GetSourceByName(ctx, workspaceID, datasourceName)
	if err == nil && len(existingSources) > 0 {
		fmt.Printf("Datasource '%s' already exists.\n", datasourceName)
		return nil
	}

	fmt.Printf("Creating new datasource with name: '%s'\n", datasourceName)

	// Create the source with required configuration
	source := &client.Source{
		Type: "source",
		Spec: map[string]interface{}{
			"connection": map[string]interface{}{
				"type":         "databricks",
				"workspaceUrl": workspaceURL,
				"httpPath":     httpPath,
				"token":        token,
				"catalog":      catalogName,
			},
			"governance": map[string]interface{}{
				"allowPreviewsWhenPaused":            false,
				"allowRawDataSamples":                true,
				"allowRecordStorage":                 true,
				"cacheFailingRecordsCount":           false,
				"indexedTimestampColumnsOnly":        false,
				"maxBackfillDurationInSeconds":       63244800,
				"maxCategoricalDistinctCount":        50000,
				"maxCategoricalDistinctPercent":      50,
				"maxQueryRetries":                    3,
				"saveCompleteFullCompareDiffSamples": false,
			},
			"isLive":          true,
			"pollingInterval": 300,
			"profiler": map[string]interface{}{
				"enabled":      true,
				"forceScan":    false,
				"scanInterval": 3600,
				"schemaListChange": map[string]interface{}{
					"enabled": false,
					"monitoring": map[string]interface{}{
						"alertConfig": map[string]interface{}{
							"isMuted": true,
						},
						"enabled": false,
					},
				},
			},
		},
	}

	// Set metadata fields
	source.Metadata.Name = datasourceName

	// Create the datasource
	fmt.Println("Calling CreateSource API...")
	created, createErr := lightupClient.Source.CreateSource(ctx, workspaceID, source)
	if createErr != nil {
		return fmt.Errorf("failed to create datasource: %w", createErr)
	}

	if created == nil {
		return fmt.Errorf("received nil response from CreateSource")
	}

	if created.Metadata.UUID == "" {
		return fmt.Errorf("created source has empty UUID")
	}

	// Verify the created source
	fmt.Printf("✅ Successfully created datasource: %s (UUID: %s)\n", created.Metadata.Name, created.Metadata.UUID)

	// Double check if the source exists in the list
	time.Sleep(2 * time.Second) // Give API a moment to reflect the change
	sources, listErr := lightupClient.Source.ListSources(ctx, workspaceID)
	if listErr != nil {
		fmt.Printf("⚠️ Warning: Could not verify source creation: %v\n", listErr)
		return nil
	}

	for _, s := range sources {
		if s.Metadata.UUID == created.Metadata.UUID {
			fmt.Printf("✅ Verified source exists in listing with UUID: %s\n", s.Metadata.UUID)
			return nil
		}
	}

	fmt.Println("⚠️ Warning: Created source not found in listing. It might take some time to appear.")
	return nil
}

// loadEnv loads environment variables from .env file
func loadEnv(filename string) {
	file, err := os.Open(filename)
	if err != nil {
		return // .env file is optional
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		parts := strings.SplitN(line, "=", 2)
		if len(parts) == 2 {
			key := strings.TrimSpace(parts[0])
			value := strings.Trim(strings.TrimSpace(parts[1]), `"`)
			if err := os.Setenv(key, value); err != nil {
				log.Printf("Warning: could not set %s: %v", key, err)
			}
		}
	}
}

// maskToken masks sensitive token for display
func maskToken(token string) string {
	if token == "" {
		return "<not set>"
	}
	if len(token) > 8 {
		return token[:4] + "****" + token[len(token)-4:]
	}
	return "****"
}
