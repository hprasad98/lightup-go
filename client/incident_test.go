package client

import (
	"testing"
)

func TestIncidentClient_New(t *testing.T) {
	baseClient := &BaseClient{}
	client := NewIncidentClient(baseClient)
	if client == nil {
		t.Error("NewIncidentClient() returned nil")
	}
}

func TestStatusToString(t *testing.T) {
	tests := []struct {
		status   IncidentStatus
		expected string
	}{
		{IncidentStatusUnviewed, "unviewed"},
		{IncidentStatusViewed, "viewed"},
		{IncidentStatusRejected, "rejected"},
		{IncidentStatusSubmitted, "submitted"},
		{IncidentStatusClosed, "closed"},
		{IncidentStatus(999), "unknown"},
	}

	for _, tt := range tests {
		result := StatusToString(tt.status)
		if result != tt.expected {
			t.Errorf("StatusToString(%v) = %v, want %v", tt.status, result, tt.expected)
		}
	}
}

func TestStringToStatus(t *testing.T) {
	tests := []struct {
		input     string
		expected  IncidentStatus
		shouldErr bool
	}{
		{"unviewed", IncidentStatusUnviewed, false},
		{"viewed", IncidentStatusViewed, false},
		{"invalid", IncidentStatus(0), true},
	}

	for _, tt := range tests {
		result, err := StringToStatus(tt.input)
		if (err != nil) != tt.shouldErr {
			t.Errorf("StringToStatus(%q) error = %v, wantErr %v", tt.input, err, tt.shouldErr)
		}
		if !tt.shouldErr && result != tt.expected {
			t.Errorf("StringToStatus(%q) = %v, want %v", tt.input, result, tt.expected)
		}
	}
}
