package models

import (
	"time"

	"go.laravel.com/date"

	appmodels "app/models"
	peoplemodels "app/modules/people/models"
	platformmodels "app/modules/platform/models"
)

// EmployeeAttendance marks one teacher or staff member for one date. Exactly
// one of TeacherID and StaffID is set.
type EmployeeAttendance struct {
	ID         int64            `json:"id"`
	SchoolID   int64            `json:"school_id"`
	TeacherID  *int64           `json:"teacher_id"`
	StaffID    *int64           `json:"staff_id"`
	Date       date.Date        `json:"date"`
	Status     AttendanceStatus `json:"status"`
	CheckInAt  *time.Time       `json:"check_in_at"`
	CheckOutAt *time.Time       `json:"check_out_at"`
	Note       *string          `json:"note"`
	RecordedBy *int64           `json:"recorded_by"`
	CreatedAt  time.Time        `json:"created_at"`
	UpdatedAt  time.Time        `json:"updated_at"`

	School   *platformmodels.School `json:"school,omitzero" model:"belongs_to"`
	Teacher  *peoplemodels.Teacher  `json:"teacher,omitzero" model:"belongs_to"`
	Staff    *peoplemodels.Staff    `json:"staff,omitzero" model:"belongs_to"`
	Recorder *appmodels.User        `json:"recorder,omitzero" model:"belongs_to,foreign_key=recorded_by"`
}
