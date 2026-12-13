package models

import (
	"time"

	appmodels "app/models"
	peoplemodels "app/modules/people/models"
)

// HealthVisitStatus is the state of a clinic visit.
type HealthVisitStatus string

const (
	HealthVisitOpen     HealthVisitStatus = "open"
	HealthVisitTreated  HealthVisitStatus = "treated"
	HealthVisitReferred HealthVisitStatus = "referred"
	HealthVisitClosed   HealthVisitStatus = "closed"
)

// Valid reports whether s is a status the application recognizes.
func (s HealthVisitStatus) Valid() bool {
	return s == HealthVisitOpen || s == HealthVisitTreated || s == HealthVisitReferred || s == HealthVisitClosed
}

// HealthVisit is one clinic (UKS) visit by a student.
type HealthVisit struct {
	ID         int64             `json:"id"`
	SchoolID   int64             `json:"school_id"`
	StudentID  int64             `json:"student_id"`
	VisitedAt  time.Time         `json:"visited_at"`
	Complaint  string            `json:"complaint"`
	Action     *string           `json:"action"`
	AttendedBy *int64            `json:"attended_by"`
	Status     HealthVisitStatus `json:"status" db:",default"`
	ResolvedAt *time.Time        `json:"resolved_at"`
	CreatedAt  time.Time         `json:"created_at"`
	UpdatedAt  time.Time         `json:"updated_at"`

	Student   *peoplemodels.Student `json:"student,omitzero" model:"belongs_to"`
	Attendant *appmodels.User       `json:"attendant,omitzero" model:"belongs_to,foreign_key=attended_by"`
}

// TableName keeps the table name from the schema plan.
func (HealthVisit) TableName() string {
	return "student_health_visits"
}
