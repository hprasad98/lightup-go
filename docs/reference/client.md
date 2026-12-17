package client // import "github.com/hprasad98/lightup-go/client"

Package client holds the service clients behind lightup.Client: one type per
Lightup API area, such as WorkspaceClient, MetricClient and IncidentClient.
Most programs create them through lightup.NewClient rather than directly.

All service clients share one BaseClient, which handles authentication, retries
and timeouts. Build one with NewBaseClient and the With... options when you need
settings that lightup.NewClient does not expose, such as WithTokenCachePath or
WithAPIVersion.

Each method comment names the request it sends. Paths are shown with the default
API version, v1; WithAPIVersion changes it for every service except health,
incidents and users, which always use /api/v0.

Results that follow a fixed shape use Go types, such as Workspace, Source,
Monitor and Incident. Metrics and profiler configurations are returned as
map[string]interface{}, because their fields vary by type.

Errors from non-2xx responses include the status code and up to 64 KB of the
response body.

[lightup.Client]: https://pkg.go.dev/github.com/hprasad98/lightup-go#Client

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
const TriggerStatusCompleted = "completed"
    TriggerStatusCompleted is the [TriggerStatus.Status] of a trigger run that
    has finished.


FUNCTIONS

func StatusToString(status IncidentStatus) string
    StatusToString returns the name of status: "unviewed", "viewed", "rejected",
    "submitted" or "closed". Any other value gives "unknown".


TYPES

type AppRole string
    AppRole is a user's role in the whole app. Its values are "app_admin"
    (AppRoleAdmin), "app_editor" (AppRoleEditor) and "app_viewer"
    (AppRoleViewer).

const (
	AppRoleAdmin  AppRole = "app_admin"
	AppRoleEditor AppRole = "app_editor"
	AppRoleViewer AppRole = "app_viewer"
)
type BaseClient struct {
	// Has unexported fields.
}
    BaseClient holds what every service client shares: the server URL,
    the API version, the credentials and the HTTP client. It signs each request
    with the access token, refreshes the token once when the server answers 401,
    and retries failed requests. Create one with NewBaseClient and pass it to
    the New...Client functions.

func NewBaseClient(opts ...ClientOption) (*BaseClient, error)
    NewBaseClient builds a BaseClient from the given options. It looks for
    credentials in the *.json files of the credential directory, then in the
    file named by LIGHTCTL_CREDENTIAL_PATH, then in the options; without a
    credential file it also reads LIGHTUP_REFRESH_TOKEN. It returns an error
    when no refresh token is found or the cluster ID or base URL is invalid.
    It makes no network request.

type ClientOption func(*BaseClient)
    ClientOption changes a setting of the BaseClient that NewBaseClient builds.

func WithAPIVersion(apiVersion string) ClientOption
    WithAPIVersion sets the API version used by most services, for example "v1".
    The default is DefaultAPIVersion. Health, incidents and users always use v0.

func WithAccessToken(token string) ClientOption
    WithAccessToken sets the access token to start with. The client still
    refreshes it from the refresh token when the server answers 401.

func WithBaseURL(url string) ClientOption
    WithBaseURL sets the server URL, for example https://app.example.com.
    It must use https, except for loopback hosts. A cluster ID or a credential
    file can override it.

func WithClusterID(clusterID string) ClientOption
    WithClusterID sets the cluster ID, which gives the server URL
    https://app.{clusterID}.lightup.ai and overrides WithBaseURL. When it is
    empty, NewBaseClient reads LIGHTUP_CLUSTER_ID.

func WithCredentialPath(path string) ClientOption
    WithCredentialPath sets the directory searched for *.json credential files.
    It must be an absolute path. The default is ~/.lightup/credential.

func WithRefreshToken(token string) ClientOption
    WithRefreshToken sets the refresh token used to obtain access tokens.
    A credential file found by NewBaseClient takes precedence over it.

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
    Credentials is the layout of a credential file: the refresh token in
    data.refresh and, optionally, the server URL in data.server.

type DatapointClient struct {
	*BaseClient
}
    DatapointClient reads datapoints of metrics and monitors. Create one with
    NewDatapointClient.

func NewDatapointClient(base *BaseClient) *DatapointClient
    NewDatapointClient returns a DatapointClient that sends its requests through
    base.

func (c *DatapointClient) GetMetricDatapoints(ctx context.Context, workspaceID, metricUUID string, opts *GetMetricDatapointsOptions) ([]map[string]interface{}, error)
    GetMetricDatapoints returns the datapoints of a metric, each as a map.
    It sends GET /api/v1/ws/{workspaceID}/metrics/{metricUUID}/datapoints,
    with start_ts and end_ts query parameters when opts sets them, and expects
    the response body to be a JSON array. opts may be nil. It returns an error,
    without sending a request, when workspaceID or metricUUID is blank.

func (c *DatapointClient) GetMonitorDatapoints(ctx context.Context, workspaceID, monitorUUID string, opts *GetMetricDatapointsOptions) ([]map[string]interface{}, error)
    GetMonitorDatapoints returns the datapoints a monitor produced, each as a
    map. It sends GET /api/v1/ws/{workspaceID}/monitors/{monitorUUID}/metrics,
    with start_ts and end_ts query parameters when opts sets them, and expects
    the response body to be a JSON array. opts may be nil. It returns an error,
    without sending a request, when workspaceID or monitorUUID is blank.

