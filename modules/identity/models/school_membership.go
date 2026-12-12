package models

import (
	"time"

	appmodels "app/models"
	platformmodels "app/modules/platform/models"
)

// MembershipStatus is the state of a user's link to a school. Only active
// memberships grant tenant access; the remaining states are not decided yet.
type MembershipStatus string

const (
	MembershipStatusActive MembershipStatus = "active"
)

type SchoolMembership struct {
	ID        int64            `json:"id"`
	SchoolID  int64            `json:"school_id"`
	UserID    int64            `json:"user_id"`
	RoleID    *int64           `json:"role_id"`
	Status    MembershipStatus `json:"status" db:",default"`
	InvitedBy *int64           `json:"invited_by"`
	JoinedAt  *time.Time       `json:"joined_at"`
	CreatedAt time.Time        `json:"created_at"`
	UpdatedAt time.Time        `json:"updated_at"`

	School *platformmodels.School `json:"school,omitzero" model:"belongs_to"`
	User   *appmodels.User        `json:"user,omitzero" model:"belongs_to"`
	Role   *Role                  `json:"role,omitzero" model:"belongs_to"`
}
