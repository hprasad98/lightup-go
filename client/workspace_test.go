package client

import (
	"testing"
)

func TestWorkspaceClient_getWorkspacesURL(t *testing.T) {
	client := &WorkspaceClient{}
	url := client.getWorkspacesURL()
	expected := "/workspaces/"
	if url != expected {
		t.Errorf("getWorkspacesURL() = %v, want %v", url, expected)
	}
}

func TestWorkspaceClient_New(t *testing.T) {
	baseClient := &BaseClient{}
	client := NewWorkspaceClient(baseClient)
	if client == nil {
		t.Error("NewWorkspaceClient() returned nil")
		return
	}
	if client.BaseClient != baseClient {
		t.Error("BaseClient not set correctly")
	}
}
