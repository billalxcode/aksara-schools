package models

import (
	"time"

	"go.laravel.com/date"
	"go.laravel.com/numeric"

	appmodels "app/models"
	peoplemodels "app/modules/people/models"
)

// PaymentMethod is how a payment was made. Gateway details are not built yet.
type PaymentMethod string

const (
	PaymentMethodCash         PaymentMethod = "cash"
	PaymentMethodBankTransfer PaymentMethod = "bank_transfer"
	PaymentMethodQRIS         PaymentMethod = "qris"
	PaymentMethodEWallet      PaymentMethod = "ewallet"
	PaymentMethodCard         PaymentMethod = "card"
)

// Valid reports whether m is a method the application recognizes.
func (m PaymentMethod) Valid() bool {
	switch m {
	case PaymentMethodCash, PaymentMethodBankTransfer, PaymentMethodQRIS, PaymentMethodEWallet, PaymentMethodCard:
		return true
	}

	return false
}

// StudentPayment is one manual payment against one invoice.
type StudentPayment struct {
	ID         int64           `json:"id"`
	SchoolID   int64           `json:"school_id"`
	InvoiceID  int64           `json:"invoice_id"`
	StudentID  int64           `json:"student_id"`
	Amount     numeric.Decimal `json:"amount"`
	Method     PaymentMethod   `json:"method"`
	Reference  *string         `json:"reference"`
	PaidOn     date.Date       `json:"paid_on"`
	Notes      *string         `json:"notes"`
	RecordedBy *int64          `json:"recorded_by"`
	CreatedAt  time.Time       `json:"created_at"`
	UpdatedAt  time.Time       `json:"updated_at"`

	Invoice  *StudentInvoice       `json:"invoice,omitzero" model:"belongs_to"`
	Student  *peoplemodels.Student `json:"student,omitzero" model:"belongs_to"`
	Recorder *appmodels.User       `json:"recorder,omitzero" model:"belongs_to,foreign_key=recorded_by"`
	Receipt  *StudentReceipt       `json:"receipt,omitzero" model:"has_one,foreign_key=payment_id"`
}
