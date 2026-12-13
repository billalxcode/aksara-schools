package models

import (
	"time"

	"go.laravel.com/date"

	academicsmodels "app/modules/academics/models"
	platformmodels "app/modules/platform/models"
)

// EnrollmentType is why a student is enrolled.
type EnrollmentType string

const (
	EnrollmentTypeNew          EnrollmentType = "new"
	EnrollmentTypeReturning    EnrollmentType = "returning"
	EnrollmentTypeTransferIn   EnrollmentType = "transfer_in"
	EnrollmentTypeTransferOut  EnrollmentType = "transfer_out"
	EnrollmentTypeReEnrollment EnrollmentType = "re_enrollment"
	EnrollmentTypeSpecial      EnrollmentType = "special"
)

// Valid reports whether t is an enrollment type the application recognizes.
func (t EnrollmentType) Valid() bool {
	switch t {
	case EnrollmentTypeNew, EnrollmentTypeReturning, EnrollmentTypeTransferIn,
		EnrollmentTypeTransferOut, EnrollmentTypeReEnrollment, EnrollmentTypeSpecial:
		return true
	}

	return false
}

// EnrollmentStatus is the state of one enrollment row.
type EnrollmentStatus string

const (
	EnrollmentStatusEnrolled       EnrollmentStatus = "enrolled"
	EnrollmentStatusTransferredOut EnrollmentStatus = "transferred_out"
	EnrollmentStatusWithdrawn      EnrollmentStatus = "withdrawn"
	EnrollmentStatusCompleted      EnrollmentStatus = "completed"
	EnrollmentStatusCancelled      EnrollmentStatus = "cancelled"
)

// Enrollment places a student in a class for an academic year. Ending a row
// (transfer or withdrawal) keeps it as history.
type Enrollment struct {
	ID             int64            `json:"id"`
	SchoolID       int64            `json:"school_id"`
	StudentID      int64            `json:"student_id"`
	ClassID        int64            `json:"class_id"`
	AcademicYearID int64            `json:"academic_year_id"`
	Type           EnrollmentType   `json:"type"`
	Status         EnrollmentStatus `json:"status" db:",default"`
	StartedOn      date.Date        `json:"started_on"`
	EndedOn        *date.Date       `json:"ended_on"`
	CreatedAt      time.Time        `json:"created_at"`
	UpdatedAt      time.Time        `json:"updated_at"`

	School       *platformmodels.School        `json:"school,omitzero" model:"belongs_to"`
	Student      *Student                      `json:"student,omitzero" model:"belongs_to"`
	Class        *academicsmodels.Class        `json:"class,omitzero" model:"belongs_to"`
	AcademicYear *academicsmodels.AcademicYear `json:"academic_year,omitzero" model:"belongs_to"`
}
