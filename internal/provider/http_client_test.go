package provider

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"codeberg.org/mvdkleijn/forgejo-sdk/forgejo/v4"
)

// recordedRequest captures a request received by the test backend.
type recordedRequest struct {
	Method string
	Path   string
	Body   string
}

// testBackend is a minimal fake Forgejo API that records all requests.
type testBackend struct {
	*httptest.Server

	mu       sync.Mutex
	requests []recordedRequest
}

func newTestBackend(t *testing.T) *testBackend {
	t.Helper()

	b := &testBackend{}
	b.Server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)

		b.mu.Lock()
		b.requests = append(b.requests, recordedRequest{Method: r.Method, Path: r.URL.Path, Body: string(body)})
		b.mu.Unlock()

		w.Header().Set("Content-Type", "application/json")

		switch {
		case r.URL.Path == "/api/v1/version" && r.Method == http.MethodGet:
			_, _ = io.WriteString(w, `{"version":"11.0.0"}`)
		case r.URL.Path == "/api/v1/admin/users/alice/repos" && r.Method == http.MethodPost:
			w.WriteHeader(http.StatusCreated)
			_, _ = io.WriteString(w, `{"id":1,"name":"repo"}`)
		case r.URL.Path == "/api/v1/repos/alice/repo" && (r.Method == http.MethodGet || r.Method == http.MethodPatch):
			_, _ = io.WriteString(w, `{"id":1,"name":"repo","allow_rebase_explicit":true}`)
		case r.URL.Path == "/echo":
			w.WriteHeader(http.StatusOK)
		default:
			w.WriteHeader(http.StatusMethodNotAllowed)
		}
	}))
	t.Cleanup(b.Close)

	return b
}

// received returns all requests matching method and path.
func (b *testBackend) received(method, path string) []recordedRequest {
	b.mu.Lock()
	defer b.mu.Unlock()

	var reqs []recordedRequest
	for _, r := range b.requests {
		if r.Method == method && r.Path == path {
			reqs = append(reqs, r)
		}
	}

	return reqs
}

// newRedirector returns a server redirecting every request to target, using
// the given status code (e.g. mimicking an HTTP to HTTPS redirect).
func newRedirector(t *testing.T, target string, status int) *httptest.Server {
	t.Helper()

	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, target+r.URL.RequestURI(), status)
	}))
	t.Cleanup(s.Close)

	return s
}

func TestCheckRedirect(t *testing.T) {
	cases := []struct {
		name        string
		method      string
		status      int
		wantErr     bool
		wantForward string // method expected to reach the backend; empty if none
	}{
		{name: "GET 301", method: http.MethodGet, status: http.StatusMovedPermanently, wantForward: http.MethodGet},
		{name: "GET 302", method: http.MethodGet, status: http.StatusFound, wantForward: http.MethodGet},
		{name: "POST 301", method: http.MethodPost, status: http.StatusMovedPermanently, wantErr: true},
		{name: "POST 302", method: http.MethodPost, status: http.StatusFound, wantErr: true},
		{name: "POST 303", method: http.MethodPost, status: http.StatusSeeOther, wantErr: true},
		{name: "PATCH 302", method: http.MethodPatch, status: http.StatusFound, wantErr: true},
		{name: "PUT 302", method: http.MethodPut, status: http.StatusFound, wantErr: true},
		{name: "DELETE 302", method: http.MethodDelete, status: http.StatusFound, wantErr: true},
		{name: "POST 307", method: http.MethodPost, status: http.StatusTemporaryRedirect, wantForward: http.MethodPost},
		{name: "PATCH 308", method: http.MethodPatch, status: http.StatusPermanentRedirect, wantForward: http.MethodPatch},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			backend := newTestBackend(t)
			redirector := newRedirector(t, backend.URL, tc.status)

			req, err := http.NewRequest(tc.method, redirector.URL+"/echo", strings.NewReader("payload"))
			if err != nil {
				t.Fatalf("unable to create request: %s", err)
			}

			res, err := newHTTPClient().Do(req)
			if res != nil {
				_ = res.Body.Close()
			}

			if tc.wantErr {
				if err == nil {
					t.Fatalf("expected error, got none")
				}
				for _, want := range []string{
					"'" + tc.method + "' request would be re-sent as 'GET'",
					"(e.g. '" + backend.URL + "')",
				} {
					if !strings.Contains(err.Error(), want) {
						t.Errorf("error %q does not contain %q", err, want)
					}
				}
				if got := len(backend.requests); got != 0 {
					t.Errorf("expected no requests to reach the backend, got %d: %+v", got, backend.requests)
				}

				return
			}

			if err != nil {
				t.Fatalf("unexpected error: %s", err)
			}
			reqs := backend.received(tc.wantForward, "/echo")
			if len(reqs) != 1 {
				t.Fatalf("expected exactly one %s request at backend, got %+v", tc.wantForward, backend.requests)
			}
			if tc.wantForward != http.MethodGet && reqs[0].Body != "payload" {
				t.Errorf("expected body to be preserved, got %q", reqs[0].Body)
			}
		})
	}
}

