package client

import (
	"context"
	"net/http"
	"testing"
)

func TestMonitorRoutes(t *testing.T) {
	ws, mon, metric := testWorkspaceID, uid(5), uid(1)
	base := "/api/v1/ws/" + ws + "/monitors/"
	monitor := `{"metadata":{"uuid":"` + mon + `","name":"daily row count","metric_id":"` + metric + `"},"spec":{},"status":{"lastSampleTs":1700000000}}`
	sent := &Monitor{UUID: mon, Spec: map[string]interface{}{"enabled": true}}
	sent.Metadata.Name = "daily row count"
	sent.Metadata.MetricID = metric
	sentJSON := `{"uuid":"` + mon + `","metadata":{"name":"daily row count","metric_id":"` + metric + `"},"spec":{"enabled":true}}`

	wantMonitor := func(t *testing.T, got any) {
		t.Helper()
		m := got.(*Monitor)
		if m.UUID != mon || m.Metadata.Name != "daily row count" || m.Metadata.MetricID != metric {
			t.Errorf("monitor = %+v, want uuid %s, name and metric decoded", m, mon)
		}
	}
	wantMonitorList := func(t *testing.T, got any) {
		t.Helper()
		if ms := got.([]Monitor); len(ms) != 1 || ms[0].UUID != mon {
			t.Errorf("monitors = %+v, want one with uuid %s", ms, mon)
		}
	}

	runRouteCases(t, []routeCase{
		{
			name:    "list monitors unwraps data",
			replies: map[string]string{"GET " + base: `{"data":[` + monitor + `]}`},
			call: func(ctx context.Context, c *BaseClient) (any, error) {
				return NewMonitorClient(c).ListMonitors(ctx, ws)
			},
			want:  []wantReq{{method: http.MethodGet, uri: base}},
			check: wantMonitorList,
		},
		{
			name:    "get monitor",
			replies: map[string]string{"GET " + base + mon: monitor},
			call: func(ctx context.Context, c *BaseClient) (any, error) {
				return NewMonitorClient(c).GetMonitor(ctx, ws, mon)
			},
			want:  []wantReq{{method: http.MethodGet, uri: base + mon}},
			check: wantMonitor,
		},
		{
			name:    "get monitor decodes the uuid from metadata",
			replies: map[string]string{"GET " + base + mon: `{"metadata":{"uuid":"` + mon + `","name":"daily row count"},"spec":{}}`},
			call: func(ctx context.Context, c *BaseClient) (any, error) {
				return NewMonitorClient(c).GetMonitor(ctx, ws, mon)
			},
			want: []wantReq{{method: http.MethodGet, uri: base + mon}},
			check: func(t *testing.T, got any) {
				if m := got.(*Monitor); m.UUID != mon {
					t.Errorf("GetMonitor() UUID = %q, want %q", m.UUID, mon)
				}
			},
		},
		{
			name:    "get monitor by name escapes the query",
			replies: map[string]string{"GET " + base: `[` + monitor + `]`},
			call: func(ctx context.Context, c *BaseClient) (any, error) {
				return NewMonitorClient(c).GetMonitorByName(ctx, ws, "daily row count")
			},
			want:  []wantReq{{method: http.MethodGet, uri: base + "?names=daily+row+count"}},
			check: wantMonitorList,
		},
		{
			name:    "get monitors by metric decodes an array",
			replies: map[string]string{"GET " + base: `[` + monitor + `]`},
			call: func(ctx context.Context, c *BaseClient) (any, error) {
				return NewMonitorClient(c).GetMonitorsByMetric(ctx, ws, metric)
			},
			want:  []wantReq{{method: http.MethodGet, uri: base + "?metric_uuids=" + metric}},
			check: wantMonitorList,
		},
		{
			name:    "create monitor posts the body",
			replies: map[string]string{"POST " + base: monitor},
			call: func(ctx context.Context, c *BaseClient) (any, error) {
				return NewMonitorClient(c).CreateMonitor(ctx, ws, sent)
			},
			want:  []wantReq{{method: http.MethodPost, uri: base, body: sentJSON}},
			check: wantMonitor,
		},
		{
			name:    "update monitor uses metadata.uuid",
			replies: map[string]string{"PUT " + base + mon: monitor},
			call: func(ctx context.Context, c *BaseClient) (any, error) {
				m := &Monitor{Spec: map[string]interface{}{}}
				m.Metadata.UUID = mon
				return NewMonitorClient(c).UpdateMonitor(ctx, ws, m)
			},
			want: []wantReq{{method: http.MethodPut, uri: base + mon, body: `{"metadata":{"uuid":"` + mon + `","name":"","metric_id":""},"spec":{}}`}},
		},
		{
			name: "update monitor rejects a monitor without a uuid",
			call: func(ctx context.Context, c *BaseClient) (any, error) {
				return NewMonitorClient(c).UpdateMonitor(ctx, ws, &Monitor{})
			},
			wantErr: "monitor UUID cannot be empty",
		},
		{
			name:    "update monitor puts to the monitor uuid",
			replies: map[string]string{"PUT " + base + mon: monitor},
			call: func(ctx context.Context, c *BaseClient) (any, error) {
				return NewMonitorClient(c).UpdateMonitor(ctx, ws, sent)
			},
			want:  []wantReq{{method: http.MethodPut, uri: base + mon, body: sentJSON}},
			check: wantMonitor,
		},
		{
			name:    "delete monitor",
			replies: map[string]string{"DELETE " + base + mon: ""},
			call: func(ctx context.Context, c *BaseClient) (any, error) {
				return nil, NewMonitorClient(c).DeleteMonitor(ctx, ws, mon)
			},
			want: []wantReq{{method: http.MethodDelete, uri: base + mon}},
		},
		{
			name:    "last processed timestamp is nil without a status",
			replies: map[string]string{"GET " + base + mon: `{"uuid":"` + mon + `","spec":{}}`},
			call: func(ctx context.Context, c *BaseClient) (any, error) {
				return NewMonitorClient(c).LastProcessedTimestamp(ctx, ws, mon)
			},
			want: []wantReq{{method: http.MethodGet, uri: base + mon}},
			check: func(t *testing.T, got any) {
				if ts := got.(*float64); ts != nil {
					t.Errorf("LastProcessedTimestamp() = %v, want nil", *ts)
				}
			},
		},
		{
			name:    "last processed timestamp reads the top-level status",
			replies: map[string]string{"GET " + base + mon: `{"metadata":{"uuid":"` + mon + `"},"status":{"lastSampleTs":1700000000}}`},
			call: func(ctx context.Context, c *BaseClient) (any, error) {
				return NewMonitorClient(c).LastProcessedTimestamp(ctx, ws, mon)
			},
			want: []wantReq{{method: http.MethodGet, uri: base + mon}},
			check: func(t *testing.T, got any) {
				if ts := got.(*float64); ts == nil || *ts != 1700000000 {
					t.Errorf("LastProcessedTimestamp() = %v, want 1700000000", ts)
				}
			},
		},
		{
			name:   "delete monitor reports a server error",
			status: http.StatusNotFound,
			call: func(ctx context.Context, c *BaseClient) (any, error) {
				return nil, NewMonitorClient(c).DeleteMonitor(ctx, ws, mon)
			},
			want:    []wantReq{{method: http.MethodDelete, uri: base + mon}},
			wantErr: "failed to delete monitor: request failed with status 404",
		},
	})
}
