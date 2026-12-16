package client

import (
	"context"
	"net/http"
	"testing"
)

func TestDatapointRoutes(t *testing.T) {
	ws, metric, mon := testWorkspaceID, uid(1), uid(5)
	metricPath := "/api/v1/ws/" + ws + "/metrics/" + metric + "/datapoints"
	monitorPath := "/api/v1/ws/" + ws + "/monitors/" + mon + "/metrics"
	points := `[{"ts":1700000000,"value":2.5},{"ts":1700000060,"value":3}]`
	start, end := int64(1700000000), int64(1700003600)

	wantPoints := func(t *testing.T, got any) {
		t.Helper()
		pts := got.([]map[string]interface{})
		if len(pts) != 2 || pts[0]["value"] != 2.5 {
			t.Errorf("datapoints = %v, want two points starting with 2.5", pts)
		}
	}
	metricCall := func(ws, id string, opts *GetMetricDatapointsOptions) func(context.Context, *BaseClient) (any, error) {
		return func(ctx context.Context, c *BaseClient) (any, error) {
			return NewDatapointClient(c).GetMetricDatapoints(ctx, ws, id, opts)
		}
	}
	monitorCall := func(ws, id string, opts *GetMetricDatapointsOptions) func(context.Context, *BaseClient) (any, error) {
		return func(ctx context.Context, c *BaseClient) (any, error) {
			return NewDatapointClient(c).GetMonitorDatapoints(ctx, ws, id, opts)
		}
	}
	both := &GetMetricDatapointsOptions{StartTS: &start, EndTS: &end}

	runRouteCases(t, []routeCase{
		{
			name:    "metric datapoints with a time range",
			replies: map[string]string{"GET " + metricPath: points},
			call:    metricCall(ws, metric, both),
			want:    []wantReq{{method: http.MethodGet, uri: metricPath + "?start_ts=1700000000&end_ts=1700003600"}},
			check:   wantPoints,
		},
		{
			name:    "metric datapoints with only a start",
			replies: map[string]string{"GET " + metricPath: points},
			call:    metricCall(ws, metric, &GetMetricDatapointsOptions{StartTS: &start}),
			want:    []wantReq{{method: http.MethodGet, uri: metricPath + "?start_ts=1700000000"}},
			check:   wantPoints,
		},
		{
			name:    "metric datapoints without options have no query",
			replies: map[string]string{"GET " + metricPath: points},
			call:    metricCall(ws, metric, nil),
			want:    []wantReq{{method: http.MethodGet, uri: metricPath}},
			check:   wantPoints,
		},
		{
			name:    "metric datapoints reject an empty workspace",
			call:    metricCall("", metric, both),
			wantErr: "workspaceID cannot be empty",
		},
		{
			name:    "metric datapoints reject a blank metric",
			call:    metricCall(ws, "  ", both),
			wantErr: "metricUUID cannot be empty",
		},
		{
			name:    "monitor datapoints with a time range",
			replies: map[string]string{"GET " + monitorPath: points},
			call:    monitorCall(ws, mon, both),
			want:    []wantReq{{method: http.MethodGet, uri: monitorPath + "?start_ts=1700000000&end_ts=1700003600"}},
			check:   wantPoints,
		},
		{
			name:    "monitor datapoints without options have no query",
			replies: map[string]string{"GET " + monitorPath: points},
			call:    monitorCall(ws, mon, nil),
			want:    []wantReq{{method: http.MethodGet, uri: monitorPath}},
			check:   wantPoints,
		},
		{
			name:    "monitor datapoints reject an empty workspace",
			call:    monitorCall("", mon, both),
			wantErr: "workspaceID cannot be empty",
		},
		{
			name:    "monitor datapoints reject a blank monitor",
			call:    monitorCall(ws, "", both),
			wantErr: "monitorUUID cannot be empty",
		},
	})
}
