package client

import (
	"context"
	"fmt"
	"net/url"
	"strings"
)

// IncidentStatus is the numeric state of an incident. Use StatusToString and
// StringToStatus to convert it to and from its name. The values are
// IncidentStatusUnviewed (1), IncidentStatusViewed (2), IncidentStatusRejected
// (3), IncidentStatusSubmitted (4) and IncidentStatusClosed (5).
type IncidentStatus int

const (
	IncidentStatusUnviewed  IncidentStatus = 1
	IncidentStatusViewed    IncidentStatus = 2
	IncidentStatusRejected  IncidentStatus = 3
	IncidentStatusSubmitted IncidentStatus = 4
	IncidentStatusClosed    IncidentStatus = 5
)

// IncidentClient reads and updates incidents. All its requests use API version
// v0. Create one with NewIncidentClient.
type IncidentClient struct {
	*BaseClient
}

// Incident is an incident raised by a monitor. Metadata holds the details the
// server returns, as decoded JSON.
type Incident struct {
	UUID     string                 `json:"uuid"`
	Status   IncidentStatus         `json:"status"`
	Metadata map[string]interface{} `json:"metadata"`
}

// NewIncidentClient returns an IncidentClient that sends its requests through base.
func NewIncidentClient(base *BaseClient) *IncidentClient {
	return &IncidentClient{
		BaseClient: base,
	}
}

// getIncidentsURL returns the path of the incidents collection in a workspace, without a trailing slash.
func (c *IncidentClient) getIncidentsURL(workspaceID string) string {
	return fmt.Sprintf("/ws/%s/incidents", url.PathEscape(workspaceID))
}

// GetIncidentsOptions filters the incidents returned by GetIncidents. A nil
// field is not sent. StartTS and EndTS are Unix timestamps (start_ts, end_ts);
// Status is sent as status_list; MonitorID, MetricID and SourceID are sent as
// monitor_uuids, metric_uuids and source_uuids.
type GetIncidentsOptions struct {
	StartTS   *int64
	EndTS     *int64
	Status    *IncidentStatus
	MonitorID *string
	MetricID  *string
	SourceID  *string
}

// GetIncidents returns the incidents in a workspace that match opts. opts may
// be nil.
// It sends GET /api/v0/ws/{workspaceID}/incidents/ with the filters as query
// parameters, and reads the incidents from the "data" field of the response.
// It returns an error, without sending a request, when workspaceID is blank.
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

// StatusToString returns the name of status: "unviewed", "viewed", "rejected",
// "submitted" or "closed". Any other value gives "unknown".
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

// UpdateIncidentStatus sets the status of an incident.
// It sends PATCH /api/v0/ws/{workspaceID}/incidents/{incidentID} with
// {"status": status}.
func (c *IncidentClient) UpdateIncidentStatus(ctx context.Context, workspaceID, incidentID string, status IncidentStatus) error {
	path := fmt.Sprintf("%s/%s", c.getIncidentsURL(workspaceID), url.PathEscape(incidentID))
	payload := map[string]interface{}{"status": status}

	err := c.doV0Request(ctx, "PATCH", path, payload, nil, false)
	if err != nil {
		return fmt.Errorf("failed to update incident status: %w", err)
	}

	return nil
}

// UpdateIncidentValidation sets the validation status of an incident.
// It sends PATCH /api/v0/ws/{workspaceID}/incidents/{incidentID} with
// {"validation": {"status": validationStatus}}. The client does not check
// validationStatus; the server decides which values are valid.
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

// StringToStatus is the inverse of StatusToString. It returns an error for a
// name other than "unviewed", "viewed", "rejected", "submitted" or "closed".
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
