package client

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"time"

	"github.com/hashicorp/go-retryablehttp"
)

// sanitizeLogInput removes potentially dangerous characters from log input
func sanitizeLogInput(input string) string {
	return strings.ReplaceAll(strings.ReplaceAll(input, "\n", " "), "\r", " ")
}

// Credentials is the layout of a credential file: the refresh token in
// data.refresh and, optionally, the server URL in data.server.
type Credentials struct {
	Data struct {
		Refresh string `json:"refresh"`
		Server  string `json:"server"`
	} `json:"data"`
}

const (
	// DefaultAPIVersion is the default API version
	DefaultAPIVersion = "v1"
	// apiVersionV0 is the API version Lightup uses for health, incidents and users
	apiVersionV0 = "v0"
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

	// maxErrorBodyBytes caps how much of an error response is read
	maxErrorBodyBytes = 64 << 10
)

// clusterIDPattern matches a single DNS label, as used in app.<cluster>.lightup.ai
var clusterIDPattern = regexp.MustCompile(`^[A-Za-z0-9]([A-Za-z0-9-]{0,61}[A-Za-z0-9])?$`)

// BaseClient holds what every service client shares: the server URL, the API
// version, the credentials and the HTTP client. It signs each request with the
// access token, refreshes the token once when the server answers 401, and retries
// failed requests. Create one with NewBaseClient and pass it to the New...Client
// functions.
type BaseClient struct {
	httpClient     *retryablehttp.Client
	baseURL        string
	apiVersion     string
	clusterID      string
	accessToken    string
	refreshToken   string
	credentialPath string
	tokenCachePath string
	timeout        time.Duration
	mu             sync.RWMutex // guards accessToken
	refreshMu      sync.Mutex   // lets one request refresh the token at a time
}

// token returns the current access token.
func (c *BaseClient) token() string {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.accessToken
}

