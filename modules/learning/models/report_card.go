package models

import (
	"time"

	academicsmodels "app/modules/academics/models"
	peoplemodels "app/modules/people/models"
	platformmodels "app/modules/platform/models"
)

// ReportCardStatus is the lifecycle of a report card.
type ReportCardStatus string

const (
	ReportCardStatusDraft     ReportCardStatus = "draft"
	ReportCardStatusPublished ReportCardStatus = "published"
	ReportCardStatusArchived  ReportCardStatus = "archived"
)

// ReportCard is one student's report for one term, with subject lines copied
// from the gradebook.
type ReportCard struct {
	ID             int64            `json:"id"`
	SchoolID       int64            `json:"school_id"`
	StudentID      int64            `json:"student_id"`
	ClassID        int64            `json:"class_id"`
	AcademicYearID int64            `json:"academic_year_id"`
	TermID         int64            `json:"term_id"`
	Status         ReportCardStatus `json:"status" db:",default"`
	HomeroomNote   *string          `json:"homeroom_note"`
	PrincipalNote  *string          `json:"principal_note"`
	GeneratedBy    *int64           `json:"generated_by"`
	GeneratedAt    *time.Time       `json:"generated_at"`
	PublishedAt    *time.Time       `json:"published_at"`
	CreatedAt      time.Time        `json:"created_at"`
	UpdatedAt      time.Time        `json:"updated_at"`

	School       *platformmodels.School        `json:"school,omitzero" model:"belongs_to"`
	Student      *peoplemodels.Student         `json:"student,omitzero" model:"belongs_to"`
	Class        *academicsmodels.Class        `json:"class,omitzero" model:"belongs_to"`
	AcademicYear *academicsmodels.AcademicYear `json:"academic_year,omitzero" model:"belongs_to"`
	Term         *academicsmodels.Term         `json:"term,omitzero" model:"belongs_to"`
	Lines        []ReportCardLine              `json:"lines,omitzero" model:"has_many"`
}
