package client

import (
	"context"
	"fmt"
	"net/url"
	"strconv"
	"strings"
)

// DatapointClient reads datapoints of metrics and monitors.
// Create one with NewDatapointClient.
type DatapointClient struct {
	*BaseClient
}

// NewDatapointClient returns a DatapointClient that sends its requests through base.
func NewDatapointClient(base *BaseClient) *DatapointClient {
	return &DatapointClient{
		BaseClient: base,
	}
}

// getMetricDatapointsURL returns the datapoints path of a metric, or an empty
// string when workspaceID or metricUUID is blank.
func (c *DatapointClient) getMetricDatapointsURL(workspaceID, metricUUID string) string {
	if strings.TrimSpace(workspaceID) == "" || strings.TrimSpace(metricUUID) == "" {
		return ""
	}
	return fmt.Sprintf("/ws/%s/metrics/%s/datapoints",
		url.PathEscape(workspaceID),
		url.PathEscape(metricUUID),
	)
}

// GetMetricDatapointsOptions limits the datapoints returned by
// GetMetricDatapoints and GetMonitorDatapoints. StartTS and EndTS are Unix
// timestamps sent as the start_ts and end_ts query parameters; a nil field is not
// sent.
type GetMetricDatapointsOptions struct {
	StartTS *int64
	EndTS   *int64
}

// GetMetricDatapoints returns the datapoints of a metric, each as a map.
// It sends GET /api/v1/ws/{workspaceID}/metrics/{metricUUID}/datapoints, with
// start_ts and end_ts query parameters when opts sets them, and expects the
// response body to be a JSON array. opts may be nil.
// It returns an error, without sending a request, when workspaceID or metricUUID
// is blank.
func (c *DatapointClient) GetMetricDatapoints(ctx context.Context, workspaceID, metricUUID string, opts *GetMetricDatapointsOptions) ([]map[string]interface{}, error) {
	if strings.TrimSpace(workspaceID) == "" {
		return nil, fmt.Errorf("workspaceID cannot be empty")
	}
	if strings.TrimSpace(metricUUID) == "" {
		return nil, fmt.Errorf("metricUUID cannot be empty")
	}
	path := c.getMetricDatapointsURL(workspaceID, metricUUID)
	if path == "" {
		return nil, fmt.Errorf("invalid parameters")
	}

	// Build query parameters
	if opts != nil {
		params := make([]string, 0)
		if opts.StartTS != nil {
			params = append(params, fmt.Sprintf("start_ts=%s", strconv.FormatInt(*opts.StartTS, 10)))
		}
		if opts.EndTS != nil {
			params = append(params, fmt.Sprintf("end_ts=%s", strconv.FormatInt(*opts.EndTS, 10)))
		}
		if len(params) > 0 {
			path = fmt.Sprintf("%s?%s", path, strings.Join(params, "&"))
		}
	}

	var datapoints []map[string]interface{}
	err := c.doRequest(ctx, "GET", path, nil, &datapoints)
	if err != nil {
		return nil, fmt.Errorf("failed to get metric datapoints: %w", err)
	}

	return datapoints, nil
}

// getMonitorDatapointsURL returns the datapoints path of a monitor.
func (c *DatapointClient) getMonitorDatapointsURL(workspaceID, monitorUUID string) string {
	return fmt.Sprintf("/ws/%s/monitors/%s/metrics",
		url.PathEscape(workspaceID),
		url.PathEscape(monitorUUID),
	)
}

// GetMonitorDatapoints returns the datapoints a monitor produced, each as a map.
// It sends GET /api/v1/ws/{workspaceID}/monitors/{monitorUUID}/metrics, with
// start_ts and end_ts query parameters when opts sets them, and expects the
// response body to be a JSON array. opts may be nil.
// It returns an error, without sending a request, when workspaceID or
// monitorUUID is blank.
func (c *DatapointClient) GetMonitorDatapoints(ctx context.Context, workspaceID, monitorUUID string, opts *GetMetricDatapointsOptions) ([]map[string]interface{}, error) {
	if strings.TrimSpace(workspaceID) == "" {
		return nil, fmt.Errorf("workspaceID cannot be empty")
	}
	if strings.TrimSpace(monitorUUID) == "" {
		return nil, fmt.Errorf("monitorUUID cannot be empty")
	}
	path := c.getMonitorDatapointsURL(workspaceID, monitorUUID)

	// Build query parameters
	if opts != nil {
		params := make([]string, 0)
		if opts.StartTS != nil {
			params = append(params, fmt.Sprintf("start_ts=%s", strconv.FormatInt(*opts.StartTS, 10)))
		}
		if opts.EndTS != nil {
			params = append(params, fmt.Sprintf("end_ts=%s", strconv.FormatInt(*opts.EndTS, 10)))
		}
		if len(params) > 0 {
			path = fmt.Sprintf("%s?%s", path, strings.Join(params, "&"))
		}
	}

	var datapoints []map[string]interface{}
	err := c.doRequest(ctx, "GET", path, nil, &datapoints)
	if err != nil {
		return nil, fmt.Errorf("failed to get monitor datapoints: %w", err)
	}

	return datapoints, nil
}
