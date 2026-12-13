package models

import (
	"time"

	"go.laravel.com/date"

	peoplemodels "app/modules/people/models"
)

// TransportMember links one student to one route. Leaving keeps the row and a
// later join reactivates it.
type TransportMember struct {
	ID        int64        `json:"id"`
	SchoolID  int64        `json:"school_id"`
	RouteID   int64        `json:"route_id"`
	StudentID int64        `json:"student_id"`
	StopID    *int64       `json:"stop_id"`
	JoinedOn  date.Date    `json:"joined_on"`
	LeftOn    *date.Date   `json:"left_on"`
	Status    MemberStatus `json:"status" db:",default"`
	CreatedAt time.Time    `json:"created_at"`
	UpdatedAt time.Time    `json:"updated_at"`

	Route   *TransportRoute       `json:"route,omitzero" model:"belongs_to"`
	Student *peoplemodels.Student `json:"student,omitzero" model:"belongs_to"`
	Stop    *TransportStop        `json:"stop,omitzero" model:"belongs_to"`
}
