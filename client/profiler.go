package client

import (
	"context"
	"fmt"
	"net/url"
)

// ProfilerClient reads and changes profiler settings of a source's schemas and
// tables. Compare SourceClient, which reaches the same data through the
// /sources/{sourceID}/profile/ paths. Create one with NewProfilerClient.
type ProfilerClient struct {
	*BaseClient
}

// Schema is a schema of a source, as listed by the profiler.
type Schema struct {
	UUID string `json:"uuid"`
	Name string `json:"name"`
}

// SchemaResponse is the response envelope for listing schemas: the schemas are in the "data" field.
type SchemaResponse struct {
	Data []Schema `json:"data"`
}

// NewProfilerClient returns a ProfilerClient that sends its requests through base.
func NewProfilerClient(base *BaseClient) *ProfilerClient {
	return &ProfilerClient{
		BaseClient: base,
	}
}

// getProfilerBaseURL returns the profile path of a source, without a trailing slash.
func (c *ProfilerClient) getProfilerBaseURL(workspaceID, sourceUUID string) string {
	return fmt.Sprintf("/ws/%s/sources/%s/profile",
		url.PathEscape(workspaceID),
		url.PathEscape(sourceUUID),
	)
}

// ListSchemas returns the schemas the profiler found in a source, each as a map.
// It sends GET /api/v1/ws/{workspaceID}/sources/{sourceUUID}/profile/schemas and reads the schemas from the "data" field of the response.
func (c *ProfilerClient) ListSchemas(ctx context.Context, workspaceID, sourceUUID string) ([]map[string]interface{}, error) {
	var response struct {
		Data []map[string]interface{} `json:"data"`
	}
	if err := c.doRequest(ctx, "GET", c.getProfilerBaseURL(workspaceID, sourceUUID)+"/schemas", nil, &response); err != nil {
		return nil, fmt.Errorf("failed to list schemas: %w", err)
	}
	return response.Data, nil
}

// ListTables returns the tables the profiler found in a source, each as a map.
// When schemaUUID is not nil, only tables in that schema are returned.
// It sends GET /api/v1/ws/{workspaceID}/sources/{sourceUUID}/profile/tables, adding ?schema_uuids={schemaUUID} when set, and reads
// the tables from the "data" field of the response.
func (c *ProfilerClient) ListTables(ctx context.Context, workspaceID, sourceUUID string, schemaUUID *string) ([]map[string]interface{}, error) {
	var response struct {
		Data []map[string]interface{} `json:"data"`
	}
	path := c.getProfilerBaseURL(workspaceID, sourceUUID) + "/tables"
	if schemaUUID != nil {
		path += "?" + (url.Values{"schema_uuids": {*schemaUUID}}).Encode()
	}
	if err := c.doRequest(ctx, "GET", path, nil, &response); err != nil {
		return nil, fmt.Errorf("failed to list tables: %w", err)
	}
	return response.Data, nil
}

// ListColumns returns the columns of a table, each as a map.
// It sends GET /api/v1/ws/{workspaceID}/sources/{sourceUUID}/profile/tables/{tableUUID}/columns and reads the columns from the
// "data" field of the response.
func (c *ProfilerClient) ListColumns(ctx context.Context, workspaceID, sourceUUID, tableUUID string) ([]map[string]interface{}, error) {
	var response struct {
		Data []map[string]interface{} `json:"data"`
	}
	path := fmt.Sprintf("%s/tables/%s/columns", c.getProfilerBaseURL(workspaceID, sourceUUID), url.PathEscape(tableUUID))
	if err := c.doRequest(ctx, "GET", path, nil, &response); err != nil {
		return nil, fmt.Errorf("failed to list columns: %w", err)
	}
	return response.Data, nil
}

// GetColumnUUIDFromName returns the UUID of the column called columnName in a table.
// It sends GET /api/v1/ws/{workspaceID}/sources/{sourceUUID}/profile/tables/{tableUUID}/?column_names={columnName}
// and checks the names again in the client. It returns an error when no column matches.
func (c *ProfilerClient) GetColumnUUIDFromName(ctx context.Context, workspaceID, sourceUUID, tableUUID, columnName string) (string, error) {
	var response struct {
		Data []map[string]interface{} `json:"data"`
	}
	path := fmt.Sprintf("%s/tables/%s/?%s", c.getProfilerBaseURL(workspaceID, sourceUUID), url.PathEscape(tableUUID), (url.Values{"column_names": {columnName}}).Encode())
	if err := c.doRequest(ctx, "GET", path, nil, &response); err != nil {
		return "", fmt.Errorf("failed to get columns: %w", err)
	}
	for _, column := range response.Data {
		if name, ok := column["name"].(string); ok && name == columnName {
			uuid, _ := column["uuid"].(string)
			return uuid, nil
		}
	}
	return "", fmt.Errorf("column with name %s not found", columnName)
}