type GetIncidentsOptions struct {
	StartTS   *int64
	EndTS     *int64
	Status    *IncidentStatus
	MonitorID *string
	MetricID  *string
	SourceID  *string
}
    GetIncidentsOptions filters the incidents returned by GetIncidents. A nil
    field is not sent. StartTS and EndTS are Unix timestamps (start_ts, end_ts);
    Status is sent as status_list; MonitorID, MetricID and SourceID are sent as
    monitor_uuids, metric_uuids and source_uuids.

type GetMetricDatapointsOptions struct {
	StartTS *int64
	EndTS   *int64
}
    GetMetricDatapointsOptions limits the datapoints returned by
    GetMetricDatapoints and GetMonitorDatapoints. StartTS and EndTS are Unix
    timestamps sent as the start_ts and end_ts query parameters; a nil field is
    not sent.

type HealthzClient struct {
	*BaseClient
}
    HealthzClient reads the server's health information. Create one with
    NewHealthzClient.

func NewHealthzClient(base *BaseClient) *HealthzClient
    NewHealthzClient returns a HealthzClient that sends its requests through
    base.

func (c *HealthzClient) GetHealthzInfo(ctx context.Context) (map[string]interface{}, error)
    GetHealthzInfo returns the health information the server reports, as the
    decoded JSON object. It sends GET /api/v0/healthz/. This path always uses
    API version v0, whatever version the client is configured with.

type Incident struct {
	UUID     string                 `json:"uuid"`
	Status   IncidentStatus         `json:"status"`
	Metadata map[string]interface{} `json:"metadata"`
}
    Incident is an incident raised by a monitor. Metadata holds the details the
    server returns, as decoded JSON.

type IncidentClient struct {
	*BaseClient
}
    IncidentClient reads and updates incidents. All its requests use API version
    v0. Create one with NewIncidentClient.

func NewIncidentClient(base *BaseClient) *IncidentClient
    NewIncidentClient returns an IncidentClient that sends its requests through
    base.

func (c *IncidentClient) GetIncidents(ctx context.Context, workspaceID string, opts *GetIncidentsOptions) ([]Incident, error)
    GetIncidents returns the incidents in a workspace that match opts. opts may
    be nil. It sends GET /api/v0/ws/{workspaceID}/incidents/ with the filters
    as query parameters, and reads the incidents from the "data" field of the
    response. It returns an error, without sending a request, when workspaceID
    is blank.

func (c *IncidentClient) UpdateIncidentStatus(ctx context.Context, workspaceID, incidentID string, status IncidentStatus) error
    UpdateIncidentStatus sets the status of an incident. It sends PATCH
    /api/v0/ws/{workspaceID}/incidents/{incidentID} with {"status": status}.

func (c *IncidentClient) UpdateIncidentValidation(ctx context.Context, workspaceID, incidentID, validationStatus string) error
    UpdateIncidentValidation sets the validation status of an incident. It sends
    PATCH /api/v0/ws/{workspaceID}/incidents/{incidentID} with {"validation":
    {"status": validationStatus}}. The client does not check validationStatus;
    the server decides which values are valid.

type IncidentStatus int
    IncidentStatus is the numeric state of an incident. Use StatusToString
    and StringToStatus to convert it to and from its name. The values are
    IncidentStatusUnviewed (1), IncidentStatusViewed (2), IncidentStatusRejected
    (3), IncidentStatusSubmitted (4) and IncidentStatusClosed (5).

const (
	IncidentStatusUnviewed  IncidentStatus = 1
	IncidentStatusViewed    IncidentStatus = 2
	IncidentStatusRejected  IncidentStatus = 3
	IncidentStatusSubmitted IncidentStatus = 4
	IncidentStatusClosed    IncidentStatus = 5
)
func StringToStatus(status string) (IncidentStatus, error)
    StringToStatus is the inverse of StatusToString. It returns an error for a
    name other than "unviewed", "viewed", "rejected", "submitted" or "closed".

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
    Metric describes a metric. Current API responses use Metadata, Config and
    Type; the fields under "Legacy fields" are kept for older payloads.

    The MetricClient methods return metrics as map[string]interface{} rather
    than as Metric, so this type is for callers who want to decode or build
    metrics themselves.

type MetricClient struct {
	*BaseClient
}
    MetricClient manages metrics in a workspace. Metrics are passed and returned
    as map[string]interface{}, with the main keys metadata.uuid, metadata.name
    and config. Create one with NewMetricClient.

func NewMetricClient(base *BaseClient) *MetricClient
    NewMetricClient returns a MetricClient that sends its requests through base.

func (c *MetricClient) CountMetricsUsingTable(ctx context.Context, workspaceID, sourceID, tableID string) (int, error)
    CountMetricsUsingTable returns how many metrics read the table tableID of
    the source sourceID. It lists all metrics with ListMetrics (one GET request)
    and checks each metric's config: config.sources must contain sourceID,
    and config.table.id or config.table.table must equal tableID. A metric that
    matches on both table keys is counted twice.

func (c *MetricClient) CreateMetric(ctx context.Context, workspaceID string, data map[string]interface{}) (map[string]interface{}, error)
    CreateMetric creates a metric from data and returns it as the server stored
    it, including metadata.uuid. It sends POST /api/v1/ws/{workspaceID}/metrics/
    with data as the JSON body.

