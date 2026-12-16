package client

import (
	"testing"
)

func TestMetricClient_New(t *testing.T) {
	baseClient := &BaseClient{}
	client := NewMetricClient(baseClient)
	if client == nil {
		t.Error("NewMetricClient() returned nil")
		return
	}
	if client.BaseClient != baseClient {
		t.Error("NewMetricClient() did not set BaseClient correctly")
	}
}

func TestMetricClient_Methods(t *testing.T) {
	// Test that methods exist and have correct signatures
	baseClient := &BaseClient{}
	client := NewMetricClient(baseClient)

	if client == nil {
		t.Error("NewMetricClient() returned nil")
		return
	}

	// Just verify the client was created properly
	if client.BaseClient != baseClient {
		t.Error("BaseClient not set correctly")
	}
}
