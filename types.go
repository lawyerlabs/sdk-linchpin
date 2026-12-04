package accounting

import (
	"context"
	"encoding/json"
	"time"

	"github.com/shopspring/decimal"
)

const (
	HeaderPluginID    = "X-Open-Accounting-Plugin-ID"
	HeaderPluginName  = "X-Open-Accounting-Plugin-Name"
	HeaderEvent       = "X-Open-Accounting-Event"
	HeaderTenantID    = "X-Open-Accounting-Tenant-ID"
	HeaderRoutePath   = "X-Open-Accounting-Route-Path"
	HeaderRouteMethod = "X-Open-Accounting-Route-Method"
	RuntimeHealthPath = "/__open_accounting/health"

	// RuntimeSecretEnv is the environment variable the host uses to pass the
	// per-runtime bearer secret to a plugin process.
	RuntimeSecretEnv = "OPEN_ACCOUNTING_RUNTIME_SECRET"
)

// Event is an event emitted by the host.
type Event struct {
	Type     string          `json:"type"`
	TenantID string          `json:"tenant_id"`
	Data     json.RawMessage `json:"data"`
	Time     time.Time       `json:"time"`
}

// HookPayload is the host request body sent to a hook handler.
type HookPayload struct {
	PluginID   string `json:"plugin_id"`
	PluginName string `json:"plugin_name"`
	Handler    string `json:"handler"`
	Event      Event  `json:"event"`
}

// HookConfig declares an event subscription in plugin.yaml.
type HookConfig struct {
	Event   string `json:"event" yaml:"event"`
	Handler string `json:"handler" yaml:"handler"`
}

// RouteConfig declares a host route in plugin.yaml.
type RouteConfig struct {
	Method  string `json:"method" yaml:"method"`
	Path    string `json:"path" yaml:"path"`
	Handler string `json:"handler" yaml:"handler"`
}

// RuntimeContext contains host metadata for a custom route request.
type runtimeContextKey struct{}

// RuntimeContext contains host metadata for a custom route request.
type RuntimeContext struct {
	PluginID    string
	TenantID    string
	RoutePath   string
	RouteMethod string
}

// APIError is the host JSON error response. Optional correlation and retry
// fields are preserved when the host supplies them.
type APIError struct {
	Error         string `json:"error"`
	Message       string `json:"message,omitempty"`
	Code          string `json:"code,omitempty"`
	RequestID     string `json:"request_id,omitempty"`
	CorrelationID string `json:"correlation_id,omitempty"`
	Retryable     *bool  `json:"retryable,omitempty"`
}

// Contact mirrors the host contacts.Contact JSON contract.
type Contact struct {
	ID               string          `json:"id"`
	TenantID         string          `json:"tenant_id"`
	Code             string          `json:"code,omitempty"`
	Name             string          `json:"name"`
	ContactType      string          `json:"contact_type"`
	RegCode          string          `json:"reg_code,omitempty"`
	VATNumber        string          `json:"vat_number,omitempty"`
	Email            string          `json:"email,omitempty"`
	Phone            string          `json:"phone,omitempty"`
	AddressLine1     string          `json:"address_line1,omitempty"`
	AddressLine2     string          `json:"address_line2,omitempty"`
	City             string          `json:"city,omitempty"`
	PostalCode       string          `json:"postal_code,omitempty"`
	CountryCode      string          `json:"country_code"`
	PaymentTermsDays int             `json:"payment_terms_days"`
	CreditLimit      decimal.Decimal `json:"credit_limit,omitempty"`
	DefaultAccountID *string         `json:"default_account_id,omitempty"`
	IsActive         bool            `json:"is_active"`
	Notes            string          `json:"notes,omitempty"`
	CreatedAt        time.Time       `json:"created_at"`
	UpdatedAt        time.Time       `json:"updated_at"`
}

