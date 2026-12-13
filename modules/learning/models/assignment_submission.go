package models

import (
	"time"

	"go.laravel.com/numeric"

	appmodels "app/models"
	documentsmodels "app/modules/documents/models"
	peoplemodels "app/modules/people/models"
)

// SubmissionStatus is the state of one student's work.
type SubmissionStatus string

const (
	SubmissionStatusSubmitted SubmissionStatus = "submitted"
	SubmissionStatusLate      SubmissionStatus = "late"
	SubmissionStatusGraded    SubmissionStatus = "graded"
)

// AssignmentSubmission is one student's answer to an assignment.
type AssignmentSubmission struct {
	ID           int64            `json:"id"`
	SchoolID     int64            `json:"school_id"`
	AssignmentID int64            `json:"assignment_id"`
	StudentID    int64            `json:"student_id"`
	Content      *string          `json:"content"`
	Link         *string          `json:"link"`
	FileID       *int64           `json:"file_id"`
	SubmittedAt  time.Time        `json:"submitted_at"`
	Status       SubmissionStatus `json:"status" db:",default"`
	Score        *numeric.Decimal `json:"score"`
	Feedback     *string          `json:"feedback"`
	GradedBy     *int64           `json:"graded_by"`
	GradedAt     *time.Time       `json:"graded_at"`
	CreatedAt    time.Time        `json:"created_at"`
	UpdatedAt    time.Time        `json:"updated_at"`

	Assignment *Assignment           `json:"assignment,omitzero" model:"belongs_to"`
	Student    *peoplemodels.Student `json:"student,omitzero" model:"belongs_to"`
	File       *documentsmodels.File `json:"file,omitzero" model:"belongs_to,foreign_key=file_id"`
	Grader     *appmodels.User       `json:"grader,omitzero" model:"belongs_to,foreign_key=graded_by"`
}
