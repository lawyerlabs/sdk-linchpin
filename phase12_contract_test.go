package accounting

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"
)

func TestTypedCapabilitiesAndUnsupportedErrors(t *testing.T) {
	if string(CapabilityAccountRead) != "accounting.account.read" {
		t.Fatal("capability changed")
	}
	var versionErr error = &UnsupportedVersionError{Requested: "v2"}
	var capabilityErr error = &UnsupportedCapabilityError{Capability: "journal.post"}
	if versionErr.Error() == "" || capabilityErr.Error() == "" {
		t.Fatal("typed contract errors must describe failure")
	}
}
func TestRequestMetadataHeaders(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if got := r.Header.Get("Idempotency-Key"); got != "idem-1" {
			t.Errorf("idempotency = %q", got)
		}
		if got := r.Header.Get("X-Request-ID"); got != "req-1" {
			t.Errorf("request ID = %q", got)
		}
		w.WriteHeader(http.StatusNoContent)
	}))
	defer server.Close()
	client, err := NewClient(ClientOptions{BaseURL: server.URL, BearerToken: "token", HTTPClient: server.Client()})
	if err != nil {
		t.Fatal(err)
	}
	ctx := WithRequestMetadata(context.Background(), RequestMetadata{IdempotencyKey: "idem-1", RequestID: "req-1"})
	if err := client.get(ctx, "/api/v1/tenants/tenant-1/accounts", nil); err != nil {
		t.Fatal(err)
	}
}

func TestHTTPErrorPreservesCorrelationAndRetryability(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Request-ID", "req-host-1")
		w.WriteHeader(http.StatusServiceUnavailable)
	}))
	defer server.Close()
	client, err := NewClient(ClientOptions{BaseURL: server.URL, BearerToken: "token", HTTPClient: server.Client()})
	if err != nil {
		t.Fatal(err)
	}
	_, err = Get[Page[Account]](context.Background(), client, "/api/v1/tenants/tenant-1/accounts?limit=20")
	var httpErr *HTTPError
	if !errors.As(err, &httpErr) {
		t.Fatalf("error type = %T", err)
	}
	if httpErr.RequestID != "req-host-1" || !httpErr.Retryable {
		t.Fatalf("correlation/retryability = %#v", httpErr)
	}
}

func TestHTTPErrorAPIError(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusForbidden)
		_, _ = w.Write([]byte(`{"error":"permission denied","message":"account read required","code":"forbidden"}`))
	}))
	defer server.Close()
	client, err := NewClient(ClientOptions{BaseURL: server.URL, BearerToken: "token", HTTPClient: server.Client()})
	if err != nil {
		t.Fatal(err)
	}
	_, err = Get[Page[Account]](context.Background(), client, "/api/v1/tenants/tenant-1/accounts?limit=20")
	var httpErr *HTTPError
	if !errors.As(err, &httpErr) {
		t.Fatalf("error type = %T", err)
	}
	if got := httpErr.APIError(); got.Code != "forbidden" || got.Message != "account read required" {
		t.Fatalf("api error = %#v", got)
	}
}

func TestPageFixturesDecodeAllPhase2ReadShapes(t *testing.T) {
	fixtures := []struct {
		name, body string
		target     any
	}{
		{"accounts", `{"items":[{"id":"account-1","tenant_id":"tenant-1","code":"1000","name":"Cash","account_type":"ASSET","is_active":true,"is_system":false}],"next_cursor":"cursor-2"}`, &Page[Account]{}},
		{"contacts", `{"items":[{"id":"contact-1","tenant_id":"tenant-1","name":"Client","contact_type":"CUSTOMER"}]}`, &Page[Contact]{}},
		{"invoices", `{"items":[{"id":"invoice-1","tenant_id":"tenant-1","invoice_number":"INV-1","lines":[]}]}`, &Page[Invoice]{}},
		{"payments", `{"items":[{"id":"payment-1","tenant_id":"tenant-1","payment_number":"PAY-1"}]}`, &Page[Payment]{}},
		{"bank accounts", `{"items":[{"id":"bank-1","tenant_id":"tenant-1","name":"Operating","account_number":"masked","currency":"EUR","is_active":true}]}`, &Page[BankAccount]{}},
		{"bank transactions", `{"items":[{"id":"transaction-1","tenant_id":"tenant-1","bank_account_id":"bank-1","transaction_date":"2026-01-01","amount":"10.00","currency":"EUR","status":"UNMATCHED","follow_up_status":"NONE","imported_at":"2026-01-01T00:00:00Z"}]}`, &Page[BankTransaction]{}},
		{"reconciliations", `{"items":[{"id":"reconciliation-1","tenant_id":"tenant-1","bank_account_id":"bank-1","statement_date":"2026-01-01","opening_balance":"0.00","closing_balance":"10.00","status":"COMPLETED","created_at":"2026-01-01T00:00:00Z","created_by":"user-1"}]}`, &Page[ReconciliationResult]{}},
	}
	for _, fixture := range fixtures {
		t.Run(fixture.name, func(t *testing.T) {
			if err := json.Unmarshal([]byte(fixture.body), fixture.target); err != nil {
				t.Fatal(err)
			}
			value := reflect.ValueOf(fixture.target).Elem()
			if value.FieldByName("Items").Len() != 1 {
				t.Fatalf("items = %#v", value.Interface())
			}
		})
	}
}

func TestPageFixtureAcceptsLegacyHostArray(t *testing.T) {
	var page Page[Account]
	if err := json.Unmarshal([]byte(`[{"id":"account-1"}]`), &page); err != nil {
		t.Fatal(err)
	}
	if len(page.Items) != 1 || page.NextCursor != "" {
		t.Fatalf("page = %#v", page)
	}
}
