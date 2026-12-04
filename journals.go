package accounting

import (
	"context"
	"time"

	"github.com/shopspring/decimal"
)

// JournalEntry mirrors the host journal-entry read contract.
type JournalEntry struct {
	ID               string             `json:"id"`
	TenantID         string             `json:"tenant_id"`
	EntryNumber      string             `json:"entry_number"`
	EntryDate        time.Time          `json:"entry_date"`
	Description      string             `json:"description"`
	Reference        string             `json:"reference,omitempty"`
	SourceType       string             `json:"source_type,omitempty"`
	SourceID         *string            `json:"source_id,omitempty"`
	RequiresEvidence bool               `json:"requires_evidence"`
	Status           string             `json:"status"`
	Lines            []JournalEntryLine `json:"lines"`
	PostedAt         *time.Time         `json:"posted_at,omitempty"`
	PostedBy         *string            `json:"posted_by,omitempty"`
	PostReason       string             `json:"post_reason,omitempty"`
	VoidedAt         *time.Time         `json:"voided_at,omitempty"`
	VoidedBy         *string            `json:"voided_by,omitempty"`
	VoidReason       string             `json:"void_reason,omitempty"`
	CreatedAt        time.Time          `json:"created_at"`
	CreatedBy        string             `json:"created_by"`
}

// JournalEntryLine mirrors a host journal-entry line.
type JournalEntryLine struct {
	ID             string          `json:"id"`
	TenantID       string          `json:"tenant_id"`
	JournalEntryID string          `json:"journal_entry_id"`
	AccountID      string          `json:"account_id"`
	Account        *Account        `json:"account,omitempty"`
	Description    string          `json:"description,omitempty"`
	DebitAmount    decimal.Decimal `json:"debit_amount"`
	CreditAmount   decimal.Decimal `json:"credit_amount"`
	Currency       string          `json:"currency"`
	ExchangeRate   decimal.Decimal `json:"exchange_rate"`
	BaseDebit      decimal.Decimal `json:"base_debit"`
	BaseCredit     decimal.Decimal `json:"base_credit"`
	VATRate        decimal.Decimal `json:"vat_rate"`
	IsVATInclusive bool            `json:"is_vat_inclusive"`
	TaxCodeID      *string         `json:"tax_code_id,omitempty"`
}

// PeriodCloseEvent mirrors the host period-close event read contract.
type PeriodCloseEvent struct {
	ID              string    `json:"id"`
	TenantID        string    `json:"tenant_id"`
	Action          string    `json:"action"`
	CloseKind       string    `json:"close_kind"`
	PeriodEndDate   string    `json:"period_end_date"`
	LockDateBefore  *string   `json:"lock_date_before,omitempty"`
	LockDateAfter   *string   `json:"lock_date_after,omitempty"`
	Note            string    `json:"note,omitempty"`
	ReviewerSignOff bool      `json:"reviewer_sign_off,omitempty"`
	PerformedBy     string    `json:"performed_by"`
	CreatedAt       time.Time `json:"created_at"`
}

func (c *Client) ListJournalEntries(ctx context.Context, tenantID string, options ListOptions) (Page[JournalEntry], error) {
	return listWithOptions[JournalEntry](ctx, c, "journal-entries", tenantID, options)
}

func (c *Client) GetJournalEntry(ctx context.Context, tenantID, entryID string) (*JournalEntry, error) {
	if err := validateTenantID(tenantID); err != nil {
		return nil, err
	}
	entry, err := Get[JournalEntry](ctx, c, tenantPath(tenantID, "journal-entries", entryID))
	if err != nil {
		return nil, err
	}
	return &entry, nil
}

func (c *Client) ListPeriodCloseEvents(ctx context.Context, tenantID string, options ListOptions) (Page[PeriodCloseEvent], error) {
	return listWithOptions[PeriodCloseEvent](ctx, c, "period-close-events", tenantID, options)
}
