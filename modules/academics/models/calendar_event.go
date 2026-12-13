package models

import (
	"time"

	appmodels "app/models"
	platformmodels "app/modules/platform/models"
)

// EventVisibility is who may see a calendar event.
type EventVisibility string

const (
	EventVisibilitySchool  EventVisibility = "school"
	EventVisibilityPrivate EventVisibility = "private"
)

// Valid reports whether v is a visibility the application recognizes.
func (v EventVisibility) Valid() bool {
	return v == EventVisibilitySchool || v == EventVisibilityPrivate
}

// CalendarEvent is one scheduled entry in a school's calendar.
type CalendarEvent struct {
	ID          int64           `json:"id"`
	SchoolID    int64           `json:"school_id"`
	CreatedBy   *int64          `json:"created_by"`
	Title       string          `json:"title"`
	Description *string         `json:"description"`
	Location    *string         `json:"location"`
	Type        string          `json:"type" db:",default"`
	StartsAt    time.Time       `json:"starts_at"`
	EndsAt      time.Time       `json:"ends_at"`
	AllDay      bool            `json:"all_day"`
	Visibility  EventVisibility `json:"visibility" db:",default"`
	CreatedAt   time.Time       `json:"created_at"`
	UpdatedAt   time.Time       `json:"updated_at"`

	School  *platformmodels.School `json:"school,omitzero" model:"belongs_to"`
	Creator *appmodels.User        `json:"creator,omitzero" model:"belongs_to,foreign_key=created_by"`
}
