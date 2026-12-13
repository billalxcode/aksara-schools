package models

import (
	"time"

	"go.laravel.com/numeric"

	appmodels "app/models"
	academicsmodels "app/modules/academics/models"
	peoplemodels "app/modules/people/models"
	platformmodels "app/modules/platform/models"
)

// GradeStatus is whether a final grade is visible to consumers.
type GradeStatus string

const (
	GradeStatusDraft     GradeStatus = "draft"
	GradeStatusPublished GradeStatus = "published"
)

// GradeEntry is one final grade for a student in a subject and term (or the
// whole year when TermID is nil).
type GradeEntry struct {
	ID           int64            `json:"id"`
	SchoolID     int64            `json:"school_id"`
	StudentID    int64            `json:"student_id"`
	SubjectID    int64            `json:"subject_id"`
	TermID       *int64           `json:"term_id"`
	NumericScore *numeric.Decimal `json:"numeric_score"`
	LetterGrade  *string          `json:"letter_grade"`
	Competency   *string          `json:"competency"`
	Narrative    *string          `json:"narrative"`
	Status       GradeStatus      `json:"status" db:",default"`
	EnteredBy    *int64           `json:"entered_by"`
	PublishedAt  *time.Time       `json:"published_at"`
	CreatedAt    time.Time        `json:"created_at"`
	UpdatedAt    time.Time        `json:"updated_at"`

	School        *platformmodels.School   `json:"school,omitzero" model:"belongs_to"`
	Student       *peoplemodels.Student    `json:"student,omitzero" model:"belongs_to"`
	Subject       *academicsmodels.Subject `json:"subject,omitzero" model:"belongs_to"`
	Term          *academicsmodels.Term    `json:"term,omitzero" model:"belongs_to"`
	EnteredByUser *appmodels.User          `json:"entered_by_user,omitzero" model:"belongs_to,foreign_key=entered_by"`
}
