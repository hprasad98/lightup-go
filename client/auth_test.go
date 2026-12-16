package client

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

// tokenServer serves /api/v1/token/refresh/ and accepts only the token it last
// issued on every other path.
type tokenServer struct {
	*httptest.Server
	refreshes  atomic.Int32
	mu         sync.Mutex
	valid      string
	issue      string
	refreshDly time.Duration
	stop       chan struct{}
}

func newTokenServer(t *testing.T, valid, issue string) *tokenServer {
	t.Helper()
	ts := &tokenServer{valid: valid, issue: issue, stop: make(chan struct{})}
	ts.Server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/api/v1/token/refresh/" {
			ts.refreshes.Add(1)
			select {
			case <-time.After(ts.refreshDly):
			case <-r.Context().Done():
				return
			case <-ts.stop:
				return
			}
			ts.mu.Lock()
			ts.valid = ts.issue
			ts.mu.Unlock()
			_, _ = w.Write([]byte(`{"access":"` + ts.issue + `"}`))
			return
		}
		ts.mu.Lock()
		ok := r.Header.Get("Authorization") == "Bearer "+ts.valid
		ts.mu.Unlock()
		if !ok {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		_, _ = w.Write([]byte(`{}`))
	}))
	t.Cleanup(ts.Close)
	t.Cleanup(func() { close(ts.stop) }) // runs first, so Close does not wait on a slow refresh
	return ts
}

func newAuthTestClient(t *testing.T, baseURL string, opts ...ClientOption) *BaseClient {
	t.Helper()
	opts = append([]ClientOption{
		WithBaseURL(baseURL),
		WithRefreshToken("REDACTED_TOKEN"),
		WithTokenCachePath(filepath.Join(t.TempDir(), "token-cache")),
	}, opts...)
	c, err := NewBaseClient(opts...)
	if err != nil {
		t.Fatalf("NewBaseClient() error = %v", err)
	}
	return c
}

func TestRefreshOn401(t *testing.T) {
	isolateCredentials(t)
	ts := newTokenServer(t, "fresh", "fresh")
	c := newAuthTestClient(t, ts.URL, WithAccessToken("expired"))

	if err := c.doRequest(context.Background(), http.MethodGet, "/workspaces/", nil, nil); err != nil {
		t.Fatalf("doRequest() error = %v", err)
	}
	if got := ts.refreshes.Load(); got != 1 {
		t.Errorf("refreshes = %d, want 1", got)
	}
	if got := c.token(); got != "fresh" {
		t.Errorf("token = %q, want fresh", got)
	}
	cached, err := os.ReadFile(c.tokenCachePath)
	if err != nil || string(cached) != "fresh" {
		t.Errorf("cached token = %q, %v; want fresh", cached, err)
	}
}

func TestConcurrent401sRefreshOnce(t *testing.T) {
	isolateCredentials(t)
	ts := newTokenServer(t, "fresh", "fresh")
	ts.refreshDly = 50 * time.Millisecond
	c := newAuthTestClient(t, ts.URL, WithAccessToken("expired"))

	const n = 10
	var wg sync.WaitGroup
	errs := make(chan error, n)
	for range n {
		wg.Add(1)
		go func() {
			defer wg.Done()
			errs <- c.doRequest(context.Background(), http.MethodGet, "/workspaces/", nil, nil)
		}()
	}
	wg.Wait()
	close(errs)
	for err := range errs {
		if err != nil {
			t.Errorf("doRequest() error = %v", err)
		}
	}
	if got := ts.refreshes.Load(); got != 1 {
		t.Errorf("refreshes = %d, want 1", got)
	}
}

func TestRefreshHonoursContext(t *testing.T) {
	isolateCredentials(t)
	ts := newTokenServer(t, "fresh", "fresh")
	ts.refreshDly = 10 * time.Second
	c := newAuthTestClient(t, ts.URL, WithAccessToken("expired"))

	ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
	defer cancel()
	start := time.Now()
	err := c.doRequest(ctx, http.MethodGet, "/workspaces/", nil, nil)
	if err == nil {
		t.Fatal("doRequest() error = nil, want a context error")
	}
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Errorf("doRequest() error = %v, want context.DeadlineExceeded", err)
	}
	if elapsed := time.Since(start); elapsed > 5*time.Second {
		t.Errorf("doRequest() took %v, want it to stop when the context ends", elapsed)
	}
}

