package client

import (
	"testing"
)

func TestMonitorClient_New(t *testing.T) {
	baseClient := &BaseClient{}
	client := NewMonitorClient(baseClient)
	if client == nil {
		t.Error("NewMonitorClient() returned nil")
	}
}

func TestMonitorClient_getMonitorsURL(t *testing.T) {
	client := &MonitorClient{}
	url := client.getMonitorsURL("test-workspace")
	expected := "/ws/test-workspace/monitors"
	if url != expected {
		t.Errorf("getMonitorsURL() = %v, want %v", url, expected)
	}
}
