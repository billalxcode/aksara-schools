package models

import (
	"time"

	platformmodels "app/modules/platform/models"
)

// IncidentSeverity is how serious a violation is.
type IncidentSeverity string

const (
	IncidentSeverityMinor    IncidentSeverity = "minor"
	IncidentSeverityModerate IncidentSeverity = "moderate"
	IncidentSeverityMajor    IncidentSeverity = "major"
)

// Valid reports whether s is a severity the application recognizes.
func (s IncidentSeverity) Valid() bool {
	return s == IncidentSeverityMinor || s == IncidentSeverityModerate || s == IncidentSeverityMajor
}

// DisciplineCategory is a school-defined violation with points.
type DisciplineCategory struct {
	ID        int64            `json:"id"`
	SchoolID  int64            `json:"school_id"`
	Code      string           `json:"code"`
	Name      string           `json:"name"`
	Severity  IncidentSeverity `json:"severity" db:",default"`
	Points    int              `json:"points"`
	CreatedAt time.Time        `json:"created_at"`
	UpdatedAt time.Time        `json:"updated_at"`

	School *platformmodels.School `json:"school,omitzero" model:"belongs_to"`
}