func TestCheckRedirectLimit(t *testing.T) {
	var s *httptest.Server
	s = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, s.URL+"/loop", http.StatusFound)
	}))
	t.Cleanup(s.Close)

	res, err := newHTTPClient().Get(s.URL)
	if res != nil {
		_ = res.Body.Close()
	}
	if err == nil || !strings.Contains(err.Error(), "stopped after 10 redirects") {
		t.Fatalf("expected redirect limit error, got %v", err)
	}
}

// TestForgejoClientRedirect reproduces issues #187 and #240 end-to-end with
// the Forgejo SDK: a host that redirects (e.g. 'http://codeberg.org' to
// 'https://codeberg.org') via '302 Found'.
func TestForgejoClientRedirect(t *testing.T) {
	f := false
	editOpt := forgejo.EditRepoOption{AllowRebaseMerge: &f}
	createOpt := forgejo.CreateRepoOption{Name: "repo"}

	// Documents the underlying problem with Go's default redirect policy, so
	// this test fails loudly should Go ever change that behavior.
	t.Run("default HTTP client", func(t *testing.T) {
		backend := newTestBackend(t)
		redirector := newRedirector(t, backend.URL, http.StatusFound)

		client, err := forgejo.NewClient(redirector.URL, forgejo.SetToken("secret"))
		if err != nil {
			t.Fatalf("unable to create client: %s", err)
		}

		// Create: POST is re-sent as GET and rejected (#187)
		_, _, err = client.AdminCreateRepo("alice", createOpt)
		if err == nil || !strings.Contains(err.Error(), "405") {
			t.Errorf("expected 405 error, got %v", err)
		}

		// Update: PATCH is re-sent as GET and silently "succeeds" (#240)
		repo, _, err := client.EditRepo("alice", "repo", editOpt)
		if err != nil {
			t.Errorf("expected silent success, got %v", err)
		} else if !repo.AllowRebaseMerge {
			t.Errorf("expected unchanged repository to be returned")
		}

		if n := len(backend.received(http.MethodPost, "/api/v1/admin/users/alice/repos")); n != 0 {
			t.Errorf("expected no POST to reach the backend, got %d", n)
		}
		if n := len(backend.received(http.MethodPatch, "/api/v1/repos/alice/repo")); n != 0 {
			t.Errorf("expected no PATCH to reach the backend, got %d", n)
		}
	})

	t.Run("provider HTTP client", func(t *testing.T) {
		backend := newTestBackend(t)
		redirector := newRedirector(t, backend.URL, http.StatusFound)

		// GET requests (incl. the SDK's server version check) still follow
		client, err := forgejo.NewClient(
			redirector.URL,
			forgejo.SetHTTPClient(newHTTPClient()),
			forgejo.SetToken("secret"),
		)
		if err != nil {
			t.Fatalf("unable to create client: %s", err)
		}
		if n := len(backend.received(http.MethodGet, "/api/v1/version")); n != 1 {
			t.Errorf("expected version check to follow redirect, got %d requests", n)
		}

		wantErr := "set the provider 'host' to the redirect target (e.g. '" + backend.URL + "')"

		_, _, err = client.AdminCreateRepo("alice", createOpt)
		if err == nil || !strings.Contains(err.Error(), wantErr) {
			t.Errorf("expected redirect error on create, got %v", err)
		}

		_, _, err = client.EditRepo("alice", "repo", editOpt)
		if err == nil || !strings.Contains(err.Error(), wantErr) {
			t.Errorf("expected redirect error on update, got %v", err)
		}

		if n := len(backend.received(http.MethodGet, "/api/v1/admin/users/alice/repos")); n != 0 {
			t.Errorf("expected create not to be re-sent as GET, got %d", n)
		}
		if n := len(backend.received(http.MethodGet, "/api/v1/repos/alice/repo")); n != 0 {
			t.Errorf("expected update not to be re-sent as GET, got %d", n)
		}
	})

	t.Run("provider HTTP client without redirect", func(t *testing.T) {
		backend := newTestBackend(t)

		client, err := forgejo.NewClient(
			backend.URL,
			forgejo.SetHTTPClient(newHTTPClient()),
			forgejo.SetToken("secret"),
		)
		if err != nil {
			t.Fatalf("unable to create client: %s", err)
		}

		if _, _, err = client.AdminCreateRepo("alice", createOpt); err != nil {
			t.Errorf("unexpected error on create: %s", err)
		}
		if _, _, err = client.EditRepo("alice", "repo", editOpt); err != nil {
			t.Errorf("unexpected error on update: %s", err)
		}
		if n := len(backend.received(http.MethodPatch, "/api/v1/repos/alice/repo")); n != 1 {
			t.Errorf("expected exactly one PATCH at backend, got %d", n)
		}
	})
}

