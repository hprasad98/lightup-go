package client

import (
	"context"
	"net/http"
	"testing"
)

func TestUserRoutes(t *testing.T) {
	ws, u1 := testWorkspaceID, uid(41)
	wsUsers := "/api/v0/ws/" + ws + "/users/"
	user := `{"id":7,"uuid":"` + u1 + `","email":"user@example.com","role":"viewer"}`
	userCall := func(f func(ctx context.Context, u *UserClient) (any, error)) func(context.Context, *BaseClient) (any, error) {
		return func(ctx context.Context, c *BaseClient) (any, error) { return f(ctx, NewUserClient(c)) }
	}
	wantUser := func(role string) func(*testing.T, any) {
		return func(t *testing.T, got any) {
			t.Helper()
			if u := got.(*User); u.ID != 7 || u.UUID != u1 || u.Email != "user@example.com" || u.Role != role {
				t.Errorf("user = %+v, want id 7, uuid %s, email and role %s", u, u1, role)
			}
		}
	}
	wantUsers := func(t *testing.T, got any) {
		t.Helper()
		if us := got.([]User); len(us) != 1 || us[0].Email != "user@example.com" {
			t.Errorf("users = %+v, want one with the example email", us)
		}
	}

	cases := []routeCase{
		{
			name:    "list app users decodes an array",
			replies: map[string]string{"GET /api/v0/users/": `[` + user + `]`},
			call:    userCall(func(ctx context.Context, u *UserClient) (any, error) { return u.ListAppUsers(ctx) }),
			want:    []wantReq{{method: http.MethodGet, uri: "/api/v0/users/"}},
			check:   wantUsers,
		},
		{
			name:    "add app user posts email and app_role",
			replies: map[string]string{"POST /api/v0/users/": user},
			call: userCall(func(ctx context.Context, u *UserClient) (any, error) {
				return u.AddAppUser(ctx, "user@example.com", "app_viewer")
			}),
			want:  []wantReq{{method: http.MethodPost, uri: "/api/v0/users/", body: `{"email":"user@example.com","app_role":"app_viewer"}`}},
			check: wantUser("viewer"),
		},
		{
			name:    "get app user decodes the first match",
			replies: map[string]string{"GET /api/v0/users/": `[` + user + `]`},
			call:    userCall(func(ctx context.Context, u *UserClient) (any, error) { return u.GetAppUser(ctx, "user@example.com") }),
			want:    []wantReq{{method: http.MethodGet, uri: "/api/v0/users/?username=user%40example.com"}},
			check:   wantUser("viewer"),
		},
		{
			name:    "get app user reports no match",
			replies: map[string]string{"GET /api/v0/users/": `[]`},
			call:    userCall(func(ctx context.Context, u *UserClient) (any, error) { return u.GetAppUser(ctx, "nobody@example.com") }),
			want:    []wantReq{{method: http.MethodGet, uri: "/api/v0/users/?username=nobody%40example.com"}},
			wantErr: "user not found",
		},
		{
			name:    "get app user by ID decodes a user",
			replies: map[string]string{"GET /api/v0/users/7": user},
			call:    userCall(func(ctx context.Context, u *UserClient) (any, error) { return u.GetAppUserByID(ctx, "7") }),
			want:    []wantReq{{method: http.MethodGet, uri: "/api/v0/users/7"}},
			check:   wantUser("viewer"),
		},
		{
			name: "get app user by ID rejects an empty userID",
			call: userCall(func(ctx context.Context, u *UserClient) (any, error) {
				return u.GetAppUserByID(ctx, "")
			}),
			wantErr: "user ID cannot be empty",
		},
		{
			name:    "update app user patches fields and decodes a user",
			replies: map[string]string{"PATCH /api/v0/users/7": user},
			call: userCall(func(ctx context.Context, u *UserClient) (any, error) {
				return u.UpdateAppUser(ctx, "7", map[string]interface{}{"is_active": false})
			}),
			want:  []wantReq{{method: http.MethodPatch, uri: "/api/v0/users/7", body: `{"is_active":false}`}},
			check: wantUser("viewer"),
		},
		{
			name: "update app user rejects an empty userID",
			call: userCall(func(ctx context.Context, u *UserClient) (any, error) {
				return u.UpdateAppUser(ctx, "", map[string]interface{}{"is_active": false})
			}),
			wantErr: "user ID cannot be empty",
		},
		{
			name: "update app user role rejects an empty userID",
			call: userCall(func(ctx context.Context, u *UserClient) (any, error) {
				return u.UpdateAppUserRole(ctx, "", AppRoleEditor)
			}),
			wantErr: "user ID cannot be empty",
		},
		{
			name: "update app user role rejects an invalid role",
			call: userCall(func(ctx context.Context, u *UserClient) (any, error) {
				return u.UpdateAppUserRole(ctx, "7", AppRole("owner"))
			}),
			wantErr: "invalid app role",
		},
		{
			name:    "list workspace users",
			replies: map[string]string{"GET " + wsUsers: `[` + user + `]`},
			call:    userCall(func(ctx context.Context, u *UserClient) (any, error) { return u.ListWorkspaceUsers(ctx, ws) }),
			want:    []wantReq{{method: http.MethodGet, uri: wsUsers}},
			check:   wantUsers,
		},
		{
			name:    "add user to workspace posts email and role",
			replies: map[string]string{"POST " + wsUsers: user},
			call: userCall(func(ctx context.Context, u *UserClient) (any, error) {
				return u.AddUserToWorkspace(ctx, ws, "user@example.com", "viewer")
			}),
			want:  []wantReq{{method: http.MethodPost, uri: wsUsers, body: `{"email":"user@example.com","role":"viewer"}`}},
			check: wantUser("viewer"),
		},
		{
			name:    "update workspace user role with a response body",
			replies: map[string]string{"PATCH " + wsUsers + "42": user},
			call: userCall(func(ctx context.Context, u *UserClient) (any, error) {
				return u.UpdateWorkspaceUserRole(ctx, ws, "42", WorkspaceRoleViewer)
			}),
			want:  []wantReq{{method: http.MethodPatch, uri: wsUsers + "42", body: `{"role":"viewer"}`}},
			check: wantUser("viewer"),
		},
		{
			name:    "update workspace user role accepts 204 with no body",
			replies: map[string]string{"PATCH " + wsUsers + "42": ""},
			call: userCall(func(ctx context.Context, u *UserClient) (any, error) {
				return u.UpdateWorkspaceUserRole(ctx, ws, "42", WorkspaceRoleAdmin)
			}),
			want: []wantReq{{method: http.MethodPatch, uri: wsUsers + "42", body: `{"role":"admin"}`}},
		},
		{
			name: "update workspace user role rejects an empty workspace",
			call: userCall(func(ctx context.Context, u *UserClient) (any, error) {
				return u.UpdateWorkspaceUserRole(ctx, "", "42", WorkspaceRoleEditor)
			}),
			wantErr: "workspaceID cannot be empty",
		},
		{
			name: "update workspace user role rejects a blank user",
			call: userCall(func(ctx context.Context, u *UserClient) (any, error) {
				return u.UpdateWorkspaceUserRole(ctx, ws, " ", WorkspaceRoleEditor)
			}),
			wantErr: "userID cannot be empty",
		},
		{
			name: "update workspace user role rejects an invalid role",
			call: userCall(func(ctx context.Context, u *UserClient) (any, error) {
				return u.UpdateWorkspaceUserRole(ctx, ws, "42", WorkspaceRole("owner"))
			}),
			wantErr: "invalid workspace role",
		},
		{
			name: "update workspace user role rejects an app role",
			call: userCall(func(ctx context.Context, u *UserClient) (any, error) {
				return u.UpdateWorkspaceUserRole(ctx, ws, "42", WorkspaceRole(AppRoleAdmin))
			}),
			wantErr: "invalid workspace role",
		},
		{
			name:    "list workspace users reports a server error",
			status:  http.StatusNotFound,
			call:    userCall(func(ctx context.Context, u *UserClient) (any, error) { return u.ListWorkspaceUsers(ctx, ws) }),
			want:    []wantReq{{method: http.MethodGet, uri: wsUsers}},
			wantErr: "failed to list workspace users: request failed with status 404",
		},
	}
	for _, role := range []WorkspaceRole{WorkspaceRoleAdmin, WorkspaceRoleEditor} {
		cases = append(cases, routeCase{
			name:    "update workspace user role sends " + string(role),
			replies: map[string]string{"PATCH " + wsUsers + "42": user},
			call: userCall(func(ctx context.Context, u *UserClient) (any, error) {
				return u.UpdateWorkspaceUserRole(ctx, ws, "42", role)
			}),
			want: []wantReq{{method: http.MethodPatch, uri: wsUsers + "42", body: `{"role":"` + string(role) + `"}`}},
		})
	}
	for _, role := range []AppRole{AppRoleAdmin, AppRoleEditor, AppRoleViewer} {
		cases = append(cases, routeCase{
			name:    "update app user role sends " + string(role),
			replies: map[string]string{"PATCH /api/v0/users/7": user},
			call: userCall(func(ctx context.Context, u *UserClient) (any, error) {
				return u.UpdateAppUserRole(ctx, "7", role)
			}),
			want:  []wantReq{{method: http.MethodPatch, uri: "/api/v0/users/7", body: `{"role":"` + string(role) + `"}`}},
			check: wantUser("viewer"),
		})
	}
	runRouteCases(t, cases)
}
