package models

import (
	"time"

	"go.laravel.com/date"

	peoplemodels "app/modules/people/models"
)

// MemberStatus is whether a student is in an activity.
type MemberStatus string

const (
	MemberActive MemberStatus = "active"
	MemberLeft   MemberStatus = "left"
)

// ExtracurricularMember links one student to one activity. Leaving keeps the
// row and a later join reactivates it.
type ExtracurricularMember struct {
	ID                int64        `json:"id"`
	SchoolID          int64        `json:"school_id"`
	ExtracurricularID int64        `json:"extracurricular_id"`
	StudentID         int64        `json:"student_id"`
	JoinedOn          date.Date    `json:"joined_on"`
	LeftOn            *date.Date   `json:"left_on"`
	Status            MemberStatus `json:"status" db:",default"`
	CreatedAt         time.Time    `json:"created_at"`
	UpdatedAt         time.Time    `json:"updated_at"`

	Activity *Extracurricular      `json:"activity,omitzero" model:"belongs_to,foreign_key=extracurricular_id"`
	Student  *peoplemodels.Student `json:"student,omitzero" model:"belongs_to"`
}
