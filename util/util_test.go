package util

import (
	"net/http"
	"strings"
	"testing"
)

func TestNewLightupError(t *testing.T) {
	err := NewLightupError("test error")
	if err.Error() != "test error" {
		t.Errorf("NewLightupError() = %v, want %v", err.Error(), "test error")
	}
}

func TestNewCliPrinter(t *testing.T) {
	printer := NewCliPrinter(true)
	if !printer.useJSONFormat {
		t.Error("NewCliPrinter(true) should use JSON format")
	}

	printer = NewCliPrinter(false)
	if printer.useJSONFormat {
		t.Error("NewCliPrinter(false) should not use JSON format")
	}
}

func TestCliPrinterPrint(t *testing.T) {
	tests := []struct {
		name       string
		useJSON    bool
		obj        interface{}
		shouldFail bool
	}{
		{
			name:    "JSON format",
			useJSON: true,
			obj:     map[string]string{"key": "value"},
		},
		{
			name:    "YAML format",
			useJSON: false,
			obj:     map[string]string{"key": "value"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			printer := NewCliPrinter(tt.useJSON)
			err := printer.Print(tt.obj)
			if err != nil && !tt.shouldFail {
				t.Errorf("Print() error = %v", err)
			}
		})
	}
}

func TestIsRetryableError(t *testing.T) {
	tests := []struct {
		statusCode int
		expected   bool
	}{
		{http.StatusTooManyRequests, true},
		{http.StatusInternalServerError, true},
		{http.StatusBadGateway, true},
		{http.StatusServiceUnavailable, true},
		{http.StatusGatewayTimeout, true},
		{http.StatusOK, false},
		{http.StatusNotFound, false},
		{http.StatusBadRequest, false},
	}

	for _, tt := range tests {
		resp := &http.Response{StatusCode: tt.statusCode}
		result := IsRetryableError(resp)
		if result != tt.expected {
			t.Errorf("IsRetryableError(%d) = %v, want %v", tt.statusCode, result, tt.expected)
		}
	}
}

func TestCheckResponse(t *testing.T) {
	tests := []struct {
		name       string
		statusCode int
		body       string
		wantErr    bool
	}{
		{
			name:       "success",
			statusCode: http.StatusOK,
			wantErr:    false,
		},
		{
			name:       "client error",
			statusCode: http.StatusBadRequest,
			body:       `{"error":{"code":"bad_request","message":"Invalid input"}}`,
			wantErr:    true,
		},
		{
			name:       "server error",
			statusCode: http.StatusInternalServerError,
			body:       "invalid json",
			wantErr:    true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			resp := &http.Response{
				StatusCode: tt.statusCode,
				Body:       http.NoBody,
			}
			if tt.body != "" {
				resp.Body = &mockReadCloser{strings.NewReader(tt.body)}
			}

			err := CheckResponse(resp)
			if (err != nil) != tt.wantErr {
				t.Errorf("CheckResponse() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

type mockReadCloser struct {
	*strings.Reader
}

func (m *mockReadCloser) Close() error {
	return nil
}
