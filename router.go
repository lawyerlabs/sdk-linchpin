package accounting

import (
	"bytes"
	"context"
	"crypto/subtle"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"strings"
	"sync"
)

// RouteHandler handles a custom route and may return an error to produce a 500 response.
type RouteHandler func(context.Context, http.ResponseWriter, *http.Request) error

type Router struct {
	mu     sync.RWMutex
	hooks  map[string]func(context.Context, HookPayload) error
	routes map[string]map[string]http.Handler
	secret string
}

// NewRouter creates an authenticated runtime router using RuntimeSecretEnv.
func NewRouter() *Router {
	return NewRouterWithSecret(strings.TrimSpace(os.Getenv(RuntimeSecretEnv)))
}

// NewRouterWithSecret creates an authenticated runtime router. It is useful for
// tests and for hosts that provide the secret through another process boundary.
func NewRouterWithSecret(secret string) *Router {
	return &Router{hooks: make(map[string]func(context.Context, HookPayload) error), routes: make(map[string]map[string]http.Handler), secret: secret}
}

func (r *Router) HandleHook(path string, handler func(context.Context, HookPayload) error) error {
	path, err := normalizePath(path)
	if err != nil {
		return err
	}
	if handler == nil {
		return errors.New("handler is required")
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, exists := r.hooks[path]; exists || len(r.routes[path]) != 0 {
		return fmt.Errorf("handler already registered for %s", path)
	}
	r.hooks[path] = handler
	return nil
}

func (r *Router) HandleRoute(method, path string, handler any) error {
	method = strings.ToUpper(strings.TrimSpace(method))
	if method == "" {
		return errors.New("method is required")
	}
	path, err := normalizePath(path)
	if err != nil {
		return err
	}
	if handler == nil {
		return errors.New("handler is required")
	}
	var h http.Handler
	switch typed := handler.(type) {
	case RouteHandler:
		h = routeHTTPHandler(typed)
	case func(context.Context, http.ResponseWriter, *http.Request) error:
		h = routeHTTPHandler(typed)
	case http.Handler:
		h = typed
	default:
		return fmt.Errorf("unsupported route handler type %T", handler)
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, exists := r.hooks[path]; exists {
		return fmt.Errorf("handler already registered for %s", path)
	}
	if r.routes[path] == nil {
		r.routes[path] = make(map[string]http.Handler)
	}
	if _, exists := r.routes[path][method]; exists {
		return fmt.Errorf("handler already registered for %s %s", method, path)
	}
	r.routes[path][method] = h
	return nil
}

func routeHTTPHandler(handler func(context.Context, http.ResponseWriter, *http.Request) error) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		rec := newBufferedResponse(w)
		if err := handler(req.Context(), rec, req); err != nil {
			http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
			return
		}
		rec.commit()
	})
}

type bufferedResponse struct {
	target http.ResponseWriter
	header http.Header
	body   bytes.Buffer
	status int
}

func newBufferedResponse(target http.ResponseWriter) *bufferedResponse {
	return &bufferedResponse{target: target, header: make(http.Header)}
}
func (r *bufferedResponse) Header() http.Header { return r.header }
func (r *bufferedResponse) WriteHeader(status int) {
	if r.status == 0 {
		r.status = status
	}
}
func (r *bufferedResponse) Write(body []byte) (int, error) {
	if r.status == 0 {
		r.status = http.StatusOK
	}
	return r.body.Write(body)
}
func (r *bufferedResponse) commit() {
	for key, values := range r.header {
		r.target.Header()[key] = values
	}
	if r.status != 0 {
		r.target.WriteHeader(r.status)
	}
	_, _ = r.target.Write(r.body.Bytes())
}

func normalizePath(path string) (string, error) {
	path = strings.TrimSpace(path)
	if path == "" {
		return "", errors.New("path is required")
	}
	if !strings.HasPrefix(path, "/") {
		path = "/" + path
	}
	parsed, err := url.ParseRequestURI(path)
	if err != nil || parsed.Path != path || parsed.RawQuery != "" {
		return "", fmt.Errorf("invalid handler path %q", path)
	}
	if path == RuntimeHealthPath {
		return "", fmt.Errorf("path %s is reserved", path)
	}
	return path, nil
}

func (r *Router) Handler() http.Handler { return r }

func RuntimeContextFromContext(ctx context.Context) (RuntimeContext, bool) {
	value, ok := ctx.Value(runtimeContextKey{}).(RuntimeContext)
	return value, ok
}

func (r *Router) ServeHTTP(w http.ResponseWriter, req *http.Request) {
	if !r.authorized(req) {
		http.Error(w, http.StatusText(http.StatusUnauthorized), http.StatusUnauthorized)
		return
	}
	path := strings.TrimSpace(req.URL.Path)
	if path == RuntimeHealthPath {
		if req.Method != http.MethodGet {
			w.Header().Set("Allow", http.MethodGet)
			http.Error(w, http.StatusText(http.StatusMethodNotAllowed), http.StatusMethodNotAllowed)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
		return
	}
	r.mu.RLock()
	hook, hasHook := r.hooks[path]
	routes := r.routes[path]
	route := routes[strings.ToUpper(strings.TrimSpace(req.Method))]
	r.mu.RUnlock()
	if hasHook {
		if req.Method != http.MethodPost {
			w.Header().Set("Allow", http.MethodPost)
			http.Error(w, http.StatusText(http.StatusMethodNotAllowed), http.StatusMethodNotAllowed)
			return
		}
		payload, err := DecodeHookRequest(req)
		if err != nil {
			http.Error(w, http.StatusText(http.StatusBadRequest), http.StatusBadRequest)
			return
		}
		if err := hook(req.Context(), payload); err != nil {
			http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
			return
		}
		w.WriteHeader(http.StatusNoContent)
		return
	}
	if len(routes) == 0 {
		http.NotFound(w, req)
		return
	}
	if route == nil {
		w.Header().Set("Allow", allowedMethods(routes))
		http.Error(w, http.StatusText(http.StatusMethodNotAllowed), http.StatusMethodNotAllowed)
		return
	}
	runtimeContext := RuntimeContext{
		PluginID:    req.Header.Get(HeaderPluginID),
		TenantID:    req.Header.Get(HeaderTenantID),
		RoutePath:   req.Header.Get(HeaderRoutePath),
		RouteMethod: strings.ToUpper(strings.TrimSpace(req.Header.Get(HeaderRouteMethod))),
	}
	req = req.WithContext(context.WithValue(req.Context(), runtimeContextKey{}, runtimeContext))
	route.ServeHTTP(w, req)
}

func (r *Router) authorized(req *http.Request) bool {
	const prefix = "Bearer "
	value := req.Header.Get("Authorization")
	if !strings.HasPrefix(value, prefix) || r.secret == "" {
		return false
	}
	token := strings.TrimSpace(strings.TrimPrefix(value, prefix))
	return len(token) == len(r.secret) && subtle.ConstantTimeCompare([]byte(token), []byte(r.secret)) == 1
}

func allowedMethods(routes map[string]http.Handler) string {
	methods := make([]string, 0, len(routes))
	for method := range routes {
		methods = append(methods, method)
	}
	return strings.Join(methods, ", ")
}
