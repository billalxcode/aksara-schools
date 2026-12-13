package models

import (
	"time"

	"go.laravel.com/date"
	"go.laravel.com/numeric"

	appmodels "app/models"
	platformmodels "app/modules/platform/models"
)

// ExpenseStatus is the lifecycle of an expense.
type ExpenseStatus string

const (
	ExpenseDraft     ExpenseStatus = "draft"
	ExpenseApproved  ExpenseStatus = "approved"
	ExpensePaid      ExpenseStatus = "paid"
	ExpenseCancelled ExpenseStatus = "cancelled"
)

// Valid reports whether s is a status the application recognizes.
func (s ExpenseStatus) Valid() bool {
	return s == ExpenseDraft || s == ExpenseApproved || s == ExpensePaid || s == ExpenseCancelled
}

// Expense is one school expenditure.
type Expense struct {
	ID          int64           `json:"id"`
	SchoolID    int64           `json:"school_id"`
	VendorID    *int64          `json:"vendor_id"`
	Category    *string         `json:"category"`
	Description string          `json:"description"`
	Amount      numeric.Decimal `json:"amount"`
	ExpenseDate date.Date       `json:"expense_date"`
	Status      ExpenseStatus   `json:"status" db:",default"`
	ApprovedBy  *int64          `json:"approved_by"`
	ApprovedAt  *time.Time      `json:"approved_at"`
	PaidAt      *time.Time      `json:"paid_at"`
	CreatedBy   *int64          `json:"created_by"`
	CreatedAt   time.Time       `json:"created_at"`
	UpdatedAt   time.Time       `json:"updated_at"`

	School   *platformmodels.School `json:"school,omitzero" model:"belongs_to"`
	Vendor   *Vendor                `json:"vendor,omitzero" model:"belongs_to"`
	Approver *appmodels.User        `json:"approver,omitzero" model:"belongs_to,foreign_key=approved_by"`
	Creator  *appmodels.User        `json:"creator,omitzero" model:"belongs_to,foreign_key=created_by"`
}