// CreateContactRequest mirrors the host contacts.CreateContactRequest body.
type CreateContactRequest struct {
	Code             string          `json:"code,omitempty"`
	Name             string          `json:"name"`
	ContactType      string          `json:"contact_type"`
	RegCode          string          `json:"reg_code,omitempty"`
	VATNumber        string          `json:"vat_number,omitempty"`
	Email            string          `json:"email,omitempty"`
	Phone            string          `json:"phone,omitempty"`
	AddressLine1     string          `json:"address_line1,omitempty"`
	AddressLine2     string          `json:"address_line2,omitempty"`
	City             string          `json:"city,omitempty"`
	PostalCode       string          `json:"postal_code,omitempty"`
	CountryCode      string          `json:"country_code,omitempty"`
	PaymentTermsDays int             `json:"payment_terms_days,omitempty"`
	CreditLimit      decimal.Decimal `json:"credit_limit,omitempty"`
	DefaultAccountID *string         `json:"default_account_id,omitempty"`
	Notes            string          `json:"notes,omitempty"`
}

// Invoice mirrors the host invoicing.Invoice JSON contract.
type Invoice struct {
	ID             string          `json:"id"`
	TenantID       string          `json:"tenant_id"`
	InvoiceNumber  string          `json:"invoice_number"`
	InvoiceType    string          `json:"invoice_type"`
	ContactID      string          `json:"contact_id"`
	Contact        *Contact        `json:"contact,omitempty"`
	IssueDate      time.Time       `json:"issue_date"`
	DueDate        time.Time       `json:"due_date"`
	Currency       string          `json:"currency"`
	ExchangeRate   decimal.Decimal `json:"exchange_rate"`
	Subtotal       decimal.Decimal `json:"subtotal"`
	VATAmount      decimal.Decimal `json:"vat_amount"`
	Total          decimal.Decimal `json:"total"`
	BaseSubtotal   decimal.Decimal `json:"base_subtotal"`
	BaseVATAmount  decimal.Decimal `json:"base_vat_amount"`
	BaseTotal      decimal.Decimal `json:"base_total"`
	AmountPaid     decimal.Decimal `json:"amount_paid"`
	Status         string          `json:"status"`
	Reference      string          `json:"reference,omitempty"`
	Notes          string          `json:"notes,omitempty"`
	Lines          []InvoiceLine   `json:"lines"`
	JournalEntryID *string         `json:"journal_entry_id,omitempty"`
	EInvoiceSentAt *time.Time      `json:"einvoice_sent_at,omitempty"`
	EInvoiceID     *string         `json:"einvoice_id,omitempty"`
	CreatedAt      time.Time       `json:"created_at"`
	CreatedBy      string          `json:"created_by"`
	UpdatedAt      time.Time       `json:"updated_at"`
}

// InvoiceLine mirrors the host invoicing.InvoiceLine JSON contract.
type InvoiceLine struct {
	ID              string          `json:"id"`
	TenantID        string          `json:"tenant_id"`
	InvoiceID       string          `json:"invoice_id"`
	LineNumber      int             `json:"line_number"`
	Description     string          `json:"description"`
	Quantity        decimal.Decimal `json:"quantity"`
	Unit            string          `json:"unit,omitempty"`
	UnitPrice       decimal.Decimal `json:"unit_price"`
	DiscountPercent decimal.Decimal `json:"discount_percent"`
	VATRate         decimal.Decimal `json:"vat_rate"`
	VATTreatment    string          `json:"vat_treatment"`
	LineSubtotal    decimal.Decimal `json:"line_subtotal"`
	LineVAT         decimal.Decimal `json:"line_vat"`
	LineTotal       decimal.Decimal `json:"line_total"`
	AccountID       *string         `json:"account_id,omitempty"`
	ProductID       *string         `json:"product_id,omitempty"`
	TaxCodeID       *string         `json:"tax_code_id,omitempty"`
}

// CreateInvoiceRequest mirrors the host invoicing.CreateInvoiceRequest body.
type CreateInvoiceRequest struct {
	InvoiceType  string                     `json:"invoice_type"`
	ContactID    string                     `json:"contact_id"`
	IssueDate    time.Time                  `json:"issue_date"`
	DueDate      time.Time                  `json:"due_date"`
	Currency     string                     `json:"currency,omitempty"`
	ExchangeRate decimal.Decimal            `json:"exchange_rate,omitempty"`
	Reference    string                     `json:"reference,omitempty"`
	Notes        string                     `json:"notes,omitempty"`
	Lines        []CreateInvoiceLineRequest `json:"lines"`
}

