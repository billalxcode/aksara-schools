package models

import (
	"time"

	"go.laravel.com/numeric"

	peoplemodels "app/modules/people/models"
)

// PayrollItem is one employee's pay in a run. Exactly one of TeacherID and
// StaffID is set.
type PayrollItem struct {
	ID           int64           `json:"id"`
	SchoolID     int64           `json:"school_id"`
	PayrollRunID int64           `json:"payroll_run_id"`
	TeacherID    *int64          `json:"teacher_id"`
	StaffID      *int64          `json:"staff_id"`
	BaseSalary   numeric.Decimal `json:"base_salary"`
	Allowances   numeric.Decimal `json:"allowances" db:",default"`
	Deductions   numeric.Decimal `json:"deductions" db:",default"`
	NetSalary    numeric.Decimal `json:"net_salary"`
	Note         *string         `json:"note"`
	CreatedAt    time.Time       `json:"created_at"`
	UpdatedAt    time.Time       `json:"updated_at"`

	Run     *PayrollRun           `json:"run,omitzero" model:"belongs_to,foreign_key=payroll_run_id"`
	Teacher *peoplemodels.Teacher `json:"teacher,omitzero" model:"belongs_to"`
	Staff   *peoplemodels.Staff   `json:"staff,omitzero" model:"belongs_to"`
}
