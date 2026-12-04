package accounting

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestNewClientRejectsUnsafeBaseURLs(t *testing.T) {
	tests := []string{
		"", "not a url", "https://example.com", "http://192.168.1.2",
		"http://localhost:8080?x=1", "http://localhost:8080/#x",
		"http://user:pass@localhost:8080", "ftp://localhost",
	}
	for _, baseURL := range tests {
		t.Run(baseURL, func(t *testing.T) {
			if _, err := NewClient(ClientOptions{BaseURL: baseURL, BearerToken: "token"}); err == nil {
				t.Fatal("NewClient() error = nil")
			}
		})
	}
}

func TestNewClientAcceptsLoopbackHostsAndSetsDefaults(t *testing.T) {
	for _, baseURL := range []string{"http://localhost:8080", "https://127.12.34.56:8080", "http://[::1]:8080"} {
		client, err := NewClient(ClientOptions{BaseURL: baseURL, BearerToken: "token"})
		if err != nil {
			t.Fatalf("NewClient(%q): %v", baseURL, err)
		}
		if client.httpClient.Timeout != 10*time.Second {
			t.Fatalf("timeout = %v, want 10s", client.httpClient.Timeout)
		}
	}
}

func TestClientGetSetsHeadersEscapesTenantPathAndDecodesJSON(t *testing.T) {
	var gotPath string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotPath = r.URL.EscapedPath()
		if got := r.Header.Get("Authorization"); got != "Bearer secret" {
			t.Errorf("Authorization = %q", got)
		}
		if got := r.Header.Get("Accept"); got != "application/json" {
			t.Errorf("Accept = %q", got)
		}
		if got := r.Header.Get("Content-Type"); got != "application/json" {
			t.Errorf("Content-Type = %q", got)
		}
		w.Header().Set("Content-Type", "application/json")
		io.WriteString(w, `{"name":"Ada"}`)
	}))
	defer server.Close()

	client, err := NewClient(ClientOptions{BaseURL: server.URL, BearerToken: "secret", HTTPClient: server.Client()})
	if err != nil {
		t.Fatal(err)
	}
	var result struct {
		Name string `json:"name"`
	}
	if err := client.get(context.Background(), tenantPath("tenant/one", "contacts", "contact two"), &result); err != nil {
		t.Fatal(err)
	}
	if gotPath != "/api/v1/tenants/tenant%2Fone/contacts/contact%20two" {
		t.Fatalf("path = %q", gotPath)
	}
	if result.Name != "Ada" {
		t.Fatalf("result = %#v", result)
	}
}

func TestClientPostEncodesJSON(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		if string(body) != `{"name":"Ada"}`+"\n" {
			t.Errorf("body = %q", body)
		}
		w.WriteHeader(http.StatusCreated)
		io.WriteString(w, `{"id":"1"}`)
	}))
	defer server.Close()
	client, _ := NewClient(ClientOptions{BaseURL: server.URL, BearerToken: "secret", HTTPClient: server.Client()})

	var result struct {
		ID string `json:"id"`
	}
	if err := client.post(context.Background(), tenantPath("t", "contacts"), struct {
		Name string `json:"name"`
	}{"Ada"}, &result); err != nil {
		t.Fatal(err)
	}
	if result.ID != "1" {
		t.Fatalf("result = %#v", result)
	}
}

func TestClientPreservesRequestContext(t *testing.T) {
	type key struct{}
	transport := roundTripperFunc(func(r *http.Request) (*http.Response, error) {
		if r.Context().Value(key{}) != "value" {
			t.Error("request context value missing")
		}
		return &http.Response{
			StatusCode: http.StatusNoContent,
			Status:     "204 No Content",
			Body:       io.NopCloser(strings.NewReader("")),
			Header:     make(http.Header),
		}, nil
	})
	client, _ := NewClient(ClientOptions{
		BaseURL:     "http://localhost",
		BearerToken: "secret",
		HTTPClient:  &http.Client{Transport: transport},
	})
	ctx := context.WithValue(context.Background(), key{}, "value")
	if err := client.get(ctx, tenantPath("t", "contacts"), nil); err != nil {
		t.Fatal(err)
	}
}

func TestClientHTTPError(t *testing.T) {
	tests := []struct {
		name, body, wantMessage string
	}{
		{"host JSON", `{"error":"permission denied"}`, "permission denied"},
		{"malformed JSON", `not-json`, "not-json"},
		{"empty body", ``, "HTTP 403 Forbidden"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				w.WriteHeader(http.StatusForbidden)
				io.WriteString(w, tt.body)
			}))
			defer server.Close()
			client, _ := NewClient(ClientOptions{BaseURL: server.URL, BearerToken: "secret", HTTPClient: server.Client()})
			err := client.get(context.Background(), "/x", nil)
			var httpErr *HTTPError
			if !errors.As(err, &httpErr) {
				t.Fatalf("error = %T %v, want *HTTPError", err, err)
			}
			if httpErr.StatusCode != http.StatusForbidden || httpErr.Message != tt.wantMessage || string(httpErr.Body) != tt.body {
				t.Fatalf("HTTPError = %#v", httpErr)
			}
		})
	}
}

func TestClientRejectsMalformedAndOversizedSuccessBodies(t *testing.T) {
	tests := []struct{ name, body string }{
		{"malformed", `{`},
		{"oversized", strings.Repeat("x", maxResponseBody+1)},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { io.WriteString(w, tt.body) }))
			defer server.Close()
			client, _ := NewClient(ClientOptions{BaseURL: server.URL, BearerToken: "secret", HTTPClient: server.Client()})
			var dst any
			if err := client.get(context.Background(), "/x", &dst); err == nil {
				t.Fatal("error = nil")
			}
		})
	}
}

func TestClientRejectsRequestURLOutsideBase(t *testing.T) {
	client, err := NewClient(ClientOptions{BaseURL: "http://localhost", BearerToken: "secret"})
	if err != nil {
		t.Fatal(err)
	}
	for _, path := range []string{"https://example.com/x", "//example.com/x", "relative"} {
		if err := client.get(context.Background(), path, nil); err == nil {
			t.Errorf("get(%q) error = nil", path)
		}
	}
}

func TestPublicJSONHelpers(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPost {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		io.WriteString(w, `{"id":"1"}`)
	}))
	defer server.Close()
	client, _ := NewClient(ClientOptions{BaseURL: server.URL, BearerToken: "secret", HTTPClient: server.Client()})

	got, err := Get[struct {
		ID string `json:"id"`
	}](context.Background(), client, "/x")
	if err != nil || got.ID != "1" {
		t.Fatalf("Get() = %#v, %v", got, err)
	}
	if _, err := Post[struct{}, struct{}](context.Background(), client, "/x", struct{}{}); err != nil {
		t.Fatalf("Post(): %v", err)
	}
}

func TestClientReturnsTransportError(t *testing.T) {
	want := errors.New("transport failed")
	client, err := NewClient(ClientOptions{
		BaseURL:     "http://localhost",
		BearerToken: "secret",
		HTTPClient:  &http.Client{Transport: roundTripperFunc(func(*http.Request) (*http.Response, error) { return nil, want })},
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := client.get(context.Background(), "/x", nil); !errors.Is(err, want) {
		t.Fatalf("error = %v, want wrapped transport error", err)
	}
}

type roundTripperFunc func(*http.Request) (*http.Response, error)

func (f roundTripperFunc) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }
