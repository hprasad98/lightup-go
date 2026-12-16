package lightup

import "fmt"

// Predefined error types following Go standards for common API scenarios.
// These errors provide consistent error handling across the SDK.
var (
	// ErrInvalidCredentials is returned when authentication credentials are invalid or expired.
	// This typically occurs when the API token is malformed, expired, or revoked.
	ErrInvalidCredentials = fmt.Errorf("invalid credentials")

	// ErrUnauthorized is returned when the request lacks proper authorization.
	// This occurs when the user doesn't have permission to access the requested resource.
	ErrUnauthorized = fmt.Errorf("unauthorized")

	// ErrNotFound is returned when a requested resource cannot be found.
	// This includes workspaces, metrics, monitors, or other entities that don't exist.
	ErrNotFound = fmt.Errorf("resource not found")

	// ErrRateLimited is returned when the API rate limit has been exceeded.
	// Clients should implement exponential backoff when encountering this error.
	ErrRateLimited = fmt.Errorf("rate limit exceeded")

	// ErrServerError is returned when the Lightup API encounters an internal error.
	// These errors are typically temporary and requests can be retried.
	ErrServerError = fmt.Errorf("server error")
)

// APIError represents a structured error response from the Lightup API.
// It provides detailed information about what went wrong, including HTTP status codes,
// human-readable messages, and machine-readable error codes for programmatic handling.
type APIError struct {
	StatusCode int    // HTTP status code (e.g., 400, 401, 404, 500)
	Message    string // Human-readable error message from the API
	Code       string // Machine-readable error code for programmatic handling
}

// Error implements the error interface, providing a formatted error message.
// The message includes the HTTP status code, human-readable message, and error code
// for comprehensive error reporting and debugging.
//
// Returns:
//   - string: A formatted error message containing all error details
func (e *APIError) Error() string {
	return fmt.Sprintf("API error %d: %s (code: %s)", e.StatusCode, e.Message, e.Code)
}

// IsRetryable determines whether the API error represents a temporary condition
// that can be resolved by retrying the request. This includes server errors (5xx)
// and rate limiting (429) responses.
//
// Returns:
//   - bool: true if the error condition is temporary and the request can be retried
//
// Retryable conditions:
//   - HTTP 5xx: Server errors (temporary server issues)
//   - HTTP 429: Rate limit exceeded (temporary throttling)
func (e *APIError) IsRetryable() bool {
	return e.StatusCode >= 500 || e.StatusCode == 429
}
