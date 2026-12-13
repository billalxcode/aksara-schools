package models

import (
	"time"

	"go.laravel.com/date"

	platformmodels "app/modules/platform/models"
)

// AcademicYearStatus is the lifecycle of a school period. Transition rules
// are not decided yet.
type AcademicYearStatus string

const (
	AcademicYearStatusDraft     AcademicYearStatus = "draft"
	AcademicYearStatusPlanning  AcademicYearStatus = "planning"
	AcademicYearStatusActive    AcademicYearStatus = "active"
	AcademicYearStatusLocked    AcademicYearStatus = "locked"
	AcademicYearStatusCompleted AcademicYearStatus = "completed"
	AcademicYearStatusArchived  AcademicYearStatus = "archived"
)

// Valid reports whether s is a status the application recognizes.
func (s AcademicYearStatus) Valid() bool {
	switch s {
	case AcademicYearStatusDraft, AcademicYearStatusPlanning, AcademicYearStatusActive,
		AcademicYearStatusLocked, AcademicYearStatusCompleted, AcademicYearStatusArchived:
		return true
	}

	return false
}

// AcademicYear is one school year, labeled like 2026/2027.
type AcademicYear struct {
	ID        int64              `json:"id"`
	SchoolID  int64              `json:"school_id"`
	Label     string             `json:"label"`
	StartsOn  date.Date          `json:"starts_on"`
	EndsOn    date.Date          `json:"ends_on"`
	Status    AcademicYearStatus `json:"status" db:",default"`
	CreatedAt time.Time          `json:"created_at"`
	UpdatedAt time.Time          `json:"updated_at"`

	School *platformmodels.School `json:"school,omitzero" model:"belongs_to"`
	Terms  []Term                 `json:"terms,omitzero" model:"has_many"`
}
