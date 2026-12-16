package client

import (
	"context"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"
)

const testWorkspaceID = "00000000-0000-0000-0000-000000000000"

// newRouteTestClient returns a client that talks to an httptest server which
// records each request and replies with body.
func newRouteTestClient(t *testing.T, body string) (*BaseClient, *[]*http.Request) {
	t.Helper()
	isolateCredentials(t)

	var got []*http.Request
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		got = append(got, r)
		w.Header().Set("Content-Type", "application/json")
		if r.Method == http.MethodDelete {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		_, _ = w.Write([]byte(body))
	}))
	t.Cleanup(srv.Close)

	c, err := NewBaseClient(
		WithBaseURL(srv.URL),
		WithRefreshToken("REDACTED_TOKEN"),
		WithAccessToken("REDACTED_TOKEN"),
		WithTokenCachePath(filepath.Join(t.TempDir(), "token-cache")),
	)
	if err != nil {
		t.Fatalf("NewBaseClient() error = %v", err)
	}
	return c, &got
}

func TestRoutes(t *testing.T) {
	ws := testWorkspaceID
	tests := []struct {
		name      string
		body      string
		call      func(ctx context.Context, c *BaseClient) error
		method    string
		uri       string
		wantForce bool
	}{
		{
			name: "healthz uses v0",
			body: `{}`,
			call: func(ctx context.Context, c *BaseClient) error {
				_, err := NewHealthzClient(c).GetHealthzInfo(ctx)
				return err
			},
			method: http.MethodGet,
			uri:    "/api/v0/healthz/",
		},
		{
			name: "list incidents uses v0 and unwraps data",
			body: `{"data":[{"uuid":"00000000-0000-0000-0000-000000000001","status":1}]}`,
			call: func(ctx context.Context, c *BaseClient) error {
				start, end := int64(1), int64(2)
				got, err := NewIncidentClient(c).GetIncidents(ctx, ws, &GetIncidentsOptions{StartTS: &start, EndTS: &end})
				if err == nil && len(got) != 1 {
					t.Errorf("GetIncidents() returned %d incidents, want 1", len(got))
				}
				return err
			},
			method: http.MethodGet,
			uri:    "/api/v0/ws/" + ws + "/incidents/?start_ts=1&end_ts=2",
		},
		{
			name: "update incident status uses v0",
			body: `{}`,
			call: func(ctx context.Context, c *BaseClient) error {
				return NewIncidentClient(c).UpdateIncidentStatus(ctx, ws, "inc-1", IncidentStatusClosed)
			},
			method: http.MethodPatch,
			uri:    "/api/v0/ws/" + ws + "/incidents/inc-1",
		},
		{
			name: "list app users uses v0",
			body: `[]`,
			call: func(ctx context.Context, c *BaseClient) error {
				_, err := NewUserClient(c).ListAppUsers(ctx)
				return err
			},
			method: http.MethodGet,
			uri:    "/api/v0/users/",
		},
		{
			name: "get app user escapes the query",
			body: `[{"email":"user@example.com"}]`,
			call: func(ctx context.Context, c *BaseClient) error {
				_, err := NewUserClient(c).GetAppUser(ctx, "user+1@example.com")
				return err
			},
			method: http.MethodGet,
			uri:    "/api/v0/users/?username=user%2B1%40example.com",
		},
		{
			name:      "delete app user forces",
			call:      func(ctx context.Context, c *BaseClient) error { return NewUserClient(c).DeleteAppUser(ctx, "42") },
			method:    http.MethodDelete,
			uri:       "/api/v0/users/42",
			wantForce: true,
		},
		{
			name: "add workspace user uses v0",
			body: `{}`,
			call: func(ctx context.Context, c *BaseClient) error {
				_, err := NewUserClient(c).AddUserToWorkspace(ctx, ws, "user@example.com", "viewer")
				return err
			},
			method: http.MethodPost,
			uri:    "/api/v0/ws/" + ws + "/users/",
		},
		{
			name: "remove workspace user forces",
			call: func(ctx context.Context, c *BaseClient) error {
				return NewUserClient(c).RemoveWorkspaceUser(ctx, ws, "42")
			},
			method:    http.MethodDelete,
			uri:       "/api/v0/ws/" + ws + "/users/42",
			wantForce: true,
		},
		{
			name: "list sources keeps v1",
			body: `[]`,
			call: func(ctx context.Context, c *BaseClient) error {
				_, err := NewSourceClient(c).ListSources(ctx, ws)
				return err
			},
			method: http.MethodGet,
			uri:    "/api/v1/ws/" + ws + "/sources/",
		},
		{
			name: "list monitors",
			body: `{"data":[]}`,
			call: func(ctx context.Context, c *BaseClient) error {
				_, err := NewMonitorClient(c).ListMonitors(ctx, ws)
				return err
			},
			method: http.MethodGet,
			uri:    "/api/v1/ws/" + ws + "/monitors/",
		},
		{
			name: "monitors by metric",
			body: `[]`,
			call: func(ctx context.Context, c *BaseClient) error {
				_, err := NewMonitorClient(c).GetMonitorsByMetric(ctx, ws, "m-1")
				return err
			},
			method: http.MethodGet,
			uri:    "/api/v1/ws/" + ws + "/monitors/?metric_uuids=m-1",
		},
		{
			name: "list metrics",
			body: `[]`,
			call: func(ctx context.Context, c *BaseClient) error {
				_, err := NewMetricClient(c).ListMetrics(ctx, ws)
				return err
			},
			method: http.MethodGet,
			uri:    "/api/v1/ws/" + ws + "/metrics/",
		},
		{
			name: "get workspace has a single slash",
			body: `{"data":{}}`,
			call: func(ctx context.Context, c *BaseClient) error {
				_, err := NewWorkspaceClient(c).GetWorkspace(ctx, ws)
				return err
			},
			method: http.MethodGet,
			uri:    "/api/v1/workspaces/" + ws,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c, got := newRouteTestClient(t, tt.body)
			if err := tt.call(context.Background(), c); err != nil {
				t.Fatalf("call error = %v", err)
			}
			if len(*got) != 1 {
				t.Fatalf("server saw %d requests, want 1", len(*got))
			}
			r := (*got)[0]
			if r.Method != tt.method {
				t.Errorf("method = %s, want %s", r.Method, tt.method)
			}
			if r.RequestURI != tt.uri {
				t.Errorf("uri = %s, want %s", r.RequestURI, tt.uri)
			}
			if force := r.Header.Get("X-Lup-Action-Type") == "force"; force != tt.wantForce {
				t.Errorf("force header = %v, want %v", force, tt.wantForce)
			}
			if auth := r.Header.Get("Authorization"); auth != "Bearer REDACTED_TOKEN" {
				t.Errorf("Authorization = %q, want bearer token", auth)
			}
		})
	}
}
