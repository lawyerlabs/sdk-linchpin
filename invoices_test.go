package accounting

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"reflect"
	"testing"
	"time"

	"github.com/shopspring/decimal"
)

func invoiceTestClient(t *testing.T, handler http.HandlerFunc) *Client {
	t.Helper()
	server := httptest.NewServer(handler)
	t.Cleanup(server.Close)
	client, err := NewClient(ClientOptions{BaseURL: server.URL, BearerToken: "secret"})
	if err != nil {
		t.Fatal(err)
	}
	return client
}

func TestListInvoices(t *testing.T) {
	want := []Invoice{{ID: "invoice-1", Subtotal: decimal.NewFromInt(0), VATAmount: decimal.NewFromInt(0), Total: decimal.NewFromInt(0), AmountPaid: decimal.NewFromInt(0)}}
	client := invoiceTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			t.Errorf("method = %q, want GET", r.Method)
		}
		if got, want := r.URL.EscapedPath(), "/api/v1/tenants/tenant%2Fone/invoices"; got != want {
			t.Errorf("path = %q, want %q", got, want)
		}
		if got, want := r.URL.RawQuery, "limit=10&status=DRAFT"; got != want {
			t.Errorf("query = %q, want %q", got, want)
		}
		if got := r.Header.Get("Authorization"); got != "Bearer secret" {
			t.Errorf("Authorization = %q", got)
		}
		json.NewEncoder(w).Encode(want)
	})

	got, err := client.ListInvoices(context.Background(), "tenant/one", url.Values{"status": {"DRAFT"}, "limit": {"10"}})
	if err != nil {
		t.Fatal(err)
	}
	if !equalJSON(got.Items, want) {
		t.Fatalf("invoices = %#v, want %#v", got.Items, want)
	}
}

func TestGetInvoice(t *testing.T) {
	want := Invoice{ID: "invoice/1", Subtotal: decimal.NewFromInt(0), VATAmount: decimal.NewFromInt(0), Total: decimal.NewFromInt(0), AmountPaid: decimal.NewFromInt(0)}
	client := invoiceTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || r.URL.EscapedPath() != "/api/v1/tenants/tenant%2Fone/invoices/invoice%2F1" {
			t.Errorf("request = %s %s", r.Method, r.URL.EscapedPath())
		}
		if got := r.Header.Get("Authorization"); got != "Bearer secret" {
			t.Errorf("Authorization = %q", got)
		}
		json.NewEncoder(w).Encode(want)
	})

	got, err := client.GetInvoice(context.Background(), "tenant/one", "invoice/1")
	if err != nil {
		t.Fatal(err)
	}
	if !equalJSON(got, &want) {
		t.Fatalf("invoice = %#v, want %#v", got, &want)
	}
}

func TestCreateInvoice(t *testing.T) {
	var request CreateInvoiceRequest
	if err := json.Unmarshal([]byte(`{"invoice_type":"SALES","contact_id":"contact-1","currency":"CAD"}`), &request); err != nil {
		t.Fatal(err)
	}
	want := Invoice{ID: "invoice-1", Subtotal: decimal.NewFromInt(0), VATAmount: decimal.NewFromInt(0), Total: decimal.NewFromInt(0), AmountPaid: decimal.NewFromInt(0)}
	client := invoiceTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.EscapedPath() != "/api/v1/tenants/tenant%2Fone/invoices" {
			t.Errorf("request = %s %s", r.Method, r.URL.EscapedPath())
		}
		if got := r.Header.Get("Authorization"); got != "Bearer secret" {
			t.Errorf("Authorization = %q", got)
		}
		if got := r.Header.Get("Content-Type"); got != "application/json" {
			t.Errorf("Content-Type = %q", got)
		}
		body, err := io.ReadAll(r.Body)
		if err != nil {
			t.Fatal(err)
		}
		var got, expected map[string]any
		if err := json.Unmarshal(body, &got); err != nil {
			t.Fatal(err)
		}
		expectedBody, _ := json.Marshal(request)
		json.Unmarshal(expectedBody, &expected)
		if !equalJSON(got, expected) {
			t.Errorf("body = %s, want %s", body, expectedBody)
		}
		w.WriteHeader(http.StatusCreated)
		json.NewEncoder(w).Encode(want)
	})

	got, err := client.CreateInvoice(context.Background(), "tenant/one", request)
	if err != nil {
		t.Fatal(err)
	}
	if !equalJSON(got, &want) {
		t.Fatalf("invoice = %#v, want %#v", got, &want)
	}
}

func TestInvoiceClientDecodesHostError(t *testing.T) {
	client := invoiceTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusForbidden)
		io.WriteString(w, `{"error":"invoice access denied"}`)
	})

	_, err := client.GetInvoice(context.Background(), "tenant-1", "invoice-1")
	var httpErr *HTTPError
	if !errors.As(err, &httpErr) {
		t.Fatalf("error = %T %v, want *HTTPError", err, err)
	}
	if httpErr.StatusCode != http.StatusForbidden || httpErr.Message != "invoice access denied" {
		t.Fatalf("HTTPError = %#v", httpErr)
	}
}