// GetColumnProfilerConfig returns the profiler configuration of a column, as a map.
// It sends GET /api/v1/ws/{workspaceID}/sources/{sourceUUID}/profile/tables/{tableUUID}/columns/{columnUUID}/profiler-config.
func (c *ProfilerClient) GetColumnProfilerConfig(ctx context.Context, workspaceID, sourceUUID, tableUUID, columnUUID string) (map[string]interface{}, error) {
	var config map[string]interface{}
	path := fmt.Sprintf("%s/tables/%s/columns/%s/profiler-config", c.getProfilerBaseURL(workspaceID, sourceUUID), url.PathEscape(tableUUID), url.PathEscape(columnUUID))
	if err := c.doRequest(ctx, "GET", path, nil, &config); err != nil {
		return nil, fmt.Errorf("failed to get column profiler config: %w", err)
	}
	return config, nil
}

// UpdateColumnProfilerConfig replaces the profiler configuration of a column and
// returns the configuration the server sends back.
// It sends PUT /api/v1/ws/{workspaceID}/sources/{sourceUUID}/profile/tables/{tableUUID}/columns/{columnUUID}/profiler-config
// with config as the JSON body.
func (c *ProfilerClient) UpdateColumnProfilerConfig(ctx context.Context, workspaceID, sourceUUID, tableUUID, columnUUID string, config map[string]interface{}) (map[string]interface{}, error) {
	var updated map[string]interface{}
	path := fmt.Sprintf("%s/tables/%s/columns/%s/profiler-config", c.getProfilerBaseURL(workspaceID, sourceUUID), url.PathEscape(tableUUID), url.PathEscape(columnUUID))
	if err := c.doRequest(ctx, "PUT", path, config, &updated); err != nil {
		return nil, fmt.Errorf("failed to update column profiler config: %w", err)
	}
	return updated, nil
}

// CreateTable adds a table to a source's profile and returns the created table
// as a map. data is the table definition, sent as the JSON body.
// It sends POST /api/v1/ws/{workspaceID}/sources/{sourceUUID}/profile/tables.
func (c *ProfilerClient) CreateTable(ctx context.Context, workspaceID, sourceUUID string, data map[string]interface{}) (map[string]interface{}, error) {
	var table map[string]interface{}
	if err := c.doRequest(ctx, "POST", c.getProfilerBaseURL(workspaceID, sourceUUID)+"/tables", data, &table); err != nil {
		return nil, fmt.Errorf("failed to create table: %w", err)
	}
	return table, nil
}

// GetSchemaUUIDFromName returns the UUID of the schema called schemaName.
// It sends GET /api/v1/ws/{workspaceID}/sources/{sourceUUID}/profile/schemas and
// picks the schema with that exact name from the "data" field. It returns an
// error when no schema has that name.
func (c *ProfilerClient) GetSchemaUUIDFromName(ctx context.Context, workspaceID, sourceUUID, schemaName string) (string, error) {
	var response SchemaResponse
	path := fmt.Sprintf("%s/schemas", c.getProfilerBaseURL(workspaceID, sourceUUID))

	err := c.doRequest(ctx, "GET", path, nil, &response)
	if err != nil {
		return "", fmt.Errorf("failed to get schemas: %w", err)
	}

	for _, schema := range response.Data {
		if schema.Name == schemaName {
			return schema.UUID, nil
		}
	}

	return "", fmt.Errorf("schema with name %s not found", schemaName)
}

