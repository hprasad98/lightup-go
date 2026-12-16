package client // import "github.com/hprasad98/lightup-go/client"

Package client provides HTTP client implementations for the Lightup API. It
contains all service clients for interacting with different Lightup endpoints.

CONSTANTS

const (
	// DefaultAPIVersion is the default API version
	DefaultAPIVersion = "v1"

	// DefaultBaseURL is the default base URL for the API
	DefaultBaseURL = "https://app.trial.lightup.ai"
	// DefaultRetryMax is the default maximum number of retries
	DefaultRetryMax = 3
	// DefaultRetryWaitMin is the default minimum wait time between retries
	DefaultRetryWaitMin = 1 * time.Second
	// DefaultRetryWaitMax is the default maximum wait time between retries
	DefaultRetryWaitMax = 30 * time.Second
	// DefaultTimeout is the default time limit for one HTTP attempt
	DefaultTimeout = 30 * time.Second
)

FUNCTIONS

func StatusToString(status IncidentStatus) string
    StatusToString converts an incident status to its string representation


TYPES

type AppRole string
    AppRole represents the role of a user in the app

const (
	AppRoleAdmin  AppRole = "app_admin"
	AppRoleEditor AppRole = "app_editor"
	AppRoleViewer AppRole = "app_viewer"
)
type BaseClient struct {
	// Has unexported fields.
}
    BaseClient provides common functionality for all API clients

func NewBaseClient(opts ...ClientOption) (*BaseClient, error)
    NewBaseClient creates a new base client with default configuration

type ClientOption func(*BaseClient)
    ClientOption is a function that configures the base client

func WithAPIVersion(apiVersion string) ClientOption
    WithAPIVersion sets the API version

func WithAccessToken(token string) ClientOption
    WithAccessToken sets the access token for authentication

func WithBaseURL(url string) ClientOption
    WithBaseURL sets the base URL for the API

func WithClusterID(clusterID string) ClientOption
    WithClusterID sets the cluster ID for the API

func WithCredentialPath(path string) ClientOption
    WithCredentialPath sets the path to the credential file

func WithRefreshToken(token string) ClientOption
    WithRefreshToken sets the refresh token for authentication

func WithTimeout(timeout time.Duration) ClientOption
    WithTimeout sets the time limit for one HTTP attempt. Retries each get their
    own limit. Zero or less keeps DefaultTimeout.

func WithTokenCachePath(path string) ClientOption
    WithTokenCachePath sets the path to the access token cache file. By default
    each server gets its own file under ~/.lightup, so a cached token is only
    sent to the server that issued it. A path set here is used for any server.

type Credentials struct {
	Data struct {
		Refresh string `json:"refresh"`
		Server  string `json:"server"`
	} `json:"data"`
}
    Credentials represents the authentication credentials

type DatapointClient struct {
	*BaseClient
}
    DatapointClient handles operations related to datapoints

func NewDatapointClient(base *BaseClient) *DatapointClient
    NewDatapointClient creates a new datapoint client

func (c *DatapointClient) GetMetricDatapoints(ctx context.Context, workspaceID, metricUUID string, opts *GetMetricDatapointsOptions) ([]map[string]interface{}, error)
    GetMetricDatapoints retrieves datapoints for a specific metric

func (c *DatapointClient) GetMonitorDatapoints(ctx context.Context, workspaceID, monitorUUID string, opts *GetMetricDatapointsOptions) ([]map[string]interface{}, error)
    GetMonitorDatapoints retrieves datapoints for a specific monitor

type GetIncidentsOptions struct {
	StartTS   *int64
	EndTS     *int64
	Status    *IncidentStatus
	MonitorID *string
	MetricID  *string
	SourceID  *string
}
    GetIncidentsOptions contains options for fetching incidents

type GetMetricDatapointsOptions struct {
	StartTS *int64
	EndTS   *int64
}
    GetMetricDatapointsOptions contains options for fetching metric datapoints

type HealthzClient struct {
	*BaseClient
}
    HealthzClient handles health check operations

func NewHealthzClient(base *BaseClient) *HealthzClient
    NewHealthzClient creates a new health check client

