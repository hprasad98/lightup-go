package client

import (
	"testing"
)

func TestDatapointClient_New(t *testing.T) {
	baseClient := &BaseClient{}
	client := NewDatapointClient(baseClient)
	if client == nil {
		t.Error("NewDatapointClient() returned nil")
	}
}

func TestDatapointClient_getMetricDatapointsURL(t *testing.T) {
	client := &DatapointClient{}

	tests := []struct {
		workspace string
		metric    string
		expected  string
	}{
		{"ws1", "metric1", "/ws/ws1/metrics/metric1/datapoints"},
		{"", "metric1", ""},
		{"ws1", "", ""},
	}

	for _, tt := range tests {
		result := client.getMetricDatapointsURL(tt.workspace, tt.metric)
		if result != tt.expected {
			t.Errorf("getMetricDatapointsURL(%q, %q) = %q, want %q",
				tt.workspace, tt.metric, result, tt.expected)
		}
	}
}
