package accounting

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func authRequest(method, target string, body io.Reader) *http.Request {
	req := httptest.NewRequest(method, target, body)
	req.Header.Set("Authorization", "Bearer test-secret")
	return req
}

func TestRouterHealth(t *testing.T) {
	r := NewRouterWithSecret("test-secret")
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, authRequest(http.MethodGet, "/__open_accounting/health", nil))

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
	if got := rec.Header().Get("Content-Type"); got != "application/json" {
		t.Fatalf("Content-Type = %q, want application/json", got)
	}
	var body map[string]string
	if err := json.NewDecoder(rec.Body).Decode(&body); err != nil {
		t.Fatal(err)
	}
	if body["status"] != "ok" {
		t.Fatalf("body = %#v, want status ok", body)
	}
}

func TestRouterDispatchesHook(t *testing.T) {
	r := NewRouterWithSecret("test-secret")
	called := false
	if err := r.HandleHook("/hooks/invoice", func(_ context.Context, p HookPayload) error {
		called = true
		return nil
	}); err != nil {
		t.Fatal(err)
	}

	body := `{"plugin_id":"plugin-1","plugin_name":"Example","handler":"/hooks/invoice","event":{"type":"invoice.created","tenant_id":"tenant-1"}}`
	rec := httptest.NewRecorder()
	r.Handler().ServeHTTP(rec, authRequest(http.MethodPost, "/hooks/invoice", strings.NewReader(body)))
	if rec.Code != http.StatusNoContent {
		t.Fatalf("status = %d, want 204; body=%s", rec.Code, rec.Body.String())
	}
	if !called {
		t.Fatal("hook handler was not called")
	}
}

func TestRouterRejectsBadHookAndReportsHookFailure(t *testing.T) {
	r := NewRouterWithSecret("test-secret")
	if err := r.HandleHook("/hooks/fail", func(context.Context, HookPayload) error { return errors.New("failed") }); err != nil {
		t.Fatal(err)
	}

	for _, tc := range []struct {
		name string
		body string
		want int
	}{
		{name: "invalid JSON", body: `{`, want: http.StatusBadRequest},
		{name: "handler failure", body: `{"plugin_id":"p","plugin_name":"n","handler":"/hooks/fail","event":{"type":"test","tenant_id":"tenant-1"}}`, want: http.StatusInternalServerError},
	} {
		t.Run(tc.name, func(t *testing.T) {
			rec := httptest.NewRecorder()
			r.ServeHTTP(rec, authRequest(http.MethodPost, "/hooks/fail", strings.NewReader(tc.body)))
			if rec.Code != tc.want {
				t.Fatalf("status = %d, want %d", rec.Code, tc.want)
			}
		})
	}
}

func TestRouterDispatchesCustomRouteWithRuntimeContext(t *testing.T) {
	r := NewRouterWithSecret("test-secret")
	if err := r.HandleRoute(http.MethodPost, "/routes/echo", http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		ctx, ok := RuntimeContextFromContext(req.Context())
		if !ok {
			t.Error("runtime context missing")
		}
		if ctx.PluginID != "plugin-1" || ctx.TenantID != "tenant-1" || ctx.RoutePath != "/invoices/42" || ctx.RouteMethod != "POST" {
			t.Errorf("runtime context = %#v", ctx)
		}
		body, err := io.ReadAll(req.Body)
		if err != nil {
			t.Error(err)
		}
		w.Header().Set("X-Query", req.URL.Query().Get("expand"))
		_, _ = w.Write(body)
	})); err != nil {
		t.Fatal(err)
	}

	req := authRequest(http.MethodPost, "/routes/echo?expand=lines", strings.NewReader("payload"))
	req.Header.Set("X-Open-Accounting-Plugin-ID", "plugin-1")
	req.Header.Set("X-Open-Accounting-Tenant-ID", "tenant-1")
	req.Header.Set("X-Open-Accounting-Route-Path", "/invoices/42")
	req.Header.Set("X-Open-Accounting-Route-Method", "POST")
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK || rec.Body.String() != "payload" || rec.Header().Get("X-Query") != "lines" {
		t.Fatalf("response = status %d body %q query %q", rec.Code, rec.Body.String(), rec.Header().Get("X-Query"))
	}
}

func TestRouterTypedRouteHandler(t *testing.T) {
	r := NewRouterWithSecret("test-secret")
	if err := r.HandleRoute(http.MethodGet, "/routes/typed", RouteHandler(func(ctx context.Context, w http.ResponseWriter, _ *http.Request) error {
		if _, ok := RuntimeContextFromContext(ctx); !ok {
			t.Error("runtime context missing")
		}
		w.WriteHeader(http.StatusAccepted)
		return nil
	})); err != nil {
		t.Fatal(err)
	}
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, authRequest(http.MethodGet, "/routes/typed", nil))
	if rec.Code != http.StatusAccepted {
		t.Fatalf("status = %d, want 202", rec.Code)
	}
}

func TestRouterNotFoundAndMethodNotAllowed(t *testing.T) {
	r := NewRouterWithSecret("test-secret")
	if err := r.HandleRoute(http.MethodGet, "/routes/items", http.HandlerFunc(func(http.ResponseWriter, *http.Request) {})); err != nil {
		t.Fatal(err)
	}

	for _, tc := range []struct {
		method string
		path   string
		want   int
	}{
		{method: http.MethodGet, path: "/missing", want: http.StatusNotFound},
		{method: http.MethodPost, path: "/routes/items", want: http.StatusMethodNotAllowed},
		{method: http.MethodPost, path: "/__open_accounting/health", want: http.StatusMethodNotAllowed},
	} {
		rec := httptest.NewRecorder()
		r.ServeHTTP(rec, authRequest(tc.method, tc.path, nil))
		if rec.Code != tc.want {
			t.Errorf("%s %s: status = %d, want %d", tc.method, tc.path, rec.Code, tc.want)
		}
	}
}

func TestRouterRejectsInvalidAndDuplicateRegistrations(t *testing.T) {
	r := NewRouterWithSecret("test-secret")
	hook := func(context.Context, HookPayload) error { return nil }
	httpHandler := http.HandlerFunc(func(http.ResponseWriter, *http.Request) {})

	if err := r.HandleHook("hooks/no-leading-slash", hook); err != nil {
		t.Fatal(err)
	}
	if err := r.HandleHook("/hooks/x", nil); err == nil {
		t.Error("nil hook accepted")
	}
	if err := r.HandleHook("/__open_accounting/health", hook); err == nil {
		t.Error("reserved health path accepted")
	}
	if err := r.HandleRoute("", "/routes/x", httpHandler); err == nil {
		t.Error("empty method accepted")
	}
	if err := r.HandleRoute(http.MethodGet, "routes/x", httpHandler); err != nil {
		t.Fatal(err)
	}
	if err := r.HandleRoute(http.MethodGet, "/routes/x", nil); err == nil {
		t.Error("nil route handler accepted")
	}
	if err := r.HandleHook("/hooks/duplicate", hook); err != nil {
		t.Fatal(err)
	}
	if err := r.HandleHook("/hooks/duplicate", hook); err == nil {
		t.Error("duplicate hook accepted")
	}
	if err := r.HandleRoute(http.MethodGet, "/routes/duplicate", httpHandler); err != nil {
		t.Fatal(err)
	}
	if err := r.HandleRoute(http.MethodGet, "/routes/duplicate", httpHandler); err == nil {
		t.Error("duplicate route accepted")
	}
}
