// Package main demonstrates listing schemas and tables from a data source using the Lightup Go SDK.
package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"time"

	"github.com/hprasad98/lightup-go"
)

func main() {
	fmt.Println("Lightup Go SDK - List Schemas and Tables Example")
	fmt.Println("=============================================")

	// Create Lightup client
	client, err := lightup.NewClient(
		lightup.WithBaseURL("https://app.test.lightup.ai"),
		lightup.WithRefreshToken("REDACTED_TOKEN"),
	)
	if err != nil {
		log.Fatalf("Failed to create client: %v", err)
	}

	ctx := context.Background()
	workspaceID := "00000000-0000-0000-0000-000000000000"

	// Target schema to inspect
	targetSchema := "customer360"

	// First list all sources to get their IDs
	fmt.Println("\nListing sources...")
	sources, err := client.Source.ListSources(ctx, workspaceID)
	if err != nil {
		log.Fatalf("Failed to list sources: %v", err)
	}

	if len(sources) == 0 {
		log.Fatalf("No sources found in workspace %s", workspaceID)
	}

	fmt.Printf("Found %d sources:\n", len(sources))

	// Print detailed source information
	for i, source := range sources {
		fmt.Printf("\nSource #%d Details:\n", i+1)
		fmt.Printf("  Name (from Metadata): %s\n", source.Metadata.Name)
		fmt.Printf("  Type: %s\n", source.Type)
		fmt.Printf("  UUID: %s\n", source.Metadata.UUID)
		fmt.Printf("  Workspace ID: %s\n", source.Metadata.WorkspaceID)
		if source.Spec != nil {
			fmt.Printf("  Spec: %+v\n", source.Spec)
			if conn, ok := source.Spec["connection"].(map[string]interface{}); ok {
				fmt.Printf("  Connection Type: %v\n", conn["type"])
			}
		}
	}

	fmt.Println("\nFetching schemas and tables for each source...")
	for _, source := range sources {
		if source.Metadata.UUID == "" {
			fmt.Printf("\nSkipping source (Name: %s): missing UUID\n", source.Metadata.Name)
			continue
		}

		fmt.Printf("\n=== Source: %s (UUID: %s) ===\n", source.Metadata.Name, source.Metadata.UUID)

		// List schemas for this source
		fmt.Println("Listing schemas...")
		// Add a small delay before API call to prevent rate limiting
		time.Sleep(500 * time.Millisecond)

		schemas, err := client.Source.ListSchemas(ctx, workspaceID, source.Metadata.UUID)
		if err != nil {
			fmt.Printf("Failed to list schemas: %v\n", err)
			continue
		}

		// Look for the specific target schema only
		found := false
		for _, schema := range schemas {
			// Safe access for schema name
			schemaNameVal, ok := schema["name"]
			if !ok || schemaNameVal == nil {
				continue
			}
			schemaName, ok := schemaNameVal.(string)
			if !ok {
				continue
			}

			if schemaName != targetSchema {
				continue
			}

			// Only consider schema if active (profilerConfig.enabled == true)
			profVal, ok := schema["profilerConfig"]
			if !ok || profVal == nil {
				continue
			}
			profCfg, ok := profVal.(map[string]interface{})
			if !ok {
				continue
			}
			enabledVal, ok := profCfg["enabled"]
			if !ok || enabledVal == nil {
				continue
			}
			enabled, ok := enabledVal.(bool)
			if !ok || !enabled {
				continue
			}

			found = true
			fmt.Printf("\n📁 Schema: %s\n", schemaName)

			// List tables for this source
			fmt.Printf("   Loading tables...\n")
			tables, err := client.Source.ListTables(ctx, workspaceID, source.Metadata.UUID)
			if err != nil {
				fmt.Printf("   Failed to list tables: %v\n", err)
				break
			}

			// Debug: dump raw tables response to inspect fields for filtering
			if raw, jerr := json.MarshalIndent(tables, "", "  "); jerr == nil {
				fmt.Printf("\n   DEBUG: raw tables response:\n%s\n", string(raw))
			}

			// Filter and list only active tables for this schema
			for _, table := range tables {
				sVal, ok := table["schema_name"]
				if !ok || sVal == nil {
					continue
				}
				sName, ok := sVal.(string)
				if !ok || sName != schemaName {
					continue
				}

				// Only list active tables (profilerConfig.enabled == true)
				profVal, ok := table["profilerConfig"]
				if !ok || profVal == nil {
					continue
				}
				profCfg, ok := profVal.(map[string]interface{})
				if !ok {
					continue
				}
				enabledVal, ok := profCfg["enabled"]
				if !ok || enabledVal == nil {
					continue
				}
				enabled, ok := enabledVal.(bool)
				if !ok || !enabled {
					continue
				}

				tVal, ok := table["name"]
				if !ok || tVal == nil {
					fmt.Printf("   📊 Table: <unknown>\n")
					continue
				}
				tName, ok := tVal.(string)
				if !ok {
					fmt.Printf("   📊 Table: <invalid-name>\n")
					continue
				}
				fmt.Printf("   📊 Table: %s\n", tName)
			}
			break
		}
		if !found {
			fmt.Printf("\nSchema '%s' not found or not active in source %s\n", targetSchema, source.Metadata.Name)
		}

		// Add a small delay between sources to prevent rate limiting
		time.Sleep(1 * time.Second)
	}
}