func (c *MetricClient) DeleteMetric(ctx context.Context, workspaceID, metricID string, force bool) error
    DeleteMetric deletes the metric metricID. It sends DELETE
    /api/v1/ws/{workspaceID}/metrics/{metricID}. If force is true it adds the
    X-Lup-Action-Type: force header, which also removes the monitors that depend
    on the metric.

func (c *MetricClient) GetMetric(ctx context.Context, workspaceID, metricID string) (map[string]interface{}, error)
    GetMetric returns the metric with the given UUID, as a map with
    the main keys metadata.uuid, metadata.name and config. It sends GET
    /api/v1/ws/{workspaceID}/metrics/{metricID}.

func (c *MetricClient) GetMetricByName(ctx context.Context, workspaceID, name string) ([]map[string]interface{}, error)
    GetMetricByName returns the metrics whose name is name. Names are not
    unique, so the result can hold several metrics. It lists all metrics with
    ListMetrics (one GET request) and filters them in the client, matching
    metadata.name or the older top-level name key. A metric that carries both
    keys with the same value is returned twice.

func (c *MetricClient) GetTableSamples(ctx context.Context, workspaceID string, data map[string]interface{}) (map[string]interface{}, error)
    GetTableSamples returns a preview of the table rows that a
    metric definition would read, as a map. data is the metric
    definition, as for MetricClient.CreateMetric. It sends POST
    /api/v1/ws/{workspaceID}/metrics/table-samples-preview.

func (c *MetricClient) ListMetrics(ctx context.Context, workspaceID string) ([]map[string]interface{}, error)
    ListMetrics returns every metric in the workspace. Each metric is a map
    with the main keys metadata.uuid, metadata.name and config. It sends GET
    /api/v1/ws/{workspaceID}/metrics/ and expects the response body to be a JSON
    array.

func (c *MetricClient) UpdateMetric(ctx context.Context, workspaceID, metricID string, data map[string]interface{}, force bool) (map[string]interface{}, error)
    UpdateMetric replaces the metric metricID with data and returns the updated
    metric. It sends PUT /api/v1/ws/{workspaceID}/metrics/{metricID}. If force
    is true it adds the X-Lup-Action-Type: force header.

type MetricService interface {
	ListMetrics(ctx context.Context, workspaceID string) ([]map[string]interface{}, error)
	GetMetric(ctx context.Context, workspaceID, metricID string) (map[string]interface{}, error)
	GetMetricByName(ctx context.Context, workspaceID, name string) ([]map[string]interface{}, error)
	CreateMetric(ctx context.Context, workspaceID string, data map[string]interface{}) (map[string]interface{}, error)
	UpdateMetric(ctx context.Context, workspaceID, metricID string, data map[string]interface{}, force bool) (map[string]interface{}, error)
	DeleteMetric(ctx context.Context, workspaceID, metricID string, force bool) error
}
    MetricService is the set of MetricClient methods that callers can replace
    with a test double.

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
    Monitor is a data quality monitor. A monitor evaluates one metric
    (Metadata.MetricID) against the rules in Spec and raises incidents when they
    are broken.

    The API identifies a monitor by metadata.uuid. UnmarshalJSON copies that
    value into UUID, so either field can be read after decoding.

func (m *Monitor) UnmarshalJSON(data []byte) error
    UnmarshalJSON decodes a monitor and keeps UUID and Metadata.UUID in step,
    because the API returns the identifier as metadata.uuid. If only one of them
    is set, the other is filled from it.

type MonitorClient struct {
	*BaseClient
}
    MonitorClient manages data quality monitors in a workspace. Create one with
    NewMonitorClient.

func NewMonitorClient(base *BaseClient) *MonitorClient
    NewMonitorClient returns a MonitorClient that sends its requests through
    base.

func (c *MonitorClient) CreateMonitor(ctx context.Context, workspaceID string, monitor *Monitor) (*Monitor, error)
    CreateMonitor creates a monitor from monitor and returns it as
    the server stored it, including its generated UUID. It sends POST
    /api/v1/ws/{workspaceID}/monitors/ with monitor as the JSON body.

func (c *MonitorClient) DeleteMonitor(ctx context.Context, workspaceID, monitorID string) error
    DeleteMonitor deletes a monitor. It sends DELETE
    /api/v1/ws/{workspaceID}/monitors/{monitorID}. The deletion cannot be
    undone.

func (c *MonitorClient) GetMonitor(ctx context.Context, workspaceID, monitorID string) (*Monitor, error)
    GetMonitor returns the monitor with the given UUID, including its Status.
    It sends GET /api/v1/ws/{workspaceID}/monitors/{monitorID}. A missing
    monitor comes back as the error for the server's non-2xx response.

func (c *MonitorClient) GetMonitorByName(ctx context.Context, workspaceID, name string) ([]Monitor, error)
    GetMonitorByName returns the monitors whose name is name. Names are
    not unique, so the result can hold several monitors. It sends GET
    /api/v1/ws/{workspaceID}/monitors/?names={name} and expects the response
    body to be a JSON array.

func (c *MonitorClient) GetMonitorsByMetric(ctx context.Context, workspaceID, metricID string) ([]Monitor, error)
    GetMonitorsByMetric returns the monitors that evaluate the metric metricID.
    It sends GET /api/v1/ws/{workspaceID}/monitors/?metric_uuids={metricID} and
    expects the response body to be a JSON array.

