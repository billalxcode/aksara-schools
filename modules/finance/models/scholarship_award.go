package models

import (
	"time"

	"go.laravel.com/date"

	academicsmodels "app/modules/academics/models"
	peoplemodels "app/modules/people/models"
)

// AwardStatus is the state of one scholarship award.
type AwardStatus string

const (
	AwardStatusActive  AwardStatus = "active"
	AwardStatusEnded   AwardStatus = "ended"
	AwardStatusRevoked AwardStatus = "revoked"
)

// Valid reports whether s is a status the application recognizes.
func (s AwardStatus) Valid() bool {
	return s == AwardStatusActive || s == AwardStatusEnded || s == AwardStatusRevoked
}

// ScholarshipAward gives one program to one student for a period.
type ScholarshipAward struct {
	ID             int64       `json:"id"`
	SchoolID       int64       `json:"school_id"`
	ProgramID      int64       `json:"program_id"`
	StudentID      int64       `json:"student_id"`
	AcademicYearID *int64      `json:"academic_year_id"`
	AwardedOn      date.Date   `json:"awarded_on"`
	EndedOn        *date.Date  `json:"ended_on"`
	Status         AwardStatus `json:"status" db:",default"`
	Note           *string     `json:"note"`
	CreatedAt      time.Time   `json:"created_at"`
	UpdatedAt      time.Time   `json:"updated_at"`

	Program      *ScholarshipProgram           `json:"program,omitzero" model:"belongs_to"`
	Student      *peoplemodels.Student         `json:"student,omitzero" model:"belongs_to"`
	AcademicYear *academicsmodels.AcademicYear `json:"academic_year,omitzero" model:"belongs_to"`
}
