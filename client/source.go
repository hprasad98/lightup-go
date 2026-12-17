package client

import (
	"context"
	"fmt"
	"net/url"
)

// Source is a data source. Metadata.UUID identifies it in API paths, Spec holds
// its connection and profiler settings, and Status holds server-reported state.
// Spec and Status are decoded JSON objects.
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

// SourceClient manages data sources and their profiled schemas, tables and
// columns. Create one with NewSourceClient.
type SourceClient struct {
	*BaseClient
}

// NewSourceClient returns a SourceClient that sends its requests through base.
func NewSourceClient(base *BaseClient) *SourceClient {
	return &SourceClient{
		BaseClient: base,
	}
}

// getSourcesURL returns the path of the sources collection in a workspace, without a trailing slash.
func (c *SourceClient) getSourcesURL(workspaceID string) string {
	return fmt.Sprintf("/ws/%s/sources", url.PathEscape(workspaceID))
}

// ListSources returns every source in the workspace.
// It sends GET /api/v1/ws/{workspaceID}/sources/ and expects the response body to be a JSON array.
func (c *SourceClient) ListSources(ctx context.Context, workspaceID string) ([]Source, error) {
	var sources []Source
	path := c.getSourcesURL(workspaceID) + "/"

	err := c.doRequest(ctx, "GET", path, nil, &sources)
	if err != nil {
		return nil, fmt.Errorf("failed to list sources: %w", err)
	}

	return sources, nil
}

// GetSource returns the source with the given UUID.
// It sends GET /api/v1/ws/{workspaceID}/sources/{sourceID}.
func (c *SourceClient) GetSource(ctx context.Context, workspaceID, sourceID string) (*Source, error) {
	var source Source
	path := fmt.Sprintf("%s/%s", c.getSourcesURL(workspaceID), url.PathEscape(sourceID))

	err := c.doRequest(ctx, "GET", path, nil, &source)
	if err != nil {
		return nil, fmt.Errorf("failed to get source: %w", err)
	}

	return &source, nil
}

// GetSourceByName returns the sources whose metadata.name is name. Names are not
// unique, so the result can hold several sources.
// It lists all sources with ListSources (one GET request) and filters them in the
// client.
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

// CreateSource creates a source and returns it as the server stored it,
// including metadata.uuid.
// It sends POST /api/v1/ws/{workspaceID}/sources/ with source as the JSON body. The server answers with an
// array holding the new source; CreateSource returns its first element, and an
// error when the array is empty.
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

// UpdateSource replaces a source and returns the updated source. The source is
// identified by source.Metadata.UUID.
// It sends PUT /api/v1/ws/{workspaceID}/sources/{UUID} with source as the JSON body.
func (c *SourceClient) UpdateSource(ctx context.Context, workspaceID string, source *Source) (*Source, error) {
	var updated Source
	path := fmt.Sprintf("%s/%s", c.getSourcesURL(workspaceID), url.PathEscape(source.Metadata.UUID))

	err := c.doRequest(ctx, "PUT", path, source, &updated)
	if err != nil {
		return nil, fmt.Errorf("failed to update source: %w", err)
	}

	return &updated, nil
}

// DeleteSource deletes a source.
// It sends DELETE /api/v1/ws/{workspaceID}/sources/{sourceID}.
func (c *SourceClient) DeleteSource(ctx context.Context, workspaceID, sourceID string) error {
	path := fmt.Sprintf("%s/%s", c.getSourcesURL(workspaceID), url.PathEscape(sourceID))

	err := c.doRequest(ctx, "DELETE", path, nil, nil)
	if err != nil {
		return fmt.Errorf("failed to delete source: %w", err)
	}

	return nil
}

// ValidateSource asks the server to check a source configuration without saving
// it. It returns nil when the server answers 2xx and the error for a non-2xx
// response.
// It sends POST /api/v1/ws/{workspaceID}/sources/validate with source as the JSON body.
//
// Lightup's reference client calls /sources/inspection instead, so this path has
// not been verified against a live server.
func (c *SourceClient) ValidateSource(ctx context.Context, workspaceID string, source *Source) error {
	path := fmt.Sprintf("%s/validate", c.getSourcesURL(workspaceID))

	err := c.doRequest(ctx, "POST", path, source, nil)
	if err != nil {
		return fmt.Errorf("source validation failed: %w", err)
	}

	return nil
}

// TestSourceConnection asks the server to test the connection of a saved
// source. It returns nil when the server answers 2xx and the error for a non-2xx
// response.
// It sends POST /api/v1/ws/{workspaceID}/sources/{sourceID}/test with no body.
//
// Lightup's reference client uses a different path (/sources/inspection), so this
// path has not been verified against a live server.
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

