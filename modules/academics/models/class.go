package models

import (
	"time"

	platformmodels "app/modules/platform/models"
)

// Class is one section of a grade (and optional track) in an academic year.
type Class struct {
	ID             int64           `json:"id"`
	SchoolID       int64           `json:"school_id"`
	AcademicYearID int64           `json:"academic_year_id"`
	GradeLevelID   int64           `json:"grade_level_id"`
	TrackID        *int64          `json:"track_id"`
	Section        string          `json:"section"`
	Code           string          `json:"code"`
	DisplayName    string          `json:"display_name"`
	Capacity       int             `json:"capacity"`
	Status         StructureStatus `json:"status" db:",default"`
	CreatedAt      time.Time       `json:"created_at"`
	UpdatedAt      time.Time       `json:"updated_at"`

	School       *platformmodels.School `json:"school,omitzero" model:"belongs_to"`
	AcademicYear *AcademicYear          `json:"academic_year,omitzero" model:"belongs_to"`
	GradeLevel   *GradeLevel            `json:"grade_level,omitzero" model:"belongs_to"`
	Track        *Track                 `json:"track,omitzero" model:"belongs_to"`
}
