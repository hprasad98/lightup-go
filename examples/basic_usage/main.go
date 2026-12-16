// Package main demonstrates basic usage of the Lightup Go SDK.
// This example shows how to create a client, list workspaces, and find workspaces by name.
package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/hprasad98/lightup-go"
)

// main demonstrates basic Lightup SDK operations including workspace management.
// It creates a client and performs workspace operations with proper error handling.
func main() {
	fmt.Println("Lightup Go SDK - Basic Usage Example")
	fmt.Println("====================================")

	// Example: Credential loading fallback order
	// 1. If ~/.lightup/credential/*.json exists, it will be used automatically
	// 2. Else, if LIGHTCTL_CREDENTIAL_PATH env var is set, it will be used
	// 3. Else, you can pass baseURL and refreshToken directly
	// 4. Else, you can pass clusterID and refreshToken directly

	// Example using input params (if no credential file or env var).
	// Alternatively use lightup.WithClusterID("<cluster-id>") instead of WithBaseURL.
	baseURL := "https://app.test.lightup.ai" // Replace with actual base URL
	refreshToken := os.Getenv("LIGHTUP_REFRESH_TOKEN")

	client, err := lightup.NewClient(
		lightup.WithBaseURL(baseURL),
		lightup.WithRefreshToken(refreshToken),
	)
	if err != nil {
		log.Fatalf("Failed to create client: %v", err)
	}

	if err := listWorkspaces(client); err != nil {
		log.Fatalf("Failed to list workspaces: %v", err)
	}

	if name := os.Getenv("LIGHTCTL_WORKSPACE"); name != "" {
		if err := getWorkspaceByName(client, name); err != nil {
			log.Printf("Warning: %v", err)
		}
	}
}

// listWorkspaces retrieves and displays all workspaces accessible to the authenticated user.
// It demonstrates how to use the Workspace client to fetch workspace data with proper
// context handling and timeout management.
//
// Parameters:
//   - client: Initialized Lightup client with authentication
//
// Returns:
//   - error: Any error encountered during the workspace listing operation
func listWorkspaces(client *lightup.Client) error {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	fmt.Println("Fetching workspaces...")
	workspaces, err := client.Workspace.ListWorkspaces(ctx)
	if err != nil {
		return fmt.Errorf("failed to fetch workspaces: %w", err)
	}

	fmt.Printf("\nFound %d workspace(s):\n", len(workspaces))
	for i, workspace := range workspaces {
		fmt.Printf("%d. %s (UUID: %s)\n", i+1, workspace.Name, workspace.UUID)
	}

	if len(workspaces) == 0 {
		fmt.Println("No workspaces found. Make sure you have access to at least one workspace.")
	}

	return nil
}

// getWorkspaceByName searches for and displays a workspace with the specified name.
// This function demonstrates how to query workspaces by name and handle cases where
// no matching workspace is found.
//
// Parameters:
//   - client: Initialized Lightup client with authentication
//   - name: The exact name of the workspace to search for (case-sensitive)
//
// Returns:
//   - error: Any error encountered during the workspace search operation
//
// Note: Workspace names are not unique, so this function returns the first match found.
func getWorkspaceByName(client *lightup.Client, name string) error {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	workspaces, err := client.Workspace.GetWorkspacesByName(ctx, name)
	if err != nil {
		return fmt.Errorf("failed to fetch workspaces: %w", err)
	}

	if len(workspaces) == 0 {
		fmt.Printf("No workspace found with name: %s\n", name)
		return nil
	}

	fmt.Println(workspaces[0].Config)
	fmt.Println(workspaces[0].CreatedAt)
	fmt.Printf("Found workspace: %s (UUID: %s)\n", workspaces[0].Name, workspaces[0].UUID)
	return nil
}
