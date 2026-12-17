package client

import (
	"context"
	"fmt"
	"net/url"
)

// Metric describes a metric. Current API responses use Metadata, Config and
// Type; the fields under "Legacy fields" are kept for older payloads.
//
// The MetricClient methods return metrics as map[string]interface{} rather than
// as Metric, so this type is for callers who want to decode or build metrics
// themselves.
type Metric struct {
	Metadata struct {
		UUID        string `json:"uuid,omitempty"`
		Name        string `json:"name,omitempty"`
		WorkspaceID string `json:"workspace_id,omitempty"`
	} `json:"metadata,omitempty"`
	Config map[string]interface{} `json:"config,omitempty"`
	Type   string                 `json:"type,omitempty"`

	// Legacy fields for backward compatibility
	ID          string `json:"id,omitempty"`
	Name        string `json:"name,omitempty"`
	Description string `json:"description,omitempty"`
	WorkspaceID string `json:"workspace_id,omitempty"`
	Active      bool   `json:"active,omitempty"`
	CreatedAt   int64  `json:"created_at,omitempty"`
}

// MetricClient manages metrics in a workspace. Metrics are passed and returned
// as map[string]interface{}, with the main keys metadata.uuid, metadata.name and
// config. Create one with NewMetricClient.
type MetricClient struct {
	*BaseClient
}

// NewMetricClient returns a MetricClient that sends its requests through base.
func NewMetricClient(base *BaseClient) *MetricClient {
	return &MetricClient{
		BaseClient: base,
	}
}

// getMetricsURL returns the path of the metrics collection in a workspace, without a trailing slash.
func (c *MetricClient) getMetricsURL(workspaceID string) string {
	return fmt.Sprintf("/ws/%s/metrics", url.PathEscape(workspaceID))
}

// ListMetrics returns every metric in the workspace. Each metric is a map with
// the main keys metadata.uuid, metadata.name and config.
// It sends GET /api/v1/ws/{workspaceID}/metrics/ and expects the response body to
// be a JSON array.
func (c *MetricClient) ListMetrics(ctx context.Context, workspaceID string) ([]map[string]interface{}, error) {
	var metrics []map[string]interface{}
	path := c.getMetricsURL(workspaceID) + "/"

	err := c.doRequest(ctx, "GET", path, nil, &metrics)
	if err != nil {
		return nil, fmt.Errorf("failed to list metrics: %w", err)
	}

	return metrics, nil
}

// GetMetric returns the metric with the given UUID, as a map with the main keys
// metadata.uuid, metadata.name and config.
// It sends GET /api/v1/ws/{workspaceID}/metrics/{metricID}.
func (c *MetricClient) GetMetric(ctx context.Context, workspaceID, metricID string) (map[string]interface{}, error) {
	var metric map[string]interface{}
	path := fmt.Sprintf("%s/%s", c.getMetricsURL(workspaceID), url.PathEscape(metricID))

	err := c.doRequest(ctx, "GET", path, nil, &metric)
	if err != nil {
		return nil, fmt.Errorf("failed to get metric: %w", err)
	}

	return metric, nil
}

// GetMetricByName returns the metrics whose name is name. Names are not unique,
// so the result can hold several metrics.
// It lists all metrics with ListMetrics (one GET request) and filters them in the
// client, matching metadata.name or the older top-level name key. A metric that
// carries both keys with the same value is returned twice.
func (c *MetricClient) GetMetricByName(ctx context.Context, workspaceID, name string) ([]map[string]interface{}, error) {
	metrics, err := c.ListMetrics(ctx, workspaceID)
	if err != nil {
		return nil, err
	}

	var result []map[string]interface{}
	for _, metric := range metrics {
		if metadata, ok := metric["metadata"].(map[string]interface{}); ok {
			if metricName, ok := metadata["name"].(string); ok && metricName == name {
				result = append(result, metric)
			}
		}
		// Check legacy name field
		if metricName, ok := metric["name"].(string); ok && metricName == name {
			result = append(result, metric)
		}
	}

	return result, nil
}

