# sdk-linchpin — Linchpin Plugin SDK for Go

Small, stdlib-only helpers for a Linchpin plugin HTTP runtime and its calls back to the host API.

## Install

```sh
go get github.com/lawyerlabs/sdk-linchpin
```

```go
import accounting "github.com/lawyerlabs/sdk-linchpin"
```

## Minimal runtime

Register paths that match the handlers declared in `plugin.yaml`, then serve the router:

```go
package main

import (
    "context"
    "log"
    "net/http"
    "os"

    accounting "github.com/lawyerlabs/sdk-linchpin"
)

func main() {
    router := accounting.NewRouter()

    if err := router.HandleHook("/hooks/invoice-created", func(ctx context.Context, payload accounting.HookPayload) error {
        log.Printf("received %s", payload.Event.Type)
        return nil
    }); err != nil {
        log.Fatal(err)
    }

    if err := router.HandleRoute(http.MethodGet, "/reports/summary", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        runtime, _ := accounting.RuntimeContextFromContext(r.Context())
        _, _ = w.Write([]byte("tenant: " + runtime.TenantID))
    })); err != nil {
        log.Fatal(err)
    }

    // The host assigns a loopback address to package runtimes.
    log.Fatal(http.ListenAndServe(os.Getenv("OPEN_ACCOUNTING_RUNTIME_ADDR"), router.Handler()))
}
```

`HandleHook` accepts POST hook payloads shaped as `{plugin_id, plugin_name, handler, event}`. A successful hook returns `204 No Content`; malformed payloads and handler errors become HTTP error responses.

`HandleRoute` registers an exact method and path. It accepts `http.Handler`, `http.HandlerFunc`, or `accounting.RouteHandler`.

`NewRouter` reads the required `OPEN_ACCOUNTING_RUNTIME_SECRET` environment variable. Requests without `Authorization: Bearer <secret>` receive `401 Unauthorized`; use `NewRouterWithSecret` only when the host supplies the secret through another process boundary or in tests. The secret is compared in constant time and is never returned in responses.

## Health

Every router handles `GET /__open_accounting/health` automatically and returns:

```json
{"status":"ok"}
```

Other methods return `405 Method Not Allowed`. Health path is reserved and cannot be registered as a hook or custom route.

## Host API client

Host API access is loopback-only and requires an explicit bearer token:

```go
client, err := accounting.NewClient(accounting.ClientOptions{
    BaseURL:     "http://127.0.0.1:8081",
    BearerToken: os.Getenv("OPEN_ACCOUNTING_TOKEN"),
})
if err != nil {
    log.Fatal(err)
}

contact, err := client.GetContact(ctx, tenantID, contactID)
```

`Client` provides list, get, and create methods for contacts, invoices, and payments. List methods accept `url.Values` for host-supported filters. Non-2xx responses return `*accounting.HTTPError`.

## Permissions and security

SDK does not grant or bypass permissions. Host enforces tenant access and permissions granted to plugin. Bearer token must be host-issued, scoped, and granted required resource actions. Keep it secret; do not log, embed, or send it outside loopback host API. `NewClient` rejects non-loopback base URLs.

Host supplies route metadata through these headers, exposed to custom handlers through `RuntimeContextFromContext`:

- `X-Open-Accounting-Plugin-ID`
- `X-Open-Accounting-Tenant-ID`
- `X-Open-Accounting-Route-Path`
- `X-Open-Accounting-Route-Method`

Hook payload also contains plugin and event metadata. Do not treat forwarded headers or payload fields as authorization outside host-managed runtime.

## Limitations

- Runtime handlers are exact paths; no path parameters or wildcard routing.
- `plugin.yaml` parsing and validation remain host/plugin-author responsibility.
- Client supports only loopback HTTP(S), JSON, and current contacts/invoices/payments list/get/create operations.
- SDK does not manage tokens, permissions, retries, pagination, webhooks, or runtime lifecycle.
