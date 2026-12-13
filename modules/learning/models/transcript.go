package models

import (
	"time"

	academicsmodels "app/modules/academics/models"
	peoplemodels "app/modules/people/models"
	platformmodels "app/modules/platform/models"
)

// TranscriptStatus is the lifecycle of a transcript.
type TranscriptStatus string

const (
	TranscriptStatusDraft     TranscriptStatus = "draft"
	TranscriptStatusPublished TranscriptStatus = "published"
	TranscriptStatusRevoked   TranscriptStatus = "revoked"
)

// Transcript is one student's academic record for one year, with subject lines.
type Transcript struct {
	ID             int64            `json:"id"`
	SchoolID       int64            `json:"school_id"`
	StudentID      int64            `json:"student_id"`
	AcademicYearID int64            `json:"academic_year_id"`
	Status         TranscriptStatus `json:"status" db:",default"`
	Notes          *string          `json:"notes"`
	GeneratedBy    *int64           `json:"generated_by"`
	GeneratedAt    *time.Time       `json:"generated_at"`
	PublishedAt    *time.Time       `json:"published_at"`
	CreatedAt      time.Time        `json:"created_at"`
	UpdatedAt      time.Time        `json:"updated_at"`

	School       *platformmodels.School        `json:"school,omitzero" model:"belongs_to"`
	Student      *peoplemodels.Student         `json:"student,omitzero" model:"belongs_to"`
	AcademicYear *academicsmodels.AcademicYear `json:"academic_year,omitzero" model:"belongs_to"`
	Lines        []TranscriptLine              `json:"lines,omitzero" model:"has_many"`
}