func (c *HealthzClient) GetHealthzInfo(ctx context.Context) (map[string]interface{}, error)
    GetHealthzInfo retrieves health check information

type Incident struct {
	UUID     string                 `json:"uuid"`
	Status   IncidentStatus         `json:"status"`
	Metadata map[string]interface{} `json:"metadata"`
}
    Incident represents an incident in the system

type IncidentClient struct {
	*BaseClient
}
    IncidentClient handles operations on incidents

func NewIncidentClient(base *BaseClient) *IncidentClient
    NewIncidentClient creates a new incident client

func (c *IncidentClient) GetIncidents(ctx context.Context, workspaceID string, opts *GetIncidentsOptions) ([]Incident, error)
    GetIncidents retrieves incidents based on the provided options

func (c *IncidentClient) UpdateIncidentStatus(ctx context.Context, workspaceID, incidentID string, status IncidentStatus) error
    UpdateIncidentStatus updates the status of an incident

func (c *IncidentClient) UpdateIncidentValidation(ctx context.Context, workspaceID, incidentID, validationStatus string) error
    UpdateIncidentValidation updates the validation status of an incident

type IncidentStatus int
    IncidentStatus represents the status of an incident

const (
	IncidentStatusUnviewed  IncidentStatus = 1
	IncidentStatusViewed    IncidentStatus = 2
	IncidentStatusRejected  IncidentStatus = 3
	IncidentStatusSubmitted IncidentStatus = 4
	IncidentStatusClosed    IncidentStatus = 5
)
func StringToStatus(status string) (IncidentStatus, error)
    StringToStatus converts a string to its incident status representation

type Metric struct {
	Metadata struct {
		UUID        string `json:"uuid,omitempty"`
		Name        string `json:"name,omitempty"`
		WorkspaceID string `json:"workspace_id,omitempty"`
	} `json:"metadata,omitempty"`
	Config map[string]interface{} `json:"config,omitempty"`
	Type   string                 `json:"type,omitempty"`

	// Legacy fields for backward compatibility
	ID          string `json:"id,omitempty"`
	Name        string `json:"name,omitempty"`
	Description string `json:"description,omitempty"`
	WorkspaceID string `json:"workspace_id,omitempty"`
	Active      bool   `json:"active,omitempty"`
	CreatedAt   int64  `json:"created_at,omitempty"`
}
    Metric represents a metric in the Lightup platform

type MetricClient struct {
	*BaseClient
}
    MetricClient handles metric-related operations

func NewMetricClient(base *BaseClient) *MetricClient
    NewMetricClient creates a new metric client

func (c *MetricClient) CountMetricsUsingTable(ctx context.Context, workspaceID, sourceID, tableID string) (int, error)
    CountMetricsUsingTable counts how many metrics are using a specific table

func (c *MetricClient) CreateMetric(ctx context.Context, workspaceID string, data map[string]interface{}) (map[string]interface{}, error)
    CreateMetric creates a new metric

func (c *MetricClient) DeleteMetric(ctx context.Context, workspaceID, metricID string, force bool) error
    DeleteMetric deletes a metric

func (c *MetricClient) GetMetric(ctx context.Context, workspaceID, metricID string) (map[string]interface{}, error)
    GetMetric retrieves a specific metric by ID

func (c *MetricClient) GetMetricByName(ctx context.Context, workspaceID, name string) ([]map[string]interface{}, error)
    GetMetricByName retrieves metrics by name

func (c *MetricClient) ListMetrics(ctx context.Context, workspaceID string) ([]map[string]interface{}, error)
    ListMetrics retrieves all metrics in the workspace

func (c *MetricClient) UpdateMetric(ctx context.Context, workspaceID, metricID string, data map[string]interface{}, force bool) (map[string]interface{}, error)
    UpdateMetric updates an existing metric

type MetricService interface {
	ListMetrics(ctx context.Context, workspaceID string) ([]map[string]interface{}, error)
	GetMetric(ctx context.Context, workspaceID, metricID string) (map[string]interface{}, error)
	GetMetricByName(ctx context.Context, workspaceID, name string) ([]map[string]interface{}, error)
	CreateMetric(ctx context.Context, workspaceID string, data map[string]interface{}) (map[string]interface{}, error)
	UpdateMetric(ctx context.Context, workspaceID, metricID string, data map[string]interface{}, force bool) (map[string]interface{}, error)
	DeleteMetric(ctx context.Context, workspaceID, metricID string, force bool) error
}
    MetricService defines the interface for metric operations

