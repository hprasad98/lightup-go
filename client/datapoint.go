package client

import (
	"context"
	"fmt"
	"net/url"
	"strconv"
	"strings"
)

// DatapointClient handles operations related to datapoints
type DatapointClient struct {
	*BaseClient
}

// NewDatapointClient creates a new datapoint client
func NewDatapointClient(base *BaseClient) *DatapointClient {
	return &DatapointClient{
		BaseClient: base,
	}
}

// getMetricDatapointsURL returns the URL for metric datapoints operations
func (c *DatapointClient) getMetricDatapointsURL(workspaceID, metricUUID string) string {
	if strings.TrimSpace(workspaceID) == "" || strings.TrimSpace(metricUUID) == "" {
		return ""
	}
	return fmt.Sprintf("/ws/%s/metrics/%s/datapoints",
		url.PathEscape(workspaceID),
		url.PathEscape(metricUUID),
	)
}

// GetMetricDatapointsOptions contains options for fetching metric datapoints
type GetMetricDatapointsOptions struct {
	StartTS *int64
	EndTS   *int64
}

// GetMetricDatapoints retrieves datapoints for a specific metric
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

// getMonitorDatapointsURL returns the URL for monitor datapoints operations
func (c *DatapointClient) getMonitorDatapointsURL(workspaceID, monitorUUID string) string {
	return fmt.Sprintf("/ws/%s/monitors/%s/metrics",
		url.PathEscape(workspaceID),
		url.PathEscape(monitorUUID),
	)
}

// GetMonitorDatapoints retrieves datapoints for a specific monitor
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
