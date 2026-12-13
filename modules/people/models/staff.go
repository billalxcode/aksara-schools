package models

import (
	"time"

	"go.laravel.com/date"

	appmodels "app/models"
	academicsmodels "app/modules/academics/models"
	documentsmodels "app/modules/documents/models"
	platformmodels "app/modules/platform/models"
)

// Staff is a school's record of a non-teaching employee. Payroll, shifts, and
// HR documents are separate.
type Staff struct {
	ID               int64            `json:"id"`
	SchoolID         int64            `json:"school_id"`
	UserID           *int64           `json:"user_id"`
	PhotoFileID      *int64           `json:"photo_file_id"`
	DepartmentID     *int64           `json:"department_id"`
	EmployeeNumber   string           `json:"employee_number"`
	Name             string           `json:"name"`
	Gender           Gender           `json:"gender"`
	DateOfBirth      *date.Date       `json:"date_of_birth"`
	Email            *string          `json:"email"`
	Phone            *string          `json:"phone"`
	Position         string           `json:"position"`
	EmploymentType   EmploymentType   `json:"employment_type"`
	EmploymentStatus EmploymentStatus `json:"employment_status" db:",default"`
	JoinedOn         *date.Date       `json:"joined_on"`
	ArchivedAt       *time.Time       `json:"archived_at"`
	CreatedAt        time.Time        `json:"created_at"`
	UpdatedAt        time.Time        `json:"updated_at"`

	School     *platformmodels.School      `json:"school,omitzero" model:"belongs_to"`
	User       *appmodels.User             `json:"user,omitzero" model:"belongs_to"`
	Photo      *documentsmodels.File       `json:"photo,omitzero" model:"belongs_to,foreign_key=photo_file_id"`
	Department *academicsmodels.Department `json:"department,omitzero" model:"belongs_to"`
}
