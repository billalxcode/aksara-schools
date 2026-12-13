package models

import (
	"time"

	"go.laravel.com/date"

	appmodels "app/models"
	documentsmodels "app/modules/documents/models"
	platformmodels "app/modules/platform/models"
)

// EmploymentType is a teacher's employment arrangement.
type EmploymentType string

const (
	EmploymentPermanent EmploymentType = "permanent"
	EmploymentTemporary EmploymentType = "temporary"
	EmploymentContract  EmploymentType = "contract"
	EmploymentHonorary  EmploymentType = "honorary"
	EmploymentIntern    EmploymentType = "intern"
	EmploymentRetired   EmploymentType = "retired"
	EmploymentPartTime  EmploymentType = "part_time"
	EmploymentVolunteer EmploymentType = "volunteer"
)

// Valid reports whether t is an employment type the application
// recognizes.
func (t EmploymentType) Valid() bool {
	switch t {
	case EmploymentPermanent, EmploymentTemporary, EmploymentContract, EmploymentHonorary,
		EmploymentIntern, EmploymentRetired, EmploymentPartTime, EmploymentVolunteer:
		return true
	}

	return false
}

// EmploymentStatus is a teacher's current working state.
type EmploymentStatus string

const (
	EmploymentStatusActive    EmploymentStatus = "active"
	EmploymentStatusInactive  EmploymentStatus = "inactive"
	EmploymentStatusSuspended EmploymentStatus = "suspended"
	EmploymentStatusOnLeave   EmploymentStatus = "on_leave"
	EmploymentStatusResigned  EmploymentStatus = "resigned"
	EmploymentStatusRetired   EmploymentStatus = "retired"
	EmploymentStatusArchived  EmploymentStatus = "archived"
)

// Valid reports whether s is a status the application recognizes.
func (s EmploymentStatus) Valid() bool {
	switch s {
	case EmploymentStatusActive, EmploymentStatusInactive, EmploymentStatusSuspended,
		EmploymentStatusOnLeave, EmploymentStatusResigned, EmploymentStatusRetired, EmploymentStatusArchived:
		return true
	}

	return false
}

// Teacher is a school's record of one teacher. Payroll and HR documents are
// separate.
type Teacher struct {
	ID               int64            `json:"id"`
	SchoolID         int64            `json:"school_id"`
	UserID           *int64           `json:"user_id"`
	PhotoFileID      *int64           `json:"photo_file_id"`
	EmployeeNumber   string           `json:"employee_number"`
	NUPTK            *string          `json:"nuptk"`
	Name             string           `json:"name"`
	Gender           Gender           `json:"gender"`
	DateOfBirth      *date.Date       `json:"date_of_birth"`
	Email            *string          `json:"email"`
	Phone            *string          `json:"phone"`
	EmploymentType   EmploymentType   `json:"employment_type"`
	EmploymentStatus EmploymentStatus `json:"employment_status" db:",default"`
	JoinedOn         *date.Date       `json:"joined_on"`
	ArchivedAt       *time.Time       `json:"archived_at"`
	CreatedAt        time.Time        `json:"created_at"`
	UpdatedAt        time.Time        `json:"updated_at"`

	School *platformmodels.School `json:"school,omitzero" model:"belongs_to"`
	User   *appmodels.User        `json:"user,omitzero" model:"belongs_to"`
	Photo  *documentsmodels.File  `json:"photo,omitzero" model:"belongs_to,foreign_key=photo_file_id"`
}
