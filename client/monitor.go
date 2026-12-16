package client

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
)

// Monitor is a data quality monitor. A monitor evaluates one metric
// (Metadata.MetricID) against the rules in Spec and raises incidents when they
// are broken.
//
// The API identifies a monitor by metadata.uuid. UnmarshalJSON copies that value
// into UUID, so either field can be read after decoding.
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
// because the API returns the identifier as metadata.uuid. If only one of them is
// set, the other is filled from it.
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

// MonitorClient manages data quality monitors in a workspace.
// Create one with NewMonitorClient.
type MonitorClient struct {
	*BaseClient
}

// NewMonitorClient returns a MonitorClient that sends its requests through base.
func NewMonitorClient(base *BaseClient) *MonitorClient {
	return &MonitorClient{
		BaseClient: base,
	}
}

// getMonitorsURL returns the path of the monitors collection in a workspace,
// without a trailing slash.
func (c *MonitorClient) getMonitorsURL(workspaceID string) string {
	return fmt.Sprintf("/ws/%s/monitors", url.PathEscape(workspaceID))
}

// ListMonitors returns every monitor in the workspace.
// It sends GET /api/v1/ws/{workspaceID}/monitors/ and reads the monitors from
// the "data" field of the response.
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

// GetMonitorByName returns the monitors whose name is name. Names are not
// unique, so the result can hold several monitors.
// It sends GET /api/v1/ws/{workspaceID}/monitors/?names={name} and expects the
// response body to be a JSON array.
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

// GetMonitorsByMetric returns the monitors that evaluate the metric metricID.
// It sends GET /api/v1/ws/{workspaceID}/monitors/?metric_uuids={metricID} and
// expects the response body to be a JSON array.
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

// CreateMonitor creates a monitor from monitor and returns it as the server
// stored it, including its generated UUID.
// It sends POST /api/v1/ws/{workspaceID}/monitors/ with monitor as the JSON body.
func (c *MonitorClient) CreateMonitor(ctx context.Context, workspaceID string, monitor *Monitor) (*Monitor, error) {
	var created Monitor
	path := c.getMonitorsURL(workspaceID) + "/"

	err := c.doRequest(ctx, "POST", path, monitor, &created)
	if err != nil {
		return nil, fmt.Errorf("failed to create monitor: %w", err)
	}

	return &created, nil
}

// UpdateMonitor replaces the configuration of an existing monitor and returns
// the updated monitor. The monitor is identified by its metadata.uuid, or by UUID
// when that is empty.
// It sends PUT /api/v1/ws/{workspaceID}/monitors/{monitorID}. It returns an error,
// without sending a request, when monitor is nil or has no UUID.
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

// GetMonitor returns the monitor with the given UUID, including its Status.
// It sends GET /api/v1/ws/{workspaceID}/monitors/{monitorID}. A missing monitor
// comes back as the error for the server's non-2xx response.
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

// DeleteMonitor deletes a monitor.
// It sends DELETE /api/v1/ws/{workspaceID}/monitors/{monitorID}. The deletion
// cannot be undone.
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

// LastProcessedTimestamp returns the status.lastSampleTs of a monitor, which is
// the time of the last sample the monitor processed. It returns nil, with no
// error, when the monitor has no such value.
// It fetches the monitor with GetMonitor, so it makes one GET request.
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
