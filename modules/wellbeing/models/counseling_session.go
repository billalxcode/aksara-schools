package models

import (
	"time"

	peoplemodels "app/modules/people/models"
)

// SessionStatus is the state of one counseling session.
type SessionStatus string

const (
	SessionScheduled SessionStatus = "scheduled"
	SessionCompleted SessionStatus = "completed"
	SessionCancelled SessionStatus = "cancelled"
	SessionNoShow    SessionStatus = "no_show"
)

// CounselingSession is one meeting for a case. Notes are highly sensitive.
type CounselingSession struct {
	ID          int64         `json:"id"`
	SchoolID    int64         `json:"school_id"`
	CaseID      int64         `json:"case_id"`
	CounselorID *int64        `json:"counselor_id"`
	ScheduledAt *time.Time    `json:"scheduled_at"`
	HeldAt      *time.Time    `json:"held_at"`
	Notes       *string       `json:"notes"`
	Status      SessionStatus `json:"status" db:",default"`
	CreatedAt   time.Time     `json:"created_at"`
	UpdatedAt   time.Time     `json:"updated_at"`

	Case      *CounselingCase       `json:"case,omitzero" model:"belongs_to"`
	Counselor *peoplemodels.Teacher `json:"counselor,omitzero" model:"belongs_to"`
}
