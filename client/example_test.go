package client_test

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/hprasad98/lightup-go"
	"github.com/hprasad98/lightup-go/client"
)

const workspaceID = "00000000-0000-0000-0000-000000000000"

func newClient() *lightup.Client {
	c, err := lightup.NewClient() // credentials from ~/.lightup/credential/
	if err != nil {
		log.Fatal(err)
	}
	return c
}

// List the incidents opened in the last 24 hours.
func ExampleIncidentClient_GetIncidents() {
	c := newClient()
	end := time.Now().Unix()
	start := end - 24*60*60

	incidents, err := c.Incident.GetIncidents(context.Background(), workspaceID,
		&client.GetIncidentsOptions{StartTS: &start, EndTS: &end})
	if err != nil {
		log.Fatal(err)
	}
	for _, inc := range incidents {
		fmt.Println(inc.UUID, client.StatusToString(inc.Status))
	}
}

// Read the data points a metric collected over the last 7 days.
func ExampleDatapointClient_GetMetricDatapoints() {
	c := newClient()
	metricID := "00000000-0000-0000-0000-000000000001"
	end := time.Now().Unix()
	start := end - 7*24*60*60

	points, err := c.Datapoint.GetMetricDatapoints(context.Background(), workspaceID, metricID,
		&client.GetMetricDatapointsOptions{StartTS: &start, EndTS: &end})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(len(points), "data points")
}

// Rename a metric. With force set, the server also accepts the change when
// monitors depend on the metric, and removes those monitors.
func ExampleMetricClient_UpdateMetric() {
	c := newClient()
	ctx := context.Background()
	metricID := "00000000-0000-0000-0000-000000000001"

	metric, err := c.Metric.GetMetric(ctx, workspaceID, metricID)
	if err != nil {
		log.Fatal(err)
	}
	if metadata, ok := metric["metadata"].(map[string]interface{}); ok {
		metadata["name"] = "orders row count"
	}
	if _, err := c.Metric.UpdateMetric(ctx, workspaceID, metricID, metric, false); err != nil {
		log.Fatal(err)
	}
}

// Turn on profiling for one table. The call does nothing if profiling is
// already on.
func ExampleProfilerClient_ActivateTable() {
	c := newClient()
	sourceID := "00000000-0000-0000-0000-000000000002"
	tableID := "00000000-0000-0000-0000-000000000003"

	config, err := c.Profiler.ActivateTable(context.Background(), workspaceID, sourceID, tableID, true)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("enabled:", config["enabled"])
}

func ExampleSourceClient_GetTriggerStatus() {
	c := newClient()
	sourceID := "00000000-0000-0000-0000-000000000002"
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	if _, err := c.Source.TriggerSource(ctx, workspaceID, sourceID, map[string]interface{}{"userDefinedId": "run-1"}); err != nil {
		log.Fatal(err)
	}
	ticker := time.NewTicker(time.Second)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			log.Print(ctx.Err())
			return
		case <-ticker.C:
			status, err := c.Source.GetTriggerStatus(ctx, workspaceID, sourceID, "run-1")
			if err != nil {
				log.Print(err)
				return
			}
			if status != nil && status.Status == client.TriggerStatusCompleted {
				fmt.Println(status.IncidentsCount)
				return
			}
		}
	}
}
