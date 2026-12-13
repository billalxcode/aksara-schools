package models

import (
	"time"

	appmodels "app/models"
)

// AnnouncementRecipient links one user to an announcement and records when
// they read it.
type AnnouncementRecipient struct {
	ID             int64      `json:"id"`
	AnnouncementID int64      `json:"announcement_id"`
	UserID         int64      `json:"user_id"`
	ReadAt         *time.Time `json:"read_at"`
	CreatedAt      time.Time  `json:"created_at"`
	UpdatedAt      time.Time  `json:"updated_at"`

	Announcement *Announcement   `json:"announcement,omitzero" model:"belongs_to"`
	User         *appmodels.User `json:"user,omitzero" model:"belongs_to"`
}
