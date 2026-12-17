package client

import (
	"context"
	"net/http"
	"testing"
)

func TestSourceRoutes(t *testing.T) {
	ws, src, tbl, col, sch := testWorkspaceID, uid(10), uid(20), uid(30), uid(40)
	base := "/api/v1/ws/" + ws + "/sources/"
	item := base + src
	prof := item + "/profile/"
	source := `{"apiVersion":"v1","type":"postgres","metadata":{"name":"warehouse","uuid":"` + src + `"},"spec":{"host":"db.example.com"}}`
	sourceCall := func(f func(ctx context.Context, s *SourceClient) (any, error)) func(context.Context, *BaseClient) (any, error) {
		return func(ctx context.Context, c *BaseClient) (any, error) { return f(ctx, NewSourceClient(c)) }
	}
	wantSource := func(t *testing.T, got any) {
		t.Helper()
		s := got.(*Source)
		if s.Metadata.UUID != src || s.Metadata.Name != "warehouse" || s.Type != "postgres" || s.Spec["host"] != "db.example.com" {
			t.Errorf("source = %+v, want uuid %s with name, type and spec decoded", s, src)
		}
	}
	newSource := func() *Source {
		s := &Source{Type: "postgres", Spec: map[string]interface{}{"host": "db.example.com"}}
		s.Metadata.Name = "warehouse"
		s.Metadata.UUID = src
		return s
	}
	sentSource := `{"type":"postgres","metadata":{"name":"warehouse","uuid":"` + src + `"},"spec":{"host":"db.example.com"}}`
	wantItems := func(t *testing.T, got any) {
		t.Helper()
		if items := got.([]map[string]interface{}); len(items) != 1 || items[0]["name"] != "orders" {
			t.Errorf("items = %v, want one named orders", items)
		}
	}
	wantMap := func(key string, val any) func(*testing.T, any) {
		return func(t *testing.T, got any) {
			t.Helper()
			if m := got.(map[string]interface{}); m[key] != val {
				t.Errorf("result = %v, want %s = %v", m, key, val)
			}
		}
	}
	// activateCases builds the GET-then-PUT cases shared by the activate methods.
	// getPath serves the object; putPath receives the updated profiler config.
	activateCases := func(label, getPath, putPath string, call func(ctx context.Context, s *SourceClient, enable bool) (any, error)) []routeCase {
		obj := func(enabled bool) string {
			return `{"uuid":"x","profilerConfig":{"enabled":` + map[bool]string{true: "true", false: "false"}[enabled] + `,"mode":"full"}}`
		}
		return []routeCase{
			{
				name:    label + " enables with GET then PUT",
				replies: map[string]string{"GET " + getPath: obj(false), "PUT " + putPath: `{"enabled":true,"mode":"full"}`},
				call:    sourceCall(func(ctx context.Context, s *SourceClient) (any, error) { return call(ctx, s, true) }),
				want: []wantReq{
					{method: http.MethodGet, uri: getPath},
					{method: http.MethodPut, uri: putPath, body: `{"enabled":true,"mode":"full"}`},
				},
				check: wantMap("enabled", true),
			},
			{
				name:    label + " disables with GET then PUT",
				replies: map[string]string{"GET " + getPath: obj(true), "PUT " + putPath: `{"enabled":false,"mode":"full"}`},
				call:    sourceCall(func(ctx context.Context, s *SourceClient) (any, error) { return call(ctx, s, false) }),
				want: []wantReq{
					{method: http.MethodGet, uri: getPath},
					{method: http.MethodPut, uri: putPath, body: `{"enabled":false,"mode":"full"}`},
				},
				check: wantMap("enabled", false),
			},
			{
				name:    label + " sends no PUT when already in the requested state",
				replies: map[string]string{"GET " + getPath: obj(true)},
				call:    sourceCall(func(ctx context.Context, s *SourceClient) (any, error) { return call(ctx, s, true) }),
				want:    []wantReq{{method: http.MethodGet, uri: getPath}},
				check:   wantMap("enabled", true),
			},
			{
				name:    label + " fails without a profiler config",
				replies: map[string]string{"GET " + getPath: `{"uuid":"x"}`},
				call:    sourceCall(func(ctx context.Context, s *SourceClient) (any, error) { return call(ctx, s, true) }),
				want:    []wantReq{{method: http.MethodGet, uri: getPath}},
				wantErr: "profiler config not found",
			},
		}
	}

	cases := []routeCase{
		{name: "trigger status completed", replies: map[string]string{"GET " + item + "/trigger": `{"triggerStatus":{"status":"completed","incidentsCount":0}}`}, call: sourceCall(func(ctx context.Context, s *SourceClient) (any, error) {
			return s.GetTriggerStatus(ctx, ws, src, "run-1")
		}), want: []wantReq{{method: http.MethodGet, uri: item + "/trigger?userDefinedId=run-1"}}, check: func(t *testing.T, got any) {
			t.Helper()
			if v := got.(*TriggerStatus); v == nil || v.Status != TriggerStatusCompleted || v.IncidentsCount != 0 {
				t.Errorf("status = %+v", v)
			}
		}},
		{name: "trigger status missing", replies: map[string]string{"GET " + item + "/trigger": `{}`}, call: sourceCall(func(ctx context.Context, s *SourceClient) (any, error) {
			return s.GetTriggerStatus(ctx, ws, src, "run-1")
		}), want: []wantReq{{method: http.MethodGet, uri: item + "/trigger?userDefinedId=run-1"}}, check: func(t *testing.T, got any) {
			if got.(*TriggerStatus) != nil {
				t.Errorf("status = %v, want nil", got)
			}
		}},
		{name: "trigger status empty ID", call: sourceCall(func(ctx context.Context, s *SourceClient) (any, error) { return s.GetTriggerStatus(ctx, ws, src, "") }), want: []wantReq{}, wantErr: "user-defined ID cannot be empty"},
		{name: "get table schema", replies: map[string]string{"GET " + item + "/schema": `{"name":"orders"}`}, call: sourceCall(func(ctx context.Context, s *SourceClient) (any, error) {
			return s.GetTableSchema(ctx, ws, src, "orders")
		}), want: []wantReq{{method: http.MethodGet, uri: item + "/schema?table_name=orders"}}, check: wantMap("name", "orders")},
		{name: "delete table", replies: map[string]string{"DELETE " + prof + "tables/" + tbl: ""}, call: sourceCall(func(ctx context.Context, s *SourceClient) (any, error) { return nil, s.DeleteTable(ctx, ws, src, tbl) }), want: []wantReq{{method: http.MethodDelete, uri: prof + "tables/" + tbl}}},

		{
			name:    "list sources decodes an array",
			replies: map[string]string{"GET " + base: `[` + source + `]`},
			call:    sourceCall(func(ctx context.Context, s *SourceClient) (any, error) { return s.ListSources(ctx, ws) }),
			want:    []wantReq{{method: http.MethodGet, uri: base}},
			check: func(t *testing.T, got any) {
				if ss := got.([]Source); len(ss) != 1 || ss[0].Metadata.UUID != src {
					t.Errorf("ListSources() = %+v, want one with uuid %s", ss, src)
				}
			},
		},
		{
			name:    "get source",
			replies: map[string]string{"GET " + item: source},
			call:    sourceCall(func(ctx context.Context, s *SourceClient) (any, error) { return s.GetSource(ctx, ws, src) }),
			want:    []wantReq{{method: http.MethodGet, uri: item}},
			check:   wantSource,
		},
		{
			name: "get source by name lists and filters",
			replies: map[string]string{"GET " + base: `[` + source + `,{"type":"postgres","metadata":{"name":"other","uuid":"` +
				uid(11) + `"},"spec":{}}]`},
			call: sourceCall(func(ctx context.Context, s *SourceClient) (any, error) {
				return s.GetSourceByName(ctx, ws, "warehouse")
			}),
			want: []wantReq{{method: http.MethodGet, uri: base}},
			check: func(t *testing.T, got any) {
				if ss := got.([]Source); len(ss) != 1 || ss[0].Metadata.UUID != src {
					t.Errorf("GetSourceByName() = %+v, want only %s", ss, src)
				}
			},
		},
		{
			name:    "create source posts the body and unwraps the array",
			replies: map[string]string{"POST " + base: `[` + source + `]`},
			call:    sourceCall(func(ctx context.Context, s *SourceClient) (any, error) { return s.CreateSource(ctx, ws, newSource()) }),
			want:    []wantReq{{method: http.MethodPost, uri: base, body: sentSource}},
			check:   wantSource,
		},
		{
			name:    "create source fails on an empty array",
			replies: map[string]string{"POST " + base: `[]`},
			call:    sourceCall(func(ctx context.Context, s *SourceClient) (any, error) { return s.CreateSource(ctx, ws, newSource()) }),
			want:    []wantReq{{method: http.MethodPost, uri: base, body: sentSource}},
			wantErr: "received empty response array",
		},
		{
			name:    "update source puts to the source uuid",
			replies: map[string]string{"PUT " + item: source},
			call:    sourceCall(func(ctx context.Context, s *SourceClient) (any, error) { return s.UpdateSource(ctx, ws, newSource()) }),
			want:    []wantReq{{method: http.MethodPut, uri: item, body: sentSource}},
			check:   wantSource,
		},
		{
			name:    "delete source",
			replies: map[string]string{"DELETE " + item: ""},
			call:    sourceCall(func(ctx context.Context, s *SourceClient) (any, error) { return nil, s.DeleteSource(ctx, ws, src) }),
			want:    []wantReq{{method: http.MethodDelete, uri: item}},
		},
		{
			// Open item: lightctl uses /sources/inspection; see fix plan phase 1.
			name:    "validate source posts the body to the current path",
			replies: map[string]string{"POST " + base + "validate": `{}`},
			call: sourceCall(func(ctx context.Context, s *SourceClient) (any, error) {
				return nil, s.ValidateSource(ctx, ws, newSource())
			}),
			want: []wantReq{{method: http.MethodPost, uri: base + "validate", body: sentSource}},
		},
		{
			// Open item: lightctl uses /sources/inspection; see fix plan phase 1.
			name:    "test source connection posts to the current path",
			replies: map[string]string{"POST " + item + "/test": `{}`},
			call: sourceCall(func(ctx context.Context, s *SourceClient) (any, error) {
				return nil, s.TestSourceConnection(ctx, ws, src)
			}),
			want: []wantReq{{method: http.MethodPost, uri: item + "/test"}},
		},
		{
			name:    "list tables unwraps data",
			replies: map[string]string{"GET " + prof + "tables": `{"data":[{"uuid":"` + tbl + `","name":"orders"}]}`},
			call:    sourceCall(func(ctx context.Context, s *SourceClient) (any, error) { return s.ListTables(ctx, ws, src) }),
			want:    []wantReq{{method: http.MethodGet, uri: prof + "tables"}},
			check:   wantItems,
		},
		{
			name:    "list schemas unwraps data",
			replies: map[string]string{"GET " + prof + "schemas": `{"data":[{"uuid":"` + sch + `","name":"orders"}]}`},
			call:    sourceCall(func(ctx context.Context, s *SourceClient) (any, error) { return s.ListSchemas(ctx, ws, src) }),
			want:    []wantReq{{method: http.MethodGet, uri: prof + "schemas"}},
			check:   wantItems,
		},
		{
			name:    "trigger source posts the body",
			replies: map[string]string{"POST " + item + "/trigger": `{"triggered":3}`},
			call: sourceCall(func(ctx context.Context, s *SourceClient) (any, error) {
				return s.TriggerSource(ctx, ws, src, map[string]interface{}{"metric_uuids": []string{uid(1)}})
			}),
			want:  []wantReq{{method: http.MethodPost, uri: item + "/trigger", body: `{"metric_uuids":["` + uid(1) + `"]}`}},
			check: wantMap("triggered", float64(3)),
		},
		{
			name:    "get column",
			replies: map[string]string{"GET " + prof + "tables/" + tbl + "/columns/" + col: `{"uuid":"` + col + `","name":"id"}`},
			call:    sourceCall(func(ctx context.Context, s *SourceClient) (any, error) { return s.GetColumn(ctx, ws, src, tbl, col) }),
			want:    []wantReq{{method: http.MethodGet, uri: prof + "tables/" + tbl + "/columns/" + col}},
			check:   wantMap("uuid", col),
		},
		{
			name:    "get schema",
			replies: map[string]string{"GET " + prof + "schemas/" + sch: `{"uuid":"` + sch + `","name":"public"}`},
			call:    sourceCall(func(ctx context.Context, s *SourceClient) (any, error) { return s.GetSchema(ctx, ws, src, sch) }),
			want:    []wantReq{{method: http.MethodGet, uri: prof + "schemas/" + sch}},
			check:   wantMap("uuid", sch),
		},
		{
			name:    "get table",
			replies: map[string]string{"GET " + prof + "tables/" + tbl: `{"uuid":"` + tbl + `","name":"orders"}`},
			call:    sourceCall(func(ctx context.Context, s *SourceClient) (any, error) { return s.GetTable(ctx, ws, src, tbl) }),
			want:    []wantReq{{method: http.MethodGet, uri: prof + "tables/" + tbl}},
			check:   wantMap("uuid", tbl),
		},
		{
			name:    "update table profiler config puts the config",
			replies: map[string]string{"PUT " + prof + "tables/" + tbl + "/profiler-config": `{"enabled":true,"mode":"full"}`},
			call: sourceCall(func(ctx context.Context, s *SourceClient) (any, error) {
				return s.UpdateTableProfilerConfig(ctx, ws, src, tbl, map[string]interface{}{"enabled": true, "mode": "full"})
			}),
			want:  []wantReq{{method: http.MethodPut, uri: prof + "tables/" + tbl + "/profiler-config", body: `{"enabled":true,"mode":"full"}`}},
			check: wantMap("mode", "full"),
		},
		{
			name:    "delete source reports a server error",
			status:  http.StatusNotFound,
			call:    sourceCall(func(ctx context.Context, s *SourceClient) (any, error) { return nil, s.DeleteSource(ctx, ws, src) }),
			want:    []wantReq{{method: http.MethodDelete, uri: item}},
			wantErr: "failed to delete source: request failed with status 404",
		},
		{
			name:    "activate source reads the profiler config from config",
			skip:    "ActivateSource reads spec.profiler but lightctl reads config.profiler (lightctl source_client.py:298); needs a live-server check before changing",
			replies: map[string]string{"GET " + item: `{"metadata":{"uuid":"` + src + `"},"config":{"profiler":{"enabled":false}}}`, "PUT " + prof + "profiler-config": `{"enabled":true}`},
			call:    sourceCall(func(ctx context.Context, s *SourceClient) (any, error) { return s.ActivateSource(ctx, ws, src, true) }),
			want: []wantReq{
				{method: http.MethodGet, uri: item},
				{method: http.MethodPut, uri: prof + "profiler-config", body: `{"enabled":true}`},
			},
		},
	}

	// ActivateSource reads spec.profiler, so it gets its own reply shape.
	cases = append(cases,
		routeCase{
			name: "activate source enables with GET then PUT",
			replies: map[string]string{
				"GET " + item:                     `{"metadata":{"uuid":"` + src + `"},"spec":{"profiler":{"enabled":false,"mode":"full"}}}`,
				"PUT " + prof + "profiler-config": `{"enabled":true,"mode":"full"}`,
			},
			call: sourceCall(func(ctx context.Context, s *SourceClient) (any, error) { return s.ActivateSource(ctx, ws, src, true) }),
			want: []wantReq{
				{method: http.MethodGet, uri: item},
				{method: http.MethodPut, uri: prof + "profiler-config", body: `{"enabled":true,"mode":"full"}`},
			},
			check: wantMap("enabled", true),
		},
		routeCase{
			name:    "activate source sends no PUT when already in the requested state",
			replies: map[string]string{"GET " + item: `{"spec":{"profiler":{"enabled":true}}}`},
			call:    sourceCall(func(ctx context.Context, s *SourceClient) (any, error) { return s.ActivateSource(ctx, ws, src, true) }),
			want:    []wantReq{{method: http.MethodGet, uri: item}},
			check:   wantMap("enabled", true),
		},
		routeCase{
			name:    "activate source fails without a profiler config",
			replies: map[string]string{"GET " + item: `{"spec":{}}`},
			call:    sourceCall(func(ctx context.Context, s *SourceClient) (any, error) { return s.ActivateSource(ctx, ws, src, true) }),
			want:    []wantReq{{method: http.MethodGet, uri: item}},
			wantErr: "profiler config not found",
		},
	)
	cases = append(cases, activateCases("activate column",
		prof+"tables/"+tbl+"/columns/"+col, prof+"tables/"+tbl+"/columns/"+col+"/profiler-config",
		func(ctx context.Context, s *SourceClient, enable bool) (any, error) {
			return s.ActivateColumn(ctx, ws, src, tbl, col, enable)
		})...)
	cases = append(cases, activateCases("activate schema",
		prof+"schemas/"+sch, prof+"schemas/"+sch+"/profiler-config",
		func(ctx context.Context, s *SourceClient, enable bool) (any, error) {
			return s.ActivateSchema(ctx, ws, src, sch, enable)
		})...)
	cases = append(cases, activateCases("activate table",
		prof+"tables/"+tbl, prof+"tables/"+tbl+"/profiler-config",
		func(ctx context.Context, s *SourceClient, enable bool) (any, error) {
			return s.ActivateTable(ctx, ws, src, tbl, enable)
		})...)

	runRouteCases(t, cases)
}
