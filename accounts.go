package accounting

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"strconv"
)

const accountsPathSuffix = "accounts"

// Account mirrors the host accounting.Account JSON contract.
type Account struct {
	ID          string  `json:"id"`
	TenantID    string  `json:"tenant_id"`
	Code        string  `json:"code"`
	Name        string  `json:"name"`
	AccountType string  `json:"account_type"`
	ParentID    *string `json:"parent_id,omitempty"`
	IsActive    bool    `json:"is_active"`
	IsSystem    bool    `json:"is_system"`
	Description string  `json:"description,omitempty"`
}

// ListAccounts returns chart-of-accounts entries visible to the plugin.
func (c *Client) ListAccounts(ctx context.Context, tenantID string, options ListOptions) (Page[Account], error) {
	if err := validateTenantID(tenantID); err != nil {
		return Page[Account]{}, err
	}
	query, err := options.query(nil)
	if err != nil {
		return Page[Account]{}, err
	}
	return Get[Page[Account]](ctx, c, tenantPath(tenantID, accountsPathSuffix)+"?"+query.Encode())
}

// GetAccount returns one chart-of-accounts entry visible to the plugin.
func (c *Client) GetAccount(ctx context.Context, tenantID, accountID string) (*Account, error) {
	if err := validateTenantID(tenantID); err != nil {
		return nil, err
	}
	account, err := Get[Account](ctx, c, tenantPath(tenantID, accountsPathSuffix, accountID))
	if err != nil {
		return nil, err
	}
	return &account, nil
}

// listWithOptions is the shared limit/cursor list helper for existing resources.
func listWithOptions[T any](ctx context.Context, c *Client, suffix, tenantID string, options ListOptions) (Page[T], error) {
	if err := validateTenantID(tenantID); err != nil {
		return Page[T]{}, err
	}
	query, err := options.query(nil)
	if err != nil {
		return Page[T]{}, err
	}
	return Get[Page[T]](ctx, c, tenantPath(tenantID, suffix)+"?"+query.Encode())
}

func listWithQuery[T any](ctx context.Context, c *Client, suffix, tenantID string, values url.Values) (Page[T], error) {
	if err := validateTenantID(tenantID); err != nil {
		return Page[T]{}, err
	}
	if values == nil {
		values = url.Values{}
	}
	if raw := values.Get("limit"); raw != "" {
		limit, err := strconv.Atoi(raw)
		if err != nil {
			return Page[T]{}, fmt.Errorf("invalid limit: %w", err)
		}
		if _, err := (ListOptions{Limit: limit}).normalized(); err != nil {
			return Page[T]{}, err
		}
		values.Set("limit", strconv.Itoa(limit))
	} else {
		values.Set("limit", strconv.Itoa(DefaultPageLimit))
	}
	if cursor := values.Get("cursor"); cursor != "" && len(cursor) > 256 {
		return Page[T]{}, errors.New("cursor exceeds 256 characters")
	}
	return Get[Page[T]](ctx, c, tenantPath(tenantID, suffix)+"?"+values.Encode())
}

func listWithParts[T any](ctx context.Context, c *Client, tenantID string, options ListOptions, parts ...string) (Page[T], error) {
	if err := validateTenantID(tenantID); err != nil {
		return Page[T]{}, err
	}
	query, err := options.query(nil)
	if err != nil {
		return Page[T]{}, err
	}
	return Get[Page[T]](ctx, c, tenantPath(tenantID, parts...)+"?"+query.Encode())
}

func (c *Client) ListContactsPaged(ctx context.Context, tenantID string, options ListOptions) (Page[Contact], error) {
	return listWithOptions[Contact](ctx, c, "contacts", tenantID, options)
}

// ListInvoicesPaged lists invoices with bounded limits.
func (c *Client) ListInvoicesPaged(ctx context.Context, tenantID string, options ListOptions) (Page[Invoice], error) {
	return listWithOptions[Invoice](ctx, c, "invoices", tenantID, options)
}

// ListPaymentsPaged lists payments with bounded limits.
func (c *Client) ListPaymentsPaged(ctx context.Context, tenantID string, options ListOptions) (Page[Payment], error) {
	return listWithOptions[Payment](ctx, c, "payments", tenantID, options)
}

var _ = url.Values{} // keep url import for future query extensions
