package accounting

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"reflect"
	"testing"
	"time"

	"github.com/shopspring/decimal"
)

func TestListPayments(t *testing.T) {
	want := []Payment{{ID: "payment-1", Amount: decimal.NewFromInt(0), ExchangeRate: decimal.NewFromInt(0), BaseAmount: decimal.NewFromInt(0)}}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			t.Errorf("method = %q, want GET", r.Method)
		}
		if r.URL.EscapedPath() != "/api/v1/tenants/tenant%2Fone/payments" {
			t.Errorf("path = %q", r.URL.EscapedPath())
		}
		if r.URL.Query().Get("status") != "posted & paid" || r.URL.Query().Get("limit") != "10" {
			t.Errorf("query = %q", r.URL.RawQuery)
		}
		if got := r.Header.Get("Authorization"); got != "Bearer secret" {
			t.Errorf("Authorization = %q", got)
		}
		json.NewEncoder(w).Encode(want)
	}))
	defer server.Close()

	client, err := NewClient(ClientOptions{BaseURL: server.URL, BearerToken: "secret"})
	if err != nil {
		t.Fatal(err)
	}
	got, err := client.ListPayments(context.Background(), "tenant/one", url.Values{"status": {"posted & paid"}, "limit": {"10"}})
	if err != nil {
		t.Fatal(err)
	}
	if !equalJSON(got.Items, want) {
		t.Fatalf("payments = %#v, want %#v", got.Items, want)
	}
}

func TestGetPayment(t *testing.T) {
	want := Payment{ID: "payment/1", Amount: decimal.NewFromInt(0), ExchangeRate: decimal.NewFromInt(0), BaseAmount: decimal.NewFromInt(0)}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || r.URL.EscapedPath() != "/api/v1/tenants/tenant%2Fone/payments/payment%2F1" {
			t.Errorf("request = %s %s", r.Method, r.URL.EscapedPath())
		}
		json.NewEncoder(w).Encode(want)
	}))
	defer server.Close()

	client, err := NewClient(ClientOptions{BaseURL: server.URL, BearerToken: "secret"})
	if err != nil {
		t.Fatal(err)
	}
	got, err := client.GetPayment(context.Background(), "tenant/one", "payment/1")
	if err != nil {
		t.Fatal(err)
	}
	if got == nil || !equalJSON(*got, want) {
		t.Fatalf("payment = %#v, want %#v", got, want)
	}
}

func TestCreatePayment(t *testing.T) {
	request := CreatePaymentRequest{PaymentType: "RECEIVED", Amount: decimal.RequireFromString("12.5"), Currency: "CAD"}
	want := Payment{ID: "payment-1", Amount: decimal.RequireFromString("12.5"), ExchangeRate: decimal.NewFromInt(0), BaseAmount: decimal.NewFromInt(0)}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.EscapedPath() != "/api/v1/tenants/tenant%2Fone/payments" {
			t.Errorf("request = %s %s", r.Method, r.URL.EscapedPath())
		}
		if got := r.Header.Get("Authorization"); got != "Bearer secret" {
			t.Errorf("Authorization = %q", got)
		}
		var got CreatePaymentRequest
		if err := json.NewDecoder(r.Body).Decode(&got); err != nil {
			t.Fatal(err)
		}
		if !equalJSON(got, request) {
			t.Errorf("body = %#v, want %#v", got, request)
		}
		w.WriteHeader(http.StatusCreated)
		json.NewEncoder(w).Encode(want)
	}))
	defer server.Close()

	client, err := NewClient(ClientOptions{BaseURL: server.URL, BearerToken: "secret"})
	if err != nil {
		t.Fatal(err)
	}
	got, err := client.CreatePayment(context.Background(), "tenant/one", request)
	if err != nil {
		t.Fatal(err)
	}
	if got == nil || !equalJSON(*got, want) {
		t.Fatalf("payment = %#v, want %#v", got, want)
	}
}

func TestPaymentClientPropagatesErrors(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, `{"message":"payment denied"}`, http.StatusForbidden)
	}))
	defer server.Close()

	client, err := NewClient(ClientOptions{BaseURL: server.URL, BearerToken: "secret"})
	if err != nil {
		t.Fatal(err)
	}
	_, err = client.GetPayment(context.Background(), "tenant", "payment")
	var httpErr *HTTPError
	if !errors.As(err, &httpErr) || httpErr.StatusCode != http.StatusForbidden {
		t.Fatalf("error = %#v, want HTTPError status 403", err)
	}
}

