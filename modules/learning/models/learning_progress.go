package models

import (
	"time"

	peoplemodels "app/modules/people/models"
)

// LearningProgress is one student's work on one lesson.
type LearningProgress struct {
	ID           int64      `json:"id"`
	SchoolID     int64      `json:"school_id"`
	LessonID     int64      `json:"lesson_id"`
	StudentID    int64      `json:"student_id"`
	SecondsSpent int        `json:"seconds_spent"`
	CompletedAt  *time.Time `json:"completed_at"`
	CreatedAt    time.Time  `json:"created_at"`
	UpdatedAt    time.Time  `json:"updated_at"`

	Lesson  *LearningLesson       `json:"lesson,omitzero" model:"belongs_to"`
	Student *peoplemodels.Student `json:"student,omitzero" model:"belongs_to"`
}

// TableName keeps the table name from the schema plan.
func (LearningProgress) TableName() string {
	return "learning_progress"
}
