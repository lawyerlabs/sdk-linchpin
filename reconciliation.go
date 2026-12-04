package accounting

import (
	"context"
	"errors"
)

// ReconciliationResult mirrors host BankReconciliation JSON.
type ReconciliationResult struct {
	ID             string  `json:"id"`
	TenantID       string  `json:"tenant_id"`
	BankAccountID  string  `json:"bank_account_id"`
	StatementDate  string  `json:"statement_date"`
	OpeningBalance string  `json:"opening_balance"`
	ClosingBalance string  `json:"closing_balance"`
	Status         string  `json:"status"`
	CompletedAt    *string `json:"completed_at,omitempty"`
	CreatedAt      string  `json:"created_at"`
	CreatedBy      string  `json:"created_by"`
}

// ListReconciliationResults returns generic reconciliation results visible to the plugin.
func (c *Client) ListReconciliationResults(ctx context.Context, tenantID, bankAccountID string, options ListOptions) (Page[ReconciliationResult], error) {
	if err := validateTenantID(tenantID); err != nil {
		return Page[ReconciliationResult]{}, err
	}
	if bankAccountID == "" {
		return Page[ReconciliationResult]{}, errors.New("bank account ID is required")
	}
	return listWithParts[ReconciliationResult](ctx, c, tenantID, options, "bank-accounts", bankAccountID, "reconciliations")
}
