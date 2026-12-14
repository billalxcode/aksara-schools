package models

import (
	"time"

	academicsmodels "app/modules/academics/models"
)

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

	Class   *academicsmodels.Class   `json:"class,omitzero" model:"belongs_to"`
	Subject *academicsmodels.Subject `json:"subject,omitzero" model:"belongs_to"`
	Period  *TimetablePeriod         `json:"period,omitzero" model:"belongs_to"`
}
