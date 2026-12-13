package models

import (
	"time"

	"go.laravel.com/db"

	appmodels "app/models"
	platformmodels "app/modules/platform/models"
)

// Channel is how a notification reaches its user.
type Channel string

const (
	ChannelInApp Channel = "in_app"
	ChannelEmail Channel = "email"
)

// Valid reports whether c is a channel the application delivers.
func (c Channel) Valid() bool {
	return c == ChannelInApp || c == ChannelEmail
}

// Notification is one in-app message for one user. ReadAt marks it read.
type Notification struct {
	ID        int64         `json:"id"`
	SchoolID  int64         `json:"school_id"`
	UserID    int64         `json:"user_id"`
	Type      string        `json:"type"`
	Title     string        `json:"title"`
	Body      string        `json:"body"`
	Data      *db.JSON[any] `json:"data"`
	ReadAt    *time.Time    `json:"read_at"`
	CreatedAt time.Time     `json:"created_at"`
	UpdatedAt time.Time     `json:"updated_at"`

	School     *platformmodels.School `json:"school,omitzero" model:"belongs_to"`
	User       *appmodels.User        `json:"user,omitzero" model:"belongs_to"`
	Deliveries []NotificationDelivery `json:"deliveries,omitzero" model:"has_many"`
}
