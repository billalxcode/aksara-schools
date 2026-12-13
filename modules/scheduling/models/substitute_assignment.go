package models

import (
	"time"

	"go.laravel.com/date"

	peoplemodels "app/modules/people/models"
	platformmodels "app/modules/platform/models"
)

// SubstituteStatus is the state of a substitute cover.
type SubstituteStatus string

const (
	SubstituteStatusAssigned  SubstituteStatus = "assigned"
	SubstituteStatusCompleted SubstituteStatus = "completed"
	SubstituteStatusCancelled SubstituteStatus = "cancelled"
)

// SubstituteAssignment covers one schedule slot on one date with another
// teacher. OriginalTeacherID is a snapshot of the slot's teacher.
type SubstituteAssignment struct {
	ID                  int64            `json:"id"`
	SchoolID            int64            `json:"school_id"`
	ScheduleID          int64            `json:"schedule_id"`
	OriginalTeacherID   int64            `json:"original_teacher_id"`
	SubstituteTeacherID int64            `json:"substitute_teacher_id"`
	Date                date.Date        `json:"date"`
	Reason              string           `json:"reason"`
	Status              SubstituteStatus `json:"status" db:",default"`
	CreatedAt           time.Time        `json:"created_at"`
	UpdatedAt           time.Time        `json:"updated_at"`

	School            *platformmodels.School `json:"school,omitzero" model:"belongs_to"`
	Schedule          *Schedule              `json:"schedule,omitzero" model:"belongs_to"`
	OriginalTeacher   *peoplemodels.Teacher  `json:"original_teacher,omitzero" model:"belongs_to,foreign_key=original_teacher_id"`
	SubstituteTeacher *peoplemodels.Teacher  `json:"substitute_teacher,omitzero" model:"belongs_to,foreign_key=substitute_teacher_id"`
}
