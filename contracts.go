package accounting

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"strconv"
	"strings"
)

const (
	HostAPIVersion   = "v1"
	DefaultPageLimit = 20
	MaxPageLimit     = 50
)

type Capability string

const (
	CapabilityAccountRead Capability = "accounting.account.read"
	CapabilityInvoiceRead Capability = "invoice.read"
	CapabilityPaymentRead Capability = "payment.read"
	CapabilityClientRead  Capability = "client.read"
	CapabilityBankingRead Capability = "banking.read"
)

type requestMetadataKey struct{}

// UnsupportedVersionError reports a host API version the SDK cannot use.
type UnsupportedVersionError struct {
	Requested string
}

func (e *UnsupportedVersionError) Error() string {
	return fmt.Sprintf("unsupported host API version %q", e.Requested)
}

// UnsupportedCapabilityError reports a capability absent from confirmed contracts.
type UnsupportedCapabilityError struct {
	Capability Capability
}

func (e *UnsupportedCapabilityError) Error() string {
	return fmt.Sprintf("unsupported capability %q", e.Capability)
}

func WithRequestMetadata(ctx context.Context, metadata RequestMetadata) context.Context {
	return context.WithValue(ctx, requestMetadataKey{}, metadata)
}

type SourceMetadata struct {
	System    string `json:"system,omitempty"`
	Type      string `json:"type,omitempty"`
	ID        string `json:"id,omitempty"`
	Reference string `json:"reference,omitempty"`
}

type RequestMetadata struct {
	IdempotencyKey string          `json:"-"`
	Source         *SourceMetadata `json:"source,omitempty"`
	ApprovalID     string          `json:"approval_id,omitempty"`
	Reason         string          `json:"reason,omitempty"`
	RequestID      string          `json:"-"`
}

func (m RequestMetadata) headers(h map[string][]string) {
	if m.IdempotencyKey != "" {
		h["Idempotency-Key"] = []string{m.IdempotencyKey}
	}
	if m.RequestID != "" {
		h["X-Request-ID"] = []string{m.RequestID}
	}
}

type ListOptions struct {
	Limit  int
	Cursor string
}

func (o ListOptions) normalized() (ListOptions, error) {
	if o.Limit == 0 {
		o.Limit = DefaultPageLimit
	}
	if o.Limit < 1 || o.Limit > MaxPageLimit {
		return ListOptions{}, fmt.Errorf("limit must be between 1 and %d", MaxPageLimit)
	}
	return o, nil
}
func (o ListOptions) query(values url.Values) (url.Values, error) {
	o, err := o.normalized()
	if err != nil {
		return nil, err
	}
	if values == nil {
		values = url.Values{}
	}
	values.Set("limit", strconv.Itoa(o.Limit))
	if o.Cursor != "" {
		values.Set("cursor", o.Cursor)
	}
	return values, nil
}

// Page is a bounded cursor response envelope used by versioned list APIs.
type Page[T any] struct {
	Items      []T    `json:"items"`
	NextCursor string `json:"next_cursor,omitempty"`
}

// UnmarshalJSON accepts versioned page envelopes and legacy host arrays.
func (p *Page[T]) UnmarshalJSON(data []byte) error {
	var envelope struct {
		Items      []T    `json:"items"`
		NextCursor string `json:"next_cursor"`
	}
	if len(data) > 0 && data[0] == '[' {
		if err := json.Unmarshal(data, &p.Items); err != nil {
			return err
		}
		p.NextCursor = ""
		return nil
	}
	if err := json.Unmarshal(data, &envelope); err != nil {
		return err
	}
	p.Items, p.NextCursor = envelope.Items, envelope.NextCursor
	return nil
}

func validateTenantID(id string) error {
	if strings.TrimSpace(id) == "" {
		return errors.New("tenant ID is required")
	}
	return nil
}
