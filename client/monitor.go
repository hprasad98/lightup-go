package client

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
)

// Monitor represents a data quality monitor in the Lightup system.
// Monitors continuously evaluate metrics against defined thresholds and rules
// to detect data quality issues and trigger alerts when anomalies are found.
type Monitor struct {
	UUID     string `json:"uuid,omitempty"` // Unique identifier; filled from metadata.uuid when the API returns it there
	Metadata struct {
		UUID        string            `json:"uuid,omitempty"`        // Unique identifier, where the API returns it
		Name        string            `json:"name"`                  // Human-readable name of the monitor
		Description string            `json:"description,omitempty"` // Optional description of the monitor's purpose
		Labels      map[string]string `json:"labels,omitempty"`      // Key-value pairs for categorization
		MetricID    string            `json:"metric_id"`             // UUID of the metric this monitor evaluates
	} `json:"metadata"` // Metadata containing monitor configuration
	Spec   map[string]interface{} `json:"spec"`             // Monitor specification including thresholds and rules
	Status map[string]interface{} `json:"status,omitempty"` // Server-reported state, such as lastSampleTs
}

// UnmarshalJSON decodes a monitor and keeps UUID and Metadata.UUID in step,
// because the API returns the identifier as metadata.uuid.
func (m *Monitor) UnmarshalJSON(data []byte) error {
	type monitorAlias Monitor
	var a monitorAlias
	if err := json.Unmarshal(data, &a); err != nil {
		return err
	}
	if a.UUID == "" {
		a.UUID = a.Metadata.UUID
	}
	if a.Metadata.UUID == "" {
		a.Metadata.UUID = a.UUID
	}
	*m = Monitor(a)
	return nil
}

// id returns the monitor's identifier from either field.
func (m *Monitor) id() string {
	if m.Metadata.UUID != "" {
		return m.Metadata.UUID
	}
	return m.UUID
}

// MonitorClient provides methods for managing data quality monitors.
// It handles all monitor-related operations including creation, configuration,
// and management of monitoring rules and thresholds.
type MonitorClient struct {
	*BaseClient
}

// NewMonitorClient creates a new monitor client instance.
// It initializes the client with the provided base client for API communication.
//
// Parameters:
//   - base: The base client containing authentication and HTTP configuration
//
// Returns:
//   - *MonitorClient: A new monitor client ready for API operations
func NewMonitorClient(base *BaseClient) *MonitorClient {
	return &MonitorClient{
		BaseClient: base,
	}
}

// getMonitorsURL returns the base URL path for monitor API operations within a workspace.
// This is an internal helper method used to construct API endpoints.
//
// Parameters:
//   - workspaceID: The UUID of the workspace containing the monitors
//
// Returns:
//   - string: The formatted URL path for monitor operations
func (c *MonitorClient) getMonitorsURL(workspaceID string) string {
	return fmt.Sprintf("/ws/%s/monitors", url.PathEscape(workspaceID))
}

// ListMonitors retrieves all data quality monitors within a workspace.
// This includes all monitors regardless of their status or associated metrics.
//
// Parameters:
//   - ctx: Context for request cancellation and timeout control
//   - workspaceID: The UUID of the workspace containing the monitors
//
// Returns:
//   - []Monitor: A slice of all monitors in the workspace
//   - error: Any error encountered during the listing operation
func (c *MonitorClient) ListMonitors(ctx context.Context, workspaceID string) ([]Monitor, error) {
	var response struct {
		Data []Monitor `json:"data"`
	}
	path := c.getMonitorsURL(workspaceID) + "/"

	err := c.doRequest(ctx, "GET", path, nil, &response)
	if err != nil {
		return nil, fmt.Errorf("failed to list monitors: %w", err)
	}

	return response.Data, nil
}

// GetMonitorByName searches for monitors with the specified name.
// Monitor names are not unique, so multiple monitors may be returned.
//
// Parameters:
//   - ctx: Context for request cancellation and timeout control
//   - workspaceID: The UUID of the workspace to search within
//   - name: The name of the monitor to search for
//
// Returns:
//   - []Monitor: A slice of monitors matching the specified name
//   - error: Any error encountered during the search operation
func (c *MonitorClient) GetMonitorByName(ctx context.Context, workspaceID, name string) ([]Monitor, error) {
	var monitors []Monitor
	path := fmt.Sprintf("%s/?names=%s",
		c.getMonitorsURL(workspaceID),
		url.QueryEscape(name),
	)

	err := c.doRequest(ctx, "GET", path, nil, &monitors)
	if err != nil {
		return nil, fmt.Errorf("failed to get monitor by name: %w", err)
	}

	return monitors, nil
}

