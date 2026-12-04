package accounting

import (
	"context"
	"net/http"
	"testing"
	"time"

	"github.com/shopspring/decimal"
)

func TestListJournalEntriesAcceptsRawArray(t *testing.T) {
	client := invoiceTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/v1/tenants/tenant-1/journal-entries" || r.URL.Query().Get("limit") != "10" {
			t.Errorf("unexpected request: %s", r.URL.String())
		}
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`[{"id":"je-1","tenant_id":"tenant-1","entry_number":"JE-1","status":"POSTED","lines":[{"id":"line-1","debit_amount":"10.00","credit_amount":"0","currency":"CAD","exchange_rate":"1","base_debit":"10.00","base_credit":"0"}]}]`))
	})
	page, err := client.ListJournalEntries(context.Background(), "tenant-1", ListOptions{Limit: 10})
	if err != nil || len(page.Items) != 1 || page.Items[0].Lines[0].DebitAmount.Cmp(decimal.NewFromInt(10)) != 0 {
		t.Fatalf("got %#v, %v", page, err)
	}
}

func TestGetJournalEntry(t *testing.T) {
	client := invoiceTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || r.URL.Path != "/api/v1/tenants/t/journal-entries/j" {
			t.Errorf("unexpected request: %s %s", r.Method, r.URL.Path)
		}
		w.Write([]byte(`{"id":"j","entry_date":"2026-01-02T00:00:00Z","created_at":"2026-01-02T00:00:00Z","lines":[]}`))
	})
	entry, err := client.GetJournalEntry(context.Background(), "t", "j")
	if err != nil || entry.ID != "j" || !entry.EntryDate.Equal(time.Date(2026, 1, 2, 0, 0, 0, 0, time.UTC)) {
		t.Fatalf("got %#v, %v", entry, err)
	}
}

func TestListPeriodCloseEvents(t *testing.T) {
	client := invoiceTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`[{"id":"e","tenant_id":"t","action":"close","close_kind":"month_end","period_end_date":"2026-01-31","performed_by":"u","created_at":"2026-02-01T00:00:00Z"}]`))
	})
	page, err := client.ListPeriodCloseEvents(context.Background(), "t", ListOptions{})
	if err != nil || len(page.Items) != 1 || page.Items[0].Action != "close" {
		t.Fatalf("got %#v, %v", page, err)
	}
}