func TestListPaymentsPropagatesDecodeErrors(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("not json"))
	}))
	defer server.Close()

	client, err := NewClient(ClientOptions{BaseURL: server.URL, BearerToken: "secret"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := client.ListPayments(context.Background(), "tenant", nil); err == nil {
		t.Fatal("ListPayments() error = nil")
	}
}

const paymentFixture = `{"id":"p1","tenant_id":"t1","payment_number":"PAY-1","payment_type":"RECEIVED","contact_id":"c1","payment_date":"2026-10-18T00:00:00Z","amount":"122","currency":"EUR","exchange_rate":"1","base_amount":"122","payment_method":"BANK","bank_account":"EE00","reference":"R","notes":"n","allocations":[{"id":"al1","tenant_id":"t1","payment_id":"p1","invoice_id":"i1","amount":"122","created_at":"2026-10-18T01:00:00Z"}],"journal_entry_id":"je1","reversal_of_payment_id":"p0","reversed_by_payment_id":"p2","reversed_at":"2026-10-20T00:00:00Z","reversed_by":"u2","reversal_reason":"dup","created_at":"2026-10-18T01:00:00Z","created_by":"u1"}`

func TestPaymentFixture(t *testing.T) {
	var p Payment
	if err := json.Unmarshal([]byte(paymentFixture), &p); err != nil {
		t.Fatal(err)
	}
	if len(p.Allocations) != 1 {
		t.Fatalf("allocations = %d", len(p.Allocations))
	}
	a := p.Allocations[0]
	for k, v := range map[string][2]string{
		"ID": {p.ID, "p1"}, "TenantID": {p.TenantID, "t1"}, "PaymentNumber": {p.PaymentNumber, "PAY-1"},
		"PaymentType": {p.PaymentType, "RECEIVED"}, "ContactID": {*p.ContactID, "c1"},
		"PaymentDate": {p.PaymentDate.Format(time.RFC3339), "2026-10-18T00:00:00Z"},
		"Amount":      {p.Amount.String(), "122"}, "Currency": {p.Currency, "EUR"}, "ExchangeRate": {p.ExchangeRate.String(), "1"},
		"BaseAmount": {p.BaseAmount.String(), "122"}, "PaymentMethod": {p.PaymentMethod, "BANK"}, "BankAccount": {p.BankAccount, "EE00"},
		"Reference": {p.Reference, "R"}, "Notes": {p.Notes, "n"}, "JournalEntryID": {*p.JournalEntryID, "je1"},
		"ReversalOfPaymentID": {*p.ReversalOfPaymentID, "p0"}, "ReversedByPaymentID": {*p.ReversedByPaymentID, "p2"},
		"ReversedAt": {p.ReversedAt.Format(time.RFC3339), "2026-10-20T00:00:00Z"}, "ReversedBy": {*p.ReversedBy, "u2"},
		"ReversalReason": {p.ReversalReason, "dup"}, "CreatedAt": {p.CreatedAt.Format(time.RFC3339), "2026-10-18T01:00:00Z"},
		"CreatedBy": {p.CreatedBy, "u1"},
		"a.ID":      {a.ID, "al1"}, "a.TenantID": {a.TenantID, "t1"}, "a.PaymentID": {a.PaymentID, "p1"},
		"a.InvoiceID": {a.InvoiceID, "i1"}, "a.Amount": {a.Amount.String(), "122"},
		"a.CreatedAt": {a.CreatedAt.Format(time.RFC3339), "2026-10-18T01:00:00Z"},
	} {
		if v[0] != v[1] {
			t.Errorf("%s = %q, want %q", k, v[0], v[1])
		}
	}
}

func TestPaymentRoundTrip(t *testing.T) {
	var p Payment
	if err := json.Unmarshal([]byte(paymentFixture), &p); err != nil {
		t.Fatal(err)
	}
	out, err := json.Marshal(p)
	if err != nil {
		t.Fatal(err)
	}
	var a, b map[string]any
	json.Unmarshal([]byte(paymentFixture), &a)
	json.Unmarshal(out, &b)
	if !reflect.DeepEqual(a, b) {
		t.Fatalf("round trip = %s", out)
	}
}
