package models

import (
	"time"

	appmodels "app/models"
	platformmodels "app/modules/platform/models"
)

// APIToken authenticates one user of one school on stateless API requests.
// Only the SHA-256 hash of the token is stored.
type APIToken struct {
	ID         int64      `json:"id"`
	SchoolID   int64      `json:"school_id"`
	UserID     int64      `json:"user_id"`
	Name       string     `json:"name"`
	TokenHash  string     `json:"-"`
	LastUsedAt *time.Time `json:"last_used_at"`
	ExpiresAt  *time.Time `json:"expires_at"`
	CreatedAt  time.Time  `json:"created_at"`
	UpdatedAt  time.Time  `json:"updated_at"`

	School *platformmodels.School `json:"school,omitzero" model:"belongs_to"`
	User   *appmodels.User        `json:"user,omitzero" model:"belongs_to"`
}
