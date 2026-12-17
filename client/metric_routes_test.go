package client

import (
	"context"
	"net/http"
	"testing"
)

func TestMetricRoutes(t *testing.T) {
	ws, m1, m2, src, tbl := testWorkspaceID, uid(1), uid(2), uid(10), uid(20)
	base := "/api/v1/ws/" + ws + "/metrics/"
	metric1 := `{"metadata":{"uuid":"` + m1 + `","name":"row_count"},"config":{"sources":["` + src + `"]}}`
	metric2 := `{"metadata":{"uuid":"` + m2 + `","name":"null_rate"},"config":{}}`
	payload := map[string]interface{}{"metadata": map[string]interface{}{"name": "row_count"}}
	payloadJSON := `{"metadata":{"name":"row_count"}}`

	metricUUID := func(t *testing.T, m map[string]interface{}) string {
		t.Helper()
		md, _ := m["metadata"].(map[string]interface{})
		s, _ := md["uuid"].(string)
		return s
	}

	runRouteCases(t, []routeCase{
		{
			name:    "get table samples posts the metric",
			replies: map[string]string{"POST " + base + "table-samples-preview": `{"rows":[{"id":1}]}`},
			call: func(ctx context.Context, c *BaseClient) (any, error) {
				return NewMetricClient(c).GetTableSamples(ctx, ws, payload)
			},
			want: []wantReq{{method: http.MethodPost, uri: base + "table-samples-preview", body: payloadJSON}},
			check: func(t *testing.T, got any) {
				t.Helper()
				if rows, _ := got.(map[string]interface{})["rows"].([]interface{}); len(rows) != 1 {
					t.Errorf("samples = %v, want one row", got)
				}
			},
		},
		{
			name:    "list metrics decodes an array",
			replies: map[string]string{"GET " + base: `[` + metric1 + `,` + metric2 + `]`},
			call: func(ctx context.Context, c *BaseClient) (any, error) {
				return NewMetricClient(c).ListMetrics(ctx, ws)
			},
			want: []wantReq{{method: http.MethodGet, uri: base}},
			check: func(t *testing.T, got any) {
				ms := got.([]map[string]interface{})
				if len(ms) != 2 || metricUUID(t, ms[1]) != m2 {
					t.Errorf("ListMetrics() = %v, want two metrics ending with %s", ms, m2)
				}
			},
		},
		{
			name:    "get metric",
			replies: map[string]string{"GET " + base + m1: metric1},
			call: func(ctx context.Context, c *BaseClient) (any, error) {
				return NewMetricClient(c).GetMetric(ctx, ws, m1)
			},
			want: []wantReq{{method: http.MethodGet, uri: base + m1}},
			check: func(t *testing.T, got any) {
				if id := metricUUID(t, got.(map[string]interface{})); id != m1 {
					t.Errorf("GetMetric() uuid = %q, want %q", id, m1)
				}
			},
		},
		{
			name: "get metric by name lists and filters on metadata and legacy name",
			replies: map[string]string{"GET " + base: `[` + metric1 + `,` + metric2 +
				`,{"name":"row_count","id":"` + uid(3) + `"}]`},
			call: func(ctx context.Context, c *BaseClient) (any, error) {
				return NewMetricClient(c).GetMetricByName(ctx, ws, "row_count")
			},
			want: []wantReq{{method: http.MethodGet, uri: base}},
			check: func(t *testing.T, got any) {
				if ms := got.([]map[string]interface{}); len(ms) != 2 {
					t.Errorf("GetMetricByName() returned %d metrics, want 2", len(ms))
				}
			},
		},
		{
			name:    "get metric by name with no match",
			replies: map[string]string{"GET " + base: `[` + metric2 + `]`},
			call: func(ctx context.Context, c *BaseClient) (any, error) {
				return NewMetricClient(c).GetMetricByName(ctx, ws, "row_count")
			},
			want: []wantReq{{method: http.MethodGet, uri: base}},
			check: func(t *testing.T, got any) {
				if ms := got.([]map[string]interface{}); len(ms) != 0 {
					t.Errorf("GetMetricByName() = %v, want none", ms)
				}
			},
		},
		{
			name:    "create metric posts the body",
			replies: map[string]string{"POST " + base: metric1},
			call: func(ctx context.Context, c *BaseClient) (any, error) {
				return NewMetricClient(c).CreateMetric(ctx, ws, payload)
			},
			want: []wantReq{{method: http.MethodPost, uri: base, body: payloadJSON}},
			check: func(t *testing.T, got any) {
				if id := metricUUID(t, got.(map[string]interface{})); id != m1 {
					t.Errorf("CreateMetric() uuid = %q, want %q", id, m1)
				}
			},
		},
		{
			name:    "update metric without force",
			replies: map[string]string{"PUT " + base + m1: metric1},
			call: func(ctx context.Context, c *BaseClient) (any, error) {
				return NewMetricClient(c).UpdateMetric(ctx, ws, m1, payload, false)
			},
			want: []wantReq{{method: http.MethodPut, uri: base + m1, body: payloadJSON}},
			check: func(t *testing.T, got any) {
				if id := metricUUID(t, got.(map[string]interface{})); id != m1 {
					t.Errorf("UpdateMetric() uuid = %q, want %q", id, m1)
				}
			},
		},
		{
			name:    "update metric with force sends the force header",
			replies: map[string]string{"PUT " + base + m1: metric1},
			call: func(ctx context.Context, c *BaseClient) (any, error) {
				return NewMetricClient(c).UpdateMetric(ctx, ws, m1, payload, true)
			},
			want: []wantReq{{method: http.MethodPut, uri: base + m1, force: true, body: payloadJSON}},
		},
		{
			name:    "delete metric without force",
			replies: map[string]string{"DELETE " + base + m1: ""},
			call: func(ctx context.Context, c *BaseClient) (any, error) {
				return nil, NewMetricClient(c).DeleteMetric(ctx, ws, m1, false)
			},
			want: []wantReq{{method: http.MethodDelete, uri: base + m1}},
		},
		{
			name:    "delete metric with force sends the force header",
			replies: map[string]string{"DELETE " + base + m1: ""},
			call: func(ctx context.Context, c *BaseClient) (any, error) {
				return nil, NewMetricClient(c).DeleteMetric(ctx, ws, m1, true)
			},
			want: []wantReq{{method: http.MethodDelete, uri: base + m1, force: true}},
		},
		{
			name: "count metrics using table matches source and table id or reference",
			replies: map[string]string{"GET " + base: `[
				{"config":{"sources":["` + src + `"],"table":{"id":"` + tbl + `"}}},
				{"config":{"sources":["` + uid(11) + `"],"table":{"id":"` + tbl + `"}}},
				{"config":{"sources":["` + src + `"],"table":{"table":"` + tbl + `"}}},
				{"config":{"sources":["` + src + `"],"table":{"id":"` + uid(21) + `"}}},
				{"config":{}}
			]`},
			call: func(ctx context.Context, c *BaseClient) (any, error) {
				return NewMetricClient(c).CountMetricsUsingTable(ctx, ws, src, tbl)
			},
			want: []wantReq{{method: http.MethodGet, uri: base}},
			check: func(t *testing.T, got any) {
				if n := got.(int); n != 2 {
					t.Errorf("CountMetricsUsingTable() = %d, want 2", n)
				}
			},
		},
		{
			name:    "list metrics reports a server error",
			status:  http.StatusNotFound,
			call:    func(ctx context.Context, c *BaseClient) (any, error) { return NewMetricClient(c).ListMetrics(ctx, ws) },
			want:    []wantReq{{method: http.MethodGet, uri: base}},
			wantErr: "failed to list metrics: request failed with status 404",
		},
	})
}
