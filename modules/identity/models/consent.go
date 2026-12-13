package models

import (
	"time"

	appmodels "app/models"
	platformmodels "app/modules/platform/models"
)

// Consent is one grant of a purpose for a subject, kept after revocation as
// history. Only rows without RevokedAt are active.
type Consent struct {
	ID          int64      `json:"id"`
	SchoolID    int64      `json:"school_id"`
	UserID      *int64     `json:"user_id"`
	SubjectType string     `json:"subject_type"`
	SubjectID   string     `json:"subject_id"`
	Purpose     string     `json:"purpose"`
	GrantedAt   time.Time  `json:"granted_at"`
	RevokedAt   *time.Time `json:"revoked_at"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`

	School *platformmodels.School `json:"school,omitzero" model:"belongs_to"`
	User   *appmodels.User        `json:"user,omitzero" model:"belongs_to"`
}
