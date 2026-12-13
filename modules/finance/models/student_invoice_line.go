package models

import (
	"time"

	"go.laravel.com/numeric"
)

// StudentInvoiceLine is one charge on an invoice.
type StudentInvoiceLine struct {
	ID          int64           `json:"id"`
	SchoolID    int64           `json:"school_id"`
	InvoiceID   int64           `json:"invoice_id"`
	FeeTypeID   *int64          `json:"fee_type_id"`
	Description string          `json:"description"`
	Amount      numeric.Decimal `json:"amount"`
	CreatedAt   time.Time       `json:"created_at"`
	UpdatedAt   time.Time       `json:"updated_at"`

	Invoice *StudentInvoice `json:"invoice,omitzero" model:"belongs_to"`
	FeeType *StudentFeeType `json:"fee_type,omitzero" model:"belongs_to"`
}
