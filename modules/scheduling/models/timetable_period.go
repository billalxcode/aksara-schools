package models

import (
	"time"

	platformmodels "app/modules/platform/models"
)

// TimetablePeriod is one time slot of a school day, stored as minutes from
// midnight.
type TimetablePeriod struct {
	ID             int64     `json:"id"`
	SchoolID       int64     `json:"school_id"`
	Name           string    `json:"name"`
	Sequence       int       `json:"sequence"`
	StartsAtMinute int       `json:"starts_at_minute"`
	EndsAtMinute   int       `json:"ends_at_minute"`
	IsBreak        bool      `json:"is_break"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`

	School    *platformmodels.School `json:"school,omitzero" model:"belongs_to"`
	Schedules []Schedule             `json:"schedules,omitzero" model:"has_many,foreign_key=period_id"`
}
