package models

import (
	"time"

	"go.laravel.com/date"

	appmodels "app/models"
	academicsmodels "app/modules/academics/models"
	peoplemodels "app/modules/people/models"
	platformmodels "app/modules/platform/models"
)

// AttendanceStatus is one day's or period's mark.
type AttendanceStatus string

const (
	AttendancePresent    AttendanceStatus = "present"
	AttendanceAbsent     AttendanceStatus = "absent"
	AttendanceLate       AttendanceStatus = "late"
	AttendanceExcused    AttendanceStatus = "excused"
	AttendanceSick       AttendanceStatus = "sick"
	AttendancePermission AttendanceStatus = "permission"
	AttendanceEarlyLeave AttendanceStatus = "early_leave"
)

// Valid reports whether s is a status the application recognizes.
func (s AttendanceStatus) Valid() bool {
	switch s {
	case AttendancePresent, AttendanceAbsent, AttendanceLate, AttendanceExcused,
		AttendanceSick, AttendancePermission, AttendanceEarlyLeave:
		return true
	}

	return false
}

// AttendanceRecord marks one student for a date, either for the whole day
// (PeriodID nil) or for one timetable period.
type AttendanceRecord struct {
	ID             int64            `json:"id"`
	SchoolID       int64            `json:"school_id"`
	StudentID      int64            `json:"student_id"`
	ClassID        int64            `json:"class_id"`
	AcademicYearID int64            `json:"academic_year_id"`
	TermID         *int64           `json:"term_id"`
	Date           date.Date        `json:"date"`
	PeriodID       *int64           `json:"period_id"`
	Status         AttendanceStatus `json:"status"`
	Note           *string          `json:"note"`
	RecordedBy     *int64           `json:"recorded_by"`
	CreatedAt      time.Time        `json:"created_at"`
	UpdatedAt      time.Time        `json:"updated_at"`

	School       *platformmodels.School        `json:"school,omitzero" model:"belongs_to"`
	Student      *peoplemodels.Student         `json:"student,omitzero" model:"belongs_to"`
	Class        *academicsmodels.Class        `json:"class,omitzero" model:"belongs_to"`
	AcademicYear *academicsmodels.AcademicYear `json:"academic_year,omitzero" model:"belongs_to"`
	Term         *academicsmodels.Term         `json:"term,omitzero" model:"belongs_to"`
	Period       *TimetablePeriod              `json:"period,omitzero" model:"belongs_to"`
	Recorder     *appmodels.User               `json:"recorder,omitzero" model:"belongs_to,foreign_key=recorded_by"`
}