const invoiceFixture = `{"id":"i1","tenant_id":"t1","invoice_number":"INV-1","invoice_type":"SALES","contact_id":"c1","issue_date":"2026-10-18T00:00:00Z","due_date":"2026-11-17T00:00:00Z","currency":"EUR","exchange_rate":"1","subtotal":"100","vat_amount":"22","total":"122","base_subtotal":"100","base_vat_amount":"22","base_total":"122","amount_paid":"10","status":"PARTIALLY_PAID","reference":"PO-9","notes":"n","lines":[{"id":"l1","tenant_id":"t1","invoice_id":"i1","line_number":1,"description":"Work","quantity":"2","unit":"h","unit_price":"50","discount_percent":"0","vat_rate":"22","vat_treatment":"STANDARD","line_subtotal":"100","line_vat":"22","line_total":"122","account_id":"a1","product_id":"p1","tax_code_id":"tc1"}],"journal_entry_id":"je1","einvoice_sent_at":"2026-10-19T01:02:03Z","einvoice_id":"ei1","created_at":"2026-10-18T01:00:00Z","created_by":"u1","updated_at":"2026-10-18T02:00:00Z"}`

func TestInvoiceFixture(t *testing.T) {
	var inv Invoice
	if err := json.Unmarshal([]byte(invoiceFixture), &inv); err != nil {
		t.Fatal(err)
	}
	strs := map[string][2]string{
		"ID": {inv.ID, "i1"}, "TenantID": {inv.TenantID, "t1"}, "InvoiceNumber": {inv.InvoiceNumber, "INV-1"},
		"InvoiceType": {inv.InvoiceType, "SALES"}, "ContactID": {inv.ContactID, "c1"}, "Currency": {inv.Currency, "EUR"},
		"ExchangeRate": {inv.ExchangeRate.String(), "1"}, "Subtotal": {inv.Subtotal.String(), "100"},
		"VATAmount": {inv.VATAmount.String(), "22"}, "Total": {inv.Total.String(), "122"},
		"BaseSubtotal": {inv.BaseSubtotal.String(), "100"}, "BaseVATAmount": {inv.BaseVATAmount.String(), "22"},
		"BaseTotal": {inv.BaseTotal.String(), "122"}, "AmountPaid": {inv.AmountPaid.String(), "10"},
		"Status": {inv.Status, "PARTIALLY_PAID"}, "Reference": {inv.Reference, "PO-9"}, "Notes": {inv.Notes, "n"},
		"JournalEntryID": {*inv.JournalEntryID, "je1"}, "EInvoiceID": {*inv.EInvoiceID, "ei1"}, "CreatedBy": {inv.CreatedBy, "u1"},
		"IssueDate":      {inv.IssueDate.Format(time.RFC3339), "2026-10-18T00:00:00Z"},
		"DueDate":        {inv.DueDate.Format(time.RFC3339), "2026-11-17T00:00:00Z"},
		"EInvoiceSentAt": {inv.EInvoiceSentAt.Format(time.RFC3339), "2026-10-19T01:02:03Z"},
		"CreatedAt":      {inv.CreatedAt.Format(time.RFC3339), "2026-10-18T01:00:00Z"},
		"UpdatedAt":      {inv.UpdatedAt.Format(time.RFC3339), "2026-10-18T02:00:00Z"},
	}
	if len(inv.Lines) != 1 || inv.Contact != nil {
		t.Fatalf("lines=%d contact=%v", len(inv.Lines), inv.Contact)
	}
	l := inv.Lines[0]
	for k, v := range map[string][2]string{
		"l.ID": {l.ID, "l1"}, "l.TenantID": {l.TenantID, "t1"}, "l.InvoiceID": {l.InvoiceID, "i1"},
		"l.LineNumber": {fmt.Sprint(l.LineNumber), "1"}, "l.Description": {l.Description, "Work"},
		"l.Quantity": {l.Quantity.String(), "2"}, "l.Unit": {l.Unit, "h"}, "l.UnitPrice": {l.UnitPrice.String(), "50"},
		"l.DiscountPercent": {l.DiscountPercent.String(), "0"}, "l.VATRate": {l.VATRate.String(), "22"},
		"l.VATTreatment": {l.VATTreatment, "STANDARD"}, "l.LineSubtotal": {l.LineSubtotal.String(), "100"},
		"l.LineVAT": {l.LineVAT.String(), "22"}, "l.LineTotal": {l.LineTotal.String(), "122"},
		"l.AccountID": {*l.AccountID, "a1"}, "l.ProductID": {*l.ProductID, "p1"}, "l.TaxCodeID": {*l.TaxCodeID, "tc1"},
	} {
		strs[k] = v
	}
	for k, v := range strs {
		if v[0] != v[1] {
			t.Errorf("%s = %q, want %q", k, v[0], v[1])
		}
	}
}

func TestInvoiceRoundTrip(t *testing.T) {
	var inv Invoice
	if err := json.Unmarshal([]byte(invoiceFixture), &inv); err != nil {
		t.Fatal(err)
	}
	out, err := json.Marshal(inv)
	if err != nil {
		t.Fatal(err)
	}
	var a, b map[string]any
	json.Unmarshal([]byte(invoiceFixture), &a)
	json.Unmarshal(out, &b)
	if !reflect.DeepEqual(a, b) {
		t.Fatalf("round trip = %s", out)
	}
}