// GetMonitorsByMetric retrieves all monitors associated with a specific metric.
// This is useful for finding all monitoring rules applied to a particular data quality metric.
//
// Parameters:
//   - ctx: Context for request cancellation and timeout control
//   - workspaceID: The UUID of the workspace containing the monitors
//   - metricID: The UUID of the metric to find monitors for
//
// Returns:
//   - []Monitor: A slice of monitors associated with the specified metric
//   - error: Any error encountered during the retrieval operation
func (c *MonitorClient) GetMonitorsByMetric(ctx context.Context, workspaceID, metricID string) ([]Monitor, error) {
	var monitors []Monitor
	path := fmt.Sprintf("%s/?metric_uuids=%s",
		c.getMonitorsURL(workspaceID),
		url.QueryEscape(metricID))

	err := c.doRequest(ctx, "GET", path, nil, &monitors)
	if err != nil {
		return nil, fmt.Errorf("failed to get monitors by metric: %w", err)
	}

	return monitors, nil
}

// CreateMonitor creates a new data quality monitor with the specified configuration.
// The monitor will begin evaluating the associated metric according to its rules.
//
// Parameters:
//   - ctx: Context for request cancellation and timeout control
//   - workspaceID: The UUID of the workspace to create the monitor in
//   - monitor: The monitor configuration including thresholds and rules
//
// Returns:
//   - *Monitor: The created monitor with generated UUID and server-assigned fields
//   - error: Any error encountered during monitor creation
func (c *MonitorClient) CreateMonitor(ctx context.Context, workspaceID string, monitor *Monitor) (*Monitor, error) {
	var created Monitor
	path := c.getMonitorsURL(workspaceID) + "/"

	err := c.doRequest(ctx, "POST", path, monitor, &created)
	if err != nil {
		return nil, fmt.Errorf("failed to create monitor: %w", err)
	}

	return &created, nil
}

// UpdateMonitor modifies an existing monitor's configuration.
// This allows changing thresholds, rules, and other monitor settings.
//
// Parameters:
//   - ctx: Context for request cancellation and timeout control
//   - workspaceID: The UUID of the workspace containing the monitor
//   - monitor: The monitor object with updated configuration
//
// Returns:
//   - *Monitor: The updated monitor as returned by the server
//   - error: Any error encountered during the update operation
func (c *MonitorClient) UpdateMonitor(ctx context.Context, workspaceID string, monitor *Monitor) (*Monitor, error) {
	if monitor == nil || monitor.id() == "" {
		return nil, fmt.Errorf("monitor UUID cannot be empty")
	}
	var updated Monitor
	path := fmt.Sprintf("%s/%s",
		c.getMonitorsURL(workspaceID),
		url.PathEscape(monitor.id()),
	)

	err := c.doRequest(ctx, "PUT", path, monitor, &updated)
	if err != nil {
		return nil, fmt.Errorf("failed to update monitor: %w", err)
	}

	return &updated, nil
}

// GetMonitor retrieves a specific monitor by its unique identifier.
// This provides complete monitor details including configuration and status.
//
// Parameters:
//   - ctx: Context for request cancellation and timeout control
//   - workspaceID: The UUID of the workspace containing the monitor
//   - monitorID: The UUID of the monitor to retrieve
//
// Returns:
//   - *Monitor: The requested monitor with full details
//   - error: Any error encountered, including monitor not found
func (c *MonitorClient) GetMonitor(ctx context.Context, workspaceID, monitorID string) (*Monitor, error) {
	var monitor Monitor
	path := fmt.Sprintf("%s/%s",
		c.getMonitorsURL(workspaceID),
		url.PathEscape(monitorID),
	)

	err := c.doRequest(ctx, "GET", path, nil, &monitor)
	if err != nil {
		return nil, fmt.Errorf("failed to get monitor: %w", err)
	}

	return &monitor, nil
}

// DeleteMonitor permanently removes a monitor from the workspace.
// This stops all monitoring activities for the associated metric rules.
//
// Parameters:
//   - ctx: Context for request cancellation and timeout control
//   - workspaceID: The UUID of the workspace containing the monitor
//   - monitorID: The UUID of the monitor to delete
//
// Returns:
//   - error: Any error encountered during monitor deletion
//
// Warning: This operation cannot be undone and will stop all monitoring for the specified rules.
func (c *MonitorClient) DeleteMonitor(ctx context.Context, workspaceID, monitorID string) error {
	path := fmt.Sprintf("%s/%s",
		c.getMonitorsURL(workspaceID),
		url.PathEscape(monitorID),
	)

	err := c.doRequest(ctx, "DELETE", path, nil, nil)
	if err != nil {
		return fmt.Errorf("failed to delete monitor: %w", err)
	}

	return nil
}

// LastProcessedTimestamp retrieves the timestamp of the last data point processed by a monitor.
// This is useful for understanding the monitor's current state and data processing progress.
//
// Parameters:
//   - ctx: Context for request cancellation and timeout control
//   - workspaceID: The UUID of the workspace containing the monitor
//   - monitorID: The UUID of the monitor to check
//
// Returns:
//   - *float64: The Unix timestamp of the last processed data point, or nil if none
//   - error: Any error encountered during the retrieval operation
func (c *MonitorClient) LastProcessedTimestamp(ctx context.Context, workspaceID, monitorID string) (*float64, error) {
	monitor, err := c.GetMonitor(ctx, workspaceID, monitorID)
	if err != nil {
		return nil, err
	}

	if lastSampleTs, ok := monitor.Status["lastSampleTs"].(float64); ok {
		return &lastSampleTs, nil
	}

	return nil, nil
}
