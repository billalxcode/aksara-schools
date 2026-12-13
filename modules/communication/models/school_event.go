package models

import (
	"time"

	appmodels "app/models"
	platformmodels "app/modules/platform/models"
)

// EventStatus is the lifecycle of a school event.
type EventStatus string

const (
	EventStatusDraft     EventStatus = "draft"
	EventStatusPublished EventStatus = "published"
	EventStatusCancelled EventStatus = "cancelled"
	EventStatusArchived  EventStatus = "archived"
)

// SchoolEvent is one scheduled school activity with optional registration.
type SchoolEvent struct {
	ID          int64       `json:"id"`
	SchoolID    int64       `json:"school_id"`
	Title       string      `json:"title"`
	Description *string     `json:"description"`
	StartsAt    time.Time   `json:"starts_at"`
	EndsAt      time.Time   `json:"ends_at"`
	Location    *string     `json:"location"`
	IsPublic    bool        `json:"is_public"`
	Capacity    *int        `json:"capacity"`
	Status      EventStatus `json:"status" db:",default"`
	CreatedBy   *int64      `json:"created_by"`
	CreatedAt   time.Time   `json:"created_at"`
	UpdatedAt   time.Time   `json:"updated_at"`

	School        *platformmodels.School `json:"school,omitzero" model:"belongs_to"`
	Creator       *appmodels.User        `json:"creator,omitzero" model:"belongs_to,foreign_key=created_by"`
	Registrations []EventRegistration    `json:"registrations,omitzero" model:"has_many,foreign_key=event_id"`
}
