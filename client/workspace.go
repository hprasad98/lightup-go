package client

import (
	"context"
	"fmt"
	"net/url"
)

// Workspace is a workspace: a container that groups related sources, metrics,
// monitors and other resources.
//
// UUID is the identifier used in API paths. CreatedAt is a Unix timestamp.
// Config.EnableApprovals says whether metric or monitor changes need approval
// before they apply.
type Workspace struct {
	Active bool `json:"active"`

	Config struct {
		EnableApprovals struct {
			MetricApproval  bool `json:"metric_approval"`
			MonitorApproval bool `json:"monitor_approval"`
		} `json:"enable_approvals"`
		SaveCompleteFullCompareDiffSamples bool `json:"save_complete_full_compare_diff_samples"`
	} `json:"config"`
	CreatedAt   int64  `json:"created_at"`
	Description string `json:"description"`
	IconID      string `json:"icon_id"`
	UUID        string `json:"uuid"`
	Name        string `json:"name"`
}

// WorkspaceResponse is the response envelope for single-workspace requests: the
// workspace is in the "data" field.
type WorkspaceResponse struct {
	Data Workspace `json:"data"`
}

// WorkspaceClient manages workspaces: create, list, look up, update and delete.
// Create one with NewWorkspaceClient.
type WorkspaceClient struct {
	*BaseClient
}

// NewWorkspaceClient returns a WorkspaceClient that sends its requests through base.
func NewWorkspaceClient(base *BaseClient) *WorkspaceClient {
	return &WorkspaceClient{
		BaseClient: base,
	}
}

// getWorkspacesURL returns the path of the workspaces collection, with a trailing slash.
func (c *WorkspaceClient) getWorkspacesURL() string {
	return "/workspaces/"
}

// CreateWorkspace creates a workspace called name and returns it, including its
// generated UUID.
// It sends POST /api/v1/workspaces/ with {"name": name} and reads the workspace
// from the "data" field of the response.
func (c *WorkspaceClient) CreateWorkspace(ctx context.Context, name string) (*Workspace, error) {
	var response WorkspaceResponse
	path := c.getWorkspacesURL()

	payload := struct {
		Name string `json:"name"`
	}{
		Name: name,
	}

	err := c.doRequest(ctx, "POST", path, payload, &response)
	if err != nil {
		return nil, fmt.Errorf("failed to create workspace: %w", err)
	}

	return &response.Data, nil
}

// DeleteWorkspace deletes a workspace and everything in it. The deletion cannot
// be undone.
// It sends DELETE /api/v1/ws/{workspaceID} with the X-Lup-Action-Type: force
// header, which is always set. Note that this path differs from the one the other
// workspace methods use.
func (c *WorkspaceClient) DeleteWorkspace(ctx context.Context, workspaceID string) error {
	// Python uses different URL for delete: /api/v1/ws/ and force=True
	path := fmt.Sprintf("/ws/%s", url.PathEscape(workspaceID))

	err := c.doRequestWithForce(ctx, "DELETE", path, nil, nil, true)
	if err != nil {
		return fmt.Errorf("failed to delete workspace: %w", err)
	}

	return nil
}

// ListWorkspaces returns the workspaces the authenticated user can access.
// It sends GET /api/v1/workspaces/ and reads the workspaces from the "data" field
// of the response.
func (c *WorkspaceClient) ListWorkspaces(ctx context.Context) ([]Workspace, error) {
	var response struct {
		Data []Workspace `json:"data"`
	}
	path := c.getWorkspacesURL()

	err := c.doRequest(ctx, "GET", path, nil, &response)
	if err != nil {
		return nil, fmt.Errorf("failed to list workspaces: %w", err)
	}

	return response.Data, nil
}

// GetWorkspace returns the workspace with the given UUID.
// It sends GET /api/v1/workspaces/{workspaceID} and reads the workspace from the
// "data" field of the response. A missing or inaccessible workspace comes back as
// the error for the server's non-2xx response.
func (c *WorkspaceClient) GetWorkspace(ctx context.Context, workspaceID string) (*Workspace, error) {
	var response struct {
		Data Workspace `json:"data"`
	}
	path := fmt.Sprintf("%s%s",
		c.getWorkspacesURL(),
		url.PathEscape(workspaceID),
	)

	err := c.doRequest(ctx, "GET", path, nil, &response)
	if err != nil {
		return nil, fmt.Errorf("failed to get workspace: %w", err)
	}

	return &response.Data, nil
}

// GetWorkspacesByName returns the workspaces whose name is name. Names are not
// unique, so the result can hold several workspaces.
// It sends GET /api/v1/workspaces/?name={name} and reads the workspaces from the
// "data" field of the response.
func (c *WorkspaceClient) GetWorkspacesByName(ctx context.Context, name string) ([]Workspace, error) {
	var response struct {
		Data []Workspace `json:"data"`
	}
	path := fmt.Sprintf("%s?name=%s", c.getWorkspacesURL(), url.QueryEscape(name))

	err := c.doRequest(ctx, "GET", path, nil, &response)
	if err != nil {
		return nil, fmt.Errorf("failed to get workspaces by name: %w", err)
	}

	return response.Data, nil
}

// GetWorkspaceByUUID is the same as GetWorkspace.
func (c *WorkspaceClient) GetWorkspaceByUUID(ctx context.Context, uuid string) (*Workspace, error) {
	return c.GetWorkspace(ctx, uuid)
}

// UpdateWorkspace sends the changed workspace and returns the updated one. The
// workspace is identified by workspace.UUID.
// It sends PUT /api/v1/workspaces/{UUID} with workspace as the JSON body, and
// decodes the response body as a workspace directly, not from a "data" field.
func (c *WorkspaceClient) UpdateWorkspace(ctx context.Context, workspace *Workspace) (*Workspace, error) {
	var updated Workspace
	path := fmt.Sprintf("%s%s",
		c.getWorkspacesURL(),
		url.PathEscape(workspace.UUID),
	)

	err := c.doRequest(ctx, "PUT", path, workspace, &updated)
	if err != nil {
		return nil, fmt.Errorf("failed to update workspace: %w", err)
	}

	return &updated, nil
}
