package models

import (
	"time"

	platformmodels "app/modules/platform/models"
)

// Vendor is an external supplier.
type Vendor struct {
	ID          int64     `json:"id"`
	SchoolID    int64     `json:"school_id"`
	Code        string    `json:"code"`
	Name        string    `json:"name"`
	ContactName *string   `json:"contact_name"`
	Phone       *string   `json:"phone"`
	Email       *string   `json:"email"`
	IsActive    bool      `json:"is_active"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`

	School   *platformmodels.School `json:"school,omitzero" model:"belongs_to"`
	Expenses []Expense              `json:"expenses,omitzero" model:"has_many,foreign_key=vendor_id"`
}
