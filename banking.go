package accounting

import (
	"context"
	"errors"
)

var ErrBankAccountIDRequired = errors.New("bank account ID is required")

// BankAccount mirrors the host banking read contract for plugin-visible accounts.
type BankAccount struct {
	ID            string  `json:"id"`
	TenantID      string  `json:"tenant_id"`
	Name          string  `json:"name"`
	AccountNumber string  `json:"account_number"`
	BankName      string  `json:"bank_name,omitempty"`
	SwiftCode     string  `json:"swift_code,omitempty"`
	Currency      string  `json:"currency"`
	GLAccountID   *string `json:"gl_account_id,omitempty"`
	IsDefault     bool    `json:"is_default"`
	IsActive      bool    `json:"is_active"`
}

// BankTransaction mirrors the host banking read contract for plugin-visible transactions.
type BankTransaction struct {
	ID                  string  `json:"id"`
	TenantID            string  `json:"tenant_id"`
	BankAccountID       string  `json:"bank_account_id"`
	TransactionDate     string  `json:"transaction_date"`
	ValueDate           *string `json:"value_date,omitempty"`
	Amount              string  `json:"amount"`
	Currency            string  `json:"currency"`
	Description         string  `json:"description,omitempty"`
	Reference           string  `json:"reference,omitempty"`
	CounterpartyName    string  `json:"counterparty_name,omitempty"`
	CounterpartyAccount string  `json:"counterparty_account,omitempty"`
	Status              string  `json:"status"`
	FollowUpStatus      string  `json:"follow_up_status"`
	ReviewNote          string  `json:"review_note,omitempty"`
	ReviewedBy          *string `json:"reviewed_by,omitempty"`
	ReviewedAt          *string `json:"reviewed_at,omitempty"`
	MatchedPaymentID    *string `json:"matched_payment_id,omitempty"`
	JournalEntryID      *string `json:"journal_entry_id,omitempty"`
	ReconciliationID    *string `json:"reconciliation_id,omitempty"`
	ImportedAt          string  `json:"imported_at"`
	ExternalID          string  `json:"external_id,omitempty"`
}

// ListBankAccounts returns bank accounts visible to the plugin.
func (c *Client) ListBankAccounts(ctx context.Context, tenantID string, options ListOptions) (Page[BankAccount], error) {
	return listWithOptions[BankAccount](ctx, c, "bank-accounts", tenantID, options)
}

// ListBankTransactions returns transactions for a bank account visible to the plugin.
func (c *Client) ListBankTransactions(ctx context.Context, tenantID, bankAccountID string, options ListOptions) (Page[BankTransaction], error) {
	if err := validateTenantID(tenantID); err != nil {
		return Page[BankTransaction]{}, err
	}
	if bankAccountID == "" {
		return Page[BankTransaction]{}, ErrBankAccountIDRequired
	}
	return listWithParts[BankTransaction](ctx, c, tenantID, options, "bank-accounts", bankAccountID, "transactions")
}
