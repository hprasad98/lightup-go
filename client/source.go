package client

import (
	"context"
	"fmt"
	"net/url"
)

// Source represents a data source in the system
type Source struct {
	APIVersion string `json:"apiVersion,omitempty"`
	Type       string `json:"type"`
	Metadata   struct {
		Name        string            `json:"name"`
		UUID        string            `json:"uuid"`
		WorkspaceID string            `json:"workspaceId,omitempty"`
		Description string            `json:"description,omitempty"`
		Labels      map[string]string `json:"labels,omitempty"`
	} `json:"metadata"`
	Spec   map[string]interface{} `json:"spec"`
	Status map[string]interface{} `json:"status,omitempty"`
}

// SourceClient handles operations on data sources
type SourceClient struct {
	*BaseClient
}

// NewSourceClient creates a new source client
func NewSourceClient(base *BaseClient) *SourceClient {
	return &SourceClient{
		BaseClient: base,
	}
}

// getSourcesURL returns the base URL for source operations
func (c *SourceClient) getSourcesURL(workspaceID string) string {
	return fmt.Sprintf("/ws/%s/sources", url.PathEscape(workspaceID))
}

// ListSources retrieves all sources in the workspace
func (c *SourceClient) ListSources(ctx context.Context, workspaceID string) ([]Source, error) {
	var sources []Source
	path := c.getSourcesURL(workspaceID) + "/"

	err := c.doRequest(ctx, "GET", path, nil, &sources)
	if err != nil {
		return nil, fmt.Errorf("failed to list sources: %w", err)
	}

	return sources, nil
}

// GetSource retrieves a specific source by ID
func (c *SourceClient) GetSource(ctx context.Context, workspaceID, sourceID string) (*Source, error) {
	var source Source
	path := fmt.Sprintf("%s/%s", c.getSourcesURL(workspaceID), url.PathEscape(sourceID))

	err := c.doRequest(ctx, "GET", path, nil, &source)
	if err != nil {
		return nil, fmt.Errorf("failed to get source: %w", err)
	}

	return &source, nil
}

// GetSourceByName retrieves sources by name
func (c *SourceClient) GetSourceByName(ctx context.Context, workspaceID, name string) ([]Source, error) {
	sources, err := c.ListSources(ctx, workspaceID)
	if err != nil {
		return nil, err
	}

	var result []Source
	for _, source := range sources {
		if source.Metadata.Name == name {
			result = append(result, source)
		}
	}

	return result, nil
}

// CreateSource creates a new source
func (c *SourceClient) CreateSource(ctx context.Context, workspaceID string, source *Source) (*Source, error) {
	path := c.getSourcesURL(workspaceID) + "/"

	// The API returns an array containing the created source
	var createdArray []Source
	err := c.doRequest(ctx, "POST", path, source, &createdArray)
	if err != nil {
		return nil, fmt.Errorf("failed to create source: %w", err)
	}

	if len(createdArray) == 0 {
		return nil, fmt.Errorf("received empty response array from API")
	}

	// Return the first (and should be only) source from the array
	createdSource := createdArray[0]
	return &createdSource, nil
}

// UpdateSource updates an existing source
func (c *SourceClient) UpdateSource(ctx context.Context, workspaceID string, source *Source) (*Source, error) {
	var updated Source
	path := fmt.Sprintf("%s/%s", c.getSourcesURL(workspaceID), url.PathEscape(source.Metadata.UUID))

	err := c.doRequest(ctx, "PUT", path, source, &updated)
	if err != nil {
		return nil, fmt.Errorf("failed to update source: %w", err)
	}

	return &updated, nil
}

// DeleteSource deletes a source
func (c *SourceClient) DeleteSource(ctx context.Context, workspaceID, sourceID string) error {
	path := fmt.Sprintf("%s/%s", c.getSourcesURL(workspaceID), url.PathEscape(sourceID))

	err := c.doRequest(ctx, "DELETE", path, nil, nil)
	if err != nil {
		return fmt.Errorf("failed to delete source: %w", err)
	}

	return nil
}

// ValidateSource validates a source configuration
func (c *SourceClient) ValidateSource(ctx context.Context, workspaceID string, source *Source) error {
	path := fmt.Sprintf("%s/validate", c.getSourcesURL(workspaceID))

	err := c.doRequest(ctx, "POST", path, source, nil)
	if err != nil {
		return fmt.Errorf("source validation failed: %w", err)
	}

	return nil
}

