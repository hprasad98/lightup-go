package client

import (
	"context"
	"fmt"
	"net/url"
)

// Metric represents a metric in the Lightup platform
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

// MetricClient handles metric-related operations
type MetricClient struct {
	*BaseClient
}

// NewMetricClient creates a new metric client
func NewMetricClient(base *BaseClient) *MetricClient {
	return &MetricClient{
		BaseClient: base,
	}
}

// getMetricsURL returns the base URL for metric operations
func (c *MetricClient) getMetricsURL(workspaceID string) string {
	return fmt.Sprintf("/ws/%s/metrics", url.PathEscape(workspaceID))
}

// ListMetrics retrieves all metrics in the workspace
func (c *MetricClient) ListMetrics(ctx context.Context, workspaceID string) ([]map[string]interface{}, error) {
	var metrics []map[string]interface{}
	path := c.getMetricsURL(workspaceID) + "/"

	err := c.doRequest(ctx, "GET", path, nil, &metrics)
	if err != nil {
		return nil, fmt.Errorf("failed to list metrics: %w", err)
	}

	return metrics, nil
}

// GetMetric retrieves a specific metric by ID
func (c *MetricClient) GetMetric(ctx context.Context, workspaceID, metricID string) (map[string]interface{}, error) {
	var metric map[string]interface{}
	path := fmt.Sprintf("%s/%s", c.getMetricsURL(workspaceID), url.PathEscape(metricID))

	err := c.doRequest(ctx, "GET", path, nil, &metric)
	if err != nil {
		return nil, fmt.Errorf("failed to get metric: %w", err)
	}

	return metric, nil
}

// GetMetricByName retrieves metrics by name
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

// CreateMetric creates a new metric
func (c *MetricClient) CreateMetric(ctx context.Context, workspaceID string, data map[string]interface{}) (map[string]interface{}, error) {
	path := c.getMetricsURL(workspaceID) + "/"

	var createdMetric map[string]interface{}
	err := c.doRequest(ctx, "POST", path, data, &createdMetric)
	if err != nil {
		return nil, fmt.Errorf("failed to create metric: %w", err)
	}

	return createdMetric, nil
}

// UpdateMetric updates an existing metric
func (c *MetricClient) UpdateMetric(ctx context.Context, workspaceID, metricID string, data map[string]interface{}, force bool) (map[string]interface{}, error) {
	path := fmt.Sprintf("%s/%s", c.getMetricsURL(workspaceID), url.PathEscape(metricID))
	if force {
		path += "?force=true"
	}

	var updatedMetric map[string]interface{}
	err := c.doRequest(ctx, "PUT", path, data, &updatedMetric)
	if err != nil {
		return nil, fmt.Errorf("failed to update metric: %w", err)
	}

	return updatedMetric, nil
}

// DeleteMetric deletes a metric
func (c *MetricClient) DeleteMetric(ctx context.Context, workspaceID, metricID string, force bool) error {
	path := fmt.Sprintf("%s/%s", c.getMetricsURL(workspaceID), url.PathEscape(metricID))
	if force {
		path += "?force=true"
	}

	err := c.doRequest(ctx, "DELETE", path, nil, nil)
	if err != nil {
		return fmt.Errorf("failed to delete metric: %w", err)
	}

	return nil
}

// CountMetricsUsingTable counts how many metrics are using a specific table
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
