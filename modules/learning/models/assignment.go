package models

import (
	"time"

	"go.laravel.com/date"
	"go.laravel.com/numeric"

	academicsmodels "app/modules/academics/models"
	peoplemodels "app/modules/people/models"
	platformmodels "app/modules/platform/models"
)

// AssignmentStatus is the lifecycle of an assignment.
type AssignmentStatus string

const (
	AssignmentStatusDraft     AssignmentStatus = "draft"
	AssignmentStatusPublished AssignmentStatus = "published"
	AssignmentStatusClosed    AssignmentStatus = "closed"
	AssignmentStatusArchived  AssignmentStatus = "archived"
)

// Assignment is a task a teacher gives one class for one subject.
type Assignment struct {
	ID           int64            `json:"id"`
	SchoolID     int64            `json:"school_id"`
	ClassID      int64            `json:"class_id"`
	SubjectID    int64            `json:"subject_id"`
	TeacherID    int64            `json:"teacher_id"`
	TermID       *int64           `json:"term_id"`
	Title        string           `json:"title"`
	Instructions *string          `json:"instructions"`
	AssignedOn   date.Date        `json:"assigned_on"`
	DueAt        time.Time        `json:"due_at"`
	MaxScore     *numeric.Decimal `json:"max_score"`
	Status       AssignmentStatus `json:"status" db:",default"`
	CreatedAt    time.Time        `json:"created_at"`
	UpdatedAt    time.Time        `json:"updated_at"`

	School      *platformmodels.School   `json:"school,omitzero" model:"belongs_to"`
	Class       *academicsmodels.Class   `json:"class,omitzero" model:"belongs_to"`
	Subject     *academicsmodels.Subject `json:"subject,omitzero" model:"belongs_to"`
	Teacher     *peoplemodels.Teacher    `json:"teacher,omitzero" model:"belongs_to"`
	Term        *academicsmodels.Term    `json:"term,omitzero" model:"belongs_to"`
	Submissions []AssignmentSubmission   `json:"submissions,omitzero" model:"has_many"`
}
