package client

import (
	"context"
	"fmt"
	"net/url"
	"strings"
)

// AppRole is a user's role in the whole app. Its values are "app_admin"
// (AppRoleAdmin), "app_editor" (AppRoleEditor) and "app_viewer" (AppRoleViewer).
type AppRole string

const (
	AppRoleAdmin  AppRole = "app_admin"
	AppRoleEditor AppRole = "app_editor"
	AppRoleViewer AppRole = "app_viewer"
)

// WorkspaceRole is a user's role in one workspace. Its values are "admin"
// (WorkspaceRoleAdmin), "editor" (WorkspaceRoleEditor) and "viewer"
// (WorkspaceRoleViewer).
type WorkspaceRole string

const (
	WorkspaceRoleAdmin  WorkspaceRole = "admin"
	WorkspaceRoleEditor WorkspaceRole = "editor"
	WorkspaceRoleViewer WorkspaceRole = "viewer"
)

// User is a user as the API returns it. Role is the role name, for example "viewer".
type User struct {
	// ID is the numeric ID the by-ID methods take.
	ID    int64  `json:"id,omitempty"`
	UUID  string `json:"uuid"`
	Email string `json:"email"`
	Role  string `json:"role"`
}

// UserClient manages app users and workspace users. All its requests use API
// version v0. Create one with NewUserClient.
type UserClient struct {
	*BaseClient
}

// NewUserClient returns a UserClient that sends its requests through base.
func NewUserClient(base *BaseClient) *UserClient {
	return &UserClient{
		BaseClient: base,
	}
}

// getAppUsersURL returns the path of the app users collection, without a trailing slash.
func (c *UserClient) getAppUsersURL() string {
	return "/users"
}

// getWorkspaceUsersURL returns the path of the users collection of a workspace, without a trailing slash.
func (c *UserClient) getWorkspaceUsersURL(workspaceID string) string {
	return fmt.Sprintf("/ws/%s/users", url.PathEscape(workspaceID))
}

// ListAppUsers returns all app users.
// It sends GET /api/v0/users/ and expects the response body to be a JSON array.
func (c *UserClient) ListAppUsers(ctx context.Context) ([]User, error) {
	var users []User
	path := c.getAppUsersURL() + "/"

	err := c.doV0Request(ctx, "GET", path, nil, &users, false)
	if err != nil {
		return nil, fmt.Errorf("failed to list app users: %w", err)
	}

	return users, nil
}

// AddAppUser adds the user with the given email to the app and returns the
// created user. role is sent as app_role; see AppRole for its values, which the
// client does not check.
// It sends POST /api/v0/users/ with {"email": email, "app_role": role}.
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

// ListWorkspaceUsers returns the users that belong to a workspace.
// It sends GET /api/v0/ws/{workspaceID}/users/ and expects the response body to
// be a JSON array.
func (c *UserClient) ListWorkspaceUsers(ctx context.Context, workspaceID string) ([]User, error) {
	var users []User
	path := c.getWorkspaceUsersURL(workspaceID) + "/"

	err := c.doV0Request(ctx, "GET", path, nil, &users, false)
	if err != nil {
		return nil, fmt.Errorf("failed to list workspace users: %w", err)
	}

	return users, nil
}

// AddUserToWorkspace adds the user with the given email to a workspace and
// returns the user. role is sent as is; see WorkspaceRole for its values, which
// the client does not check.
// It sends POST /api/v0/ws/{workspaceID}/users/ with {"email": email, "role": role}.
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

// RemoveWorkspaceUser removes a user from a workspace.
// It sends DELETE /api/v0/ws/{workspaceID}/users/{userID} with the
// X-Lup-Action-Type: force header, which is always set.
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

// UpdateWorkspaceUserRole changes a user's role in a workspace and returns the
// updated user.
// It sends PATCH /api/v0/ws/{workspaceID}/users/{userID} with {"role": role}.
// It returns an error, without sending a request, when workspaceID or userID is
// blank or role is not one of the WorkspaceRole values.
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

// GetAppUser returns the app user with the given username.
// It sends GET /api/v0/users/?username={username}, expects a JSON array and
// returns its first element. It returns a "user not found" error when the array
// is empty.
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

// DeleteAppUser deletes an app user.
// It sends DELETE /api/v0/users/{userID} with the X-Lup-Action-Type: force
// header, which is always set.
func (c *UserClient) DeleteAppUser(ctx context.Context, userID string) error {
	path := fmt.Sprintf("%s/%s", c.getAppUsersURL(), url.PathEscape(userID))

	err := c.doV0Request(ctx, "DELETE", path, nil, nil, true)
	if err != nil {
		return fmt.Errorf("failed to delete app user: %w", err)
	}

	return nil
}

// GetAppUserByID returns the app user with the given numeric ID.
// It sends GET /api/v0/users/{userID} and decodes one User object.
// It returns an error, without sending a request, when userID is empty.
func (c *UserClient) GetAppUserByID(ctx context.Context, userID string) (*User, error) {
	if strings.TrimSpace(userID) == "" {
		return nil, fmt.Errorf("user ID cannot be empty")
	}

	var user User
	path := fmt.Sprintf("%s/%s", c.getAppUsersURL(), url.PathEscape(userID))

	err := c.doV0Request(ctx, "GET", path, nil, &user, false)
	if err != nil {
		return nil, fmt.Errorf("failed to get app user: %w", err)
	}

	return &user, nil
}

// UpdateAppUser updates an app user's fields and returns the updated user.
// It sends PATCH /api/v0/users/{userID} with fields as the JSON body and decodes
// one User object.
// It returns an error, without sending a request, when userID is empty.
func (c *UserClient) UpdateAppUser(ctx context.Context, userID string, fields map[string]interface{}) (*User, error) {
	if strings.TrimSpace(userID) == "" {
		return nil, fmt.Errorf("user ID cannot be empty")
	}

	var user User
	path := fmt.Sprintf("%s/%s", c.getAppUsersURL(), url.PathEscape(userID))

	err := c.doV0Request(ctx, "PATCH", path, fields, &user, false)
	if err != nil {
		return nil, fmt.Errorf("failed to update app user: %w", err)
	}

	return &user, nil
}

// UpdateAppUserRole changes an app user's role and returns the updated user.
// It sends PATCH /api/v0/users/{userID} with {"role": role}.
// It returns an error, without sending a request, when userID is empty or role
// is not one of AppRoleAdmin, AppRoleEditor, or AppRoleViewer.
func (c *UserClient) UpdateAppUserRole(ctx context.Context, userID string, role AppRole) (*User, error) {
	if strings.TrimSpace(userID) == "" {
		return nil, fmt.Errorf("user ID cannot be empty")
	}
	if role != AppRoleAdmin && role != AppRoleEditor && role != AppRoleViewer {
		return nil, fmt.Errorf("invalid app role %q", role)
	}

	return c.UpdateAppUser(ctx, userID, map[string]interface{}{"role": string(role)})
}
