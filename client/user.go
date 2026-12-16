package client

import (
	"context"
	"fmt"
	"net/url"
	"strings"
)

// AppRole represents the role of a user in the app
type AppRole string

const (
	AppRoleAdmin  AppRole = "app_admin"
	AppRoleEditor AppRole = "app_editor"
	AppRoleViewer AppRole = "app_viewer"
)

// WorkspaceRole represents the role of a user in a workspace
type WorkspaceRole string

const (
	WorkspaceRoleAdmin  WorkspaceRole = "admin"
	WorkspaceRoleEditor WorkspaceRole = "editor"
	WorkspaceRoleViewer WorkspaceRole = "viewer"
)

// User represents a user in the system
type User struct {
	UUID  string `json:"uuid"`
	Email string `json:"email"`
	Role  string `json:"role"`
}

// UserClient handles operations on users
type UserClient struct {
	*BaseClient
}

// NewUserClient creates a new user client
func NewUserClient(base *BaseClient) *UserClient {
	return &UserClient{
		BaseClient: base,
	}
}

// getAppUsersURL returns the base URL for app user operations
func (c *UserClient) getAppUsersURL() string {
	return "/users"
}

// getWorkspaceUsersURL returns the base URL for workspace user operations
func (c *UserClient) getWorkspaceUsersURL(workspaceID string) string {
	return fmt.Sprintf("/ws/%s/users", url.PathEscape(workspaceID))
}

// ListAppUsers retrieves all app users
func (c *UserClient) ListAppUsers(ctx context.Context) ([]User, error) {
	var users []User
	path := c.getAppUsersURL() + "/"

	err := c.doV0Request(ctx, "GET", path, nil, &users, false)
	if err != nil {
		return nil, fmt.Errorf("failed to list app users: %w", err)
	}

	return users, nil
}

// AddAppUser adds a user to the app
func (c *UserClient) AddAppUser(ctx context.Context, email, role string) (*User, error) {
	var user User
	path := c.getAppUsersURL() + "/"
	payload := map[string]string{"email": email, "app_role": role}

	err := c.doV0Request(ctx, "POST", path, payload, &user, false)
	if err != nil {
		return nil, fmt.Errorf("failed to add app user: %w", err)
	}

	return &user, nil
}

// ListWorkspaceUsers retrieves all users in a workspace
func (c *UserClient) ListWorkspaceUsers(ctx context.Context, workspaceID string) ([]User, error) {
	var users []User
	path := c.getWorkspaceUsersURL(workspaceID) + "/"

	err := c.doV0Request(ctx, "GET", path, nil, &users, false)
	if err != nil {
		return nil, fmt.Errorf("failed to list workspace users: %w", err)
	}

	return users, nil
}

// AddUserToWorkspace adds a user to a workspace
func (c *UserClient) AddUserToWorkspace(ctx context.Context, workspaceID, email, role string) (*User, error) {
	var user User
	path := c.getWorkspaceUsersURL(workspaceID) + "/"
	payload := map[string]string{"email": email, "role": role}

	err := c.doV0Request(ctx, "POST", path, payload, &user, false)
	if err != nil {
		return nil, fmt.Errorf("failed to add user to workspace: %w", err)
	}

	return &user, nil
}

// RemoveWorkspaceUser removes a user from a workspace
func (c *UserClient) RemoveWorkspaceUser(ctx context.Context, workspaceID, userID string) error {
	path := fmt.Sprintf("%s/%s",
		c.getWorkspaceUsersURL(workspaceID),
		url.PathEscape(userID),
	)

	err := c.doV0Request(ctx, "DELETE", path, nil, nil, true)
	if err != nil {
		return fmt.Errorf("failed to remove workspace user: %w", err)
	}

	return nil
}

// UpdateWorkspaceUserRole updates a user's role in a workspace
func (c *UserClient) UpdateWorkspaceUserRole(ctx context.Context, workspaceID, userID string, role WorkspaceRole) (*User, error) {
	if strings.TrimSpace(workspaceID) == "" {
		return nil, fmt.Errorf("workspaceID cannot be empty")
	}
	if strings.TrimSpace(userID) == "" {
		return nil, fmt.Errorf("userID cannot be empty")
	}
	if role != WorkspaceRoleAdmin && role != WorkspaceRoleEditor && role != WorkspaceRoleViewer {
		return nil, fmt.Errorf("invalid workspace role")
	}

	var user User
	path := fmt.Sprintf("%s/%s",
		c.getWorkspaceUsersURL(workspaceID),
		url.PathEscape(userID),
	)

	payload := struct {
		Role string `json:"role"`
	}{
		Role: string(role),
	}

	err := c.doV0Request(ctx, "PATCH", path, payload, &user, false)
	if err != nil {
		return nil, fmt.Errorf("failed to update workspace user role: %w", err)
	}

	return &user, nil
}

// GetAppUser retrieves an app user by username
func (c *UserClient) GetAppUser(ctx context.Context, username string) (*User, error) {
	var users []User
	path := fmt.Sprintf("%s/?username=%s", c.getAppUsersURL(), url.QueryEscape(username))

	err := c.doV0Request(ctx, "GET", path, nil, &users, false)
	if err != nil {
		return nil, fmt.Errorf("failed to get app user: %w", err)
	}

	if len(users) > 0 {
		return &users[0], nil
	}
	return nil, fmt.Errorf("user not found")
}

// DeleteAppUser removes a user from the app
func (c *UserClient) DeleteAppUser(ctx context.Context, userID string) error {
	path := fmt.Sprintf("%s/%s", c.getAppUsersURL(), url.PathEscape(userID))

	err := c.doV0Request(ctx, "DELETE", path, nil, nil, true)
	if err != nil {
		return fmt.Errorf("failed to delete app user: %w", err)
	}

	return nil
}
