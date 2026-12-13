package models

import (
	"time"

	"go.laravel.com/numeric"

	appmodels "app/models"
	peoplemodels "app/modules/people/models"
)

// PaymentMethod is how a canteen sale was paid.
type PaymentMethod string

const (
	PaymentCash         PaymentMethod = "cash"
	PaymentQRIS         PaymentMethod = "qris"
	PaymentEWallet      PaymentMethod = "ewallet"
	PaymentCard         PaymentMethod = "card"
	PaymentBankTransfer PaymentMethod = "bank_transfer"
	PaymentBalance      PaymentMethod = "balance"
)

// Valid reports whether m is a method the application recognizes.
func (m PaymentMethod) Valid() bool {
	switch m {
	case PaymentCash, PaymentQRIS, PaymentEWallet, PaymentCard, PaymentBankTransfer, PaymentBalance:
		return true
	}

	return false
}

// CanteenSale is one sale line with its price snapshot.
type CanteenSale struct {
	ID            int64           `json:"id"`
	SchoolID      int64           `json:"school_id"`
	ProductID     int64           `json:"product_id"`
	StudentID     *int64          `json:"student_id"`
	Quantity      int             `json:"quantity"`
	UnitPrice     numeric.Decimal `json:"unit_price"`
	Total         numeric.Decimal `json:"total"`
	PaymentMethod PaymentMethod   `json:"payment_method"`
	SoldAt        time.Time       `json:"sold_at"`
	RecordedBy    *int64          `json:"recorded_by"`
	CreatedAt     time.Time       `json:"created_at"`
	UpdatedAt     time.Time       `json:"updated_at"`

	Product  *CanteenProduct       `json:"product,omitzero" model:"belongs_to"`
	Student  *peoplemodels.Student `json:"student,omitzero" model:"belongs_to"`
	Recorder *appmodels.User       `json:"recorder,omitzero" model:"belongs_to,foreign_key=recorded_by"`
}
