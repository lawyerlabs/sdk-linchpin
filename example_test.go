package accounting_test

import (
	"context"
	"log"
	"net/http"

	accounting "github.com/lawyerlabs/sdk-linchpin"
)

// Example shows a minimal plugin runtime. Paths must also be declared in
// plugin.yaml so the host knows which requests to send to this process.
func Example() {
	router := accounting.NewRouter()

	if err := router.HandleHook("/hooks/invoice-created", func(ctx context.Context, payload accounting.HookPayload) error {
		log.Printf("received %s", payload.Event.Type)
		return nil
	}); err != nil {
		log.Fatal(err)
	}

	if err := router.HandleRoute(http.MethodGet, "/reports/summary", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		runtime, _ := accounting.RuntimeContextFromContext(r.Context())
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		_, _ = w.Write([]byte("tenant: " + runtime.TenantID))
	})); err != nil {
		log.Fatal(err)
	}

	log.Fatal(http.ListenAndServe(":8080", router.Handler()))
}

func ExampleNewClient() {
	client, err := accounting.NewClient(accounting.ClientOptions{
		BaseURL:     "http://127.0.0.1:8081",
		BearerToken: "host-issued-scoped-token",
	})
	if err != nil {
		log.Fatal(err)
	}

	_, _ = client.GetContact(context.Background(), "tenant-id", "contact-id")
}
