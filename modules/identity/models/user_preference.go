package models

import (
	"time"

	appmodels "app/models"
)

// UserPreference holds one user's accessibility choices. It is per user, not
// per school.
type UserPreference struct {
	ID                int64     `json:"id"`
	UserID            int64     `json:"user_id"`
	ReducedMotion     bool      `json:"reduced_motion"`
	HighContrast      bool      `json:"high_contrast"`
	FontScale         int       `json:"font_scale"`
	ScreenReaderHints bool      `json:"screen_reader_hints"`
	CreatedAt         time.Time `json:"created_at"`
	UpdatedAt         time.Time `json:"updated_at"`

	User *appmodels.User `json:"user,omitzero" model:"belongs_to"`
}