// CreateInvoiceLineRequest mirrors the host invoicing.CreateInvoiceLineRequest body.
type CreateInvoiceLineRequest struct {
	Description     string          `json:"description"`
	Quantity        decimal.Decimal `json:"quantity"`
	Unit            string          `json:"unit,omitempty"`
	UnitPrice       decimal.Decimal `json:"unit_price"`
	DiscountPercent decimal.Decimal `json:"discount_percent,omitempty"`
	VATRate         decimal.Decimal `json:"vat_rate"`
	VATTreatment    string          `json:"vat_treatment,omitempty"`
	AccountID       *string         `json:"account_id,omitempty"`
	ProductID       *string         `json:"product_id,omitempty"`
	TaxCodeID       *string         `json:"tax_code_id,omitempty"`
}

// Payment mirrors the host payments.Payment JSON contract.
type Payment struct {
	ID                  string              `json:"id"`
	TenantID            string              `json:"tenant_id"`
	PaymentNumber       string              `json:"payment_number"`
	PaymentType         string              `json:"payment_type"`
	ContactID           *string             `json:"contact_id,omitempty"`
	PaymentDate         time.Time           `json:"payment_date"`
	Amount              decimal.Decimal     `json:"amount"`
	Currency            string              `json:"currency"`
	ExchangeRate        decimal.Decimal     `json:"exchange_rate"`
	BaseAmount          decimal.Decimal     `json:"base_amount"`
	PaymentMethod       string              `json:"payment_method,omitempty"`
	BankAccount         string              `json:"bank_account,omitempty"`
	Reference           string              `json:"reference,omitempty"`
	Notes               string              `json:"notes,omitempty"`
	Allocations         []PaymentAllocation `json:"allocations,omitempty"`
	JournalEntryID      *string             `json:"journal_entry_id,omitempty"`
	ReversalOfPaymentID *string             `json:"reversal_of_payment_id,omitempty"`
	ReversedByPaymentID *string             `json:"reversed_by_payment_id,omitempty"`
	ReversedAt          *time.Time          `json:"reversed_at,omitempty"`
	ReversedBy          *string             `json:"reversed_by,omitempty"`
	ReversalReason      string              `json:"reversal_reason,omitempty"`
	CreatedAt           time.Time           `json:"created_at"`
	CreatedBy           string              `json:"created_by"`
}

// PaymentAllocation mirrors the host payments.PaymentAllocation JSON contract.
type PaymentAllocation struct {
	ID        string          `json:"id"`
	TenantID  string          `json:"tenant_id"`
	PaymentID string          `json:"payment_id"`
	InvoiceID string          `json:"invoice_id"`
	Amount    decimal.Decimal `json:"amount"`
	CreatedAt time.Time       `json:"created_at"`
}

// CreatePaymentRequest mirrors the host payments.CreatePaymentRequest body.
type CreatePaymentRequest struct {
	PaymentType   string              `json:"payment_type"`
	ContactID     *string             `json:"contact_id,omitempty"`
	PaymentDate   time.Time           `json:"payment_date"`
	Amount        decimal.Decimal     `json:"amount"`
	Currency      string              `json:"currency,omitempty"`
	ExchangeRate  decimal.Decimal     `json:"exchange_rate,omitempty"`
	PaymentMethod string              `json:"payment_method,omitempty"`
	BankAccount   string              `json:"bank_account,omitempty"`
	Reference     string              `json:"reference,omitempty"`
	Notes         string              `json:"notes,omitempty"`
	Allocations   []AllocationRequest `json:"allocations,omitempty"`
}

// AllocationRequest mirrors the host payments.AllocationRequest body.
type AllocationRequest struct {
	InvoiceID string          `json:"invoice_id"`
	Amount    decimal.Decimal `json:"amount"`
}

// WithRuntimeContext attaches route metadata to ctx.
func WithRuntimeContext(ctx context.Context, runtime RuntimeContext) context.Context {
	return context.WithValue(ctx, runtimeContextKey{}, runtime)
}