func (c *MonitorClient) LastProcessedTimestamp(ctx context.Context, workspaceID, monitorID string) (*float64, error)
    LastProcessedTimestamp returns the status.lastSampleTs of a monitor,
    which is the time of the last sample the monitor processed. It returns nil,
    with no error, when the monitor has no such value. It fetches the monitor
    with GetMonitor, so it makes one GET request.

func (c *MonitorClient) ListMonitors(ctx context.Context, workspaceID string) ([]Monitor, error)
    ListMonitors returns every monitor in the workspace. It sends GET
    /api/v1/ws/{workspaceID}/monitors/ and reads the monitors from the "data"
    field of the response.

func (c *MonitorClient) UpdateMonitor(ctx context.Context, workspaceID string, monitor *Monitor) (*Monitor, error)
    UpdateMonitor replaces the configuration of an existing monitor
    and returns the updated monitor. The monitor is identified by
    its metadata.uuid, or by UUID when that is empty. It sends PUT
    /api/v1/ws/{workspaceID}/monitors/{monitorID}. It returns an error, without
    sending a request, when monitor is nil or has no UUID.

type MonitorService interface {
	ListMonitors(ctx context.Context, workspaceID string) ([]Monitor, error)
	GetMonitor(ctx context.Context, workspaceID, monitorID string) (*Monitor, error)
	GetMonitorByName(ctx context.Context, workspaceID, name string) ([]Monitor, error)
	GetMonitorsByMetric(ctx context.Context, workspaceID, metricID string) ([]Monitor, error)
	CreateMonitor(ctx context.Context, workspaceID string, monitor *Monitor) (*Monitor, error)
	UpdateMonitor(ctx context.Context, workspaceID string, monitor *Monitor) (*Monitor, error)
	DeleteMonitor(ctx context.Context, workspaceID, monitorID string) error
}
    MonitorService is the set of MonitorClient methods that callers can replace
    with a test double.

type ProfilerClient struct {
	*BaseClient
}
    ProfilerClient reads and changes profiler settings of a source's schemas
    and tables. Compare SourceClient, which reaches the same data through the
    /sources/{sourceID}/profile/ paths. Create one with NewProfilerClient.

func NewProfilerClient(base *BaseClient) *ProfilerClient
    NewProfilerClient returns a ProfilerClient that sends its requests through
    base.

func (c *ProfilerClient) ActivateSchema(ctx context.Context, workspaceID, sourceUUID, schemaUUID string, enable bool) (map[string]interface{}, error)
    ActivateSchema turns profiling on or off for a schema and returns the
    resulting profiler configuration. It fetches the configuration with
    GetSchemaProfilerConfig. If "enabled" already equals enable, it returns
    it without a PUT request, so calling it twice is safe. Otherwise it sets
    "enabled" and sends the configuration with UpdateSchemaProfilerConfig.

func (c *ProfilerClient) ActivateTable(ctx context.Context, workspaceID, sourceUUID, tableUUID string, enable bool) (map[string]interface{}, error)
    ActivateTable turns profiling on or off for a table and returns the
    resulting profiler configuration. It first fetches the table with GetTable
    and uses its "profilerConfig" key, falling back to GetTableProfilerConfig
    when that key is missing. If "enabled" already equals enable,
    it returns the configuration without a PUT request, so calling it twice
    is safe. Otherwise it sets "enabled" and sends the configuration with
    UpdateTableProfilerConfig.

func (c *ProfilerClient) CreateTable(ctx context.Context, workspaceID, sourceUUID string, data map[string]interface{}) (map[string]interface{}, error)
    CreateTable adds a table to a source's profile and returns the created table
    as a map. data is the table definition, sent as the JSON body. It sends POST
    /api/v1/ws/{workspaceID}/sources/{sourceUUID}/profile/tables.

func (c *ProfilerClient) GetColumnProfilerConfig(ctx context.Context, workspaceID, sourceUUID, tableUUID, columnUUID string) (map[string]interface{}, error)
    GetColumnProfilerConfig returns the profiler
    configuration of a column, as a map. It sends GET
    /api/v1/ws/{workspaceID}/sources/{sourceUUID}/profile/tables/{tableUUID}/columns/{columnUUID}/profiler-config.

func (c *ProfilerClient) GetColumnUUIDFromName(ctx context.Context, workspaceID, sourceUUID, tableUUID, columnName string) (string, error)
    GetColumnUUIDFromName returns the UUID of the
    column called columnName in a table. It sends GET
    /api/v1/ws/{workspaceID}/sources/{sourceUUID}/profile/tables/{tableUUID}/?column_names={columnName}
    and checks the names again in the client. It returns an error when no column
    matches.

func (c *ProfilerClient) GetSchemaProfilerConfig(ctx context.Context, workspaceID, sourceUUID, schemaUUID string) (map[string]interface{}, error)
    GetSchemaProfilerConfig returns the profiler configuration of a schema,
    as a map. The "enabled" key says whether profiling is on. It sends GET
    /api/v1/ws/{workspaceID}/sources/{sourceUUID}/profile/schemas/{schemaUUID}/profiler-config.

func (c *ProfilerClient) GetSchemaUUIDFromName(ctx context.Context, workspaceID, sourceUUID, schemaName string) (string, error)
    GetSchemaUUIDFromName returns the UUID of the schema called schemaName.
    It sends GET /api/v1/ws/{workspaceID}/sources/{sourceUUID}/profile/schemas
    and picks the schema with that exact name from the "data" field. It returns
    an error when no schema has that name.

