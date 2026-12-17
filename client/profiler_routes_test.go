package client

import (
	"context"
	"net/http"
	"testing"
)

func TestProfilerRoutes(t *testing.T) {
	ws, src, tbl, sch := testWorkspaceID, uid(10), uid(20), uid(40)
	prof := "/api/v1/ws/" + ws + "/sources/" + src + "/profile/"
	profilerCall := func(f func(ctx context.Context, p *ProfilerClient) (any, error)) func(context.Context, *BaseClient) (any, error) {
		return func(ctx context.Context, c *BaseClient) (any, error) { return f(ctx, NewProfilerClient(c)) }
	}
	wantString := func(want string) func(*testing.T, any) {
		return func(t *testing.T, got any) {
			t.Helper()
			if s := got.(string); s != want {
				t.Errorf("uuid = %q, want %q", s, want)
			}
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
	wantListName := func(name string) func(*testing.T, any) {
		return func(t *testing.T, got any) {
			t.Helper()
			items := got.([]map[string]interface{})
			if len(items) == 0 || items[0]["name"] != name {
				t.Errorf("result = %v, want first name %q", items, name)
			}
		}
	}
	schemas := `{"data":[{"uuid":"` + uid(41) + `","name":"staging"},{"uuid":"` + sch + `","name":"public"}]}`
	tables := `{"data":[` +
		`{"uuid":"` + uid(21) + `","name":"orders","schema_name":"staging"},` +
		`{"uuid":"` + tbl + `","name":"orders","schema_name":"public"},` +
		`{"uuid":"` + uid(22) + `","name":"customers","schema_name":"public"}]}`
	public, missing := "public", "archive"
	tableCfgPath := prof + "tables/" + tbl + "/profiler-config"
	schemaCfgPath := prof + "schemas/" + sch + "/profiler-config"
	tableObj := func(enabled string) string {
		return `{"uuid":"` + tbl + `","profilerConfig":{"enabled":` + enabled + `,"mode":"full"}}`
	}

	runRouteCases(t, []routeCase{
		{
			name: "list schemas", replies: map[string]string{"GET " + prof + "schemas": schemas},
			call: profilerCall(func(ctx context.Context, p *ProfilerClient) (any, error) { return p.ListSchemas(ctx, ws, src) }),
			want: []wantReq{{method: http.MethodGet, uri: prof + "schemas"}}, check: wantListName("staging"),
		},
		{
			name: "list tables", replies: map[string]string{"GET " + prof + "tables": tables},
			call: profilerCall(func(ctx context.Context, p *ProfilerClient) (any, error) { return p.ListTables(ctx, ws, src, nil) }),
			want: []wantReq{{method: http.MethodGet, uri: prof + "tables"}}, check: wantListName("orders"),
		},
		{
			name: "list tables by schema", replies: map[string]string{"GET " + prof + "tables": tables},
			call: profilerCall(func(ctx context.Context, p *ProfilerClient) (any, error) { return p.ListTables(ctx, ws, src, &sch) }),
			want: []wantReq{{method: http.MethodGet, uri: prof + "tables?schema_uuids=" + sch}}, check: wantListName("orders"),
		},
		{
			name: "list columns", replies: map[string]string{"GET " + prof + "tables/" + tbl + "/columns": `{"data":[{"name":"orders"}]}`},
			call: profilerCall(func(ctx context.Context, p *ProfilerClient) (any, error) { return p.ListColumns(ctx, ws, src, tbl) }),
			want: []wantReq{{method: http.MethodGet, uri: prof + "tables/" + tbl + "/columns"}}, check: wantListName("orders"),
		},
		{
			name: "column uuid found", replies: map[string]string{"GET " + prof + "tables/" + tbl + "/": `{"data":[{"name":"other","uuid":"` + uid(1) + `"},{"name":"orders","uuid":"` + uid(2) + `"}]}`},
			call: profilerCall(func(ctx context.Context, p *ProfilerClient) (any, error) {
				return p.GetColumnUUIDFromName(ctx, ws, src, tbl, "orders")
			}),
			want: []wantReq{{method: http.MethodGet, uri: prof + "tables/" + tbl + "/?column_names=orders"}}, check: wantString(uid(2)),
		},
		{
			name: "column uuid missing", replies: map[string]string{"GET " + prof + "tables/" + tbl + "/": `{"data":[{"name":"other"}]}`},
			call: profilerCall(func(ctx context.Context, p *ProfilerClient) (any, error) {
				return p.GetColumnUUIDFromName(ctx, ws, src, tbl, "orders")
			}),
			want: []wantReq{{method: http.MethodGet, uri: prof + "tables/" + tbl + "/?column_names=orders"}}, wantErr: "column with name orders not found",
		},
		{
			name: "get column profiler config", replies: map[string]string{"GET " + prof + "tables/" + tbl + "/columns/" + uid(2) + "/profiler-config": `{"enabled":true}`},
			call: profilerCall(func(ctx context.Context, p *ProfilerClient) (any, error) {
				return p.GetColumnProfilerConfig(ctx, ws, src, tbl, uid(2))
			}),
			want: []wantReq{{method: http.MethodGet, uri: prof + "tables/" + tbl + "/columns/" + uid(2) + "/profiler-config"}}, check: wantMap("enabled", true),
		},
		{
			name: "update column profiler config", replies: map[string]string{"PUT " + prof + "tables/" + tbl + "/columns/" + uid(2) + "/profiler-config": `{"enabled":true}`},
			call: profilerCall(func(ctx context.Context, p *ProfilerClient) (any, error) {
				return p.UpdateColumnProfilerConfig(ctx, ws, src, tbl, uid(2), map[string]interface{}{"enabled": true})
			}),
			want: []wantReq{{method: http.MethodPut, uri: prof + "tables/" + tbl + "/columns/" + uid(2) + "/profiler-config", body: `{"enabled":true}`}}, check: wantMap("enabled", true),
		},
		{
			name: "create table", replies: map[string]string{"POST " + prof + "tables": `{"name":"orders"}`},
			call: profilerCall(func(ctx context.Context, p *ProfilerClient) (any, error) {
				return p.CreateTable(ctx, ws, src, map[string]interface{}{"name": "orders"})
			}),
			want: []wantReq{{method: http.MethodPost, uri: prof + "tables", body: `{"name":"orders"}`}}, check: wantMap("name", "orders"),
		},
		{
			name:    "schema uuid from name lists and filters",
			replies: map[string]string{"GET " + prof + "schemas": schemas},
			call: profilerCall(func(ctx context.Context, p *ProfilerClient) (any, error) {
				return p.GetSchemaUUIDFromName(ctx, ws, src, "public")
			}),
			want:  []wantReq{{method: http.MethodGet, uri: prof + "schemas"}},
			check: wantString(sch),
		},
		{
			name:    "schema uuid from name reports a missing schema",
			replies: map[string]string{"GET " + prof + "schemas": schemas},
			call: profilerCall(func(ctx context.Context, p *ProfilerClient) (any, error) {
				return p.GetSchemaUUIDFromName(ctx, ws, src, "archive")
			}),
			want:    []wantReq{{method: http.MethodGet, uri: prof + "schemas"}},
			wantErr: "schema with name archive not found",
		},
		{
			name:    "get schema profiler config",
			replies: map[string]string{"GET " + schemaCfgPath: `{"enabled":true,"mode":"full"}`},
			call: profilerCall(func(ctx context.Context, p *ProfilerClient) (any, error) {
				return p.GetSchemaProfilerConfig(ctx, ws, src, sch)
			}),
			want:  []wantReq{{method: http.MethodGet, uri: schemaCfgPath}},
			check: wantMap("mode", "full"),
		},
		{
			name:    "update schema profiler config puts the config",
			replies: map[string]string{"PUT " + schemaCfgPath: `{"enabled":false,"mode":"full"}`},
			call: profilerCall(func(ctx context.Context, p *ProfilerClient) (any, error) {
				return p.UpdateSchemaProfilerConfig(ctx, ws, src, sch, map[string]interface{}{"enabled": false, "mode": "full"})
			}),
			want:  []wantReq{{method: http.MethodPut, uri: schemaCfgPath, body: `{"enabled":false,"mode":"full"}`}},
			check: wantMap("enabled", false),
		},
		{
			name:    "table uuid from name queries by table name",
			replies: map[string]string{"GET " + prof + "tables": tables},
			call: profilerCall(func(ctx context.Context, p *ProfilerClient) (any, error) {
				return p.GetTableUUIDFromName(ctx, ws, src, "customers", nil)
			}),
			want:  []wantReq{{method: http.MethodGet, uri: prof + "tables?table_names=customers"}},
			check: wantString(uid(22)),
		},
		{
			name:    "table uuid from name and schema queries by both",
			replies: map[string]string{"GET " + prof + "tables": tables},
			call: profilerCall(func(ctx context.Context, p *ProfilerClient) (any, error) {
				return p.GetTableUUIDFromName(ctx, ws, src, "orders", &public)
			}),
			want:  []wantReq{{method: http.MethodGet, uri: prof + "tables?schema_names=public&table_names=orders"}},
			check: wantString(tbl),
		},
		{
			name:    "table uuid from name reports a missing table",
			replies: map[string]string{"GET " + prof + "tables": tables},
			call: profilerCall(func(ctx context.Context, p *ProfilerClient) (any, error) {
				return p.GetTableUUIDFromName(ctx, ws, src, "orders", &missing)
			}),
			want:    []wantReq{{method: http.MethodGet, uri: prof + "tables?schema_names=archive&table_names=orders"}},
			wantErr: "table with name orders in schema archive not found",
		},
		{
			name:    "table uuid from name queries by table_names and schema_names",
			replies: map[string]string{"GET " + prof + "tables": `{"data":[{"uuid":"` + tbl + `","name":"orders","schema_name":"public"}]}`},
			call: profilerCall(func(ctx context.Context, p *ProfilerClient) (any, error) {
				return p.GetTableUUIDFromName(ctx, ws, src, "orders", &public)
			}),
			want:  []wantReq{{method: http.MethodGet, uri: prof + "tables?table_names=orders&schema_names=public"}},
			check: wantString(tbl),
		},
		{
			name:    "get table profiler config",
			replies: map[string]string{"GET " + tableCfgPath: `{"enabled":true,"mode":"full"}`},
			call: profilerCall(func(ctx context.Context, p *ProfilerClient) (any, error) {
				return p.GetTableProfilerConfig(ctx, ws, src, tbl)
			}),
			want:  []wantReq{{method: http.MethodGet, uri: tableCfgPath}},
			check: wantMap("mode", "full"),
		},
		{
			name:    "update table profiler config puts the config",
			replies: map[string]string{"PUT " + tableCfgPath: `{"enabled":true,"mode":"full"}`},
			call: profilerCall(func(ctx context.Context, p *ProfilerClient) (any, error) {
				return p.UpdateTableProfilerConfig(ctx, ws, src, tbl, map[string]interface{}{"enabled": true, "mode": "full"})
			}),
			want:  []wantReq{{method: http.MethodPut, uri: tableCfgPath, body: `{"enabled":true,"mode":"full"}`}},
			check: wantMap("enabled", true),
		},
		{
			name:    "get table",
			replies: map[string]string{"GET " + prof + "tables/" + tbl: tableObj("true")},
			call:    profilerCall(func(ctx context.Context, p *ProfilerClient) (any, error) { return p.GetTable(ctx, ws, src, tbl) }),
			want:    []wantReq{{method: http.MethodGet, uri: prof + "tables/" + tbl}},
			check:   wantMap("uuid", tbl),
		},
		{
			name:    "activate table enables using the config inside the table",
			replies: map[string]string{"GET " + prof + "tables/" + tbl: tableObj("false"), "PUT " + tableCfgPath: `{"enabled":true,"mode":"full"}`},
			call: profilerCall(func(ctx context.Context, p *ProfilerClient) (any, error) {
				return p.ActivateTable(ctx, ws, src, tbl, true)
			}),
			want: []wantReq{
				{method: http.MethodGet, uri: prof + "tables/" + tbl},
				{method: http.MethodPut, uri: tableCfgPath, body: `{"enabled":true,"mode":"full"}`},
			},
			check: wantMap("enabled", true),
		},
		{
			name:    "activate table disables using the config inside the table",
			replies: map[string]string{"GET " + prof + "tables/" + tbl: tableObj("true"), "PUT " + tableCfgPath: `{"enabled":false,"mode":"full"}`},
			call: profilerCall(func(ctx context.Context, p *ProfilerClient) (any, error) {
				return p.ActivateTable(ctx, ws, src, tbl, false)
			}),
			want: []wantReq{
				{method: http.MethodGet, uri: prof + "tables/" + tbl},
				{method: http.MethodPut, uri: tableCfgPath, body: `{"enabled":false,"mode":"full"}`},
			},
			check: wantMap("enabled", false),
		},
		{
			name: "activate table falls back to the profiler-config endpoint",
			replies: map[string]string{
				"GET " + prof + "tables/" + tbl: `{"uuid":"` + tbl + `"}`,
				"GET " + tableCfgPath:           `{"enabled":false}`,
				"PUT " + tableCfgPath:           `{"enabled":true}`,
			},
			call: profilerCall(func(ctx context.Context, p *ProfilerClient) (any, error) {
				return p.ActivateTable(ctx, ws, src, tbl, true)
			}),
			want: []wantReq{
				{method: http.MethodGet, uri: prof + "tables/" + tbl},
				{method: http.MethodGet, uri: tableCfgPath},
				{method: http.MethodPut, uri: tableCfgPath, body: `{"enabled":true}`},
			},
			check: wantMap("enabled", true),
		},
		{
			name:    "activate table sends no PUT when already in the requested state",
			replies: map[string]string{"GET " + prof + "tables/" + tbl: tableObj("true")},
			call: profilerCall(func(ctx context.Context, p *ProfilerClient) (any, error) {
				return p.ActivateTable(ctx, ws, src, tbl, true)
			}),
			want:  []wantReq{{method: http.MethodGet, uri: prof + "tables/" + tbl}},
			check: wantMap("enabled", true),
		},
		{
			name:    "activate schema enables with GET then PUT of the config",
			replies: map[string]string{"GET " + schemaCfgPath: `{"enabled":false,"mode":"full"}`, "PUT " + schemaCfgPath: `{"enabled":true,"mode":"full"}`},
			call: profilerCall(func(ctx context.Context, p *ProfilerClient) (any, error) {
				return p.ActivateSchema(ctx, ws, src, sch, true)
			}),
			want: []wantReq{
				{method: http.MethodGet, uri: schemaCfgPath},
				{method: http.MethodPut, uri: schemaCfgPath, body: `{"enabled":true,"mode":"full"}`},
			},
			check: wantMap("enabled", true),
		},
		{
			name:    "activate schema disables with GET then PUT of the config",
			replies: map[string]string{"GET " + schemaCfgPath: `{"enabled":true}`, "PUT " + schemaCfgPath: `{"enabled":false}`},
			call: profilerCall(func(ctx context.Context, p *ProfilerClient) (any, error) {
				return p.ActivateSchema(ctx, ws, src, sch, false)
			}),
			want: []wantReq{
				{method: http.MethodGet, uri: schemaCfgPath},
				{method: http.MethodPut, uri: schemaCfgPath, body: `{"enabled":false}`},
			},
			check: wantMap("enabled", false),
		},
		{
			name:    "activate schema sends no PUT when already in the requested state",
			replies: map[string]string{"GET " + schemaCfgPath: `{"enabled":false}`},
			call: profilerCall(func(ctx context.Context, p *ProfilerClient) (any, error) {
				return p.ActivateSchema(ctx, ws, src, sch, false)
			}),
			want:  []wantReq{{method: http.MethodGet, uri: schemaCfgPath}},
			check: wantMap("enabled", false),
		},
		{
			name:    "get table reports a server error",
			status:  http.StatusNotFound,
			call:    profilerCall(func(ctx context.Context, p *ProfilerClient) (any, error) { return p.GetTable(ctx, ws, src, tbl) }),
			want:    []wantReq{{method: http.MethodGet, uri: prof + "tables/" + tbl}},
			wantErr: "failed to get table: request failed with status 404",
		},
	})
}
