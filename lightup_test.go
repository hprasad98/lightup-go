package lightup

import (
	"testing"
)

// isolateCredentials keeps tests independent of the developer's home directory
// and LIGHTUP_* environment variables.
func isolateCredentials(t *testing.T) {
	t.Helper()
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	t.Setenv("LIGHTCTL_CREDENTIAL_PATH", "")
	t.Setenv("LIGHTUP_CLUSTER_ID", "")
	t.Setenv("LIGHTUP_REFRESH_TOKEN", "")
}

func TestNewClient(t *testing.T) {
	tests := []struct {
		name    string
		opts    []Option
		wantErr bool
	}{
		{
			name:    "no credentials",
			opts:    nil,
			wantErr: true,
		},
		{
			name:    "base URL without token",
			opts:    []Option{WithBaseURL("https://api.example.com")},
			wantErr: true,
		},
		{
			name:    "with refresh token",
			opts:    []Option{WithRefreshToken("test-refresh-token")},
			wantErr: false,
		},
		{
			name:    "with base URL and refresh token",
			opts:    []Option{WithBaseURL("https://api.example.com"), WithRefreshToken("test-refresh-token")},
			wantErr: false,
		},
		{
			name:    "with workspace ID and refresh token",
			opts:    []Option{WithWorkspaceID("test-workspace"), WithRefreshToken("test-refresh-token")},
			wantErr: false,
		},
		{
			name:    "nil option should cause error",
			opts:    []Option{nil},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			isolateCredentials(t)
			_, err := NewClient(tt.opts...)
			if (err != nil) != tt.wantErr {
				t.Errorf("NewClient() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestWithBaseURL(t *testing.T) {
	client := &Client{}
	opt := WithBaseURL("https://api.example.com")
	opt(client)

	if client.baseURL != "https://api.example.com" {
		t.Errorf("WithBaseURL() = %v, want %v", client.baseURL, "https://api.example.com")
	}
}

func TestWithRefreshToken(t *testing.T) {
	client := &Client{}
	opt := WithRefreshToken("test-refresh-token")
	opt(client)

	if client.refreshToken != "test-refresh-token" {
		t.Errorf("WithRefreshToken() = %v, want %v", client.refreshToken, "test-refresh-token")
	}
}

func TestWithWorkspaceID(t *testing.T) {
	client := &Client{}
	opt := WithWorkspaceID("test-workspace")
	opt(client)

	if client.workspaceID != "test-workspace" {
		t.Errorf("WithWorkspaceID() = %v, want %v", client.workspaceID, "test-workspace")
	}
}
