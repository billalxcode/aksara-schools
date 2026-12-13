package models

import (
	"time"

	platformmodels "app/modules/platform/models"
	"go.laravel.com/numeric"
)

// StudentFeeType is a school-defined charge such as tuition or an exam fee.
type StudentFeeType struct {
	ID            int64           `json:"id"`
	SchoolID      int64           `json:"school_id"`
	Code          string          `json:"code"`
	Name          string          `json:"name"`
	DefaultAmount numeric.Decimal `json:"default_amount"`
	CreatedAt     time.Time       `json:"created_at"`
	UpdatedAt     time.Time       `json:"updated_at"`

	School       *platformmodels.School `json:"school,omitzero" model:"belongs_to"`
	InvoiceLines []StudentInvoiceLine   `json:"invoice_lines,omitzero" model:"has_many,foreign_key=fee_type_id"`
}
