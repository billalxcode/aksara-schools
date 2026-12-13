package models

import (
	"time"

	"go.laravel.com/date"
)

// Term is one semester of an academic year.
type Term struct {
	ID             int64              `json:"id"`
	SchoolID       int64              `json:"school_id"`
	AcademicYearID int64              `json:"academic_year_id"`
	Name           string             `json:"name"`
	Sequence       int                `json:"sequence"`
	StartsOn       date.Date          `json:"starts_on"`
	EndsOn         date.Date          `json:"ends_on"`
	Status         AcademicYearStatus `json:"status" db:",default"`
	CreatedAt      time.Time          `json:"created_at"`
	UpdatedAt      time.Time          `json:"updated_at"`

	AcademicYear *AcademicYear `json:"academic_year,omitzero" model:"belongs_to"`
}
