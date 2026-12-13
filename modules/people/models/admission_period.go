package models

import (
	"time"

	academicsmodels "app/modules/academics/models"
	platformmodels "app/modules/platform/models"
)

// PeriodStatus is the state of an admission period.
type PeriodStatus string

const (
	PeriodStatusOpen     PeriodStatus = "open"
	PeriodStatusClosed   PeriodStatus = "closed"
	PeriodStatusArchived PeriodStatus = "archived"
)

// AdmissionPeriod is one registration window for a grade in an academic year.
type AdmissionPeriod struct {
	ID             int64        `json:"id"`
	SchoolID       int64        `json:"school_id"`
	AcademicYearID int64        `json:"academic_year_id"`
	GradeLevelID   int64        `json:"grade_level_id"`
	Name           string       `json:"name"`
	OpensAt        time.Time    `json:"opens_at"`
	ClosesAt       time.Time    `json:"closes_at"`
	Capacity       int          `json:"capacity"`
	Status         PeriodStatus `json:"status" db:",default"`
	CreatedAt      time.Time    `json:"created_at"`
	UpdatedAt      time.Time    `json:"updated_at"`

	School       *platformmodels.School        `json:"school,omitzero" model:"belongs_to"`
	AcademicYear *academicsmodels.AcademicYear `json:"academic_year,omitzero" model:"belongs_to"`
	GradeLevel   *academicsmodels.GradeLevel   `json:"grade_level,omitzero" model:"belongs_to"`
	Applications []AdmissionApplication        `json:"applications,omitzero" model:"has_many"`
}
