package models

import (
	"time"

	"go.laravel.com/db"

	appmodels "app/models"
)

// SecurityEvent is one append-only record of a security-relevant event, such
// as a failed login or a denied access. It has no updated_at.
type SecurityEvent struct {
	ID        int64         `json:"id"`
	SchoolID  *int64        `json:"school_id"`
	UserID    *int64        `json:"user_id"`
	EventType string        `json:"event_type"`
	IPAddress *string       `json:"ip_address"`
	Detail    *db.JSON[any] `json:"detail"`
	CreatedAt time.Time     `json:"created_at"`

	School *School         `json:"school,omitzero" model:"belongs_to"`
	User   *appmodels.User `json:"user,omitzero" model:"belongs_to"`
}
