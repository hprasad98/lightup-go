package main

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"strings"

	"github.com/hprasad98/lightup-go"
)

func main() {
	loadEnv(".env")

	// Clear cluster ID to prevent override of base URL
	if err := os.Unsetenv("LIGHTUP_CLUSTER_ID"); err != nil {
		log.Printf("Warning: could not unset LIGHTUP_CLUSTER_ID: %v", err)
	}

	// Load refresh token from credential file
	credentialPath := "../../lightup-api-credential.json"
	if refreshToken, err := loadRefreshTokenFromFile(credentialPath); err == nil && refreshToken != "" {
		if err := os.Setenv("LIGHTUP_REFRESH_TOKEN", refreshToken); err != nil {
			log.Printf("Warning: could not set LIGHTUP_REFRESH_TOKEN: %v", err)
		}
	}

	// Create Lightup client with the correct base URL
	lightupClient, err := lightup.NewClient(
		lightup.WithBaseURL("https://app.test.lightup.ai"),
	)
	if err != nil {
		log.Fatalf("Failed to create client: %v", err)
	}

	if err := metricsOperations(lightupClient); err != nil {
		log.Fatalf("Failed to perform metrics operations: %v", err)
	}
}

func metricsOperations(lightupClient *lightup.Client) error {
	ctx := context.Background()
	workspaceID := "00000000-0000-0000-0000-000000000000"

	fmt.Println("Demonstrating Metrics Client CRUD Operations")
	fmt.Println("============================================")

	// 1. List existing metrics
	fmt.Println("\n1. Listing existing metrics...")
	metrics, err := lightupClient.Metric.ListMetrics(ctx, workspaceID)
	if err != nil {
		return fmt.Errorf("failed to list metrics: %w", err)
	}
	fmt.Printf("Found %d existing metrics\n", len(metrics))

	// Display first few metrics if any exist
	for i, metric := range metrics {
		if i >= 3 { // Show only first 3
			fmt.Printf("... and %d more metrics\n", len(metrics)-3)
			break
		}
		if metadata, ok := metric["metadata"].(map[string]interface{}); ok {
			if name, ok := metadata["name"].(string); ok {
				if uuid, ok := metadata["uuid"].(string); ok {
					fmt.Printf("  - %s (ID: %s)\n", name, uuid)
				}
			}
		}
	}

	// 2. Demonstrate other CRUD methods (without actual creation due to complexity)
	fmt.Println("\n2. Available CRUD Operations:")
	fmt.Println("   ✓ ListMetrics() - List all metrics in workspace")
	fmt.Println("   ✓ GetMetric(id) - Get specific metric by ID")
	fmt.Println("   ✓ GetMetricByName(name) - Search metrics by name")
	fmt.Println("   ✓ CreateMetric(data) - Create new metric")
	fmt.Println("   ✓ UpdateMetric(id, data, force) - Update existing metric")
	fmt.Println("   ✓ DeleteMetric(id, force) - Delete metric")

	// 3. Search for specific metric: "Brand Null Check ‑ App Shopper Rate"
	targetMetricName := "Brand Null Check ‑ App Shopper Rate"
	fmt.Printf("\n3. Searching for metric: '%s'...\n", targetMetricName)
	foundMetrics, err := lightupClient.Metric.GetMetricByName(ctx, workspaceID, targetMetricName)
	if err != nil {
		fmt.Printf("Error searching for metric: %v\n", err)
	} else if len(foundMetrics) > 0 {
		fmt.Printf("Found %d metric(s) matching '%s'\n", len(foundMetrics), targetMetricName)
		for i, metric := range foundMetrics {
			fmt.Printf("\n--- Metric %d Details ---\n", i+1)
			prettyPrintMetric(metric)

			// Save to JSON file
			filename := fmt.Sprintf("metric_%d.json", i+1)
			if err := saveMetricToJSON(metric, filename); err != nil {
				fmt.Printf("Error saving metric to JSON: %v\n", err)
			} else {
				fmt.Printf("✓ Metric saved to %s\n", filename)
			}
		}
	} else {
		fmt.Printf("No metrics found with name '%s'\n", targetMetricName)

		// Search for metrics containing "Brand" as fallback
		fmt.Println("\nSearching for metrics containing 'Brand'...")
		brandMetrics := make([]map[string]interface{}, 0)
		for _, metric := range metrics {
			if metadata, ok := metric["metadata"].(map[string]interface{}); ok {
				if name, ok := metadata["name"].(string); ok {
					if strings.Contains(strings.ToLower(name), "brand") {
						brandMetrics = append(brandMetrics, metric)
					}
				}
			}
		}

		// Further filter for "Null Check" and "App Shopper"
		nullCheckMetrics := make([]map[string]interface{}, 0)
		appShopperMetrics := make([]map[string]interface{}, 0)

		for _, metric := range brandMetrics {
			if metadata, ok := metric["metadata"].(map[string]interface{}); ok {
				if name, ok := metadata["name"].(string); ok {
					if strings.Contains(strings.ToLower(name), "null check") {
						nullCheckMetrics = append(nullCheckMetrics, metric)
					}
					if strings.Contains(strings.ToLower(name), "app shopper") {
						appShopperMetrics = append(appShopperMetrics, metric)
					}
				}
			}
		}

		if len(nullCheckMetrics) > 0 {
			fmt.Printf("\nFound %d metric(s) with 'Null Check':\n", len(nullCheckMetrics))
			for i, metric := range nullCheckMetrics {
				if i >= 10 {
					fmt.Printf("... and %d more\n", len(nullCheckMetrics)-10)
					break
				}
				if metadata, ok := metric["metadata"].(map[string]interface{}); ok {
					if name, ok := metadata["name"].(string); ok {
						if uuid, ok := metadata["uuid"].(string); ok {
							fmt.Printf("  %d. %s (ID: %s)\n", i+1, name, uuid)
						}
					}
				}
			}
		}

		if len(appShopperMetrics) > 0 {
			fmt.Printf("\nFound %d metric(s) with 'App Shopper':\n", len(appShopperMetrics))
			for i, metric := range appShopperMetrics {
				if i >= 10 {
					fmt.Printf("... and %d more\n", len(appShopperMetrics)-10)
					break
				}
				if metadata, ok := metric["metadata"].(map[string]interface{}); ok {
					if name, ok := metadata["name"].(string); ok {
						if uuid, ok := metadata["uuid"].(string); ok {
							fmt.Printf("  %d. %s (ID: %s)\n", i+1, name, uuid)

							// Download this metric
							fmt.Printf("\n--- Downloading metric details for: %s ---\n", name)
							metric, err := lightupClient.Metric.GetMetric(ctx, workspaceID, uuid)
							if err != nil {
								fmt.Printf("Error fetching metric: %v\n", err)
							} else {
								prettyPrintMetric(metric)

								// Save to JSON file
								filename := fmt.Sprintf("metric_%s.json", uuid)
								if err := saveMetricToJSON(metric, filename); err != nil {
									fmt.Printf("Error saving metric to JSON: %v\n", err)
								} else {
									fmt.Printf("✓ Metric saved to %s\n", filename)
								}
							}
						}
					}
				}
			}
		}

		if len(nullCheckMetrics) == 0 && len(appShopperMetrics) == 0 {
			fmt.Printf("Found %d metric(s) containing 'Brand' (showing first 10):\n", len(brandMetrics))
			for i, metric := range brandMetrics {
				if i >= 10 {
					fmt.Printf("... and %d more\n", len(brandMetrics)-10)
					break
				}
				if metadata, ok := metric["metadata"].(map[string]interface{}); ok {
					if name, ok := metadata["name"].(string); ok {
						if uuid, ok := metadata["uuid"].(string); ok {
							fmt.Printf("  %d. %s (ID: %s)\n", i+1, name, uuid)
						}
					}
				}
			}
		}
	}

	fmt.Println("\nNote: Metric creation requires complex configuration with data sources,")
	fmt.Println("tables, and value columns. The MetricClient provides full CRUD capability")
	fmt.Println("matching the Python lightctl library functionality.")

	fmt.Println("\nMetrics Client demonstration completed successfully!")
	return nil
}

