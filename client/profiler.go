package client

import (
	"context"
	"fmt"
	"net/url"
)

// ProfilerClient handles operations on profiler configurations
type ProfilerClient struct {
	*BaseClient
}

// Schema represents a schema in the profiler
type Schema struct {
	UUID string `json:"uuid"`
	Name string `json:"name"`
}

// SchemaResponse represents the API response for schema operations
type SchemaResponse struct {
	Data []Schema `json:"data"`
}

// NewProfilerClient creates a new profiler client
func NewProfilerClient(base *BaseClient) *ProfilerClient {
	return &ProfilerClient{
		BaseClient: base,
	}
}

// getProfilerBaseURL returns the base URL for profiler operations
func (c *ProfilerClient) getProfilerBaseURL(workspaceID, sourceUUID string) string {
	return fmt.Sprintf("/ws/%s/sources/%s/profile",
		url.PathEscape(workspaceID),
		url.PathEscape(sourceUUID),
	)
}

// GetSchemaUUIDFromName retrieves the schema UUID based on its name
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

// GetSchemaProfilerConfig retrieves the profiler configuration for a schema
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

// UpdateSchemaProfilerConfig updates the profiler configuration for a schema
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

// Table represents a table in the profiler
type Table struct {
	UUID       string `json:"uuid"`
	Name       string `json:"name"`
	SchemaName string `json:"schema_name,omitempty"`
}

// TableResponse represents the API response for table operations
type TableResponse struct {
	Data []Table `json:"data"`
}

// GetTableUUIDFromName retrieves the table UUID based on its name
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

// GetTableProfilerConfig retrieves the profiler configuration for a table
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

// UpdateTableProfilerConfig updates the profiler configuration for a table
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

// ActivateTable enables or disables profiling for a table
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

// GetTable retrieves the full table object (including profilerConfig)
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

// ActivateSchema enables or disables profiling for a schema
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
