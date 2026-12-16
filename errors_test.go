package lightup

import (
	"testing"
)

func TestAPIError_Error(t *testing.T) {
	err := &APIError{
		StatusCode: 400,
		Message:    "Bad Request",
		Code:       "bad_request",
	}

	expected := "API error 400: Bad Request (code: bad_request)"
	if err.Error() != expected {
		t.Errorf("Error() = %v, want %v", err.Error(), expected)
	}
}

func TestAPIError_IsRetryable(t *testing.T) {
	tests := []struct {
		statusCode int
		expected   bool
	}{
		{500, true},
		{502, true},
		{429, true},
		{400, false},
		{404, false},
	}

	for _, tt := range tests {
		err := &APIError{StatusCode: tt.statusCode}
		result := err.IsRetryable()
		if result != tt.expected {
			t.Errorf("IsRetryable() for status %d = %v, want %v",
				tt.statusCode, result, tt.expected)
		}
	}
}
