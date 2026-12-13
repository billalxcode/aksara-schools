package models

import (
	"time"

	"go.laravel.com/date"

	appmodels "app/models"
)

// IncidentStatus is the state of a discipline incident.
type IncidentStatus string

const (
	IncidentStatusOpen     IncidentStatus = "open"
	IncidentStatusResolved IncidentStatus = "resolved"
	IncidentStatusClosed   IncidentStatus = "closed"
)

// Valid reports whether s is a status the application recognizes.
func (s IncidentStatus) Valid() bool {
	return s == IncidentStatusOpen || s == IncidentStatusResolved || s == IncidentStatusClosed
}

// DisciplineIncident is one reported violation by one student. Points are a
// snapshot of the category at recording time.
type DisciplineIncident struct {
	ID          int64          `json:"id"`
	SchoolID    int64          `json:"school_id"`
	StudentID   int64          `json:"student_id"`
	CategoryID  int64          `json:"category_id"`
	ReportedBy  *int64         `json:"reported_by"`
	OccurredOn  date.Date      `json:"occurred_on"`
	Description string         `json:"description"`
	ActionTaken *string        `json:"action_taken"`
	Points      int            `json:"points"`
	Status      IncidentStatus `json:"status" db:",default"`
	ResolvedAt  *time.Time     `json:"resolved_at"`
	ResolvedBy  *int64         `json:"resolved_by"`
	CreatedAt   time.Time      `json:"created_at"`
	UpdatedAt   time.Time      `json:"updated_at"`

	Student  *Student            `json:"student,omitzero" model:"belongs_to"`
	Category *DisciplineCategory `json:"category,omitzero" model:"belongs_to"`
	Reporter *appmodels.User     `json:"reporter,omitzero" model:"belongs_to,foreign_key=reported_by"`
	Resolver *appmodels.User     `json:"resolver,omitzero" model:"belongs_to,foreign_key=resolved_by"`
}
