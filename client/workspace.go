package client

import (
	"context"
	"fmt"
	"net/url"
)

// Workspace represents a workspace in the Lightup system.
// A workspace is a logical container that groups related data sources,
// metrics, monitors, and other resources together.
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

// WorkspaceResponse represents the API response structure for workspace operations.
// It wraps the workspace data in a standard API response format.
type WorkspaceResponse struct {
	Data Workspace `json:"data"`
}

// WorkspaceClient provides methods for managing workspaces in the Lightup platform.
// It handles all workspace-related operations including creation, deletion, listing,
// and updates through the Lightup API.
type WorkspaceClient struct {
	*BaseClient
}

// NewWorkspaceClient creates a new workspace client instance.
// It initializes the client with the provided base client for API communication.
//
// Parameters:
//   - base: The base client containing authentication and HTTP configuration
//
// Returns:
//   - *WorkspaceClient: A new workspace client ready for API operations
func NewWorkspaceClient(base *BaseClient) *WorkspaceClient {
	return &WorkspaceClient{
		BaseClient: base,
	}
}

// getWorkspacesURL returns the base URL path for workspace API operations.
// This is an internal helper method used to construct API endpoints.
func (c *WorkspaceClient) getWorkspacesURL() string {
	return "/workspaces/"
}

// CreateWorkspace creates a new workspace with the specified name.
// The workspace will be created in the authenticated user's organization.
//
// Parameters:
//   - ctx: Context for request cancellation and timeout control
//   - name: The name for the new workspace (must be non-empty)
//
// Returns:
//   - *Workspace: The created workspace with generated UUID and metadata
//   - error: Any error encountered during workspace creation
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

// DeleteWorkspace permanently deletes a workspace and all its associated resources.
// This operation cannot be undone and will remove all data sources, metrics,
// monitors, and other resources within the workspace.
//
// Parameters:
//   - ctx: Context for request cancellation and timeout control
//   - workspaceID: The UUID of the workspace to delete
//
// Returns:
//   - error: Any error encountered during workspace deletion
//
// Warning: This is a destructive operation that cannot be reversed.
func (c *WorkspaceClient) DeleteWorkspace(ctx context.Context, workspaceID string) error {
	// Python uses different URL for delete: /api/v1/ws/ and force=True
	path := fmt.Sprintf("/ws/%s", url.PathEscape(workspaceID))

	err := c.doRequestWithForce(ctx, "DELETE", path, nil, nil, true)
	if err != nil {
		return fmt.Errorf("failed to delete workspace: %w", err)
	}

	return nil
}

// ListWorkspaces retrieves all workspaces accessible to the authenticated user.
// This includes workspaces where the user has any level of access (viewer, editor, admin).
//
// Parameters:
//   - ctx: Context for request cancellation and timeout control
//
// Returns:
//   - []Workspace: A slice of all accessible workspaces
//   - error: Any error encountered during the listing operation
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

// GetWorkspace retrieves a specific workspace by its unique identifier.
// The user must have at least viewer access to the workspace.
//
// Parameters:
//   - ctx: Context for request cancellation and timeout control
//   - workspaceID: The UUID of the workspace to retrieve
//
// Returns:
//   - *Workspace: The requested workspace with full details
//   - error: Any error encountered, including workspace not found or access denied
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

// GetWorkspacesByName searches for workspaces with an exact name match.
// The search is case-sensitive and returns all workspaces with the specified name.
// Note that workspace names are not unique, so multiple results may be returned.
//
// Parameters:
//   - ctx: Context for request cancellation and timeout control
//   - name: The exact name to search for (case-sensitive)
//
// Returns:
//   - []Workspace: A slice of workspaces matching the specified name
//   - error: Any error encountered during the search operation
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

// GetWorkspaceByUUID retrieves a workspace by its UUID.
// This is an alias for GetWorkspace provided for API consistency.
//
// Parameters:
//   - ctx: Context for request cancellation and timeout control
//   - uuid: The UUID of the workspace to retrieve
//
// Returns:
//   - *Workspace: The requested workspace with full details
//   - error: Any error encountered during the retrieval operation
func (c *WorkspaceClient) GetWorkspaceByUUID(ctx context.Context, uuid string) (*Workspace, error) {
	return c.GetWorkspace(ctx, uuid)
}

// UpdateWorkspace modifies an existing workspace with new information.
// The user must have editor or admin access to the workspace.
//
// Parameters:
//   - ctx: Context for request cancellation and timeout control
//   - workspace: The workspace object with updated fields
//
// Returns:
//   - *Workspace: The updated workspace as returned by the server
//   - error: Any error encountered during the update operation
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
