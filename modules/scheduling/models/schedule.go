package models

import "time"

// Schedule is one class's lesson slot: a subject taught by a teacher on a
// weekday in a timetable period.
type Schedule struct {
	ID             int64     `json:"id"`
	SchoolID       int64     `json:"school_id"`
	AcademicYearID int64     `json:"academic_year_id"`
	TermID         *int64    `json:"term_id"`
	ClassID        int64     `json:"class_id"`
	SubjectID      int64     `json:"subject_id"`
	TeacherID      int64     `json:"teacher_id"`
	PeriodID       int64     `json:"period_id"`
	DayOfWeek      int       `json:"day_of_week"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
}