func (c *ProfilerClient) GetTable(ctx context.Context, workspaceID, sourceUUID, tableUUID string) (map[string]interface{}, error)
    GetTable returns the full table object as a map,
    including its "profilerConfig" key. It sends GET
    /api/v1/ws/{workspaceID}/sources/{sourceUUID}/profile/tables/{tableUUID}.

func (c *ProfilerClient) GetTableProfilerConfig(ctx context.Context, workspaceID, sourceUUID, tableUUID string) (map[string]interface{}, error)
    GetTableProfilerConfig returns the profiler configuration of a table,
    as a map. The "enabled" key says whether profiling is on. It sends GET
    /api/v1/ws/{workspaceID}/sources/{sourceUUID}/profile/tables/{tableUUID}/profiler-config.

func (c *ProfilerClient) GetTableUUIDFromName(ctx context.Context, workspaceID, sourceUUID, tableName string, schemaName *string) (string, error)
    GetTableUUIDFromName returns the UUID of the table called tableName.
    If schemaName is not nil, the table must also be in that schema. It sends
    GET /api/v1/ws/{workspaceID}/sources/{sourceUUID}/profile/tables with the
    table_names query parameter (and schema_names when schemaName is set),
    then checks the names again in the client. It returns an error when no table
    matches.

func (c *ProfilerClient) ListColumns(ctx context.Context, workspaceID, sourceUUID, tableUUID string) ([]map[string]interface{}, error)
    ListColumns returns the columns of a table, each as a map. It sends GET
    /api/v1/ws/{workspaceID}/sources/{sourceUUID}/profile/tables/{tableUUID}/columns
    and reads the columns from the "data" field of the response.

func (c *ProfilerClient) ListSchemas(ctx context.Context, workspaceID, sourceUUID string) ([]map[string]interface{}, error)
    ListSchemas returns the schemas the profiler
    found in a source, each as a map. It sends GET
    /api/v1/ws/{workspaceID}/sources/{sourceUUID}/profile/schemas and reads the
    schemas from the "data" field of the response.

func (c *ProfilerClient) ListTables(ctx context.Context, workspaceID, sourceUUID string, schemaUUID *string) ([]map[string]interface{}, error)
    ListTables returns the tables the profiler found in a source, each as a map.
    When schemaUUID is not nil, only tables in that schema are returned.
    It sends GET /api/v1/ws/{workspaceID}/sources/{sourceUUID}/profile/tables,
    adding ?schema_uuids={schemaUUID} when set, and reads the tables from the
    "data" field of the response.

func (c *ProfilerClient) UpdateColumnProfilerConfig(ctx context.Context, workspaceID, sourceUUID, tableUUID, columnUUID string, config map[string]interface{}) (map[string]interface{}, error)
    UpdateColumnProfilerConfig replaces the profiler configuration of a
    column and returns the configuration the server sends back. It sends PUT
    /api/v1/ws/{workspaceID}/sources/{sourceUUID}/profile/tables/{tableUUID}/columns/{columnUUID}/profiler-config
    with config as the JSON body.

func (c *ProfilerClient) UpdateSchemaProfilerConfig(ctx context.Context, workspaceID, sourceUUID, schemaUUID string, config map[string]interface{}) (map[string]interface{}, error)
    UpdateSchemaProfilerConfig replaces the profiler configuration of a
    schema with config and returns the updated configuration. It sends PUT
    /api/v1/ws/{workspaceID}/sources/{sourceUUID}/profile/schemas/{schemaUUID}/profiler-config.

func (c *ProfilerClient) UpdateTableProfilerConfig(ctx context.Context, workspaceID, sourceUUID, tableUUID string, config map[string]interface{}) (map[string]interface{}, error)
    UpdateTableProfilerConfig replaces the profiler configuration of a
    table with config and returns the updated configuration. It sends PUT
    /api/v1/ws/{workspaceID}/sources/{sourceUUID}/profile/tables/{tableUUID}/profiler-config.

type Schema struct {
	UUID string `json:"uuid"`
	Name string `json:"name"`
}
    Schema is a schema of a source, as listed by the profiler.

type SchemaResponse struct {
	Data []Schema `json:"data"`
}
    SchemaResponse is the response envelope for listing schemas: the schemas are
    in the "data" field.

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
    Source is a data source. Metadata.UUID identifies it in API paths, Spec
    holds its connection and profiler settings, and Status holds server-reported
    state. Spec and Status are decoded JSON objects.

type SourceClient struct {
	*BaseClient
}
    SourceClient manages data sources and their profiled schemas, tables and
    columns. Create one with NewSourceClient.

func NewSourceClient(base *BaseClient) *SourceClient
    NewSourceClient returns a SourceClient that sends its requests through base.

func (c *SourceClient) ActivateColumn(ctx context.Context, workspaceID, sourceID, tableID, columnID string, enable bool) (map[string]interface{}, error)
    ActivateColumn turns profiling on or off for a column and returns
    the resulting profiler configuration. It fetches the column with
    GetColumn and reads its "profilerConfig" key; it returns an error
    when that key is missing. If "enabled" already equals enable,
    it returns the configuration without a PUT request, so calling
    it twice is safe. Otherwise it sets "enabled" and sends PUT
    /api/v1/ws/{workspaceID}/sources/{sourceID}/profile/tables/{tableID}/columns/{columnID}/profiler-config.

