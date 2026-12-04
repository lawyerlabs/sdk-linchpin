package accounting

import (
	"context"
	"net/url"
)

// ListInvoices returns a bounded page of invoices visible to the plugin.
func (c *Client) ListInvoices(ctx context.Context, tenantID string, query url.Values) (Page[Invoice], error) {
	return listWithQuery[Invoice](ctx, c, "invoices", tenantID, query)
}

// GetInvoice returns one invoice visible to the plugin.
func (c *Client) GetInvoice(ctx context.Context, tenantID, invoiceID string) (*Invoice, error) {
	if err := validateTenantID(tenantID); err != nil {
		return nil, err
	}
	invoice, err := Get[Invoice](ctx, c, tenantPath(tenantID, "invoices", invoiceID))
	if err != nil {
		return nil, err
	}
	return &invoice, nil
}

// CreateInvoice creates an invoice through the host API.
func (c *Client) CreateInvoice(ctx context.Context, tenantID string, request CreateInvoiceRequest) (*Invoice, error) {
	if err := validateTenantID(tenantID); err != nil {
		return nil, err
	}
	invoice, err := Post[CreateInvoiceRequest, Invoice](ctx, c, tenantPath(tenantID, "invoices"), request)
	if err != nil {
		return nil, err
	}
	return &invoice, nil
}
