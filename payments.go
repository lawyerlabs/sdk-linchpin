package accounting

import (
	"context"
	"net/url"
)

// ListPayments returns a bounded page of payments visible to the plugin.
func (c *Client) ListPayments(ctx context.Context, tenantID string, query url.Values) (Page[Payment], error) {
	return listWithQuery[Payment](ctx, c, "payments", tenantID, query)
}

// GetPayment returns one payment visible to the plugin.
func (c *Client) GetPayment(ctx context.Context, tenantID, paymentID string) (*Payment, error) {
	if err := validateTenantID(tenantID); err != nil {
		return nil, err
	}
	payment, err := Get[Payment](ctx, c, tenantPath(tenantID, "payments", paymentID))
	if err != nil {
		return nil, err
	}
	return &payment, nil
}

// CreatePayment creates a payment through the host API.
func (c *Client) CreatePayment(ctx context.Context, tenantID string, request CreatePaymentRequest) (*Payment, error) {
	if err := validateTenantID(tenantID); err != nil {
		return nil, err
	}
	payment, err := Post[CreatePaymentRequest, Payment](ctx, c, tenantPath(tenantID, "payments"), request)
	if err != nil {
		return nil, err
	}
	return &payment, nil
}
