package models

import (
	"time"

	"go.laravel.com/date"

	platformmodels "app/modules/platform/models"
)

// ApplicationStatus is the admission application state machine. Transitions
// live with the admissions actions.
type ApplicationStatus string

const (
	ApplicationDraft            ApplicationStatus = "draft"
	ApplicationSubmitted        ApplicationStatus = "submitted"
	ApplicationDocumentsPending ApplicationStatus = "documents_pending"
	ApplicationVerification     ApplicationStatus = "verification"
	ApplicationWaitlisted       ApplicationStatus = "waitlisted"
	ApplicationAccepted         ApplicationStatus = "accepted"
	ApplicationRejected         ApplicationStatus = "rejected"
	ApplicationOffered          ApplicationStatus = "offered"
	ApplicationOfferAccepted    ApplicationStatus = "offer_accepted"
	ApplicationOfferDeclined    ApplicationStatus = "offer_declined"
	ApplicationEnrolled         ApplicationStatus = "enrolled"
	ApplicationWithdrawn        ApplicationStatus = "withdrawn"
	ApplicationExpired          ApplicationStatus = "expired"
	ApplicationArchived         ApplicationStatus = "archived"
)

// Valid reports whether s is a status the application recognizes.
func (s ApplicationStatus) Valid() bool {
	switch s {
	case ApplicationDraft, ApplicationSubmitted, ApplicationDocumentsPending, ApplicationVerification,
		ApplicationWaitlisted, ApplicationAccepted, ApplicationRejected, ApplicationOffered,
		ApplicationOfferAccepted, ApplicationOfferDeclined, ApplicationEnrolled, ApplicationWithdrawn,
		ApplicationExpired, ApplicationArchived:
		return true
	}

	return false
}

// AdmissionApplication is one prospective student's registration.
type AdmissionApplication struct {
	ID                int64             `json:"id"`
	SchoolID          int64             `json:"school_id"`
	AdmissionPeriodID int64             `json:"admission_period_id"`
	ApplicationNumber *string           `json:"application_number"`
	StudentName       string            `json:"student_name"`
	Gender            Gender            `json:"gender"`
	DateOfBirth       date.Date         `json:"date_of_birth"`
	GuardianName      string            `json:"guardian_name"`
	GuardianEmail     string            `json:"guardian_email"`
	GuardianPhone     string            `json:"guardian_phone"`
	Address           *string           `json:"address"`
	PreviousSchool    *string           `json:"previous_school"`
	Status            ApplicationStatus `json:"status" db:",default"`
	SubmittedAt       *time.Time        `json:"submitted_at"`
	DecidedAt         *time.Time        `json:"decided_at"`
	CreatedAt         time.Time         `json:"created_at"`
	UpdatedAt         time.Time         `json:"updated_at"`

	School          *platformmodels.School `json:"school,omitzero" model:"belongs_to"`
	AdmissionPeriod *AdmissionPeriod       `json:"admission_period,omitzero" model:"belongs_to"`
}
