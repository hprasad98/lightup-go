package client

import (
	"context"
	"net/http"
	"testing"
)

func TestWorkspaceRoutes(t *testing.T) {
	ws, other := testWorkspaceID, uid(7)
	workspace := func(id, name string) string {
		return `{"active":true,"uuid":"` + id + `","name":"` + name + `","description":"","icon_id":"","created_at":1700000000,` +
			`"config":{"enable_approvals":{"metric_approval":true,"monitor_approval":false},"save_complete_full_compare_diff_samples":false}}`
	}
	wantWorkspace := func(id, name string) func(*testing.T, any) {
		return func(t *testing.T, got any) {
			t.Helper()
			w := got.(*Workspace)
			if w.UUID != id || w.Name != name || !w.Active || !w.Config.EnableApprovals.MetricApproval || w.CreatedAt != 1700000000 {
				t.Errorf("workspace = %+v, want uuid %s name %s with config decoded", w, id, name)
			}
		}
	}
	wantList := func(t *testing.T, got any) {
		t.Helper()
		if ws := got.([]Workspace); len(ws) != 2 || ws[1].Name != "sandbox" {
			t.Errorf("workspaces = %+v, want two ending with sandbox", ws)
		}
	}

	runRouteCases(t, []routeCase{
		{
			name:    "create workspace posts the name and unwraps data",
			replies: map[string]string{"POST /api/v1/workspaces/": `{"data":` + workspace(ws, "analytics") + `}`},
			call: func(ctx context.Context, c *BaseClient) (any, error) {
				return NewWorkspaceClient(c).CreateWorkspace(ctx, "analytics")
			},
			want:  []wantReq{{method: http.MethodPost, uri: "/api/v1/workspaces/", body: `{"name":"analytics"}`}},
			check: wantWorkspace(ws, "analytics"),
		},
		{
			name:    "delete workspace uses /ws and forces",
			replies: map[string]string{"DELETE /api/v1/ws/" + ws: ""},
			call: func(ctx context.Context, c *BaseClient) (any, error) {
				return nil, NewWorkspaceClient(c).DeleteWorkspace(ctx, ws)
			},
			want: []wantReq{{method: http.MethodDelete, uri: "/api/v1/ws/" + ws, force: true}},
		},
		{
			name: "list workspaces unwraps data",
			replies: map[string]string{"GET /api/v1/workspaces/": `{"data":[` + workspace(ws, "analytics") + `,` +
				workspace(other, "sandbox") + `]}`},
			call: func(ctx context.Context, c *BaseClient) (any, error) {
				return NewWorkspaceClient(c).ListWorkspaces(ctx)
			},
			want:  []wantReq{{method: http.MethodGet, uri: "/api/v1/workspaces/"}},
			check: wantList,
		},
		{
			name: "get workspaces by name escapes the query",
			replies: map[string]string{"GET /api/v1/workspaces/": `{"data":[` + workspace(ws, "analytics") + `,` +
				workspace(other, "sandbox") + `]}`},
			call: func(ctx context.Context, c *BaseClient) (any, error) {
				return NewWorkspaceClient(c).GetWorkspacesByName(ctx, "data team")
			},
			want:  []wantReq{{method: http.MethodGet, uri: "/api/v1/workspaces/?name=data+team"}},
			check: wantList,
		},
		{
			name:    "get workspace by uuid unwraps data",
			replies: map[string]string{"GET /api/v1/workspaces/" + ws: `{"data":` + workspace(ws, "analytics") + `}`},
			call: func(ctx context.Context, c *BaseClient) (any, error) {
				return NewWorkspaceClient(c).GetWorkspaceByUUID(ctx, ws)
			},
			want:  []wantReq{{method: http.MethodGet, uri: "/api/v1/workspaces/" + ws}},
			check: wantWorkspace(ws, "analytics"),
		},
		{
			// lightctl has no update_workspace, so this asserts the current Go
			// behaviour: a PUT whose response is decoded without a data wrapper.
			name:    "update workspace puts the workspace",
			replies: map[string]string{"PUT /api/v1/workspaces/" + ws: workspace(ws, "renamed")},
			call: func(ctx context.Context, c *BaseClient) (any, error) {
				w := &Workspace{UUID: ws, Name: "renamed"}
				return NewWorkspaceClient(c).UpdateWorkspace(ctx, w)
			},
			want: []wantReq{{
				method: http.MethodPut,
				uri:    "/api/v1/workspaces/" + ws,
				body: `{"active":false,"config":{"enable_approvals":{"metric_approval":false,"monitor_approval":false},` +
					`"save_complete_full_compare_diff_samples":false},"created_at":0,"description":"","icon_id":"","uuid":"` + ws + `","name":"renamed"}`,
			}},
			check: wantWorkspace(ws, "renamed"),
		},
		{
			name:   "get workspaces by name reports a server error",
			status: http.StatusNotFound,
			call: func(ctx context.Context, c *BaseClient) (any, error) {
				return NewWorkspaceClient(c).GetWorkspacesByName(ctx, "x")
			},
			want:    []wantReq{{method: http.MethodGet, uri: "/api/v1/workspaces/?name=x"}},
			wantErr: "failed to get workspaces by name: request failed with status 404",
		},
	})
}
