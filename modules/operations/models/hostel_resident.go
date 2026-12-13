package models

import (
	"time"

	"go.laravel.com/date"

	peoplemodels "app/modules/people/models"
)

// HostelResident places one student in one room. Leaving keeps the row.
type HostelResident struct {
	ID        int64        `json:"id"`
	SchoolID  int64        `json:"school_id"`
	RoomID    int64        `json:"room_id"`
	StudentID int64        `json:"student_id"`
	JoinedOn  date.Date    `json:"joined_on"`
	LeftOn    *date.Date   `json:"left_on"`
	Status    MemberStatus `json:"status" db:",default"`
	CreatedAt time.Time    `json:"created_at"`
	UpdatedAt time.Time    `json:"updated_at"`

	Room    *HostelRoom           `json:"room,omitzero" model:"belongs_to"`
	Student *peoplemodels.Student `json:"student,omitzero" model:"belongs_to"`
}
