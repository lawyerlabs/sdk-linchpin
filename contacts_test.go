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

func TestListContacts(t *testing.T) {
	want := []Contact{{ID: "contact-1"}}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			t.Errorf("method = %q, want GET", r.Method)
		}
		if r.URL.EscapedPath() != "/api/v1/tenants/tenant%2Fone/contacts" {
			t.Errorf("path = %q", r.URL.EscapedPath())
		}
		if r.URL.Query().Get("search") != "Acme & Sons" || r.URL.Query().Get("limit") != "10" {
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
	got, err := client.ListContacts(context.Background(), "tenant/one", url.Values{"search": {"Acme & Sons"}, "limit": {"10"}})
	if err != nil {
		t.Fatal(err)
	}
	if !equalJSON(got.Items, want) {
		t.Fatalf("contacts = %#v, want %#v", got.Items, want)
	}
}

func TestGetContact(t *testing.T) {
	want := Contact{CreditLimit: decimal.NewFromInt(0), ID: "contact/1"}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || r.URL.EscapedPath() != "/api/v1/tenants/tenant%2Fone/contacts/contact%2F1" {
			t.Errorf("request = %s %s", r.Method, r.URL.EscapedPath())
		}
		json.NewEncoder(w).Encode(want)
	}))
	defer server.Close()

	client, err := NewClient(ClientOptions{BaseURL: server.URL, BearerToken: "secret"})
	if err != nil {
		t.Fatal(err)
	}
	got, err := client.GetContact(context.Background(), "tenant/one", "contact/1")
	if err != nil {
		t.Fatal(err)
	}
	if !equalJSON(got, &want) {
		t.Fatalf("contact = %#v, want %#v", got, &want)
	}
}

func TestCreateContact(t *testing.T) {
	request := CreateContactRequest{Name: "Acme"}
	want := Contact{CreditLimit: decimal.NewFromInt(0), ID: "contact-1", Name: "Acme"}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.EscapedPath() != "/api/v1/tenants/tenant%2Fone/contacts" {
			t.Errorf("request = %s %s", r.Method, r.URL.EscapedPath())
		}
		if got := r.Header.Get("Content-Type"); got != "application/json" {
			t.Errorf("Content-Type = %q", got)
		}
		var got CreateContactRequest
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
	got, err := client.CreateContact(context.Background(), "tenant/one", request)
	if err != nil {
		t.Fatal(err)
	}
	if !equalJSON(got, &want) {
		t.Fatalf("contact = %#v, want %#v", got, &want)
	}
}

func TestContactsPropagateHostError(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, `{"error":"forbidden"}`, http.StatusForbidden)
	}))
	defer server.Close()

	client, err := NewClient(ClientOptions{BaseURL: server.URL, BearerToken: "secret"})
	if err != nil {
		t.Fatal(err)
	}
	assertForbidden := func(err error) {
		t.Helper()
		var hostErr *HTTPError
		if !errors.As(err, &hostErr) || hostErr.StatusCode != http.StatusForbidden {
			t.Fatalf("error = %v, want HTTPError status 403", err)
		}
	}
	_, err = client.ListContacts(context.Background(), "tenant", nil)
	assertForbidden(err)
	_, err = client.GetContact(context.Background(), "tenant", "contact")
	assertForbidden(err)
	_, err = client.CreateContact(context.Background(), "tenant", CreateContactRequest{})
	assertForbidden(err)
}

const contactFixture = `{"id":"c1","tenant_id":"t1","code":"C-001","name":"Acme OU","contact_type":"BOTH","reg_code":"12345678","vat_number":"EE100000001","email":"a@example.com","phone":"+3725550000","address_line1":"Main 1","address_line2":"Floor 2","city":"Tallinn","postal_code":"10111","country_code":"EE","payment_terms_days":30,"credit_limit":"1500.5","default_account_id":"acc-1","is_active":true,"notes":"vip","created_at":"2026-01-02T03:04:05Z","updated_at":"2026-02-03T04:05:06Z"}`

func TestContactFixtureTable(t *testing.T) {
	str := func(s string) *string { return &s }
	tests := []struct {
		name string
		json string
		want Contact
	}{
		{"full", contactFixture, Contact{
			ID: "c1", TenantID: "t1", Code: "C-001", Name: "Acme OU", ContactType: "BOTH",
			RegCode: "12345678", VATNumber: "EE100000001", Email: "a@example.com", Phone: "+3725550000",
			AddressLine1: "Main 1", AddressLine2: "Floor 2", City: "Tallinn", PostalCode: "10111",
			CountryCode: "EE", PaymentTermsDays: 30, CreditLimit: decimal.RequireFromString("1500.5"),
			DefaultAccountID: str("acc-1"), IsActive: true, Notes: "vip",
			CreatedAt: time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC), UpdatedAt: time.Date(2026, 2, 3, 4, 5, 6, 0, time.UTC),
		}},
		{"minimal", `{"id":"c2","contact_type":"CUSTOMER","country_code":"EE","payment_terms_days":0,"is_active":false}`,
			Contact{ID: "c2", ContactType: "CUSTOMER", CountryCode: "EE"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var got Contact
			if err := json.Unmarshal([]byte(tt.json), &got); err != nil {
				t.Fatal(err)
			}
			w := tt.want
			if (got.DefaultAccountID == nil) != (w.DefaultAccountID == nil) || (w.DefaultAccountID != nil && *got.DefaultAccountID != *w.DefaultAccountID) {
				t.Errorf("DefaultAccountID = %v, want %v", got.DefaultAccountID, w.DefaultAccountID)
			}
			if !got.CreditLimit.Equal(w.CreditLimit) {
				t.Errorf("CreditLimit = %s, want %s", got.CreditLimit, w.CreditLimit)
			}
			if !got.CreatedAt.Equal(w.CreatedAt) || !got.UpdatedAt.Equal(w.UpdatedAt) {
				t.Errorf("times = %v/%v, want %v/%v", got.CreatedAt, got.UpdatedAt, w.CreatedAt, w.UpdatedAt)
			}
			got.DefaultAccountID, w.DefaultAccountID = nil, nil
			got.CreditLimit, w.CreditLimit = decimal.Zero, decimal.Zero
			got.CreatedAt, w.CreatedAt, got.UpdatedAt, w.UpdatedAt = time.Time{}, time.Time{}, time.Time{}, time.Time{}
			if got != w {
				t.Errorf("contact = %+v, want %+v", got, w)
			}
		})
	}
}

func TestContactRoundTrip(t *testing.T) {
	var c Contact
	if err := json.Unmarshal([]byte(contactFixture), &c); err != nil {
		t.Fatal(err)
	}
	out, err := json.Marshal(c)
	if err != nil {
		t.Fatal(err)
	}
	var a, b map[string]any
	json.Unmarshal([]byte(contactFixture), &a)
	json.Unmarshal(out, &b)
	if !reflect.DeepEqual(a, b) {
		t.Fatalf("round trip = %s, want %s", out, contactFixture)
	}
}
