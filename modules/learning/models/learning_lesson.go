package models

import "time"

// LessonStatus is the lifecycle of a lesson.
type LessonStatus string

const (
	LessonStatusDraft     LessonStatus = "draft"
	LessonStatusPublished LessonStatus = "published"
	LessonStatusArchived  LessonStatus = "archived"
)

// LearningLesson is one ordered unit of a course.
type LearningLesson struct {
	ID        int64        `json:"id"`
	SchoolID  int64        `json:"school_id"`
	CourseID  int64        `json:"course_id"`
	Title     string       `json:"title"`
	Content   *string      `json:"content"`
	Position  int          `json:"position"`
	Status    LessonStatus `json:"status" db:",default"`
	ReleaseAt *time.Time   `json:"release_at"`
	CreatedAt time.Time    `json:"created_at"`
	UpdatedAt time.Time    `json:"updated_at"`

	Course   *LearningCourse    `json:"course,omitzero" model:"belongs_to"`
	Progress []LearningProgress `json:"progress,omitzero" model:"has_many"`
}