// ListTables returns the tables the profiler found in a source, each as a map.
// It sends GET /api/v1/ws/{workspaceID}/sources/{sourceID}/profile/tables and reads the tables from the "data"
// field of the response.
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

// ListSchemas returns the schemas the profiler found in a source, each as a map.
// It sends GET /api/v1/ws/{workspaceID}/sources/{sourceID}/profile/schemas and reads the schemas from the
// "data" field of the response.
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

// TriggerSource starts data collection for all triggered metrics of a source and
// returns the server's response as a map. data is sent as the JSON body and may
// be nil.
// It sends POST /api/v1/ws/{workspaceID}/sources/{sourceID}/trigger.
func (c *SourceClient) TriggerSource(ctx context.Context, workspaceID, sourceID string, data map[string]interface{}) (map[string]interface{}, error) {
	var resp map[string]interface{}
	path := fmt.Sprintf("%s/%s/trigger", c.getSourcesURL(workspaceID), url.PathEscape(sourceID))

	err := c.doRequest(ctx, "POST", path, data, &resp)
	if err != nil {
		return nil, fmt.Errorf("failed to trigger source: %w", err)
	}

	return resp, nil
}

// ActivateSource turns profiling on or off for a source and returns the
// resulting profiler configuration.
// It fetches the source with GetSource and reads its spec.profiler object; it
// returns an error when that object is missing. If "enabled" already equals
// enable, it returns the object without a PUT request, so calling it twice is
// safe. Otherwise it sets "enabled" and sends PUT /api/v1/ws/{workspaceID}/sources/{sourceID}/profile/profiler-config.
//
// Lightup's reference client reads config.profiler instead of spec.profiler, so
// this has not been verified against a live server.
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

// GetColumn returns the configuration of a column as a map, including its
// "profilerConfig" key.
// It sends GET /api/v1/ws/{workspaceID}/sources/{sourceID}/profile/tables/{tableID}/columns/{columnID}.
func (c *SourceClient) GetColumn(ctx context.Context, workspaceID, sourceID, tableID, columnID string) (map[string]interface{}, error) {
	var column map[string]interface{}
	path := fmt.Sprintf("%s/%s/profile/tables/%s/columns/%s", c.getSourcesURL(workspaceID), url.PathEscape(sourceID), url.PathEscape(tableID), url.PathEscape(columnID))

	err := c.doRequest(ctx, "GET", path, nil, &column)
	if err != nil {
		return nil, fmt.Errorf("failed to get column: %w", err)
	}

	return column, nil
}

// ActivateColumn turns profiling on or off for a column and returns the
// resulting profiler configuration.
// It fetches the column with GetColumn and reads its "profilerConfig" key; it
// returns an error when that key is missing. If "enabled" already equals enable,
// it returns the configuration without a PUT request, so calling it twice is
// safe. Otherwise it sets "enabled" and sends PUT
// /api/v1/ws/{workspaceID}/sources/{sourceID}/profile/tables/{tableID}/columns/{columnID}/profiler-config.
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

// GetSchema returns the configuration of a schema as a map, including its
// "profilerConfig" key.
// It sends GET /api/v1/ws/{workspaceID}/sources/{sourceID}/profile/schemas/{schemaID}.
func (c *SourceClient) GetSchema(ctx context.Context, workspaceID, sourceID, schemaID string) (map[string]interface{}, error) {
	var schema map[string]interface{}
	path := fmt.Sprintf("%s/%s/profile/schemas/%s", c.getSourcesURL(workspaceID), url.PathEscape(sourceID), url.PathEscape(schemaID))

	err := c.doRequest(ctx, "GET", path, nil, &schema)
	if err != nil {
		return nil, fmt.Errorf("failed to get schema: %w", err)
	}

	return schema, nil
}

// ActivateSchema turns profiling on or off for a schema and returns the
// resulting profiler configuration.
// It fetches the schema with GetSchema and reads its "profilerConfig" key; it
// returns an error when that key is missing. If "enabled" already equals enable,
// it returns the configuration without a PUT request, so calling it twice is
// safe. Otherwise it sets "enabled" and sends PUT
// /api/v1/ws/{workspaceID}/sources/{sourceID}/profile/schemas/{schemaID}/profiler-config.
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

// GetTable returns the configuration of a table as a map, including its
// "profilerConfig" key.
// It sends GET /api/v1/ws/{workspaceID}/sources/{sourceID}/profile/tables/{tableID}.
func (c *SourceClient) GetTable(ctx context.Context, workspaceID, sourceID, tableID string) (map[string]interface{}, error) {
	var table map[string]interface{}
	path := fmt.Sprintf("%s/%s/profile/tables/%s", c.getSourcesURL(workspaceID), url.PathEscape(sourceID), url.PathEscape(tableID))

	err := c.doRequest(ctx, "GET", path, nil, &table)
	if err != nil {
		return nil, fmt.Errorf("failed to get table: %w", err)
	}

	return table, nil
}

