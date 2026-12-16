package client

import (
	"context"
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

func TestNewBaseClient(t *testing.T) {
	tests := []struct {
		name    string
		opts    []ClientOption
		wantErr bool
	}{
		{
			name:    "no credentials",
			opts:    nil,
			wantErr: true,
		},
		{
			name:    "base URL without token",
			opts:    []ClientOption{WithBaseURL("https://test.com")},
			wantErr: true,
		},
		{
			name:    "with refresh token",
			opts:    []ClientOption{WithRefreshToken("test-refresh-token")},
			wantErr: false,
		},
		{
			name:    "with base URL and refresh token",
			opts:    []ClientOption{WithBaseURL("https://test.com"), WithRefreshToken("test-refresh-token")},
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			isolateCredentials(t)
			_, err := NewBaseClient(tt.opts...)
			if (err != nil) != tt.wantErr {
				t.Errorf("NewBaseClient() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestDoRequestValidation(t *testing.T) {
	client := &BaseClient{}

	tests := []struct {
		name    string
		ctx     context.Context
		method  string
		path    string
		wantErr bool
	}{
		{
			name:    "nil context",
			ctx:     nil,
			method:  "GET",
			path:    "/test",
			wantErr: true,
		},
		{
			name:    "empty method",
			ctx:     context.Background(),
			method:  "",
			path:    "/test",
			wantErr: true,
		},
		{
			name:    "empty path",
			ctx:     context.Background(),
			method:  "GET",
			path:    "",
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := client.doRequest(tt.ctx, tt.method, tt.path, nil, nil)
			if (err != nil) != tt.wantErr {
				t.Errorf("doRequest() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestSanitizeLogInput(t *testing.T) {
	tests := []struct {
		input    string
		expected string
	}{
		{"hello\nworld", "hello world"},
		{"test\r\ndata", "test  data"},
		{"normal text", "normal text"},
	}

	for _, tt := range tests {
		result := sanitizeLogInput(tt.input)
		if result != tt.expected {
			t.Errorf("sanitizeLogInput(%q) = %q, want %q", tt.input, result, tt.expected)
		}
	}
}

func TestNewBaseClientRefreshTokenFromEnv(t *testing.T) {
	isolateCredentials(t)
	t.Setenv("LIGHTUP_REFRESH_TOKEN", "test-refresh-token")

	c, err := NewBaseClient()
	if err != nil {
		t.Fatalf("NewBaseClient() error = %v", err)
	}
	if c.refreshToken != "test-refresh-token" {
		t.Errorf("refreshToken = %q, want %q", c.refreshToken, "test-refresh-token")
	}
}