// refreshAccessToken gets a new access token from the refresh token. stale is
// the token the caller was rejected with: if another request has already
// replaced it, no new refresh is made. The HTTP call is made without holding
// the token lock, so other requests are not blocked while it runs.
func (c *BaseClient) refreshAccessToken(ctx context.Context, stale string) error {
	c.refreshMu.Lock()
	defer c.refreshMu.Unlock()

	if c.token() != stale {
		return nil
	}

	endpoint := fmt.Sprintf("%s/api/%s/token/refresh/", c.baseURL, c.apiVersion)
	data, err := json.Marshal(map[string]string{"refresh": c.refreshToken})
	if err != nil {
		return fmt.Errorf("failed to marshal refresh token request: %w", err)
	}

	req, err := retryablehttp.NewRequestWithContext(ctx, http.MethodPost, endpoint, data)
	if err != nil {
		return fmt.Errorf("failed to create refresh token request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("failed to refresh token: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("failed to refresh token: status code %d", resp.StatusCode)
	}

	var result struct {
		Access string `json:"access"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return fmt.Errorf("failed to decode refresh token response: %w", err)
	}
	if result.Access == "" {
		return fmt.Errorf("refresh token response has no access token")
	}

	c.mu.Lock()
	c.accessToken = result.Access
	c.mu.Unlock()

	if err := c.setCachedToken(result.Access); err != nil {
		return fmt.Errorf("failed to cache token: %w", err)
	}

	return nil
}

// doRequest performs a request against the configured API version (v1 by
// default) with automatic token refresh.
func (c *BaseClient) doRequest(ctx context.Context, method, path string, body interface{}, result interface{}) error {
	if ctx == nil {
		return fmt.Errorf("context cannot be nil")
	}
	if method == "" {
		return fmt.Errorf("method cannot be empty")
	}
	if path == "" {
		return fmt.Errorf("path cannot be empty")
	}
	return c.doRequestWithForce(ctx, method, path, body, result, false)
}

// doRequestWithForce is doRequest with an optional force flag. When force is
// true it sets the X-Lup-Action-Type: force header.
func (c *BaseClient) doRequestWithForce(ctx context.Context, method, path string, body interface{}, result interface{}, force bool) error {
	return c.send(ctx, c.apiVersion, method, path, body, result, force)
}

// doV0Request performs a request against the v0 API. Lightup serves health,
// incidents and users under /api/v0 whatever the client's configured version.
func (c *BaseClient) doV0Request(ctx context.Context, method, path string, body interface{}, result interface{}, force bool) error {
	if ctx == nil {
		return fmt.Errorf("context cannot be nil")
	}
	return c.send(ctx, apiVersionV0, method, path, body, result, force)
}

// send performs an HTTP request against the given API version, refreshing the
// access token once on a 401 response.
func (c *BaseClient) send(ctx context.Context, apiVersion, method, path string, body interface{}, result interface{}, force bool) error {
	var data []byte
	var err error

	if body != nil {
		data, err = json.Marshal(body)
		if err != nil {
			return fmt.Errorf("failed to marshal request body: %w", err)
		}
	}

	endpoint := fmt.Sprintf("%s/api/%s%s", c.baseURL, apiVersion, path)
	req, err := retryablehttp.NewRequestWithContext(ctx, method, endpoint, data)
	if err != nil {
		return fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")
	if force {
		req.Header.Set("X-Lup-Action-Type", "force")
	}

	// Try request with current token
	sent := c.token()
	if sent != "" {
		req.Header.Set("Authorization", "Bearer "+sent)
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("failed to execute request: %w", err)
	}
	defer func() { resp.Body.Close() }()

	// If unauthorized and we have a refresh token, refresh once and retry
	if resp.StatusCode == http.StatusUnauthorized && c.refreshToken != "" {
		if err := c.refreshAccessToken(ctx, sent); err != nil {
			return fmt.Errorf("failed to refresh token: %w", err)
		}
		resp.Body.Close()

		req.Header.Set("Authorization", "Bearer "+c.token())
		resp, err = c.httpClient.Do(req)
		if err != nil {
			return fmt.Errorf("failed to execute request after token refresh: %w", err)
		}
	}

	// Handle non-success status codes
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		body, err := io.ReadAll(io.LimitReader(resp.Body, maxErrorBodyBytes))
		if err != nil {
			return fmt.Errorf("request failed with status %d: failed to read response body: %w", resp.StatusCode, err)
		}
		return fmt.Errorf("request failed with status %d: %s", resp.StatusCode, sanitizeLogInput(string(body)))
	}

	// Parse response if result pointer is provided
	if result != nil && resp.StatusCode != http.StatusNoContent {
		if err := json.NewDecoder(resp.Body).Decode(result); err != nil {
			return fmt.Errorf("failed to decode response: %w", err)
		}
	}

	return nil
}

// ClientOption changes a setting of the BaseClient that NewBaseClient builds.
type ClientOption func(*BaseClient)

// WithRefreshToken sets the refresh token used to obtain access tokens. A
// credential file found by NewBaseClient takes precedence over it.
func WithRefreshToken(token string) ClientOption {
	return func(c *BaseClient) {
		c.refreshToken = token
	}
}

// WithCredentialPath sets the directory searched for *.json credential files. It
// must be an absolute path. The default is ~/.lightup/credential.
func WithCredentialPath(path string) ClientOption {
	return func(c *BaseClient) {
		c.credentialPath = path
	}
}

// WithTokenCachePath sets the path to the access token cache file. By default
// each server gets its own file under ~/.lightup, so a cached token is only
// sent to the server that issued it. A path set here is used for any server.
func WithTokenCachePath(path string) ClientOption {
	return func(c *BaseClient) {
		c.tokenCachePath = path
	}
}

// WithBaseURL sets the server URL, for example https://app.example.com. It must
// use https, except for loopback hosts. A cluster ID or a credential file can
// override it.
func WithBaseURL(url string) ClientOption {
	return func(c *BaseClient) {
		c.baseURL = url
	}
}

// WithClusterID sets the cluster ID, which gives the server URL
// https://app.{clusterID}.lightup.ai and overrides WithBaseURL. When it is empty,
// NewBaseClient reads LIGHTUP_CLUSTER_ID.
func WithClusterID(clusterID string) ClientOption {
	return func(c *BaseClient) {
		c.clusterID = clusterID
	}
}

// WithTimeout sets the time limit for one HTTP attempt. Retries each get
// their own limit. Zero or less keeps DefaultTimeout.
func WithTimeout(timeout time.Duration) ClientOption {
	return func(c *BaseClient) {
		c.timeout = timeout
	}
}

// WithAPIVersion sets the API version used by most services, for example "v1". The default is DefaultAPIVersion. Health, incidents and users always use v0.
func WithAPIVersion(apiVersion string) ClientOption {
	return func(c *BaseClient) {
		c.apiVersion = apiVersion
	}
}

// NewBaseClient builds a BaseClient from the given options.
// It looks for credentials in the *.json files of the credential directory, then
// in the file named by LIGHTCTL_CREDENTIAL_PATH, then in the options; without a
// credential file it also reads LIGHTUP_REFRESH_TOKEN. It returns an error when
// no refresh token is found or the cluster ID or base URL is invalid. It makes no
// network request.
func NewBaseClient(opts ...ClientOption) (*BaseClient, error) {
	retryClient := retryablehttp.NewClient()
	retryClient.RetryMax = DefaultRetryMax
	retryClient.RetryWaitMin = DefaultRetryWaitMin
	retryClient.RetryWaitMax = DefaultRetryWaitMax
	retryClient.Logger = nil // the default logger writes every request to stderr

	homeDir, err := os.UserHomeDir()
	if err != nil {
		return nil, fmt.Errorf("failed to get user home directory: %w", err)
	}

	c := &BaseClient{
		httpClient:     retryClient,
		apiVersion:     DefaultAPIVersion,
		baseURL:        DefaultBaseURL,
		credentialPath: filepath.Join(homeDir, ".lightup", "credential"),
		timeout:        DefaultTimeout,
	}

	// Apply options
	for _, opt := range opts {
		opt(c)
	}

	// TODO: handle proper flow of clusterID and baseURL
	// TODO: Prefer baseURL if provided
	// TODO: If baseURL is provided, try to extract clusterID from it
	if c.clusterID == "" {
		envClusterID := os.Getenv("LIGHTUP_CLUSTER_ID")

		if envClusterID != "" {
			c.clusterID = envClusterID
		}
	}

	if c.timeout <= 0 {
		c.timeout = DefaultTimeout
	}
	retryClient.HTTPClient.Timeout = c.timeout

	if c.clusterID != "" && !clusterIDPattern.MatchString(c.clusterID) {
		return nil, fmt.Errorf("invalid cluster ID %q: use letters, digits and hyphens only", sanitizeLogInput(c.clusterID))
	}

	// Dynamically construct baseURL if clusterID is provided
	if c.clusterID != "" {
		c.baseURL = fmt.Sprintf("https://app.%s.lightup.ai", c.clusterID)
	}

	// If still missing, error out
	// if c.clusterID == "" {
	// 	return nil, fmt.Errorf("No credential file found and no cluster_id provided via options or environment variable")
	// }

	// Try to resolve apiVersion from baseURL if not set explicitly
	if c.apiVersion == "" && c.baseURL != "" {
		// Example: https://app.trial.lightup.ai/api/v1
		parts := strings.Split(c.baseURL, "/")
		for i, part := range parts {
			if part == "api" && i+1 < len(parts) {
				c.apiVersion = parts[i+1]
				break
			}
		}
		if c.apiVersion == "" {
			c.apiVersion = DefaultAPIVersion
		}
	}

	// Load credentials
	credErr := c.loadCredentials()
	if credErr != nil {
		// If credential file is missing, use input params if provided
		// clusterID is already set from options
		// refreshToken: look for environment variable or option
		if c.refreshToken == "" {
			envRefresh := os.Getenv("LIGHTUP_REFRESH_TOKEN")

			if envRefresh != "" {
				c.refreshToken = envRefresh
			}
		}
		// If still missing, error out
		if c.refreshToken == "" {
			return nil, fmt.Errorf("no credential file found and no refresh token provided via options or environment variable")
		}
	}

	baseURL, err := validateBaseURL(c.baseURL)
	if err != nil {
		return nil, err
	}
	c.baseURL = baseURL

	// Cache tokens per server, so a token is never sent to another host
	if c.tokenCachePath == "" {
		c.tokenCachePath = defaultTokenCachePath(homeDir, c.baseURL)
	}

	// Use the cached token unless one was given with WithAccessToken
	if c.accessToken == "" {
		c.accessToken = c.getCachedToken()
	}

	return c, nil
}

// loadCredentials loads the credentials from the first .json file in credentials folder
func (c *BaseClient) loadCredentials() error {
	if !filepath.IsAbs(c.credentialPath) {
		return fmt.Errorf("credential path must be absolute")
	}

	// 1. Try home/.lightup/credential/*.json
	files, err := filepath.Glob(filepath.Join(c.credentialPath, "*.json"))
	if err != nil {
		return fmt.Errorf("failed to search for credentials files: %w", err)
	}
	var credFile string
	if len(files) > 0 {
		credFile = files[0]
	} else {
		// 2. Fallback to environment variable LIGHTCTL_CREDENTIAL_PATH
		envPath := os.Getenv("LIGHTCTL_CREDENTIAL_PATH")
		if envPath != "" {
			if !filepath.IsAbs(envPath) {
				return fmt.Errorf("LIGHTCTL_CREDENTIAL_PATH must be an absolute path")
			}
			credFile = envPath
		}
	}

	if credFile != "" {
		data, err := os.ReadFile(credFile)
		if err != nil {
			return fmt.Errorf("failed to read credentials file: %w", err)
		}
		var creds Credentials
		if err := json.Unmarshal(data, &creds); err != nil {
			return fmt.Errorf("failed to parse credentials: %w", err)
		}
		c.refreshToken = creds.Data.Refresh
		if creds.Data.Server != "" {
			c.baseURL = creds.Data.Server
		}
		return nil
	}

	// 3. Fallback to input params: baseURL + refreshToken
	if c.baseURL != "" && c.refreshToken != "" {
		return nil
	}

	// 4. Fallback to input params: clusterID + refreshToken
	if c.clusterID != "" && c.refreshToken != "" {
		c.baseURL = fmt.Sprintf("https://app.%s.lightup.ai", c.clusterID)
		return nil
	}

	return fmt.Errorf("no credentials found: no .json file, no env path, no input params")
}

// getCachedToken retrieves the cached access token
func (c *BaseClient) getCachedToken() string {
	if !filepath.IsAbs(c.tokenCachePath) {
		return ""
	}
	data, err := os.ReadFile(c.tokenCachePath)
	if err != nil {
		return ""
	}
	return string(data)
}

// setCachedToken saves the access token to cache
func (c *BaseClient) setCachedToken(token string) error {
	if !filepath.IsAbs(c.tokenCachePath) {
		return fmt.Errorf("token cache path must be absolute")
	}
	dir := filepath.Dir(c.tokenCachePath)
	if err := os.MkdirAll(dir, 0700); err != nil {
		return fmt.Errorf("failed to create token cache directory: %w", err)
	}
	return os.WriteFile(c.tokenCachePath, []byte(token), 0600)
}

// WithAccessToken sets the access token to start with. The client still
// refreshes it from the refresh token when the server answers 401.
func WithAccessToken(token string) ClientOption {
	return func(c *BaseClient) {
		c.accessToken = token
	}
}

// validateBaseURL checks that raw is an https URL with a host, and returns it
// without a trailing slash. Plain http is allowed only for loopback hosts, which
// local test servers use.
func validateBaseURL(raw string) (string, error) {
	u, err := url.Parse(raw)
	if err != nil || u.Host == "" {
		return "", fmt.Errorf("invalid base URL %q", sanitizeLogInput(raw))
	}
	if u.User != nil || u.RawQuery != "" || u.Fragment != "" {
		return "", fmt.Errorf("base URL must not contain user info, a query or a fragment")
	}
	switch u.Scheme {
	case "https":
	case "http":
		if !isLoopback(u.Hostname()) {
			return "", fmt.Errorf("base URL must use https, got %q", sanitizeLogInput(raw))
		}
	default:
		return "", fmt.Errorf("base URL must use https, got %q", sanitizeLogInput(raw))
	}
	return strings.TrimRight(u.String(), "/"), nil
}

// isLoopback reports whether host is localhost or a loopback IP address.
func isLoopback(host string) bool {
	if strings.EqualFold(host, "localhost") {
		return true
	}
	ip := net.ParseIP(host)
	return ip != nil && ip.IsLoopback()
}

// defaultTokenCachePath returns a cache file for baseURL under ~/.lightup.
func defaultTokenCachePath(homeDir, baseURL string) string {
	sum := sha256.Sum256([]byte(baseURL))
	return filepath.Join(homeDir, ".lightup", ".access-token-cache-"+hex.EncodeToString(sum[:8]))
}
