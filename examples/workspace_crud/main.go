// Package main demonstrates complete CRUD operations for Lightup workspaces.
// This example shows how to create, read, update, and delete workspaces using the Go SDK.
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
)

func main() {
	fmt.Println("Lightup Go SDK - Workspace CRUD Operations")
	fmt.Println("==========================================")

	// Initialize client
	lightupClient, err := lightup.NewClient()
	if err != nil {
		log.Fatalf("Failed to create client: %v", err)
	}

	// Perform CRUD operations
	if err := performWorkspaceCRUD(lightupClient); err != nil {
		log.Fatalf("CRUD operations failed: %v", err)
	}

	fmt.Println("\n✅ All workspace operations completed successfully!")
}

// performWorkspaceCRUD demonstrates workspace operations with user interaction
func performWorkspaceCRUD(client *lightup.Client) error {
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()

	scanner := bufio.NewScanner(os.Stdin)

	// 1. LIST - List all workspaces
	fmt.Println("\n1. LIST - List all workspaces")
	fmt.Print("Press 1 and Enter to list workspaces: ")
	if !waitForInput(scanner, "1") {
		return fmt.Errorf("operation cancelled")
	}

	fmt.Println("Listing all workspaces...")
	workspaces, err := client.Workspace.ListWorkspaces(ctx)
	if err != nil {
		return fmt.Errorf("list failed: %w", err)
	}

	if len(workspaces) == 0 {
		fmt.Println("✅ No workspaces found")
		return nil
	}

	fmt.Printf("✅ Found %d workspace(s):\n", len(workspaces))
	for i, ws := range workspaces {
		fmt.Printf("  %d. %s (UUID: %s)\n", i+1, ws.Name, ws.UUID)
	}

	// Use first workspace for READ operation
	firstWorkspace := workspaces[0]

	// 2. READ - Get workspace by ID
	fmt.Println("\n2. READ - Read workspace by ID")
	fmt.Printf("Will read workspace: %s\n", firstWorkspace.Name)
	fmt.Print("Press 1 and Enter to read workspace: ")
	if !waitForInput(scanner, "1") {
		return fmt.Errorf("operation cancelled")
	}

	fmt.Println("Reading workspace by ID...")
	readWorkspace, err := client.Workspace.GetWorkspace(ctx, firstWorkspace.UUID)
	if err != nil {
		return fmt.Errorf("read failed: %w", err)
	}
	fmt.Printf("✅ Read workspace: %s (UUID: %s)\n", readWorkspace.Name, readWorkspace.UUID)

	// 3. SEARCH - Search workspace by name
	fmt.Println("\n3. SEARCH - Search workspace by name")
	fmt.Printf("Will search for workspace: %s\n", firstWorkspace.Name)
	fmt.Print("Press 1 and Enter to search workspace: ")
	if !waitForInput(scanner, "1") {
		return fmt.Errorf("operation cancelled")
	}

	fmt.Println("Searching workspace by name...")
	foundWorkspaces, err := client.Workspace.GetWorkspacesByName(ctx, firstWorkspace.Name)
	if err != nil {
		return fmt.Errorf("search failed: %w", err)
	}
	fmt.Printf("✅ Found %d workspace(s) with name '%s'\n", len(foundWorkspaces), firstWorkspace.Name)

	// 4. INFO - Show workspace details
	fmt.Println("\n4. INFO - Show workspace details")
	fmt.Print("Press 1 and Enter to show details: ")
	if !waitForInput(scanner, "1") {
		return fmt.Errorf("operation cancelled")
	}

	fmt.Println("Workspace details:")
	fmt.Printf("✅ Name: %s\n", readWorkspace.Name)
	fmt.Printf("✅ UUID: %s\n", readWorkspace.UUID)
	fmt.Printf("✅ Description: %s\n", readWorkspace.Description)

	return nil
}

// waitForInput waits for user to input the expected value
func waitForInput(scanner *bufio.Scanner, expected string) bool {
	if scanner.Scan() {
		input := strings.TrimSpace(scanner.Text())
		if input == expected {
			return true
		}
		fmt.Printf("Invalid input '%s'. Expected '%s'. Operation cancelled.\n", input, expected)
	}
	return false
}
