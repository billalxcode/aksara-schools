package models

import (
	"time"

	"go.laravel.com/numeric"

	appmodels "app/models"
	peoplemodels "app/modules/people/models"
)

// AssessmentScore is one student's score on one assessment.
type AssessmentScore struct {
	ID           int64            `json:"id"`
	SchoolID     int64            `json:"school_id"`
	AssessmentID int64            `json:"assessment_id"`
	StudentID    int64            `json:"student_id"`
	Score        *numeric.Decimal `json:"score"`
	GradedBy     *int64           `json:"graded_by"`
	GradedAt     *time.Time       `json:"graded_at"`
	CreatedAt    time.Time        `json:"created_at"`
	UpdatedAt    time.Time        `json:"updated_at"`

	Assessment *Assessment           `json:"assessment,omitzero" model:"belongs_to"`
	Student    *peoplemodels.Student `json:"student,omitzero" model:"belongs_to"`
	Grader     *appmodels.User       `json:"grader,omitzero" model:"belongs_to,foreign_key=graded_by"`
}