type Monitor struct {
	UUID     string `json:"uuid,omitempty"` // Unique identifier; filled from metadata.uuid when the API returns it there
	Metadata struct {
		UUID        string            `json:"uuid,omitempty"`        // Unique identifier, where the API returns it
		Name        string            `json:"name"`                  // Human-readable name of the monitor
		Description string            `json:"description,omitempty"` // Optional description of the monitor's purpose
		Labels      map[string]string `json:"labels,omitempty"`      // Key-value pairs for categorization
		MetricID    string            `json:"metric_id"`             // UUID of the metric this monitor evaluates
	} `json:"metadata"` // Metadata containing monitor configuration
	Spec   map[string]interface{} `json:"spec"`             // Monitor specification including thresholds and rules
	Status map[string]interface{} `json:"status,omitempty"` // Server-reported state, such as lastSampleTs
}
    Monitor represents a data quality monitor in the Lightup system. Monitors
    continuously evaluate metrics against defined thresholds and rules to detect
    data quality issues and trigger alerts when anomalies are found.

func (m *Monitor) UnmarshalJSON(data []byte) error
    UnmarshalJSON decodes a monitor and keeps UUID and Metadata.UUID in step,
    because the API returns the identifier as metadata.uuid.

type MonitorClient struct {
	*BaseClient
}
    MonitorClient provides methods for managing data quality monitors.
    It handles all monitor-related operations including creation, configuration,
    and management of monitoring rules and thresholds.

func NewMonitorClient(base *BaseClient) *MonitorClient
    NewMonitorClient creates a new monitor client instance. It initializes the
    client with the provided base client for API communication.

    Parameters:
      - base: The base client containing authentication and HTTP configuration

    Returns:
      - *MonitorClient: A new monitor client ready for API operations

func (c *MonitorClient) CreateMonitor(ctx context.Context, workspaceID string, monitor *Monitor) (*Monitor, error)
    CreateMonitor creates a new data quality monitor with the specified
    configuration. The monitor will begin evaluating the associated metric
    according to its rules.

    Parameters:
      - ctx: Context for request cancellation and timeout control
      - workspaceID: The UUID of the workspace to create the monitor in
      - monitor: The monitor configuration including thresholds and rules

    Returns:
      - *Monitor: The created monitor with generated UUID and server-assigned
        fields
      - error: Any error encountered during monitor creation

func (c *MonitorClient) DeleteMonitor(ctx context.Context, workspaceID, monitorID string) error
    DeleteMonitor permanently removes a monitor from the workspace. This stops
    all monitoring activities for the associated metric rules.

    Parameters:
      - ctx: Context for request cancellation and timeout control
      - workspaceID: The UUID of the workspace containing the monitor
      - monitorID: The UUID of the monitor to delete

    Returns:
      - error: Any error encountered during monitor deletion

    Warning: This operation cannot be undone and will stop all monitoring for
    the specified rules.

func (c *MonitorClient) GetMonitor(ctx context.Context, workspaceID, monitorID string) (*Monitor, error)
    GetMonitor retrieves a specific monitor by its unique identifier. This
    provides complete monitor details including configuration and status.

    Parameters:
      - ctx: Context for request cancellation and timeout control
      - workspaceID: The UUID of the workspace containing the monitor
      - monitorID: The UUID of the monitor to retrieve

    Returns:
      - *Monitor: The requested monitor with full details
      - error: Any error encountered, including monitor not found

func (c *MonitorClient) GetMonitorByName(ctx context.Context, workspaceID, name string) ([]Monitor, error)
    GetMonitorByName searches for monitors with the specified name. Monitor
    names are not unique, so multiple monitors may be returned.

    Parameters:
      - ctx: Context for request cancellation and timeout control
      - workspaceID: The UUID of the workspace to search within
      - name: The name of the monitor to search for

    Returns:
      - []Monitor: A slice of monitors matching the specified name
      - error: Any error encountered during the search operation