func TestTokenCacheIsPerServer(t *testing.T) {
	isolateCredentials(t)
	home, err := os.UserHomeDir()
	if err != nil {
		t.Fatal(err)
	}
	a := defaultTokenCachePath(home, "https://a.example.com")
	b := defaultTokenCachePath(home, "https://b.example.com")
	if a == b {
		t.Fatalf("cache paths for different servers are equal: %s", a)
	}
	if err := os.MkdirAll(filepath.Dir(a), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(a, []byte("token-for-a"), 0o600); err != nil {
		t.Fatal(err)
	}

	ca, err := NewBaseClient(WithBaseURL("https://a.example.com/"), WithRefreshToken("REDACTED_TOKEN"))
	if err != nil {
		t.Fatal(err)
	}
	if got := ca.token(); got != "token-for-a" {
		t.Errorf("server a token = %q, want token-for-a", got)
	}
	cb, err := NewBaseClient(WithBaseURL("https://b.example.com"), WithRefreshToken("REDACTED_TOKEN"))
	if err != nil {
		t.Fatal(err)
	}
	if got := cb.token(); got != "" {
		t.Errorf("server b token = %q, want none", got)
	}
}

func TestValidateBaseURL(t *testing.T) {
	tests := []struct {
		in      string
		want    string
		wantErr bool
	}{
		{in: "https://app.example.com", want: "https://app.example.com"},
		{in: "https://app.example.com/", want: "https://app.example.com"},
		{in: "http://127.0.0.1:8080", want: "http://127.0.0.1:8080"},
		{in: "http://localhost:8080", want: "http://localhost:8080"},
		{in: "http://[::1]:8080", want: "http://[::1]:8080"},
		{in: "http://app.example.com", wantErr: true},
		{in: "ftp://app.example.com", wantErr: true},
		{in: "app.example.com", wantErr: true},
		{in: "", wantErr: true},
		{in: "https://user:pass@app.example.com", wantErr: true},
		{in: "https://app.example.com?x=1", wantErr: true},
		{in: "https://app.example.com\r\nX-Evil: 1", wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.in, func(t *testing.T) {
			got, err := validateBaseURL(tt.in)
			if (err != nil) != tt.wantErr {
				t.Fatalf("validateBaseURL() error = %v, wantErr %v", err, tt.wantErr)
			}
			if got != tt.want {
				t.Errorf("validateBaseURL() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestNewBaseClientRejectsBadClusterID(t *testing.T) {
	for _, id := range []string{"evil.com/x", "a b", "-trial", "trial-", "x@y"} {
		t.Run(id, func(t *testing.T) {
			isolateCredentials(t)
			if _, err := NewBaseClient(WithClusterID(id), WithRefreshToken("REDACTED_TOKEN")); err == nil {
				t.Errorf("NewBaseClient(WithClusterID(%q)) error = nil, want error", id)
			}
		})
	}
	isolateCredentials(t)
	c, err := NewBaseClient(WithClusterID("trial"), WithRefreshToken("REDACTED_TOKEN"))
	if err != nil {
		t.Fatalf("NewBaseClient(WithClusterID(trial)) error = %v", err)
	}
	if c.baseURL != "https://app.trial.lightup.ai" {
		t.Errorf("baseURL = %q", c.baseURL)
	}
}

func TestCredentialPathFromEnvMustBeAbsolute(t *testing.T) {
	isolateCredentials(t)
	t.Setenv("LIGHTCTL_CREDENTIAL_PATH", filepath.Join("relative", "cred.json"))
	c := &BaseClient{credentialPath: t.TempDir()}
	if err := c.loadCredentials(); err == nil || !strings.Contains(err.Error(), "absolute") {
		t.Errorf("loadCredentials() error = %v, want an absolute-path error", err)
	}
}

func TestCredentialFileServerIsValidated(t *testing.T) {
	isolateCredentials(t)
	dir := t.TempDir()
	cred := `{"data":{"refresh":"REDACTED_TOKEN","server":"http://app.example.com"}}`
	if err := os.WriteFile(filepath.Join(dir, "cred.json"), []byte(cred), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := NewBaseClient(WithCredentialPath(dir)); err == nil {
		t.Error("NewBaseClient() error = nil, want an https error for the credential file server")
	}
}

func TestErrorBodyIsCapped(t *testing.T) {
	isolateCredentials(t)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusBadRequest)
		_, _ = w.Write([]byte(strings.Repeat("x", 1<<20)))
	}))
	t.Cleanup(srv.Close)
	c := newAuthTestClient(t, srv.URL, WithAccessToken("REDACTED_TOKEN"))

	err := c.doRequest(context.Background(), http.MethodGet, "/workspaces/", nil, nil)
	if err == nil {
		t.Fatal("doRequest() error = nil, want a status error")
	}
	if len(err.Error()) > maxErrorBodyBytes+200 {
		t.Errorf("error length = %d, want at most about %d", len(err.Error()), maxErrorBodyBytes)
	}
}

func TestHTTPClientDefaults(t *testing.T) {
	isolateCredentials(t)
	c := newAuthTestClient(t, "https://app.example.com")
	if c.httpClient.HTTPClient.Timeout != DefaultTimeout {
		t.Errorf("timeout = %v, want %v", c.httpClient.HTTPClient.Timeout, DefaultTimeout)
	}
	if c.httpClient.Logger != nil {
		t.Errorf("logger = %v, want nil", c.httpClient.Logger)
	}
	c = newAuthTestClient(t, "https://app.example.com", WithTimeout(5*time.Second))
	if c.httpClient.HTTPClient.Timeout != 5*time.Second {
		t.Errorf("timeout = %v, want 5s", c.httpClient.HTTPClient.Timeout)
	}
}
