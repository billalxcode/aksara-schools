package models

import "time"

// StudentGuardian links one guardian to one student with contact roles.
// Only one primary guardian per student is allowed.
type StudentGuardian struct {
	ID              int64     `json:"id"`
	SchoolID        int64     `json:"school_id"`
	StudentID       int64     `json:"student_id"`
	GuardianID      int64     `json:"guardian_id"`
	IsPrimary       bool      `json:"is_primary"`
	IsEmergency     bool      `json:"is_emergency"`
	ReceivesBilling bool      `json:"receives_billing"`
	CanPickup       bool      `json:"can_pickup"`
	CreatedAt       time.Time `json:"created_at"`
	UpdatedAt       time.Time `json:"updated_at"`

	Student  *Student  `json:"student,omitzero" model:"belongs_to"`
	Guardian *Guardian `json:"guardian,omitzero" model:"belongs_to"`
}
