package models

import (
	"time"

	platformmodels "app/modules/platform/models"
)

// TransportRoute is one pick-up and drop-off route.
type TransportRoute struct {
	ID          int64     `json:"id"`
	SchoolID    int64     `json:"school_id"`
	Code        string    `json:"code"`
	Name        string    `json:"name"`
	Description *string   `json:"description"`
	IsActive    bool      `json:"is_active"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`

	School  *platformmodels.School `json:"school,omitzero" model:"belongs_to"`
	Stops   []TransportStop        `json:"stops,omitzero" model:"has_many,foreign_key=route_id"`
	Members []TransportMember      `json:"members,omitzero" model:"has_many,foreign_key=route_id"`
}