// ActivateTable turns profiling on or off for a table and returns the resulting
// profiler configuration.
// It fetches the table with GetTable and reads its "profilerConfig" key; it
// returns an error when that key is missing. If "enabled" already equals enable,
// it returns the configuration without a PUT request, so calling it twice is
// safe. Otherwise it sets "enabled" and sends PUT
// /api/v1/ws/{workspaceID}/sources/{sourceID}/profile/tables/{tableID}/profiler-config.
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

// UpdateTableProfilerConfig replaces the profiler configuration of a table with
// config and returns the updated configuration.
// It sends PUT /api/v1/ws/{workspaceID}/sources/{sourceID}/profile/tables/{tableID}/profiler-config.
func (c *SourceClient) UpdateTableProfilerConfig(ctx context.Context, workspaceID, sourceID, tableID string, config map[string]interface{}) (map[string]interface{}, error) {
	var updated map[string]interface{}
	path := fmt.Sprintf("%s/%s/profile/tables/%s/profiler-config", c.getSourcesURL(workspaceID), url.PathEscape(sourceID), url.PathEscape(tableID))

	err := c.doRequest(ctx, "PUT", path, config, &updated)
	if err != nil {
		return nil, fmt.Errorf("failed to update table profiler config: %w", err)
	}

	return updated, nil
}

// TriggerStatus is the result of a source trigger, as [SourceClient.GetTriggerStatus]
// returns it. Status is "completed" once the run has finished; IncidentsCount is
// the number of incidents the run raised.
type TriggerStatus struct {
	Status         string `json:"status"`
	IncidentsCount int    `json:"incidentsCount"`
}

// TriggerStatusCompleted is the [TriggerStatus.Status] of a trigger run that has finished.
const TriggerStatusCompleted = "completed"

// GetTriggerStatus returns the status of the trigger run that was started with
// the given userDefinedId (see [SourceClient.TriggerSource]).
// It sends GET /api/v1/ws/{workspaceID}/sources/{sourceID}/trigger?userDefinedId={userDefinedID}
// and reads the "triggerStatus" field of the response. It returns nil and no
// error while the server has no status for the run yet, so callers can poll it.
// It returns an error, without sending a request, when userDefinedID is empty.
func (c *SourceClient) GetTriggerStatus(ctx context.Context, workspaceID, sourceID, userDefinedID string) (*TriggerStatus, error) {
	if userDefinedID == "" {
		return nil, fmt.Errorf("user-defined ID cannot be empty")
	}
	path := fmt.Sprintf("%s/%s/trigger?%s", c.getSourcesURL(workspaceID), url.PathEscape(sourceID), url.Values{"userDefinedId": {userDefinedID}}.Encode())
	var response struct {
		TriggerStatus *TriggerStatus `json:"triggerStatus"`
	}
	if err := c.doRequest(ctx, "GET", path, nil, &response); err != nil {
		return nil, fmt.Errorf("failed to get trigger status: %w", err)
	}
	return response.TriggerStatus, nil
}

// GetTableSchema returns the schema of a table in a source, as a map.
// It sends GET /api/v1/ws/{workspaceID}/sources/{sourceID}/schema?table_name={tableName}.
func (c *SourceClient) GetTableSchema(ctx context.Context, workspaceID, sourceID, tableName string) (map[string]interface{}, error) {
	path := fmt.Sprintf("%s/%s/schema?%s", c.getSourcesURL(workspaceID), url.PathEscape(sourceID), url.Values{"table_name": {tableName}}.Encode())
	var result map[string]interface{}
	if err := c.doRequest(ctx, "GET", path, nil, &result); err != nil {
		return nil, fmt.Errorf("failed to get table schema: %w", err)
	}
	return result, nil
}

// DeleteTable deletes a table from a source's profile.
// It sends DELETE /api/v1/ws/{workspaceID}/sources/{sourceID}/profile/tables/{tableID}.
func (c *SourceClient) DeleteTable(ctx context.Context, workspaceID, sourceID, tableID string) error {
	path := fmt.Sprintf("%s/%s/profile/tables/%s", c.getSourcesURL(workspaceID), url.PathEscape(sourceID), url.PathEscape(tableID))
	if err := c.doRequest(ctx, "DELETE", path, nil, nil); err != nil {
		return fmt.Errorf("failed to delete table: %w", err)
	}
	return nil
}
