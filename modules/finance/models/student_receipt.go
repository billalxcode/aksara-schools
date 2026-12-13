package models

import (
	"time"

	"go.laravel.com/date"
)

// StudentReceipt is the numbered acknowledgement of one payment.
type StudentReceipt struct {
	ID        int64     `json:"id"`
	SchoolID  int64     `json:"school_id"`
	PaymentID int64     `json:"payment_id"`
	Number    *string   `json:"number"`
	IssuedOn  date.Date `json:"issued_on"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`

	Payment *StudentPayment `json:"payment,omitzero" model:"belongs_to"`
}