func prettyPrintMetric(metric interface{}) {
	if m, ok := metric.(map[string]interface{}); ok {
		// Pretty print the entire metric
		for key, value := range m {
			switch v := value.(type) {
			case map[string]interface{}:
				fmt.Printf("%s:\n", key)
				for k, val := range v {
					fmt.Printf("  %s: %v\n", k, val)
				}
			case []interface{}:
				fmt.Printf("%s: [%d items]\n", key, len(v))
				for i, item := range v {
					fmt.Printf("  [%d]: %v\n", i, item)
				}
			default:
				fmt.Printf("%s: %v\n", key, v)
			}
		}
	}
}

func saveMetricToJSON(metric interface{}, filename string) error {
	// Marshal the metric to pretty JSON
	data, err := json.MarshalIndent(metric, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal metric: %w", err)
	}

	// Write to file
	if err := os.WriteFile(filename, data, 0o600); err != nil {
		return fmt.Errorf("failed to write JSON file: %w", err)
	}

	return nil
}

func loadRefreshTokenFromFile(filepath string) (string, error) {
	data, err := os.ReadFile(filepath)
	if err != nil {
		return "", fmt.Errorf("failed to read credential file: %w", err)
	}

	var credentialData map[string]interface{}
	if err := json.Unmarshal(data, &credentialData); err != nil {
		return "", fmt.Errorf("failed to parse credential file: %w", err)
	}

	// Extract refresh token from data.refresh
	if credData, ok := credentialData["data"].(map[string]interface{}); ok {
		if refreshToken, ok := credData["refresh"].(string); ok {
			return refreshToken, nil
		}
	}

	return "", fmt.Errorf("refresh token not found in credential file")
}

func loadEnv(filename string) {
	file, err := os.Open(filename)
	if err != nil {
		return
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
			if err := os.Setenv(key, strings.TrimSpace(parts[1])); err != nil {
				log.Printf("Warning: could not set %s: %v", key, err)
			}
		}
	}
}
