// Package main walks through the read-only operations of each service: health,
// workspaces, metrics, monitors, data points and incidents.
//
// It reads credentials as lightup.NewClient does: a credential file in
// ~/.lightup/credential/, or LIGHTUP_REFRESH_TOKEN with LIGHTUP_CLUSTER_ID.
// Set LIGHTCTL_WORKSPACE to pick a workspace by name; otherwise the first
// workspace is used.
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
	c, err := lightup.NewClient(lightup.WithRefreshToken(os.Getenv("LIGHTUP_REFRESH_TOKEN")))
	if err != nil {
		log.Fatalf("Failed to create client: %v", err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()

	fmt.Println("=== Health ===")
	health, err := c.Healthz.GetHealthzInfo(ctx)
	if err != nil {
		log.Printf("Failed to get health info: %v", err)
	} else {
		fmt.Printf("Health: %v\n", health)
	}

	fmt.Println("\n=== Workspaces ===")
	workspaceID, err := pickWorkspace(ctx, c, os.Getenv("LIGHTCTL_WORKSPACE"))
	if err != nil {
		log.Fatalf("Failed to pick a workspace: %v", err)
	}
	fmt.Printf("Using workspace %s\n", workspaceID)

	fmt.Println("\n=== Metrics ===")
	metrics, err := c.Metric.ListMetrics(ctx, workspaceID)
	if err != nil {
		log.Printf("Failed to list metrics: %v", err)
	} else {
		fmt.Printf("Found %d metrics\n", len(metrics))
	}

	fmt.Println("\n=== Monitors ===")
	monitors, err := c.Monitor.ListMonitors(ctx, workspaceID)
	if err != nil {
		log.Printf("Failed to list monitors: %v", err)
	} else {
		fmt.Printf("Found %d monitors\n", len(monitors))
	}

	fmt.Println("\n=== Data points ===")
	if metricID := firstMetricID(metrics); metricID != "" {
		datapoints, err := c.Datapoint.GetMetricDatapoints(ctx, workspaceID, metricID, nil)
		if err != nil {
			log.Printf("Failed to get metric data points: %v", err)
		} else {
			fmt.Printf("Found %d data points for metric %s\n", len(datapoints), metricID)
		}
	} else {
		fmt.Println("No metrics, so no data points to read")
	}

	fmt.Println("\n=== Incidents in the last 7 days ===")
	end := time.Now().Unix()
	start := end - 7*24*60*60
	incidents, err := c.Incident.GetIncidents(ctx, workspaceID, &client.GetIncidentsOptions{StartTS: &start, EndTS: &end})
	if err != nil {
		log.Printf("Failed to get incidents: %v", err)
	} else {
		fmt.Printf("Found %d incidents\n", len(incidents))
		for _, inc := range incidents {
			fmt.Printf("- %s: %s\n", inc.UUID, client.StatusToString(inc.Status))
		}
	}
}

// pickWorkspace returns the UUID of the workspace called name, or of the first
// workspace when name is empty.
func pickWorkspace(ctx context.Context, c *lightup.Client, name string) (string, error) {
	if name != "" {
		found, err := c.Workspace.GetWorkspacesByName(ctx, name)
		if err != nil {
			return "", err
		}
		if len(found) == 0 {
			return "", fmt.Errorf("no workspace named %q", name)
		}
		return found[0].UUID, nil
	}
	all, err := c.Workspace.ListWorkspaces(ctx)
	if err != nil {
		return "", err
	}
	if len(all) == 0 {
		return "", fmt.Errorf("no workspaces found")
	}
	return all[0].UUID, nil
}

// firstMetricID returns the UUID of the first metric, or "" if there is none.
func firstMetricID(metrics []map[string]interface{}) string {
	if len(metrics) == 0 {
		return ""
	}
	if metadata, ok := metrics[0]["metadata"].(map[string]interface{}); ok {
		if id, ok := metadata["uuid"].(string); ok {
			return id
		}
	}
	return ""
}
