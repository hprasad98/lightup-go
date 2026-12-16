package client

import (
	"context"
	"net/http"
	"testing"
)

func TestIncidentRoutes(t *testing.T) {
	ws, mon, metric, src, inc := testWorkspaceID, uid(5), uid(1), uid(10), uid(30)
	base := "/api/v0/ws/" + ws + "/incidents/"
	list := `{"data":[{"uuid":"` + inc + `","status":2,"metadata":{"monitor_uuid":"` + mon + `"}}]}`
	start, end := int64(1700000000), int64(1700003600)
	status := IncidentStatusClosed
	incidentCall := func(f func(ctx context.Context, i *IncidentClient) (any, error)) func(context.Context, *BaseClient) (any, error) {
		return func(ctx context.Context, c *BaseClient) (any, error) { return f(ctx, NewIncidentClient(c)) }
	}

	runRouteCases(t, []routeCase{
		{
			name:    "get incidents with every filter",
			replies: map[string]string{"GET " + base: list},
			call: incidentCall(func(ctx context.Context, i *IncidentClient) (any, error) {
				return i.GetIncidents(ctx, ws, &GetIncidentsOptions{
					StartTS: &start, EndTS: &end, Status: &status, MonitorID: &mon, MetricID: &metric, SourceID: &src,
				})
			}),
			want: []wantReq{{method: http.MethodGet, uri: base + "?start_ts=1700000000&end_ts=1700003600&status_list=5" +
				"&monitor_uuids=" + mon + "&metric_uuids=" + metric + "&source_uuids=" + src}},
			check: func(t *testing.T, got any) {
				incidents := got.([]Incident)
				if len(incidents) != 1 || incidents[0].UUID != inc || incidents[0].Status != IncidentStatusViewed ||
					incidents[0].Metadata["monitor_uuid"] != mon {
					t.Errorf("incidents = %+v, want one decoded incident", incidents)
				}
			},
		},
		{
			name:    "get incidents without options have no query",
			replies: map[string]string{"GET " + base: `{"data":[]}`},
			call:    incidentCall(func(ctx context.Context, i *IncidentClient) (any, error) { return i.GetIncidents(ctx, ws, nil) }),
			want:    []wantReq{{method: http.MethodGet, uri: base}},
		},
		{
			name:    "get incidents rejects an empty workspace",
			call:    incidentCall(func(ctx context.Context, i *IncidentClient) (any, error) { return i.GetIncidents(ctx, " ", nil) }),
			wantErr: "workspaceID cannot be empty",
		},
		{
			name:    "update incident status sends the numeric status",
			replies: map[string]string{"PATCH " + base + inc: `{}`},
			call: incidentCall(func(ctx context.Context, i *IncidentClient) (any, error) {
				return nil, i.UpdateIncidentStatus(ctx, ws, inc, IncidentStatusRejected)
			}),
			want: []wantReq{{method: http.MethodPatch, uri: base + inc, body: `{"status":3}`}},
		},
		{
			name:    "update incident validation sends the validation status",
			replies: map[string]string{"PATCH " + base + inc: ""},
			call: incidentCall(func(ctx context.Context, i *IncidentClient) (any, error) {
				return nil, i.UpdateIncidentValidation(ctx, ws, inc, "running")
			}),
			want: []wantReq{{method: http.MethodPatch, uri: base + inc, body: `{"validation":{"status":"running"}}`}},
		},
		{
			name:   "update incident validation reports a server error",
			status: http.StatusNotFound,
			call: incidentCall(func(ctx context.Context, i *IncidentClient) (any, error) {
				return nil, i.UpdateIncidentValidation(ctx, ws, inc, "canceling")
			}),
			want:    []wantReq{{method: http.MethodPatch, uri: base + inc, body: `{"validation":{"status":"canceling"}}`}},
			wantErr: "failed to update incident validation: request failed with status 404",
		},
	})
}

func TestHealthzRoutes(t *testing.T) {
	runRouteCases(t, []routeCase{
		{
			name:    "healthz decodes the response",
			replies: map[string]string{"GET /api/v0/healthz/": `{"status":"ok","version":"1.2.3"}`},
			call:    func(ctx context.Context, c *BaseClient) (any, error) { return NewHealthzClient(c).GetHealthzInfo(ctx) },
			want:    []wantReq{{method: http.MethodGet, uri: "/api/v0/healthz/"}},
			check: func(t *testing.T, got any) {
				info := got.(map[string]interface{})
				if info["status"] != "ok" || info["version"] != "1.2.3" {
					t.Errorf("GetHealthzInfo() = %v, want status ok and version 1.2.3", info)
				}
			},
		},
	})
}
