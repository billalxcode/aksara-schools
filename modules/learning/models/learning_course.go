package models

import (
	"time"

	academicsmodels "app/modules/academics/models"
	peoplemodels "app/modules/people/models"
	platformmodels "app/modules/platform/models"
)

// CourseStatus is the lifecycle of a learning course.
type CourseStatus string

const (
	CourseStatusDraft     CourseStatus = "draft"
	CourseStatusPublished CourseStatus = "published"
	CourseStatusScheduled CourseStatus = "scheduled"
	CourseStatusArchived  CourseStatus = "archived"
)

// LearningCourse is one class's materials for one subject in a year.
type LearningCourse struct {
	ID             int64        `json:"id"`
	SchoolID       int64        `json:"school_id"`
	ClassID        int64        `json:"class_id"`
	SubjectID      int64        `json:"subject_id"`
	TeacherID      int64        `json:"teacher_id"`
	AcademicYearID int64        `json:"academic_year_id"`
	TermID         *int64       `json:"term_id"`
	Title          string       `json:"title"`
	Description    *string      `json:"description"`
	Status         CourseStatus `json:"status" db:",default"`
	ReleaseAt      *time.Time   `json:"release_at"`
	CreatedAt      time.Time    `json:"created_at"`
	UpdatedAt      time.Time    `json:"updated_at"`

	School       *platformmodels.School        `json:"school,omitzero" model:"belongs_to"`
	Class        *academicsmodels.Class        `json:"class,omitzero" model:"belongs_to"`
	Subject      *academicsmodels.Subject      `json:"subject,omitzero" model:"belongs_to"`
	Teacher      *peoplemodels.Teacher         `json:"teacher,omitzero" model:"belongs_to"`
	AcademicYear *academicsmodels.AcademicYear `json:"academic_year,omitzero" model:"belongs_to"`
	Term         *academicsmodels.Term         `json:"term,omitzero" model:"belongs_to"`
	Lessons      []LearningLesson              `json:"lessons,omitzero" model:"has_many,foreign_key=course_id"`
}
