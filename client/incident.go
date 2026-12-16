package client

import (
	"context"
	"fmt"
	"net/url"
	"strings"
)

// IncidentStatus represents the status of an incident
type IncidentStatus int

const (
	IncidentStatusUnviewed  IncidentStatus = 1
	IncidentStatusViewed    IncidentStatus = 2
	IncidentStatusRejected  IncidentStatus = 3
	IncidentStatusSubmitted IncidentStatus = 4
	IncidentStatusClosed    IncidentStatus = 5
)

// IncidentClient handles operations on incidents
type IncidentClient struct {
	*BaseClient
}

// Incident represents an incident in the system
type Incident struct {
	UUID     string                 `json:"uuid"`
	Status   IncidentStatus         `json:"status"`
	Metadata map[string]interface{} `json:"metadata"`
}

// NewIncidentClient creates a new incident client
func NewIncidentClient(base *BaseClient) *IncidentClient {
	return &IncidentClient{
		BaseClient: base,
	}
}

// getIncidentsURL returns the base URL for incident operations
func (c *IncidentClient) getIncidentsURL(workspaceID string) string {
	return fmt.Sprintf("/ws/%s/incidents", url.PathEscape(workspaceID))
}

// GetIncidentsOptions contains options for fetching incidents
type GetIncidentsOptions struct {
	StartTS   *int64
	EndTS     *int64
	Status    *IncidentStatus
	MonitorID *string
	MetricID  *string
	SourceID  *string
}

// GetIncidents retrieves incidents based on the provided options
func (c *IncidentClient) GetIncidents(ctx context.Context, workspaceID string, opts *GetIncidentsOptions) ([]Incident, error) {
	if strings.TrimSpace(workspaceID) == "" {
		return nil, fmt.Errorf("workspaceID cannot be empty")
	}
	path := c.getIncidentsURL(workspaceID) + "/"

	// Build query parameters
	if opts != nil {
		params := make([]string, 0)
		if opts.StartTS != nil {
			params = append(params, fmt.Sprintf("start_ts=%d", *opts.StartTS))
		}
		if opts.EndTS != nil {
			params = append(params, fmt.Sprintf("end_ts=%d", *opts.EndTS))
		}
		if opts.Status != nil {
			params = append(params, fmt.Sprintf("status_list=%d", *opts.Status))
		}
		if opts.MonitorID != nil {
			params = append(params, fmt.Sprintf("monitor_uuids=%s", url.QueryEscape(*opts.MonitorID)))
		}
		if opts.MetricID != nil {
			params = append(params, fmt.Sprintf("metric_uuids=%s", url.QueryEscape(*opts.MetricID)))
		}
		if opts.SourceID != nil {
			params = append(params, fmt.Sprintf("source_uuids=%s", url.QueryEscape(*opts.SourceID)))
		}
		if len(params) > 0 {
			path = fmt.Sprintf("%s?%s", path, params[0])
			for _, param := range params[1:] {
				path = fmt.Sprintf("%s&%s", path, param)
			}
		}
	}

	var response struct {
		Data []Incident `json:"data"`
	}
	err := c.doV0Request(ctx, "GET", path, nil, &response, false)
	if err != nil {
		return nil, fmt.Errorf("failed to get incidents: %w", err)
	}

	return response.Data, nil
}

// StatusToString converts an incident status to its string representation
func StatusToString(status IncidentStatus) string {
	switch status {
	case IncidentStatusUnviewed:
		return "unviewed"
	case IncidentStatusViewed:
		return "viewed"
	case IncidentStatusRejected:
		return "rejected"
	case IncidentStatusSubmitted:
		return "submitted"
	case IncidentStatusClosed:
		return "closed"
	default:
		return "unknown"
	}
}

// UpdateIncidentStatus updates the status of an incident
func (c *IncidentClient) UpdateIncidentStatus(ctx context.Context, workspaceID, incidentID string, status IncidentStatus) error {
	path := fmt.Sprintf("%s/%s", c.getIncidentsURL(workspaceID), url.PathEscape(incidentID))
	payload := map[string]interface{}{"status": status}

	err := c.doV0Request(ctx, "PATCH", path, payload, nil, false)
	if err != nil {
		return fmt.Errorf("failed to update incident status: %w", err)
	}

	return nil
}

// UpdateIncidentValidation updates the validation status of an incident
func (c *IncidentClient) UpdateIncidentValidation(ctx context.Context, workspaceID, incidentID, validationStatus string) error {
	path := fmt.Sprintf("%s/%s", c.getIncidentsURL(workspaceID), url.PathEscape(incidentID))
	payload := map[string]interface{}{
		"validation": map[string]string{"status": validationStatus},
	}

	err := c.doV0Request(ctx, "PATCH", path, payload, nil, false)
	if err != nil {
		return fmt.Errorf("failed to update incident validation: %w", err)
	}

	return nil
}

// StringToStatus converts a string to its incident status representation
func StringToStatus(status string) (IncidentStatus, error) {
	switch status {
	case "unviewed":
		return IncidentStatusUnviewed, nil
	case "viewed":
		return IncidentStatusViewed, nil
	case "rejected":
		return IncidentStatusRejected, nil
	case "submitted":
		return IncidentStatusSubmitted, nil
	case "closed":
		return IncidentStatusClosed, nil
	default:
		return 0, fmt.Errorf("unknown incident status")
	}
}
