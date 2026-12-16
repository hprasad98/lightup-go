# API Documentation

## Package lightup

```go
package lightup // import "github.com/hprasad98/lightup-go"
```

Package lightup provides a Go SDK for the Lightup API. It offers a comprehensive
client for interacting with Lightup's data quality platform.

## Variables

```go
var (
    // ErrInvalidCredentials is returned when credentials are invalid
    ErrInvalidCredentials = fmt.Errorf("invalid credentials")
    // ErrUnauthorized is returned when the request is unauthorized
    ErrUnauthorized = fmt.Errorf("unauthorized")
    // ErrNotFound is returned when a resource is not found
    ErrNotFound = fmt.Errorf("resource not found")
    // ErrRateLimited is returned when rate limit is exceeded
    ErrRateLimited = fmt.Errorf("rate limit exceeded")
    // ErrServerError is returned when there's a server error
    ErrServerError = fmt.Errorf("server error")
)
```

Error types following Go standards.

## Types

### APIError

```go
type APIError struct {
    StatusCode int
    Message    string
    Code       string
}
```

APIError represents an API error with additional context.

#### Methods

```go
func (e *APIError) Error() string
```

Error implements the error interface.

```go
func (e *APIError) IsRetryable() bool
```

IsRetryable returns true if the error is retryable.

### Client

```go
type Client struct {
    Datapoint *client.DatapointClient
    Healthz   *client.HealthzClient
    Incident  *client.IncidentClient
    Metric    *client.MetricClient
    Monitor   *client.MonitorClient
    Profiler  *client.ProfilerClient
    Source    *client.SourceClient
    User      *client.UserClient
    Workspace *client.WorkspaceClient
    // Has unexported fields.
}
```

Client is the main interface for interacting with the Lightup API.

#### Constructor

```go
func NewClient(opts ...Option) (*Client, error)
```

NewClient creates a new Lightup client with the provided options.

### MetricData

```go
type MetricData struct {
    Name      string            `json:"name"`
    Value     float64           `json:"value"`
    Timestamp string            `json:"timestamp"`
    Labels    map[string]string `json:"labels,omitempty"`
}
```

MetricData represents metric data to be sent to the Lightup platform.

### Option

```go
type Option func(*Client)
```

Option is a function that configures the client during initialization.

#### Option Functions

```go
func WithBaseURL(baseURL string) Option
```

WithBaseURL sets the base URL for API requests.

```go
func WithRefreshToken(token string) Option
```

WithRefreshToken sets the refresh token for authentication.

```go
func WithWorkspaceID(workspaceID string) Option
```

WithWorkspaceID sets the default workspace ID for operations.

```go
func WithTimeout(timeout time.Duration) Option
```

WithTimeout sets the time limit for one HTTP attempt; each retry gets its own limit. The default is 30 seconds.
