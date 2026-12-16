// Package util provides utility functions and types for the Lightup Go SDK.
// It includes error handling, file operations, HTTP response processing,
// and output formatting utilities used throughout the SDK.
package util

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"gopkg.in/yaml.v3"
)

// LightupError represents a custom error type for Lightup SDK operations.
// It provides structured error information with consistent formatting
// across all SDK components.
type LightupError struct {
	Message string // The error message describing what went wrong
}

// Error implements the error interface for LightupError.
// It returns the formatted error message for display and logging.
//
// Returns:
//   - string: The error message
func (e *LightupError) Error() string {
	return e.Message
}

// NewLightupError creates a new LightupError with the specified message.
// This is the preferred way to create custom errors within the SDK.
//
// Parameters:
//   - message: The error message describing the problem
//
// Returns:
//   - *LightupError: A new error instance with the provided message
func NewLightupError(message string) *LightupError {
	return &LightupError{Message: message}
}

// CliPrinter handles formatted output for command-line interfaces.
// It supports both JSON and YAML output formats for displaying
// API responses and data structures in a human-readable way.
type CliPrinter struct {
	useJSONFormat bool // true for JSON output, false for YAML output
}

// NewCliPrinter creates a new CliPrinter with the specified output format.
//
// Parameters:
//   - useJSONFormat: true to output JSON, false to output YAML
//
// Returns:
//   - *CliPrinter: A new printer instance configured for the specified format
func NewCliPrinter(useJSONFormat bool) *CliPrinter {
	return &CliPrinter{useJSONFormat: useJSONFormat}
}

// Print outputs the provided object in the configured format (JSON or YAML).
// The output is formatted with proper indentation for readability.
//
// Parameters:
//   - obj: The object to serialize and print (must be serializable)
//
// Returns:
//   - error: Any error encountered during serialization or output
func (cp *CliPrinter) Print(obj interface{}) error {
	if cp.useJSONFormat {
		data, err := json.MarshalIndent(obj, "", "    ")
		if err != nil {
			return err
		}
		fmt.Println(string(data))
	} else {
		data, err := yaml.Marshal(obj)
		if err != nil {
			return err
		}
		fmt.Print(string(data))
	}
	return nil
}

// FileLoader handles loading and parsing configuration files.
// It supports both JSON and YAML file formats and provides
// a unified interface for reading structured data from files.
type FileLoader struct {
	useJSONFormat bool // true to parse as JSON, false to parse as YAML
}

// NewFileLoader creates a new FileLoader for the specified file format.
//
// Parameters:
//   - useJSONFormat: true to parse JSON files, false to parse YAML files
//
// Returns:
//   - *FileLoader: A new file loader configured for the specified format
func NewFileLoader(useJSONFormat bool) *FileLoader {
	return &FileLoader{useJSONFormat: useJSONFormat}
}

// Load reads and parses a configuration file into a map structure.
// The file must be in the format specified when creating the FileLoader.
//
// Parameters:
//   - filename: Absolute path to the file to load
//
// Returns:
//   - map[string]interface{}: The parsed file content as a map
//   - error: Any error encountered during file reading or parsing
func (fl *FileLoader) Load(filename string) (map[string]interface{}, error) {
	if !filepath.IsAbs(filename) {
		return nil, fmt.Errorf("filename must be absolute path")
	}
	file, err := os.Open(filename)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	data, err := io.ReadAll(file)
	if err != nil {
		return nil, err
	}

	var result map[string]interface{}
	if fl.useJSONFormat {
		err = json.Unmarshal(data, &result)
	} else {
		err = yaml.Unmarshal(data, &result)
	}

	if err != nil {
		return nil, err
	}

	return result, nil
}

// CheckStatusCode verifies that an HTTP response has the expected status code.
// If the status code doesn't match, it returns a detailed error with the response body.
//
// Parameters:
//   - resp: The HTTP response to check
//   - expected: The expected HTTP status code
//
// Returns:
//   - error: A LightupError if the status code doesn't match, nil otherwise
func CheckStatusCode(resp *http.Response, expected int) error {
	if resp.StatusCode != expected {
		body, _ := io.ReadAll(resp.Body)
		sanitizedBody := strings.ReplaceAll(strings.ReplaceAll(string(body), "\n", " "), "\r", " ")
		return NewLightupError(fmt.Sprintf("Status: %d. Expected Status: %d. Error Text: %s",
			resp.StatusCode, expected, sanitizedBody))
	}
	return nil
}

// CheckResponse verifies that an HTTP response indicates success (2xx status code).
// For error responses, it attempts to parse the error details from the response body
// and returns a formatted error message.
//
// Parameters:
//   - resp: The HTTP response to check
//
// Returns:
//   - error: A formatted error if the response indicates failure, nil for success
func CheckResponse(resp *http.Response) error {
	if resp.StatusCode >= 200 && resp.StatusCode < 300 {
		return nil
	}

	var errResp struct {
		Error struct {
			Code    string `json:"code"`
			Message string `json:"message"`
		} `json:"error"`
	}

	if err := json.NewDecoder(resp.Body).Decode(&errResp); err != nil {
		return fmt.Errorf("api error with status code: %d", resp.StatusCode)
	}

	return fmt.Errorf("api error: %s - %s",
		strings.ReplaceAll(strings.ReplaceAll(errResp.Error.Code, "\n", " "), "\r", " "),
		strings.ReplaceAll(strings.ReplaceAll(errResp.Error.Message, "\n", " "), "\r", " "))
}

// IsRetryableError determines whether an HTTP response represents a temporary error
// that should trigger an automatic retry. This includes server errors and rate limiting.
//
// Parameters:
//   - resp: The HTTP response to evaluate
//
// Returns:
//   - bool: true if the error is temporary and the request should be retried
//
// Retryable status codes:
//   - 429: Too Many Requests (rate limiting)
//   - 500: Internal Server Error
//   - 502: Bad Gateway
//   - 503: Service Unavailable
//   - 504: Gateway Timeout
func IsRetryableError(resp *http.Response) bool {
	retryableCodes := map[int]bool{
		http.StatusTooManyRequests:     true,
		http.StatusInternalServerError: true,
		http.StatusBadGateway:          true,
		http.StatusServiceUnavailable:  true,
		http.StatusGatewayTimeout:      true,
	}
	return retryableCodes[resp.StatusCode]
}