// TestSourceConnection tests the connection to a source
func (c *SourceClient) TestSourceConnection(ctx context.Context, workspaceID, sourceID string) error {
	path := fmt.Sprintf("%s/%s/test",
		c.getSourcesURL(workspaceID),
		url.PathEscape(sourceID),
	)

	err := c.doRequest(ctx, "POST", path, nil, nil)
	if err != nil {
		return fmt.Errorf("source connection test failed: %w", err)
	}

	return nil
}

// ListTables retrieves all tables in a datasource
func (c *SourceClient) ListTables(ctx context.Context, workspaceID, sourceID string) ([]map[string]interface{}, error) {
	var response struct {
		Data []map[string]interface{} `json:"data"`
	}
	path := fmt.Sprintf("%s/%s/profile/tables", c.getSourcesURL(workspaceID), url.PathEscape(sourceID))

	err := c.doRequest(ctx, "GET", path, nil, &response)
	if err != nil {
		return nil, fmt.Errorf("failed to list tables: %w", err)
	}

	return response.Data, nil
}

// ListSchemas retrieves all schemas in a datasource
func (c *SourceClient) ListSchemas(ctx context.Context, workspaceID, sourceID string) ([]map[string]interface{}, error) {
	var response struct {
		Data []map[string]interface{} `json:"data"`
	}
	path := fmt.Sprintf("%s/%s/profile/schemas", c.getSourcesURL(workspaceID), url.PathEscape(sourceID))

	err := c.doRequest(ctx, "GET", path, nil, &response)
	if err != nil {
		return nil, fmt.Errorf("failed to list schemas: %w", err)
	}

	return response.Data, nil
}

// TriggerSource triggers data collection on all triggered metrics in a datasource
func (c *SourceClient) TriggerSource(ctx context.Context, workspaceID, sourceID string, data map[string]interface{}) (map[string]interface{}, error) {
	var resp map[string]interface{}
	path := fmt.Sprintf("%s/%s/trigger", c.getSourcesURL(workspaceID), url.PathEscape(sourceID))

	err := c.doRequest(ctx, "POST", path, data, &resp)
	if err != nil {
		return nil, fmt.Errorf("failed to trigger source: %w", err)
	}

	return resp, nil
}

// ActivateSource enables or disables profiling for a source
func (c *SourceClient) ActivateSource(ctx context.Context, workspaceID, sourceID string, enable bool) (map[string]interface{}, error) {
	source, err := c.GetSource(ctx, workspaceID, sourceID)
	if err != nil {
		return nil, fmt.Errorf("failed to get source: %w", err)
	}

	// Navigate to profiler config in source config
	config, ok := source.Spec["profiler"].(map[string]interface{})
	if !ok {
		return nil, fmt.Errorf("profiler config not found in source spec")
	}

	// Check if already in desired state
	if enabled, ok := config["enabled"].(bool); ok && enabled == enable {
		return config, nil
	}

	// Update enabled state
	config["enabled"] = enable

	// PUT the updated profiler config
	var updated map[string]interface{}
	path := fmt.Sprintf("%s/%s/profile/profiler-config", c.getSourcesURL(workspaceID), url.PathEscape(sourceID))

	err = c.doRequest(ctx, "PUT", path, config, &updated)
	if err != nil {
		return nil, fmt.Errorf("failed to activate source: %w", err)
	}

	return updated, nil
}

// GetColumn retrieves a specific column configuration
func (c *SourceClient) GetColumn(ctx context.Context, workspaceID, sourceID, tableID, columnID string) (map[string]interface{}, error) {
	var column map[string]interface{}
	path := fmt.Sprintf("%s/%s/profile/tables/%s/columns/%s", c.getSourcesURL(workspaceID), url.PathEscape(sourceID), url.PathEscape(tableID), url.PathEscape(columnID))

	err := c.doRequest(ctx, "GET", path, nil, &column)
	if err != nil {
		return nil, fmt.Errorf("failed to get column: %w", err)
	}

	return column, nil
}

// ActivateColumn enables or disables profiling for a column
func (c *SourceClient) ActivateColumn(ctx context.Context, workspaceID, sourceID, tableID, columnID string, enable bool) (map[string]interface{}, error) {
	column, err := c.GetColumn(ctx, workspaceID, sourceID, tableID, columnID)
	if err != nil {
		return nil, fmt.Errorf("failed to get column: %w", err)
	}

	// Navigate to profiler config in column
	config, ok := column["profilerConfig"].(map[string]interface{})
	if !ok {
		return nil, fmt.Errorf("profiler config not found in column")
	}

	// Check if already in desired state
	if enabled, ok := config["enabled"].(bool); ok && enabled == enable {
		return config, nil
	}

	// Update enabled state
	config["enabled"] = enable

	// PUT the updated profiler config
	var updated map[string]interface{}
	path := fmt.Sprintf("%s/%s/profile/tables/%s/columns/%s/profiler-config", c.getSourcesURL(workspaceID), url.PathEscape(sourceID), url.PathEscape(tableID), url.PathEscape(columnID))

	err = c.doRequest(ctx, "PUT", path, config, &updated)
	if err != nil {
		return nil, fmt.Errorf("failed to activate column: %w", err)
	}

	return updated, nil
}