// GetSchemaProfilerConfig returns the profiler configuration of a schema, as a
// map. The "enabled" key says whether profiling is on.
// It sends GET /api/v1/ws/{workspaceID}/sources/{sourceUUID}/profile/schemas/{schemaUUID}/profiler-config.
func (c *ProfilerClient) GetSchemaProfilerConfig(ctx context.Context, workspaceID, sourceUUID, schemaUUID string) (map[string]interface{}, error) {
	var config map[string]interface{}
	path := fmt.Sprintf("%s/schemas/%s/profiler-config",
		c.getProfilerBaseURL(workspaceID, sourceUUID),
		url.PathEscape(schemaUUID),
	)

	err := c.doRequest(ctx, "GET", path, nil, &config)
	if err != nil {
		return nil, fmt.Errorf("failed to get schema profiler config: %w", err)
	}

	return config, nil
}

// UpdateSchemaProfilerConfig replaces the profiler configuration of a schema
// with config and returns the updated configuration.
// It sends PUT /api/v1/ws/{workspaceID}/sources/{sourceUUID}/profile/schemas/{schemaUUID}/profiler-config.
func (c *ProfilerClient) UpdateSchemaProfilerConfig(ctx context.Context, workspaceID, sourceUUID, schemaUUID string, config map[string]interface{}) (map[string]interface{}, error) {
	var updated map[string]interface{}
	path := fmt.Sprintf("%s/schemas/%s/profiler-config",
		c.getProfilerBaseURL(workspaceID, sourceUUID),
		url.PathEscape(schemaUUID),
	)

	err := c.doRequest(ctx, "PUT", path, config, &updated)
	if err != nil {
		return nil, fmt.Errorf("failed to update schema profiler config: %w", err)
	}

	return updated, nil
}

// Table is a table of a source, as listed by the profiler.
type Table struct {
	UUID       string `json:"uuid"`
	Name       string `json:"name"`
	SchemaName string `json:"schema_name,omitempty"`
}

// TableResponse is the response envelope for listing tables: the tables are in the "data" field.
type TableResponse struct {
	Data []Table `json:"data"`
}

// GetTableUUIDFromName returns the UUID of the table called tableName. If
// schemaName is not nil, the table must also be in that schema.
// It sends GET /api/v1/ws/{workspaceID}/sources/{sourceUUID}/profile/tables with
// the table_names query parameter (and schema_names when schemaName is set), then
// checks the names again in the client. It returns an error when no table
// matches.
func (c *ProfilerClient) GetTableUUIDFromName(ctx context.Context, workspaceID, sourceUUID, tableName string, schemaName *string) (string, error) {
	var response struct {
		Data []map[string]interface{} `json:"data"`
	}
	query := url.Values{"table_names": {tableName}}
	if schemaName != nil {
		query.Set("schema_names", *schemaName)
	}
	path := fmt.Sprintf("%s/tables?%s", c.getProfilerBaseURL(workspaceID, sourceUUID), query.Encode())

	// The server filters by name; the loop below also checks the result.
	err := c.doRequest(ctx, "GET", path, nil, &response)
	if err != nil {
		return "", fmt.Errorf("failed to get tables: %w", err)
	}

	for _, table := range response.Data {
		uuid := ""
		name := ""
		schemaNameVal := ""

		if u, ok := table["uuid"].(string); ok {
			uuid = u
		}
		if n, ok := table["name"].(string); ok {
			name = n
		}
		if s, ok := table["schema_name"].(string); ok {
			schemaNameVal = s
		}

		if name == tableName {
			// If schema name is provided, match it too
			if schemaName != nil {
				if schemaNameVal == *schemaName {
					return uuid, nil
				}
			} else {
				return uuid, nil
			}
		}
	}

	if schemaName != nil {
		return "", fmt.Errorf("table with name %s in schema %s not found", tableName, *schemaName)
	}
	return "", fmt.Errorf("table with name %s not found", tableName)
}

// GetTableProfilerConfig returns the profiler configuration of a table, as a
// map. The "enabled" key says whether profiling is on.
// It sends GET /api/v1/ws/{workspaceID}/sources/{sourceUUID}/profile/tables/{tableUUID}/profiler-config.
func (c *ProfilerClient) GetTableProfilerConfig(ctx context.Context, workspaceID, sourceUUID, tableUUID string) (map[string]interface{}, error) {
	var config map[string]interface{}
	path := fmt.Sprintf("%s/tables/%s/profiler-config",
		c.getProfilerBaseURL(workspaceID, sourceUUID),
		url.PathEscape(tableUUID),
	)

	err := c.doRequest(ctx, "GET", path, nil, &config)
	if err != nil {
		return nil, fmt.Errorf("failed to get table profiler config: %w", err)
	}

	return config, nil
}

