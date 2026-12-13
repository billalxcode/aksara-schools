package models

import (
	"time"

	platformmodels "app/modules/platform/models"
)

// PayrollStatus is the lifecycle of a payroll run.
type PayrollStatus string

const (
	PayrollDraft     PayrollStatus = "draft"
	PayrollProcessed PayrollStatus = "processed"
	PayrollPaid      PayrollStatus = "paid"
	PayrollCancelled PayrollStatus = "cancelled"
)

// PayrollRun is one period's payroll for the school.
type PayrollRun struct {
	ID          int64         `json:"id"`
	SchoolID    int64         `json:"school_id"`
	Period      string        `json:"period"`
	Status      PayrollStatus `json:"status" db:",default"`
	ProcessedAt *time.Time    `json:"processed_at"`
	Note        *string       `json:"note"`
	CreatedAt   time.Time     `json:"created_at"`
	UpdatedAt   time.Time     `json:"updated_at"`

	School *platformmodels.School `json:"school,omitzero" model:"belongs_to"`
	Items  []PayrollItem          `json:"items,omitzero" model:"has_many,foreign_key=payroll_run_id"`
}