// GetSchema retrieves a specific schema configuration by ID
func (c *SourceClient) GetSchema(ctx context.Context, workspaceID, sourceID, schemaID string) (map[string]interface{}, error) {
	var schema map[string]interface{}
	path := fmt.Sprintf("%s/%s/profile/schemas/%s", c.getSourcesURL(workspaceID), url.PathEscape(sourceID), url.PathEscape(schemaID))

	err := c.doRequest(ctx, "GET", path, nil, &schema)
	if err != nil {
		return nil, fmt.Errorf("failed to get schema: %w", err)
	}

	return schema, nil
}

// ActivateSchema enables or disables profiling for a schema
func (c *SourceClient) ActivateSchema(ctx context.Context, workspaceID, sourceID, schemaID string, enable bool) (map[string]interface{}, error) {
	schema, err := c.GetSchema(ctx, workspaceID, sourceID, schemaID)
	if err != nil {
		return nil, fmt.Errorf("failed to get schema: %w", err)
	}

	// Navigate to profiler config in schema
	config, ok := schema["profilerConfig"].(map[string]interface{})
	if !ok {
		return nil, fmt.Errorf("profiler config not found in schema")
	}

	// Check if already in desired state
	if enabled, ok := config["enabled"].(bool); ok && enabled == enable {
		return config, nil
	}

	// Update enabled state
	config["enabled"] = enable

	// PUT the updated profiler config
	var updated map[string]interface{}
	path := fmt.Sprintf("%s/%s/profile/schemas/%s/profiler-config", c.getSourcesURL(workspaceID), url.PathEscape(sourceID), url.PathEscape(schemaID))

	err = c.doRequest(ctx, "PUT", path, config, &updated)
	if err != nil {
		return nil, fmt.Errorf("failed to activate schema: %w", err)
	}

	return updated, nil
}

// GetTable retrieves a specific table configuration by ID
func (c *SourceClient) GetTable(ctx context.Context, workspaceID, sourceID, tableID string) (map[string]interface{}, error) {
	var table map[string]interface{}
	path := fmt.Sprintf("%s/%s/profile/tables/%s", c.getSourcesURL(workspaceID), url.PathEscape(sourceID), url.PathEscape(tableID))

	err := c.doRequest(ctx, "GET", path, nil, &table)
	if err != nil {
		return nil, fmt.Errorf("failed to get table: %w", err)
	}

	return table, nil
}

// ActivateTable enables or disables profiling for a table
func (c *SourceClient) ActivateTable(ctx context.Context, workspaceID, sourceID, tableID string, enable bool) (map[string]interface{}, error) {
	table, err := c.GetTable(ctx, workspaceID, sourceID, tableID)
	if err != nil {
		return nil, fmt.Errorf("failed to get table: %w", err)
	}

	// Navigate to profiler config in table
	config, ok := table["profilerConfig"].(map[string]interface{})
	if !ok {
		return nil, fmt.Errorf("profiler config not found in table")
	}

	// Check if already in desired state
	if enabled, ok := config["enabled"].(bool); ok && enabled == enable {
		return config, nil
	}

	// Update enabled state
	config["enabled"] = enable

	// PUT the updated profiler config
	var updated map[string]interface{}
	path := fmt.Sprintf("%s/%s/profile/tables/%s/profiler-config", c.getSourcesURL(workspaceID), url.PathEscape(sourceID), url.PathEscape(tableID))

	err = c.doRequest(ctx, "PUT", path, config, &updated)
	if err != nil {
		return nil, fmt.Errorf("failed to activate table: %w", err)
	}

	return updated, nil
}

// UpdateTableProfilerConfig updates the profiler configuration for a table
func (c *SourceClient) UpdateTableProfilerConfig(ctx context.Context, workspaceID, sourceID, tableID string, config map[string]interface{}) (map[string]interface{}, error) {
	var updated map[string]interface{}
	path := fmt.Sprintf("%s/%s/profile/tables/%s/profiler-config", c.getSourcesURL(workspaceID), url.PathEscape(sourceID), url.PathEscape(tableID))

	err := c.doRequest(ctx, "PUT", path, config, &updated)
	if err != nil {
		return nil, fmt.Errorf("failed to update table profiler config: %w", err)
	}

	return updated, nil
}