func (c *SourceClient) ActivateSchema(ctx context.Context, workspaceID, sourceID, schemaID string, enable bool) (map[string]interface{}, error)
    ActivateSchema turns profiling on or off for a schema and returns
    the resulting profiler configuration. It fetches the schema with
    GetSchema and reads its "profilerConfig" key; it returns an error
    when that key is missing. If "enabled" already equals enable,
    it returns the configuration without a PUT request, so calling
    it twice is safe. Otherwise it sets "enabled" and sends PUT
    /api/v1/ws/{workspaceID}/sources/{sourceID}/profile/schemas/{schemaID}/profiler-config.

func (c *SourceClient) ActivateSource(ctx context.Context, workspaceID, sourceID string, enable bool) (map[string]interface{}, error)
    ActivateSource turns profiling on or off for a source and returns
    the resulting profiler configuration. It fetches the source with
    GetSource and reads its spec.profiler object; it returns an error
    when that object is missing. If "enabled" already equals enable,
    it returns the object without a PUT request, so calling it
    twice is safe. Otherwise it sets "enabled" and sends PUT
    /api/v1/ws/{workspaceID}/sources/{sourceID}/profile/profiler-config.

    Lightup's reference client reads config.profiler instead of spec.profiler,
    so this has not been verified against a live server.

func (c *SourceClient) ActivateTable(ctx context.Context, workspaceID, sourceID, tableID string, enable bool) (map[string]interface{}, error)
    ActivateTable turns profiling on or off for a table and returns
    the resulting profiler configuration. It fetches the table with
    GetTable and reads its "profilerConfig" key; it returns an error
    when that key is missing. If "enabled" already equals enable,
    it returns the configuration without a PUT request, so calling
    it twice is safe. Otherwise it sets "enabled" and sends PUT
    /api/v1/ws/{workspaceID}/sources/{sourceID}/profile/tables/{tableID}/profiler-config.

func (c *SourceClient) CreateSource(ctx context.Context, workspaceID string, source *Source) (*Source, error)
    CreateSource creates a source and returns it as the server stored it,
    including metadata.uuid. It sends POST /api/v1/ws/{workspaceID}/sources/
    with source as the JSON body. The server answers with an array holding the
    new source; CreateSource returns its first element, and an error when the
    array is empty.

func (c *SourceClient) DeleteSource(ctx context.Context, workspaceID, sourceID string) error
    DeleteSource deletes a source. It sends DELETE
    /api/v1/ws/{workspaceID}/sources/{sourceID}.

func (c *SourceClient) DeleteTable(ctx context.Context, workspaceID, sourceID, tableID string) error
    DeleteTable deletes a table from a source's profile. It sends DELETE
    /api/v1/ws/{workspaceID}/sources/{sourceID}/profile/tables/{tableID}.

func (c *SourceClient) GetColumn(ctx context.Context, workspaceID, sourceID, tableID, columnID string) (map[string]interface{}, error)
    GetColumn returns the configuration of a column as a map,
    including its "profilerConfig" key. It sends GET
    /api/v1/ws/{workspaceID}/sources/{sourceID}/profile/tables/{tableID}/columns/{columnID}.

func (c *SourceClient) GetSchema(ctx context.Context, workspaceID, sourceID, schemaID string) (map[string]interface{}, error)
    GetSchema returns the configuration of a schema as a map,
    including its "profilerConfig" key. It sends GET
    /api/v1/ws/{workspaceID}/sources/{sourceID}/profile/schemas/{schemaID}.

func (c *SourceClient) GetSource(ctx context.Context, workspaceID, sourceID string) (*Source, error)
    GetSource returns the source with the given UUID. It sends GET
    /api/v1/ws/{workspaceID}/sources/{sourceID}.

func (c *SourceClient) GetSourceByName(ctx context.Context, workspaceID, name string) ([]Source, error)
    GetSourceByName returns the sources whose metadata.name is name. Names are
    not unique, so the result can hold several sources. It lists all sources
    with ListSources (one GET request) and filters them in the client.

func (c *SourceClient) GetTable(ctx context.Context, workspaceID, sourceID, tableID string) (map[string]interface{}, error)
    GetTable returns the configuration of a table as a map,
    including its "profilerConfig" key. It sends GET
    /api/v1/ws/{workspaceID}/sources/{sourceID}/profile/tables/{tableID}.

func (c *SourceClient) GetTableSchema(ctx context.Context, workspaceID, sourceID, tableName string) (map[string]interface{}, error)
    GetTableSchema returns the schema of a
    table in a source, as a map. It sends GET
    /api/v1/ws/{workspaceID}/sources/{sourceID}/schema?table_name={tableName}.

func (c *SourceClient) GetTriggerStatus(ctx context.Context, workspaceID, sourceID, userDefinedID string) (*TriggerStatus, error)
    GetTriggerStatus returns the status of the trigger run that was started
    with the given userDefinedId (see SourceClient.TriggerSource). It sends GET
    /api/v1/ws/{workspaceID}/sources/{sourceID}/trigger?userDefinedId={userDefinedID}
    and reads the "triggerStatus" field of the response. It returns nil and no
    error while the server has no status for the run yet, so callers can poll
    it. It returns an error, without sending a request, when userDefinedID is
    empty.

