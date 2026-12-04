package accounting

import (
	"context"
	"net/url"
)

// ListContacts returns a bounded page of contacts visible to the plugin.
func (c *Client) ListContacts(ctx context.Context, tenantID string, query url.Values) (Page[Contact], error) {
	return listWithQuery[Contact](ctx, c, "contacts", tenantID, query)
}

// GetContact returns one contact visible to the plugin.
func (c *Client) GetContact(ctx context.Context, tenantID, contactID string) (*Contact, error) {
	if err := validateTenantID(tenantID); err != nil {
		return nil, err
	}
	contact, err := Get[Contact](ctx, c, tenantPath(tenantID, "contacts", contactID))
	if err != nil {
		return nil, err
	}
	return &contact, nil
}

// CreateContact creates a contact through the host API.
func (c *Client) CreateContact(ctx context.Context, tenantID string, request CreateContactRequest) (*Contact, error) {
	if err := validateTenantID(tenantID); err != nil {
		return nil, err
	}
	contact, err := Post[CreateContactRequest, Contact](ctx, c, tenantPath(tenantID, "contacts"), request)
	if err != nil {
		return nil, err
	}
	return &contact, nil
}
