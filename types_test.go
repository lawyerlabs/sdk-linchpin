package accounting

import (
	"context"
	"encoding/json"
	"reflect"
	"testing"

	"github.com/shopspring/decimal"
	"time"
)

func TestHookPayloadWireShape(t *testing.T) {
	when := time.Date(2026, time.October, 18, 12, 34, 56, 0, time.UTC)
	payload := HookPayload{
		PluginID:   "018f5f0c-6d37-7b24-a046-2f1740d7d601",
		PluginName: "example",
		Handler:    "/hooks/invoice",
		Event: Event{
			Type:     "invoice.created",
			TenantID: "018f5f0c-6d37-7b24-a046-2f1740d7d602",
			Data:     json.RawMessage(`{"invoice_id":"invoice-1"}`),
			Time:     when,
		},
	}

	got, err := json.Marshal(payload)
	if err != nil {
		t.Fatal(err)
	}
	want := `{"plugin_id":"018f5f0c-6d37-7b24-a046-2f1740d7d601","plugin_name":"example","handler":"/hooks/invoice","event":{"type":"invoice.created","tenant_id":"018f5f0c-6d37-7b24-a046-2f1740d7d602","data":{"invoice_id":"invoice-1"},"time":"2026-10-18T12:34:56Z"}}`
	if string(got) != want {
		t.Fatalf("JSON = %s, want %s", got, want)
	}
}

func TestContractConstants(t *testing.T) {
	got := []string{
		HeaderPluginID, HeaderPluginName, HeaderEvent, HeaderTenantID,
		HeaderRoutePath, HeaderRouteMethod, RuntimeHealthPath,
	}
	want := []string{
		"X-Open-Accounting-Plugin-ID",
		"X-Open-Accounting-Plugin-Name",
		"X-Open-Accounting-Event",
		"X-Open-Accounting-Tenant-ID",
		"X-Open-Accounting-Route-Path",
		"X-Open-Accounting-Route-Method",
		"/__open_accounting/health",
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("constants = %#v, want %#v", got, want)
	}
}

func TestManifestConfigJSONShape(t *testing.T) {
	value := struct {
		Hooks  []HookConfig  `json:"hooks"`
		Routes []RouteConfig `json:"routes"`
	}{
		Hooks:  []HookConfig{{Event: "invoice.created", Handler: "/hooks/invoice"}},
		Routes: []RouteConfig{{Method: "GET", Path: "/invoices", Handler: "/routes/invoices"}},
	}
	got, err := json.Marshal(value)
	if err != nil {
		t.Fatal(err)
	}
	want := `{"hooks":[{"event":"invoice.created","handler":"/hooks/invoice"}],"routes":[{"method":"GET","path":"/invoices","handler":"/routes/invoices"}]}`
	if string(got) != want {
		t.Fatalf("JSON = %s, want %s", got, want)
	}
}

func TestRuntimeContextRoundTrip(t *testing.T) {
	want := RuntimeContext{PluginID: "plugin-1", TenantID: "tenant-1", RoutePath: "/invoices/1", RouteMethod: "GET"}
	ctx := WithRuntimeContext(context.Background(), want)
	got, ok := RuntimeContextFromContext(ctx)
	if !ok || got != want {
		t.Fatalf("RuntimeContextFromContext() = %#v, %v, want %#v, true", got, ok, want)
	}
}

type routerContextKey struct{}

func TestResourceDTOJSONUsesNumbersAndHostFieldNames(t *testing.T) {
	invoice := CreateInvoiceRequest{
		InvoiceType: "SALES",
		ContactID:   "contact-1",
		IssueDate:   time.Date(2026, time.October, 18, 0, 0, 0, 0, time.UTC),
		DueDate:     time.Date(2026, time.November, 17, 0, 0, 0, 0, time.UTC),
		Currency:    "CAD",
		Lines: []CreateInvoiceLineRequest{{
			Description: "Services",
			Quantity:    decimal.NewFromInt(2),
			UnitPrice:   decimal.RequireFromString("125.50"),
		}},
	}
	got, err := json.Marshal(invoice)
	if err != nil {
		t.Fatal(err)
	}
	var decoded map[string]any
	if err := json.Unmarshal(got, &decoded); err != nil {
		t.Fatal(err)
	}
	if decoded["invoice_type"] != "SALES" || decoded["contact_id"] != "contact-1" {
		t.Fatalf("invoice JSON = %s", got)
	}
	line := decoded["lines"].([]any)[0].(map[string]any)
	if line["quantity"] != "2" || line["unit_price"] != "125.5" {
		t.Fatalf("invoice line JSON = %#v", line)
	}
}

func TestAPIErrorWireShape(t *testing.T) {
	got, err := json.Marshal(APIError{Error: "permission denied"})
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != `{"error":"permission denied"}` {
		t.Fatalf("JSON = %s", got)
	}
}

func equalJSON(a, b any) bool {
	aj, errA := json.Marshal(a)
	bj, errB := json.Marshal(b)
	return errA == nil && errB == nil && string(aj) == string(bj)
}