func (c *MonitorClient) GetMonitorsByMetric(ctx context.Context, workspaceID, metricID string) ([]Monitor, error)
    GetMonitorsByMetric retrieves all monitors associated with a specific
    metric. This is useful for finding all monitoring rules applied to a
    particular data quality metric.

    Parameters:
      - ctx: Context for request cancellation and timeout control
      - workspaceID: The UUID of the workspace containing the monitors
      - metricID: The UUID of the metric to find monitors for

    Returns:
      - []Monitor: A slice of monitors associated with the specified metric
      - error: Any error encountered during the retrieval operation

func (c *MonitorClient) LastProcessedTimestamp(ctx context.Context, workspaceID, monitorID string) (*float64, error)
    LastProcessedTimestamp retrieves the timestamp of the last data point
    processed by a monitor. This is useful for understanding the monitor's
    current state and data processing progress.

    Parameters:
      - ctx: Context for request cancellation and timeout control
      - workspaceID: The UUID of the workspace containing the monitor
      - monitorID: The UUID of the monitor to check

    Returns:
      - *float64: The Unix timestamp of the last processed data point, or nil if
        none
      - error: Any error encountered during the retrieval operation

func (c *MonitorClient) ListMonitors(ctx context.Context, workspaceID string) ([]Monitor, error)
    ListMonitors retrieves all data quality monitors within a workspace.
    This includes all monitors regardless of their status or associated metrics.

    Parameters:
      - ctx: Context for request cancellation and timeout control
      - workspaceID: The UUID of the workspace containing the monitors

    Returns:
      - []Monitor: A slice of all monitors in the workspace
      - error: Any error encountered during the listing operation

func (c *MonitorClient) UpdateMonitor(ctx context.Context, workspaceID string, monitor *Monitor) (*Monitor, error)
    UpdateMonitor modifies an existing monitor's configuration. This allows
    changing thresholds, rules, and other monitor settings.

    Parameters:
      - ctx: Context for request cancellation and timeout control
      - workspaceID: The UUID of the workspace containing the monitor
      - monitor: The monitor object with updated configuration

    Returns:
      - *Monitor: The updated monitor as returned by the server
      - error: Any error encountered during the update operation

type MonitorService interface {
	ListMonitors(ctx context.Context, workspaceID string) ([]Monitor, error)
	GetMonitor(ctx context.Context, workspaceID, monitorID string) (*Monitor, error)
	GetMonitorByName(ctx context.Context, workspaceID, name string) ([]Monitor, error)
	GetMonitorsByMetric(ctx context.Context, workspaceID, metricID string) ([]Monitor, error)
	CreateMonitor(ctx context.Context, workspaceID string, monitor *Monitor) (*Monitor, error)
	UpdateMonitor(ctx context.Context, workspaceID string, monitor *Monitor) (*Monitor, error)
	DeleteMonitor(ctx context.Context, workspaceID, monitorID string) error
}
    MonitorService defines the interface for monitor operations

type ProfilerClient struct {
	*BaseClient
}
    ProfilerClient handles operations on profiler configurations

func NewProfilerClient(base *BaseClient) *ProfilerClient
    NewProfilerClient creates a new profiler client

func (c *ProfilerClient) ActivateSchema(ctx context.Context, workspaceID, sourceUUID, schemaUUID string, enable bool) (map[string]interface{}, error)
    ActivateSchema enables or disables profiling for a schema

func (c *ProfilerClient) ActivateTable(ctx context.Context, workspaceID, sourceUUID, tableUUID string, enable bool) (map[string]interface{}, error)
    ActivateTable enables or disables profiling for a table

func (c *ProfilerClient) GetSchemaProfilerConfig(ctx context.Context, workspaceID, sourceUUID, schemaUUID string) (map[string]interface{}, error)
    GetSchemaProfilerConfig retrieves the profiler configuration for a schema

func (c *ProfilerClient) GetSchemaUUIDFromName(ctx context.Context, workspaceID, sourceUUID, schemaName string) (string, error)
    GetSchemaUUIDFromName retrieves the schema UUID based on its name

