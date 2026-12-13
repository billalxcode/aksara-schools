package models

import (
	"time"

	"go.laravel.com/numeric"

	academicsmodels "app/modules/academics/models"
	peoplemodels "app/modules/people/models"
	platformmodels "app/modules/platform/models"
)

// AssessmentType is the kind of assessment.
type AssessmentType string

const (
	AssessmentFormative AssessmentType = "formative"
	AssessmentSummative AssessmentType = "summative"
	AssessmentQuiz      AssessmentType = "quiz"
	AssessmentMidterm   AssessmentType = "midterm"
	AssessmentFinal     AssessmentType = "final"
	AssessmentPractical AssessmentType = "practical"
	AssessmentProject   AssessmentType = "project"
	AssessmentRemedial  AssessmentType = "remedial"
	AssessmentMakeup    AssessmentType = "makeup"
	AssessmentCustom    AssessmentType = "custom"
)

// Valid reports whether t is an assessment type the application recognizes.
func (t AssessmentType) Valid() bool {
	switch t {
	case AssessmentFormative, AssessmentSummative, AssessmentQuiz, AssessmentMidterm,
		AssessmentFinal, AssessmentPractical, AssessmentProject, AssessmentRemedial,
		AssessmentMakeup, AssessmentCustom:
		return true
	}

	return false
}

// AssessmentStatus is the lifecycle of an assessment.
type AssessmentStatus string

const (
	AssessmentStatusDraft     AssessmentStatus = "draft"
	AssessmentStatusPublished AssessmentStatus = "published"
	AssessmentStatusLocked    AssessmentStatus = "locked"
	AssessmentStatusArchived  AssessmentStatus = "archived"
)

// Assessment is one scored test of a class and subject.
type Assessment struct {
	ID          int64            `json:"id"`
	SchoolID    int64            `json:"school_id"`
	ClassID     int64            `json:"class_id"`
	SubjectID   int64            `json:"subject_id"`
	TeacherID   int64            `json:"teacher_id"`
	TermID      *int64           `json:"term_id"`
	CategoryID  *int64           `json:"category_id"`
	Title       string           `json:"title"`
	Type        AssessmentType   `json:"type"`
	MaxScore    numeric.Decimal  `json:"max_score"`
	ScheduledAt *time.Time       `json:"scheduled_at"`
	Status      AssessmentStatus `json:"status" db:",default"`
	CreatedAt   time.Time        `json:"created_at"`
	UpdatedAt   time.Time        `json:"updated_at"`

	School   *platformmodels.School   `json:"school,omitzero" model:"belongs_to"`
	Class    *academicsmodels.Class   `json:"class,omitzero" model:"belongs_to"`
	Subject  *academicsmodels.Subject `json:"subject,omitzero" model:"belongs_to"`
	Teacher  *peoplemodels.Teacher    `json:"teacher,omitzero" model:"belongs_to"`
	Term     *academicsmodels.Term    `json:"term,omitzero" model:"belongs_to"`
	Category *AssessmentCategory      `json:"category,omitzero" model:"belongs_to"`
	Scores   []AssessmentScore        `json:"scores,omitzero" model:"has_many"`
}
