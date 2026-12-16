package client

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"sync"
	"testing"
)

// mismatchEnv, when set, runs the cases that are skipped because the library
// differs from the reference client, so a fix can be checked.
const mismatchEnv = "LIGHTUP_TEST_MISMATCHES"

// uid returns a placeholder UUID that differs from the zero UUID only in n.
func uid(n int) string {
	return fmt.Sprintf("00000000-0000-0000-0000-%012d", n)
}

// recordedReq is one request seen by the fake API.
type recordedReq struct {
	method string
	uri    string
	force  bool
	auth   string
	body   string
}

// fakeAPI is an httptest server that records every request and answers from a
// map keyed by "METHOD /path" (the query is ignored for matching).
type fakeAPI struct {
	t       *testing.T
	mu      sync.Mutex
	reqs    []recordedReq
	replies map[string]string
	status  int // when set, every request gets this status
}

// newFakeAPI starts a fake API and returns a client wired to it.
func newFakeAPI(t *testing.T, replies map[string]string, status int) (*BaseClient, *fakeAPI) {
	t.Helper()
	isolateCredentials(t)

	api := &fakeAPI{t: t, replies: replies, status: status}
	srv := httptest.NewServer(api)
	t.Cleanup(srv.Close)

	c, err := NewBaseClient(
		WithBaseURL(srv.URL),
		WithRefreshToken("REDACTED_TOKEN"),
		WithAccessToken("REDACTED_TOKEN"),
		WithTokenCachePath(filepath.Join(t.TempDir(), "token-cache")),
	)
	if err != nil {
		t.Fatalf("NewBaseClient() error = %v", err)
	}
	return c, api
}

func (a *fakeAPI) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	body, _ := io.ReadAll(r.Body)
	a.mu.Lock()
	a.reqs = append(a.reqs, recordedReq{
		method: r.Method,
		uri:    r.RequestURI,
		force:  r.Header.Get("X-Lup-Action-Type") == "force",
		auth:   r.Header.Get("Authorization"),
		body:   string(body),
	})
	a.mu.Unlock()

	w.Header().Set("Content-Type", "application/json")
	if a.status != 0 {
		w.WriteHeader(a.status)
		_, _ = w.Write([]byte(`{"detail":"not found"}`))
		return
	}
	reply, ok := a.replies[r.Method+" "+r.URL.Path]
	if !ok {
		a.t.Errorf("unexpected request %s %s", r.Method, r.RequestURI)
		w.WriteHeader(http.StatusNotFound)
		return
	}
	switch {
	case reply == "":
		w.WriteHeader(http.StatusNoContent)
	case r.Method == http.MethodPost:
		w.WriteHeader(http.StatusCreated)
		_, _ = w.Write([]byte(reply))
	default:
		_, _ = w.Write([]byte(reply))
	}
}

func (a *fakeAPI) requests() []recordedReq {
	a.mu.Lock()
	defer a.mu.Unlock()
	return append([]recordedReq(nil), a.reqs...)
}

// wantReq is one expected request. uri is the path plus query; the query is
// compared as parsed values so parameter order does not matter. An empty body
// means the request must have none.
type wantReq struct {
	method string
	uri    string
	force  bool
	body   string
}

// routeCase is one table entry for runRouteCases.
type routeCase struct {
	name    string
	skip    string            // reason the library differs from the reference client
	replies map[string]string // "METHOD /path" -> response body; "" means 204
	status  int               // when set, every reply has this status
	call    func(ctx context.Context, c *BaseClient) (any, error)
	want    []wantReq // expected requests in order; nil means none are sent
	wantErr string    // substring of the expected error
	check   func(t *testing.T, got any)
}

func runRouteCases(t *testing.T, cases []routeCase) {
	t.Helper()
	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			if tt.skip != "" && os.Getenv(mismatchEnv) == "" {
				t.Skip("mismatch: " + tt.skip + "; see report")
			}
			c, api := newFakeAPI(t, tt.replies, tt.status)
			got, err := tt.call(context.Background(), c)

			switch {
			case tt.wantErr != "" && err == nil:
				t.Errorf("error = nil, want one containing %q", tt.wantErr)
			case tt.wantErr != "" && !strings.Contains(err.Error(), tt.wantErr):
				t.Errorf("error = %q, want it to contain %q", err, tt.wantErr)
			case tt.wantErr == "" && err != nil:
				t.Fatalf("error = %v", err)
			}

			reqs := api.requests()
			if len(reqs) != len(tt.want) {
				t.Fatalf("server saw %d requests %v, want %d", len(reqs), reqs, len(tt.want))
			}
			for i, w := range tt.want {
				assertRequest(t, i, reqs[i], w)
			}
			if tt.check != nil && err == nil {
				tt.check(t, got)
			}
		})
	}
}

func assertRequest(t *testing.T, i int, got recordedReq, want wantReq) {
	t.Helper()
	if got.method != want.method {
		t.Errorf("request %d: method = %s, want %s", i, got.method, want.method)
	}
	gotURL, err := url.ParseRequestURI(got.uri)
	if err != nil {
		t.Fatalf("request %d: bad uri %q: %v", i, got.uri, err)
	}
	wantURL, err := url.ParseRequestURI(want.uri)
	if err != nil {
		t.Fatalf("request %d: bad want uri %q: %v", i, want.uri, err)
	}
	if gotURL.EscapedPath() != wantURL.EscapedPath() {
		t.Errorf("request %d: path = %s, want %s", i, gotURL.EscapedPath(), wantURL.EscapedPath())
	}
	if !reflect.DeepEqual(gotURL.Query(), wantURL.Query()) {
		t.Errorf("request %d: query = %v, want %v", i, gotURL.Query(), wantURL.Query())
	}
	if (gotURL.RawQuery == "") != (wantURL.RawQuery == "") {
		t.Errorf("request %d: uri = %s, want %s", i, got.uri, want.uri)
	}
	if got.force != want.force {
		t.Errorf("request %d: force header = %v, want %v", i, got.force, want.force)
	}
	if got.auth != "Bearer REDACTED_TOKEN" {
		t.Errorf("request %d: Authorization = %q, want bearer token", i, got.auth)
	}
	assertJSONBody(t, i, got.body, want.body)
}

func assertJSONBody(t *testing.T, i int, got, want string) {
	t.Helper()
	if want == "" {
		if got != "" {
			t.Errorf("request %d: body = %s, want none", i, got)
		}
		return
	}
	var g, w any
	if err := json.Unmarshal([]byte(got), &g); err != nil {
		t.Errorf("request %d: body %q is not JSON: %v", i, got, err)
		return
	}
	if err := json.Unmarshal([]byte(want), &w); err != nil {
		t.Fatalf("request %d: bad want body %q: %v", i, want, err)
	}
	if !reflect.DeepEqual(g, w) {
		t.Errorf("request %d: body = %s, want %s", i, got, want)
	}
}