func (c *ProfilerClient) GetTable(ctx context.Context, workspaceID, sourceUUID, tableUUID string) (map[string]interface{}, error)
    GetTable retrieves the full table object (including profilerConfig)

func (c *ProfilerClient) GetTableProfilerConfig(ctx context.Context, workspaceID, sourceUUID, tableUUID string) (map[string]interface{}, error)
    GetTableProfilerConfig retrieves the profiler configuration for a table

func (c *ProfilerClient) GetTableUUIDFromName(ctx context.Context, workspaceID, sourceUUID, tableName string, schemaName *string) (string, error)
    GetTableUUIDFromName retrieves the table UUID based on its name

func (c *ProfilerClient) UpdateSchemaProfilerConfig(ctx context.Context, workspaceID, sourceUUID, schemaUUID string, config map[string]interface{}) (map[string]interface{}, error)
    UpdateSchemaProfilerConfig updates the profiler configuration for a schema

func (c *ProfilerClient) UpdateTableProfilerConfig(ctx context.Context, workspaceID, sourceUUID, tableUUID string, config map[string]interface{}) (map[string]interface{}, error)
    UpdateTableProfilerConfig updates the profiler configuration for a table

type Schema struct {
	UUID string `json:"uuid"`
	Name string `json:"name"`
}
    Schema represents a schema in the profiler

type SchemaResponse struct {
	Data []Schema `json:"data"`
}
    SchemaResponse represents the API response for schema operations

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
    Source represents a data source in the system

type SourceClient struct {
	*BaseClient
}
    SourceClient handles operations on data sources

func NewSourceClient(base *BaseClient) *SourceClient
    NewSourceClient creates a new source client

func (c *SourceClient) ActivateColumn(ctx context.Context, workspaceID, sourceID, tableID, columnID string, enable bool) (map[string]interface{}, error)
    ActivateColumn enables or disables profiling for a column

func (c *SourceClient) ActivateSchema(ctx context.Context, workspaceID, sourceID, schemaID string, enable bool) (map[string]interface{}, error)
    ActivateSchema enables or disables profiling for a schema

func (c *SourceClient) ActivateSource(ctx context.Context, workspaceID, sourceID string, enable bool) (map[string]interface{}, error)
    ActivateSource enables or disables profiling for a source

func (c *SourceClient) ActivateTable(ctx context.Context, workspaceID, sourceID, tableID string, enable bool) (map[string]interface{}, error)
    ActivateTable enables or disables profiling for a table

func (c *SourceClient) CreateSource(ctx context.Context, workspaceID string, source *Source) (*Source, error)
    CreateSource creates a new source

func (c *SourceClient) DeleteSource(ctx context.Context, workspaceID, sourceID string) error
    DeleteSource deletes a source

func (c *SourceClient) GetColumn(ctx context.Context, workspaceID, sourceID, tableID, columnID string) (map[string]interface{}, error)
    GetColumn retrieves a specific column configuration

func (c *SourceClient) GetSchema(ctx context.Context, workspaceID, sourceID, schemaID string) (map[string]interface{}, error)
    GetSchema retrieves a specific schema configuration by ID

func (c *SourceClient) GetSource(ctx context.Context, workspaceID, sourceID string) (*Source, error)
    GetSource retrieves a specific source by ID

func (c *SourceClient) GetSourceByName(ctx context.Context, workspaceID, name string) ([]Source, error)
    GetSourceByName retrieves sources by name

func (c *SourceClient) GetTable(ctx context.Context, workspaceID, sourceID, tableID string) (map[string]interface{}, error)
    GetTable retrieves a specific table configuration by ID

func (c *SourceClient) ListSchemas(ctx context.Context, workspaceID, sourceID string) ([]map[string]interface{}, error)
    ListSchemas retrieves all schemas in a datasource

func (c *SourceClient) ListSources(ctx context.Context, workspaceID string) ([]Source, error)
    ListSources retrieves all sources in the workspace

func (c *SourceClient) ListTables(ctx context.Context, workspaceID, sourceID string) ([]map[string]interface{}, error)
    ListTables retrieves all tables in a datasource

func (c *SourceClient) TestSourceConnection(ctx context.Context, workspaceID, sourceID string) error
    TestSourceConnection tests the connection to a source

