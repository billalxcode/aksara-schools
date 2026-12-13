package models

import (
	"time"

	"go.laravel.com/date"
	"go.laravel.com/numeric"

	academicsmodels "app/modules/academics/models"
	peoplemodels "app/modules/people/models"
	platformmodels "app/modules/platform/models"
)

// InvoiceStatus is the lifecycle of a student invoice. Payment statuses come
// with the payments feature.
type InvoiceStatus string

const (
	InvoiceStatusDraft     InvoiceStatus = "draft"
	InvoiceStatusIssued    InvoiceStatus = "issued"
	InvoiceStatusPaid      InvoiceStatus = "paid"
	InvoiceStatusCancelled InvoiceStatus = "cancelled"
)

// Valid reports whether s is a status the application recognizes.
func (s InvoiceStatus) Valid() bool {
	return s == InvoiceStatusDraft || s == InvoiceStatusIssued || s == InvoiceStatusPaid || s == InvoiceStatusCancelled
}

// StudentInvoice is one bill for one student.
type StudentInvoice struct {
	ID             int64           `json:"id"`
	SchoolID       int64           `json:"school_id"`
	StudentID      int64           `json:"student_id"`
	AcademicYearID *int64          `json:"academic_year_id"`
	TermID         *int64          `json:"term_id"`
	Number         *string         `json:"number"`
	IssuedOn       date.Date       `json:"issued_on"`
	DueOn          date.Date       `json:"due_on"`
	Status         InvoiceStatus   `json:"status" db:",default"`
	Total          numeric.Decimal `json:"total"`
	PaidAmount     numeric.Decimal `json:"paid_amount" db:",default"`
	Notes          *string         `json:"notes"`
	CreatedAt      time.Time       `json:"created_at"`
	UpdatedAt      time.Time       `json:"updated_at"`

	School       *platformmodels.School        `json:"school,omitzero" model:"belongs_to"`
	Student      *peoplemodels.Student         `json:"student,omitzero" model:"belongs_to"`
	AcademicYear *academicsmodels.AcademicYear `json:"academic_year,omitzero" model:"belongs_to"`
	Term         *academicsmodels.Term         `json:"term,omitzero" model:"belongs_to"`
	Lines        []StudentInvoiceLine          `json:"lines,omitzero" model:"has_many,foreign_key=invoice_id"`
}