func (c *SourceClient) ListSchemas(ctx context.Context, workspaceID, sourceID string) ([]map[string]interface{}, error)
    ListSchemas returns the schemas the profiler
    found in a source, each as a map. It sends GET
    /api/v1/ws/{workspaceID}/sources/{sourceID}/profile/schemas and reads the
    schemas from the "data" field of the response.

func (c *SourceClient) ListSources(ctx context.Context, workspaceID string) ([]Source, error)
    ListSources returns every source in the workspace. It sends GET
    /api/v1/ws/{workspaceID}/sources/ and expects the response body to be a JSON
    array.

func (c *SourceClient) ListTables(ctx context.Context, workspaceID, sourceID string) ([]map[string]interface{}, error)
    ListTables returns the tables the profiler found in a source, each as a map.
    It sends GET /api/v1/ws/{workspaceID}/sources/{sourceID}/profile/tables and
    reads the tables from the "data" field of the response.

func (c *SourceClient) TestSourceConnection(ctx context.Context, workspaceID, sourceID string) error
    TestSourceConnection asks the server to test the connection
    of a saved source. It returns nil when the server answers
    2xx and the error for a non-2xx response. It sends POST
    /api/v1/ws/{workspaceID}/sources/{sourceID}/test with no body.

    Lightup's reference client uses a different path (/sources/inspection),
    so this path has not been verified against a live server.

func (c *SourceClient) TriggerSource(ctx context.Context, workspaceID, sourceID string, data map[string]interface{}) (map[string]interface{}, error)
    TriggerSource starts data collection for all triggered metrics
    of a source and returns the server's response as a map.
    data is sent as the JSON body and may be nil. It sends POST
    /api/v1/ws/{workspaceID}/sources/{sourceID}/trigger.

func (c *SourceClient) UpdateSource(ctx context.Context, workspaceID string, source *Source) (*Source, error)
    UpdateSource replaces a source and returns the updated source.
    The source is identified by source.Metadata.UUID. It sends PUT
    /api/v1/ws/{workspaceID}/sources/{UUID} with source as the JSON body.

func (c *SourceClient) UpdateTableProfilerConfig(ctx context.Context, workspaceID, sourceID, tableID string, config map[string]interface{}) (map[string]interface{}, error)
    UpdateTableProfilerConfig replaces the profiler configuration of a
    table with config and returns the updated configuration. It sends PUT
    /api/v1/ws/{workspaceID}/sources/{sourceID}/profile/tables/{tableID}/profiler-config.

func (c *SourceClient) ValidateSource(ctx context.Context, workspaceID string, source *Source) error
    ValidateSource asks the server to check a source configuration without
    saving it. It returns nil when the server answers 2xx and the error for a
    non-2xx response. It sends POST /api/v1/ws/{workspaceID}/sources/validate
    with source as the JSON body.

    Lightup's reference client calls /sources/inspection instead, so this path
    has not been verified against a live server.

type Table struct {
	UUID       string `json:"uuid"`
	Name       string `json:"name"`
	SchemaName string `json:"schema_name,omitempty"`
}
    Table is a table of a source, as listed by the profiler.

type TableResponse struct {
	Data []Table `json:"data"`
}
    TableResponse is the response envelope for listing tables: the tables are in
    the "data" field.

type TriggerStatus struct {
	Status         string `json:"status"`
	IncidentsCount int    `json:"incidentsCount"`
}
    TriggerStatus is the result of a source trigger, as
    SourceClient.GetTriggerStatus returns it. Status is "completed" once the run
    has finished; IncidentsCount is the number of incidents the run raised.

type User struct {
	// ID is the numeric ID the by-ID methods take.
	ID    int64  `json:"id,omitempty"`
	UUID  string `json:"uuid"`
	Email string `json:"email"`
	Role  string `json:"role"`
}
    User is a user as the API returns it. Role is the role name, for example
    "viewer".

type UserClient struct {
	*BaseClient
}
    UserClient manages app users and workspace users. All its requests use API
    version v0. Create one with NewUserClient.

func NewUserClient(base *BaseClient) *UserClient
    NewUserClient returns a UserClient that sends its requests through base.

func (c *UserClient) AddAppUser(ctx context.Context, email, role string) (*User, error)
    AddAppUser adds the user with the given email to the app and returns
    the created user. role is sent as app_role; see AppRole for its values,
    which the client does not check. It sends POST /api/v0/users/ with {"email":
    email, "app_role": role}.

func (c *UserClient) AddUserToWorkspace(ctx context.Context, workspaceID, email, role string) (*User, error)
    AddUserToWorkspace adds the user with the given email to a workspace
    and returns the user. role is sent as is; see WorkspaceRole
    for its values, which the client does not check. It sends POST
    /api/v0/ws/{workspaceID}/users/ with {"email": email, "role": role}.

func (c *UserClient) DeleteAppUser(ctx context.Context, userID string) error
    DeleteAppUser deletes an app user. It sends DELETE /api/v0/users/{userID}
    with the X-Lup-Action-Type: force header, which is always set.

func (c *UserClient) GetAppUser(ctx context.Context, username string) (*User, error)
    GetAppUser returns the app user with the given username. It sends GET
    /api/v0/users/?username={username}, expects a JSON array and returns its
    first element. It returns a "user not found" error when the array is empty.

func (c *UserClient) GetAppUserByID(ctx context.Context, userID string) (*User, error)
    GetAppUserByID returns the app user with the given numeric ID. It sends GET
    /api/v0/users/{userID} and decodes one User object. It returns an error,
    without sending a request, when userID is empty.

