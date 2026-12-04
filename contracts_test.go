package accounting

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestCreateServicesRequireTenantID(t *testing.T) {
	client := &Client{}
	ctx := context.Background()
	if _, err := client.CreateContact(ctx, "", CreateContactRequest{}); err == nil {
		t.Fatal("CreateContact accepted empty tenant ID")
	}
	if _, err := client.CreateInvoice(ctx, "", CreateInvoiceRequest{}); err == nil {
		t.Fatal("CreateInvoice accepted empty tenant ID")
	}
	if _, err := client.CreatePayment(ctx, "", CreatePaymentRequest{}); err == nil {
		t.Fatal("CreatePayment accepted empty tenant ID")
	}
}

func TestListOptionsDefaultsAndBounds(t *testing.T) {
	if got, err := (ListOptions{}).normalized(); err != nil || got.Limit != DefaultPageLimit {
		t.Fatalf("default = %#v, %v", got, err)
	}
	for _, limit := range []int{-1, MaxPageLimit + 1} {
		if _, err := (ListOptions{Limit: limit}).normalized(); err == nil {
			t.Errorf("limit %d accepted", limit)
		}
	}
}

func TestReadServicesUseTenantScopedBoundedPaths(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("limit") != "20" {
			t.Errorf("limit = %q", r.URL.Query().Get("limit"))
		}
		if r.URL.Query().Get("cursor") != "next" {
			t.Errorf("cursor = %q", r.URL.Query().Get("cursor"))
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`[]`))
	}))
	defer server.Close()
	client, err := NewClient(ClientOptions{BaseURL: server.URL, BearerToken: "token"})
	if err != nil {
		t.Fatal(err)
	}
	options := ListOptions{Cursor: "next"}
	if _, err := client.ListAccounts(context.Background(), "tenant-1", options); err != nil {
		t.Fatal(err)
	}
	if _, err := client.ListBankAccounts(context.Background(), "tenant-1", options); err != nil {
		t.Fatal(err)
	}
	if _, err := client.ListReconciliationResults(context.Background(), "tenant-1", "bank-1", options); err != nil {
		t.Fatal(err)
	}
}

func TestReadServicesRequireTenant(t *testing.T) {
	client := &Client{}
	if _, err := client.ListAccounts(context.Background(), "", ListOptions{}); err == nil {
		t.Fatal("empty tenant accepted")
	}
	if _, err := client.ListBankTransactions(context.Background(), "tenant", "", ListOptions{}); err == nil {
		t.Fatal("empty bank account accepted")
	}
}
