package models

import (
	"time"

	peoplemodels "app/modules/people/models"
)

// RegistrationStatus is the state of one attendee's registration.
type RegistrationStatus string

const (
	RegistrationRegistered RegistrationStatus = "registered"
	RegistrationWaitlisted RegistrationStatus = "waitlisted"
	RegistrationAttended   RegistrationStatus = "attended"
	RegistrationCancelled  RegistrationStatus = "cancelled"
)

// EventRegistration registers exactly one student, teacher, or staff member
// for an event.
type EventRegistration struct {
	ID           int64              `json:"id"`
	SchoolID     int64              `json:"school_id"`
	EventID      int64              `json:"event_id"`
	StudentID    *int64             `json:"student_id"`
	TeacherID    *int64             `json:"teacher_id"`
	StaffID      *int64             `json:"staff_id"`
	TicketCount  int                `json:"ticket_count"`
	Status       RegistrationStatus `json:"status" db:",default"`
	RegisteredAt time.Time          `json:"registered_at"`
	CreatedAt    time.Time          `json:"created_at"`
	UpdatedAt    time.Time          `json:"updated_at"`

	Event   *SchoolEvent          `json:"event,omitzero" model:"belongs_to"`
	Student *peoplemodels.Student `json:"student,omitzero" model:"belongs_to"`
	Teacher *peoplemodels.Teacher `json:"teacher,omitzero" model:"belongs_to"`
	Staff   *peoplemodels.Staff   `json:"staff,omitzero" model:"belongs_to"`
}