// UpdateTableProfilerConfig replaces the profiler configuration of a table with
// config and returns the updated configuration.
// It sends PUT /api/v1/ws/{workspaceID}/sources/{sourceUUID}/profile/tables/{tableUUID}/profiler-config.
func (c *ProfilerClient) UpdateTableProfilerConfig(ctx context.Context, workspaceID, sourceUUID, tableUUID string, config map[string]interface{}) (map[string]interface{}, error) {
	var updated map[string]interface{}
	path := fmt.Sprintf("%s/tables/%s/profiler-config",
		c.getProfilerBaseURL(workspaceID, sourceUUID),
		url.PathEscape(tableUUID),
	)

	err := c.doRequest(ctx, "PUT", path, config, &updated)
	if err != nil {
		return nil, fmt.Errorf("failed to update table profiler config: %w", err)
	}

	return updated, nil
}

// ActivateTable turns profiling on or off for a table and returns the resulting
// profiler configuration.
// It first fetches the table with GetTable and uses its "profilerConfig" key,
// falling back to GetTableProfilerConfig when that key is missing. If "enabled"
// already equals enable, it returns the configuration without a PUT request, so
// calling it twice is safe. Otherwise it sets "enabled" and sends the
// configuration with UpdateTableProfilerConfig.
func (c *ProfilerClient) ActivateTable(ctx context.Context, workspaceID, sourceUUID, tableUUID string, enable bool) (map[string]interface{}, error) {

	// First, get the full table object (like Python does)
	table, err := c.GetTable(ctx, workspaceID, sourceUUID, tableUUID)
	if err != nil {
		return nil, fmt.Errorf("failed to get table: %w", err)
	}

	// Extract profiler config from table object
	var profilerConfig map[string]interface{}
	if config, ok := table["profilerConfig"].(map[string]interface{}); ok {
		profilerConfig = config
	} else {
		// Fallback: fetch config directly if not in table object
		config, err := c.GetTableProfilerConfig(ctx, workspaceID, sourceUUID, tableUUID)
		if err != nil {
			return nil, fmt.Errorf("failed to get table profiler config: %w", err)
		}
		profilerConfig = config
	}

	// Check if already in desired state
	if enabled, ok := profilerConfig["enabled"].(bool); ok && enabled == enable {
		return profilerConfig, nil
	}

	// Update enabled state
	profilerConfig["enabled"] = enable

	return c.UpdateTableProfilerConfig(ctx, workspaceID, sourceUUID, tableUUID, profilerConfig)
}

// GetTable returns the full table object as a map, including its
// "profilerConfig" key.
// It sends GET /api/v1/ws/{workspaceID}/sources/{sourceUUID}/profile/tables/{tableUUID}.
func (c *ProfilerClient) GetTable(ctx context.Context, workspaceID, sourceUUID, tableUUID string) (map[string]interface{}, error) {
	var table map[string]interface{}
	path := fmt.Sprintf("%s/tables/%s",
		c.getProfilerBaseURL(workspaceID, sourceUUID),
		url.PathEscape(tableUUID),
	)

	err := c.doRequest(ctx, "GET", path, nil, &table)
	if err != nil {
		return nil, fmt.Errorf("failed to get table: %w", err)
	}

	return table, nil
}

// ActivateSchema turns profiling on or off for a schema and returns the
// resulting profiler configuration.
// It fetches the configuration with GetSchemaProfilerConfig. If "enabled"
// already equals enable, it returns it without a PUT request, so calling it twice
// is safe. Otherwise it sets "enabled" and sends the configuration with
// UpdateSchemaProfilerConfig.
func (c *ProfilerClient) ActivateSchema(ctx context.Context, workspaceID, sourceUUID, schemaUUID string, enable bool) (map[string]interface{}, error) {
	config, err := c.GetSchemaProfilerConfig(ctx, workspaceID, sourceUUID, schemaUUID)
	if err != nil {
		return nil, fmt.Errorf("failed to get schema profiler config: %w", err)
	}

	// Check if already in desired state
	if enabled, ok := config["enabled"].(bool); ok && enabled == enable {
		return config, nil
	}

	// Update enabled state
	config["enabled"] = enable

	return c.UpdateSchemaProfilerConfig(ctx, workspaceID, sourceUUID, schemaUUID, config)
}