func TestRedirectBaseURL(t *testing.T) {
	cases := map[string]string{
		"https://codeberg.org/api/v1/repos/alice/repo":       "https://codeberg.org",
		"https://example.org:8443/forgejo/api/v1/user/repos": "https://example.org:8443/forgejo",
		"https://example.org/login":                          "https://example.org",
		"https://user:pass@example.org/api/v1/version":       "https://example.org",
	}

	for in, want := range cases {
		req, err := http.NewRequest(http.MethodGet, in, nil)
		if err != nil {
			t.Fatalf("unable to parse %q: %s", in, err)
		}
		if got := redirectBaseURL(req.URL); got != want {
			t.Errorf("redirectBaseURL(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestIsInsecureHost(t *testing.T) {
	cases := map[string]bool{
		"http://codeberg.org":          true,
		"HTTP://codeberg.org":          true,
		"http://192.168.1.10:3000":     true,
		"http://[2001:db8::1]:3000":    true,
		"https://codeberg.org":         false,
		"http://localhost:3000":        false,
		"http://LOCALHOST":             false,
		"http://forgejo.localhost":     false,
		"http://127.0.0.1:3000":        false,
		"http://127.1.2.3":             false,
		"http://[::1]:3000":            false,
		"codeberg.org":                 false,
		"://invalid":                   false,
		"http://user:pass@example.org": true,
	}

	for in, want := range cases {
		if got := isInsecureHost(in); got != want {
			t.Errorf("isInsecureHost(%q) = %t, want %t", in, got, want)
		}
	}
}

func TestRedactHost(t *testing.T) {
	cases := map[string]string{
		"http://user:pass@example.org": "http://user:xxxxx@example.org",
		"http://example.org":           "http://example.org",
		"://invalid":                   "://invalid",
	}

	for in, want := range cases {
		if got := redactHost(in); got != want {
			t.Errorf("redactHost(%q) = %q, want %q", in, got, want)
		}
	}
}
