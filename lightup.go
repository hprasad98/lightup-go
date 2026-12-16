// Package lightup provides a Go SDK for the Lightup API.
// It offers a comprehensive client for interacting with Lightup's data quality platform.
package lightup

import (
	"fmt"
	"time"

	"github.com/hprasad98/lightup-go/client"
)

// MetricData represents metric data to be sent to the Lightup platform.
// It contains the essential information needed to record a data quality metric.
type MetricData struct {
	Name      string            `json:"name"`             // The name of the metric
	Value     float64           `json:"value"`            // The numeric value of the metric
	Timestamp string            `json:"timestamp"`        // ISO 8601 timestamp when the metric was recorded
	Labels    map[string]string `json:"labels,omitempty"` // Optional key-value pairs for metric categorization
}

// Client is the main interface for interacting with the Lightup API.
// It provides access to all Lightup services through specialized client instances.
// The client handles authentication, request routing, and error handling automatically.
type Client struct {
	Datapoint    *client.DatapointClient // Client for managing metric data points
	Healthz      *client.HealthzClient   // Client for health check operations
	Incident     *client.IncidentClient  // Client for incident management
	Metric       *client.MetricClient    // Client for metric definitions and operations
	Monitor      *client.MonitorClient   // Client for monitor configuration and management
	Profiler     *client.ProfilerClient  // Client for data profiling operations
	Source       *client.SourceClient    // Client for data source management
	User         *client.UserClient      // Client for user and access management
	Workspace    *client.WorkspaceClient // Client for workspace operations
	baseURL      string                  // Base URL for API requests
	workspaceID  string                  // Default workspace ID for operations
	clusterID    string                  // Cluster ID for API requests
	refreshToken string                  // Refresh token for authentication
	timeout      time.Duration           // Time limit for one HTTP attempt
}

// Option is a function that configures the client during initialization.
// Options follow the functional options pattern for flexible client configuration.
type Option func(*Client)

// NewClient creates a new Lightup client with the provided configuration options.
// It initializes all service clients and establishes authentication with the API.
//
// Parameters:
//   - opts: Variable number of Option functions to configure the client
//
// Returns:
//   - *Client: A fully initialized client ready for API operations
//   - error: Any error encountered during client initialization
//
// Example:
//
//	client, err := lightup.NewClient(
//	    lightup.WithBaseURL("https://app.trial.lightup.ai"),
//	    lightup.WithRefreshToken("your-refresh-token"),
//	)
func NewClient(opts ...Option) (*Client, error) {
	c := &Client{}

	for _, opt := range opts {
		if opt == nil {
			return nil, fmt.Errorf("option cannot be nil")
		}
		opt(c)
	}

	var baseOpts []client.ClientOption
	if c.baseURL != "" {
		baseOpts = append(baseOpts, client.WithBaseURL(c.baseURL))
	}
	if c.clusterID != "" {
		baseOpts = append(baseOpts, client.WithClusterID(c.clusterID))
	}
	if c.refreshToken != "" {
		baseOpts = append(baseOpts, client.WithRefreshToken(c.refreshToken))
	}
	if c.timeout > 0 {
		baseOpts = append(baseOpts, client.WithTimeout(c.timeout))
	}

	baseClient, err := client.NewBaseClient(baseOpts...)
	if err != nil {
		return nil, err
	}

	c.Datapoint = client.NewDatapointClient(baseClient)
	c.Healthz = client.NewHealthzClient(baseClient)
	c.Incident = client.NewIncidentClient(baseClient)
	c.Metric = client.NewMetricClient(baseClient)
	c.Monitor = client.NewMonitorClient(baseClient)
	c.Profiler = client.NewProfilerClient(baseClient)
	c.Source = client.NewSourceClient(baseClient)
	c.User = client.NewUserClient(baseClient)
	c.Workspace = client.NewWorkspaceClient(baseClient)

	return c, nil
}

// WithBaseURL sets the base URL for API requests.
// This option allows connecting to different Lightup environments (production, staging, etc.).
//
// Example:
//
//	client, err := lightup.NewClient(lightup.WithBaseURL("https://staging.lightup.ai"))
func WithBaseURL(baseURL string) Option {
	return func(c *Client) {
		if baseURL != "" {
			c.baseURL = baseURL
		}
	}
}

// WithWorkspaceID sets the workspace ID for API requests
func WithWorkspaceID(workspaceID string) Option {
	return func(c *Client) {
		if workspaceID != "" {
			c.workspaceID = workspaceID
		}
	}
}

// WithClusterID sets the cluster ID for API requests
func WithClusterID(clusterID string) Option {
	return func(c *Client) {
		if clusterID != "" {
			c.clusterID = clusterID
		}
	}
}

// WithRefreshToken sets the refresh token for authentication.
// This is the primary authentication method for the Lightup API.
// The refresh token is used to obtain access tokens automatically.
//
// Example:
//
//	client, err := lightup.NewClient(lightup.WithRefreshToken("your-refresh-token"))
func WithRefreshToken(token string) Option {
	return func(c *Client) {
		if token != "" {
			c.refreshToken = token
		}
	}
}

// WithTimeout sets the time limit for one HTTP attempt. Each retry gets its own
// limit. The default is client.DefaultTimeout (30 seconds).
//
// Example:
//
//	client, err := lightup.NewClient(lightup.WithTimeout(10 * time.Second))
func WithTimeout(timeout time.Duration) Option {
	return func(c *Client) {
		if timeout > 0 {
			c.timeout = timeout
		}
	}
}
