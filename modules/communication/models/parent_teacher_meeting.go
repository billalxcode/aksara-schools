package models

import (
	"time"

	appmodels "app/models"
	peoplemodels "app/modules/people/models"
	platformmodels "app/modules/platform/models"
)

// MeetingStatus is the state of one slot and its booking.
type MeetingStatus string

const (
	MeetingAvailable MeetingStatus = "available"
	MeetingBooked    MeetingStatus = "booked"
	MeetingCompleted MeetingStatus = "completed"
	MeetingCancelled MeetingStatus = "cancelled"
)

// ParentTeacherMeeting is one teacher's time slot and, once booked, the
// parent's appointment for one student.
type ParentTeacherMeeting struct {
	ID          int64         `json:"id"`
	SchoolID    int64         `json:"school_id"`
	TeacherID   int64         `json:"teacher_id"`
	StudentID   *int64        `json:"student_id"`
	BookedBy    *int64        `json:"booked_by"`
	StartsAt    time.Time     `json:"starts_at"`
	EndsAt      time.Time     `json:"ends_at"`
	Location    *string       `json:"location"`
	Agenda      *string       `json:"agenda"`
	Notes       *string       `json:"notes"`
	Status      MeetingStatus `json:"status" db:",default"`
	BookedAt    *time.Time    `json:"booked_at"`
	CompletedAt *time.Time    `json:"completed_at"`
	CreatedAt   time.Time     `json:"created_at"`
	UpdatedAt   time.Time     `json:"updated_at"`

	School       *platformmodels.School `json:"school,omitzero" model:"belongs_to"`
	Teacher      *peoplemodels.Teacher  `json:"teacher,omitzero" model:"belongs_to"`
	Student      *peoplemodels.Student  `json:"student,omitzero" model:"belongs_to"`
	BookedByUser *appmodels.User        `json:"booked_by_user,omitzero" model:"belongs_to,foreign_key=booked_by"`
}