func (c *UserClient) ListAppUsers(ctx context.Context) ([]User, error)
    ListAppUsers returns all app users. It sends GET /api/v0/users/ and expects
    the response body to be a JSON array.

func (c *UserClient) ListWorkspaceUsers(ctx context.Context, workspaceID string) ([]User, error)
    ListWorkspaceUsers returns the users that belong to a workspace. It sends
    GET /api/v0/ws/{workspaceID}/users/ and expects the response body to be a
    JSON array.

func (c *UserClient) RemoveWorkspaceUser(ctx context.Context, workspaceID, userID string) error
    RemoveWorkspaceUser removes a user from a workspace. It sends DELETE
    /api/v0/ws/{workspaceID}/users/{userID} with the X-Lup-Action-Type: force
    header, which is always set.

func (c *UserClient) UpdateAppUser(ctx context.Context, userID string, fields map[string]interface{}) (*User, error)
    UpdateAppUser updates an app user's fields and returns the updated user.
    It sends PATCH /api/v0/users/{userID} with fields as the JSON body and
    decodes one User object. It returns an error, without sending a request,
    when userID is empty.

func (c *UserClient) UpdateAppUserRole(ctx context.Context, userID string, role AppRole) (*User, error)
    UpdateAppUserRole changes an app user's role and returns the updated user.
    It sends PATCH /api/v0/users/{userID} with {"role": role}. It returns an
    error, without sending a request, when userID is empty or role is not one of
    AppRoleAdmin, AppRoleEditor, or AppRoleViewer.

func (c *UserClient) UpdateWorkspaceUserRole(ctx context.Context, workspaceID, userID string, role WorkspaceRole) (*User, error)
    UpdateWorkspaceUserRole changes a user's role in a workspace and returns
    the updated user. It sends PATCH /api/v0/ws/{workspaceID}/users/{userID}
    with {"role": role}. It returns an error, without sending a request,
    when workspaceID or userID is blank or role is not one of the WorkspaceRole
    values.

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
    Workspace is a workspace: a container that groups related sources, metrics,
    monitors and other resources.

    UUID is the identifier used in API paths. CreatedAt is a Unix timestamp.
    Config.EnableApprovals says whether metric or monitor changes need approval
    before they apply.

type WorkspaceClient struct {
	*BaseClient
}
    WorkspaceClient manages workspaces: create, list, look up, update and
    delete. Create one with NewWorkspaceClient.

func NewWorkspaceClient(base *BaseClient) *WorkspaceClient
    NewWorkspaceClient returns a WorkspaceClient that sends its requests through
    base.

func (c *WorkspaceClient) CreateWorkspace(ctx context.Context, name string) (*Workspace, error)
    CreateWorkspace creates a workspace called name and returns it, including
    its generated UUID. It sends POST /api/v1/workspaces/ with {"name": name}
    and reads the workspace from the "data" field of the response.

func (c *WorkspaceClient) DeleteWorkspace(ctx context.Context, workspaceID string) error
    DeleteWorkspace deletes a workspace and everything in it. The deletion
    cannot be undone. It sends DELETE /api/v1/ws/{workspaceID} with the
    X-Lup-Action-Type: force header, which is always set. Note that this path
    differs from the one the other workspace methods use.

func (c *WorkspaceClient) GetWorkspace(ctx context.Context, workspaceID string) (*Workspace, error)
    GetWorkspace returns the workspace with the given UUID. It sends GET
    /api/v1/workspaces/{workspaceID} and reads the workspace from the "data"
    field of the response. A missing or inaccessible workspace comes back as the
    error for the server's non-2xx response.

func (c *WorkspaceClient) GetWorkspaceByUUID(ctx context.Context, uuid string) (*Workspace, error)
    GetWorkspaceByUUID is the same as GetWorkspace.

func (c *WorkspaceClient) GetWorkspacesByName(ctx context.Context, name string) ([]Workspace, error)
    GetWorkspacesByName returns the workspaces whose name is name. Names
    are not unique, so the result can hold several workspaces. It sends GET
    /api/v1/workspaces/?name={name} and reads the workspaces from the "data"
    field of the response.

func (c *WorkspaceClient) ListWorkspaces(ctx context.Context) ([]Workspace, error)
    ListWorkspaces returns the workspaces the authenticated user can access.
    It sends GET /api/v1/workspaces/ and reads the workspaces from the "data"
    field of the response.

func (c *WorkspaceClient) UpdateWorkspace(ctx context.Context, workspace *Workspace) (*Workspace, error)
    UpdateWorkspace sends the changed workspace and returns the updated
    one. The workspace is identified by workspace.UUID. It sends PUT
    /api/v1/workspaces/{UUID} with workspace as the JSON body, and decodes the
    response body as a workspace directly, not from a "data" field.

type WorkspaceResponse struct {
	Data Workspace `json:"data"`
}
    WorkspaceResponse is the response envelope for single-workspace requests:
    the workspace is in the "data" field.

type WorkspaceRole string
    WorkspaceRole is a user's role in one workspace. Its values are "admin"
    (WorkspaceRoleAdmin), "editor" (WorkspaceRoleEditor) and "viewer"
    (WorkspaceRoleViewer).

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
    WorkspaceService is the set of WorkspaceClient methods that callers can
    replace with a test double.