func (c *SourceClient) TriggerSource(ctx context.Context, workspaceID, sourceID string, data map[string]interface{}) (map[string]interface{}, error)
    TriggerSource triggers data collection on all triggered metrics in a
    datasource

func (c *SourceClient) UpdateSource(ctx context.Context, workspaceID string, source *Source) (*Source, error)
    UpdateSource updates an existing source

func (c *SourceClient) UpdateTableProfilerConfig(ctx context.Context, workspaceID, sourceID, tableID string, config map[string]interface{}) (map[string]interface{}, error)
    UpdateTableProfilerConfig updates the profiler configuration for a table

func (c *SourceClient) ValidateSource(ctx context.Context, workspaceID string, source *Source) error
    ValidateSource validates a source configuration

type Table struct {
	UUID       string `json:"uuid"`
	Name       string `json:"name"`
	SchemaName string `json:"schema_name,omitempty"`
}
    Table represents a table in the profiler

type TableResponse struct {
	Data []Table `json:"data"`
}
    TableResponse represents the API response for table operations

type User struct {
	UUID  string `json:"uuid"`
	Email string `json:"email"`
	Role  string `json:"role"`
}
    User represents a user in the system

type UserClient struct {
	*BaseClient
}
    UserClient handles operations on users

func NewUserClient(base *BaseClient) *UserClient
    NewUserClient creates a new user client

func (c *UserClient) AddAppUser(ctx context.Context, email, role string) (*User, error)
    AddAppUser adds a user to the app

func (c *UserClient) AddUserToWorkspace(ctx context.Context, workspaceID, email, role string) (*User, error)
    AddUserToWorkspace adds a user to a workspace

func (c *UserClient) DeleteAppUser(ctx context.Context, userID string) error
    DeleteAppUser removes a user from the app

func (c *UserClient) GetAppUser(ctx context.Context, username string) (*User, error)
    GetAppUser retrieves an app user by username

func (c *UserClient) ListAppUsers(ctx context.Context) ([]User, error)
    ListAppUsers retrieves all app users

func (c *UserClient) ListWorkspaceUsers(ctx context.Context, workspaceID string) ([]User, error)
    ListWorkspaceUsers retrieves all users in a workspace

func (c *UserClient) RemoveWorkspaceUser(ctx context.Context, workspaceID, userID string) error
    RemoveWorkspaceUser removes a user from a workspace

func (c *UserClient) UpdateWorkspaceUserRole(ctx context.Context, workspaceID, userID string, role WorkspaceRole) (*User, error)
    UpdateWorkspaceUserRole updates a user's role in a workspace

type Workspace struct {
	Active bool `json:"active"`

	Config struct {
		EnableApprovals struct {
			MetricApproval  bool `json:"metric_approval"`
			MonitorApproval bool `json:"monitor_approval"`
		} `json:"enable_approvals"`
		SaveCompleteFullCompareDiffSamples bool `json:"save_complete_full_compare_diff_samples"`
	} `json:"config"`
	CreatedAt   int64  `json:"created_at"`
	Description string `json:"description"`
	IconID      string `json:"icon_id"`
	UUID        string `json:"uuid"`
	Name        string `json:"name"`
}
    Workspace represents a workspace in the Lightup system. A workspace is a
    logical container that groups related data sources, metrics, monitors,
    and other resources together.

type WorkspaceClient struct {
	*BaseClient
}
    WorkspaceClient provides methods for managing workspaces in the Lightup
    platform. It handles all workspace-related operations including creation,
    deletion, listing, and updates through the Lightup API.

func NewWorkspaceClient(base *BaseClient) *WorkspaceClient
    NewWorkspaceClient creates a new workspace client instance. It initializes
    the client with the provided base client for API communication.

    Parameters:
      - base: The base client containing authentication and HTTP configuration

    Returns:
      - *WorkspaceClient: A new workspace client ready for API operations

func (c *WorkspaceClient) CreateWorkspace(ctx context.Context, name string) (*Workspace, error)
    CreateWorkspace creates a new workspace with the specified name. The
    workspace will be created in the authenticated user's organization.

    Parameters:
      - ctx: Context for request cancellation and timeout control
      - name: The name for the new workspace (must be non-empty)

    Returns:
      - *Workspace: The created workspace with generated UUID and metadata
      - error: Any error encountered during workspace creation

