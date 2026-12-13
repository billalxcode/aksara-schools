package models

import (
	"time"

	"go.laravel.com/date"

	appmodels "app/models"
	peoplemodels "app/modules/people/models"
	platformmodels "app/modules/platform/models"
)

// LeaveStatus is the decision state of a leave request.
type LeaveStatus string

const (
	LeaveStatusPending   LeaveStatus = "pending"
	LeaveStatusApproved  LeaveStatus = "approved"
	LeaveStatusRejected  LeaveStatus = "rejected"
	LeaveStatusCancelled LeaveStatus = "cancelled"
)

// Valid reports whether s is a status the application recognizes.
func (s LeaveStatus) Valid() bool {
	return s == LeaveStatusPending || s == LeaveStatusApproved || s == LeaveStatusRejected || s == LeaveStatusCancelled
}

// LeaveRequest is one permission or leave request for exactly one student,
// teacher, or staff member.
type LeaveRequest struct {
	ID           int64       `json:"id"`
	SchoolID     int64       `json:"school_id"`
	LeaveTypeID  int64       `json:"leave_type_id"`
	StudentID    *int64      `json:"student_id"`
	TeacherID    *int64      `json:"teacher_id"`
	StaffID      *int64      `json:"staff_id"`
	StartsOn     date.Date   `json:"starts_on"`
	EndsOn       date.Date   `json:"ends_on"`
	Reason       string      `json:"reason"`
	Status       LeaveStatus `json:"status" db:",default"`
	DecidedBy    *int64      `json:"decided_by"`
	DecidedAt    *time.Time  `json:"decided_at"`
	DecisionNote *string     `json:"decision_note"`
	CreatedAt    time.Time   `json:"created_at"`
	UpdatedAt    time.Time   `json:"updated_at"`

	School    *platformmodels.School `json:"school,omitzero" model:"belongs_to"`
	LeaveType *LeaveType             `json:"leave_type,omitzero" model:"belongs_to"`
	Student   *peoplemodels.Student  `json:"student,omitzero" model:"belongs_to"`
	Teacher   *peoplemodels.Teacher  `json:"teacher,omitzero" model:"belongs_to"`
	Staff     *peoplemodels.Staff    `json:"staff,omitzero" model:"belongs_to"`
	Decider   *appmodels.User        `json:"decider,omitzero" model:"belongs_to,foreign_key=decided_by"`
}