// CreateMetric creates a metric from data and returns it as the server stored
// it, including metadata.uuid.
// It sends POST /api/v1/ws/{workspaceID}/metrics/ with data as the JSON body.
func (c *MetricClient) CreateMetric(ctx context.Context, workspaceID string, data map[string]interface{}) (map[string]interface{}, error) {
	path := c.getMetricsURL(workspaceID) + "/"

	var createdMetric map[string]interface{}
	err := c.doRequest(ctx, "POST", path, data, &createdMetric)
	if err != nil {
		return nil, fmt.Errorf("failed to create metric: %w", err)
	}

	return createdMetric, nil
}

// UpdateMetric replaces the metric metricID with data and returns the updated
// metric.
// It sends PUT /api/v1/ws/{workspaceID}/metrics/{metricID}. If force is true it
// adds the X-Lup-Action-Type: force header.
func (c *MetricClient) UpdateMetric(ctx context.Context, workspaceID, metricID string, data map[string]interface{}, force bool) (map[string]interface{}, error) {
	path := fmt.Sprintf("%s/%s", c.getMetricsURL(workspaceID), url.PathEscape(metricID))

	var updatedMetric map[string]interface{}
	err := c.doRequestWithForce(ctx, "PUT", path, data, &updatedMetric, force)
	if err != nil {
		return nil, fmt.Errorf("failed to update metric: %w", err)
	}

	return updatedMetric, nil
}

// DeleteMetric deletes the metric metricID.
// It sends DELETE /api/v1/ws/{workspaceID}/metrics/{metricID}. If force is true it
// adds the X-Lup-Action-Type: force header, which also removes the monitors that
// depend on the metric.
func (c *MetricClient) DeleteMetric(ctx context.Context, workspaceID, metricID string, force bool) error {
	path := fmt.Sprintf("%s/%s", c.getMetricsURL(workspaceID), url.PathEscape(metricID))

	err := c.doRequestWithForce(ctx, "DELETE", path, nil, nil, force)
	if err != nil {
		return fmt.Errorf("failed to delete metric: %w", err)
	}

	return nil
}

// CountMetricsUsingTable returns how many metrics read the table tableID of the
// source sourceID.
// It lists all metrics with ListMetrics (one GET request) and checks each
// metric's config: config.sources must contain sourceID, and config.table.id or
// config.table.table must equal tableID. A metric that matches on both table keys
// is counted twice.
func (c *MetricClient) CountMetricsUsingTable(ctx context.Context, workspaceID, sourceID, tableID string) (int, error) {
	metrics, err := c.ListMetrics(ctx, workspaceID)
	if err != nil {
		return 0, fmt.Errorf("failed to list metrics: %w", err)
	}

	count := 0
	for _, metric := range metrics {
		// Check if metric has config with sources and table
		if config, ok := metric["config"].(map[string]interface{}); ok {
			// Check sources
			if sources, ok := config["sources"].([]interface{}); ok {
				sourceFound := false
				for _, src := range sources {
					if srcStr, ok := src.(string); ok && srcStr == sourceID {
						sourceFound = true
						break
					}
				}

				// Check table
				if sourceFound {
					if table, ok := config["table"].(map[string]interface{}); ok {
						if tableIDVal, ok := table["id"].(string); ok && tableIDVal == tableID {
							count++
						}
						// Also check by table name/reference
						if tableRef, ok := table["table"].(string); ok && tableRef == tableID {
							count++
						}
					}
				}
			}
		}
	}

	return count, nil
}

// GetTableSamples returns a preview of the table rows that a metric definition
// would read, as a map. data is the metric definition, as for [MetricClient.CreateMetric].
// It sends POST /api/v1/ws/{workspaceID}/metrics/table-samples-preview.
func (c *MetricClient) GetTableSamples(ctx context.Context, workspaceID string, data map[string]interface{}) (map[string]interface{}, error) {
	var result map[string]interface{}
	if err := c.doRequest(ctx, "POST", c.getMetricsURL(workspaceID)+"/table-samples-preview", data, &result); err != nil {
		return nil, fmt.Errorf("failed to get table samples: %w", err)
	}
	return result, nil
}