func (c *WorkspaceClient) DeleteWorkspace(ctx context.Context, workspaceID string) error
    DeleteWorkspace permanently deletes a workspace and all its associated
    resources. This operation cannot be undone and will remove all data sources,
    metrics, monitors, and other resources within the workspace.

    Parameters:
      - ctx: Context for request cancellation and timeout control
      - workspaceID: The UUID of the workspace to delete

    Returns:
      - error: Any error encountered during workspace deletion

    Warning: This is a destructive operation that cannot be reversed.

func (c *WorkspaceClient) GetWorkspace(ctx context.Context, workspaceID string) (*Workspace, error)
    GetWorkspace retrieves a specific workspace by its unique identifier.
    The user must have at least viewer access to the workspace.

    Parameters:
      - ctx: Context for request cancellation and timeout control
      - workspaceID: The UUID of the workspace to retrieve

    Returns:
      - *Workspace: The requested workspace with full details
      - error: Any error encountered, including workspace not found or access
        denied

func (c *WorkspaceClient) GetWorkspaceByUUID(ctx context.Context, uuid string) (*Workspace, error)
    GetWorkspaceByUUID retrieves a workspace by its UUID. This is an alias for
    GetWorkspace provided for API consistency.

    Parameters:
      - ctx: Context for request cancellation and timeout control
      - uuid: The UUID of the workspace to retrieve

    Returns:
      - *Workspace: The requested workspace with full details
      - error: Any error encountered during the retrieval operation

func (c *WorkspaceClient) GetWorkspacesByName(ctx context.Context, name string) ([]Workspace, error)
    GetWorkspacesByName searches for workspaces with an exact name match.
    The search is case-sensitive and returns all workspaces with the specified
    name. Note that workspace names are not unique, so multiple results may be
    returned.

    Parameters:
      - ctx: Context for request cancellation and timeout control
      - name: The exact name to search for (case-sensitive)

    Returns:
      - []Workspace: A slice of workspaces matching the specified name
      - error: Any error encountered during the search operation

func (c *WorkspaceClient) ListWorkspaces(ctx context.Context) ([]Workspace, error)
    ListWorkspaces retrieves all workspaces accessible to the authenticated
    user. This includes workspaces where the user has any level of access
    (viewer, editor, admin).

    Parameters:
      - ctx: Context for request cancellation and timeout control

    Returns:
      - []Workspace: A slice of all accessible workspaces
      - error: Any error encountered during the listing operation

func (c *WorkspaceClient) UpdateWorkspace(ctx context.Context, workspace *Workspace) (*Workspace, error)
    UpdateWorkspace modifies an existing workspace with new information.
    The user must have editor or admin access to the workspace.

    Parameters:
      - ctx: Context for request cancellation and timeout control
      - workspace: The workspace object with updated fields

    Returns:
      - *Workspace: The updated workspace as returned by the server
      - error: Any error encountered during the update operation

type WorkspaceResponse struct {
	Data Workspace `json:"data"`
}
    WorkspaceResponse represents the API response structure for workspace
    operations. It wraps the workspace data in a standard API response format.

type WorkspaceRole string
    WorkspaceRole represents the role of a user in a workspace

const (
	WorkspaceRoleAdmin  WorkspaceRole = "admin"
	WorkspaceRoleEditor WorkspaceRole = "editor"
	WorkspaceRoleViewer WorkspaceRole = "viewer"
)
type WorkspaceService interface {
	ListWorkspaces(ctx context.Context) ([]Workspace, error)
	GetWorkspace(ctx context.Context, workspaceID string) (*Workspace, error)
	GetWorkspacesByName(ctx context.Context, name string) ([]Workspace, error)
	CreateWorkspace(ctx context.Context, name string) (*Workspace, error)
	UpdateWorkspace(ctx context.Context, workspace *Workspace) (*Workspace, error)
	DeleteWorkspace(ctx context.Context, workspaceID string) error
}
    WorkspaceService defines the interface for workspace operations
