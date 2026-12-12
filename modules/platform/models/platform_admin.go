package models

import (
	"time"

	appmodels "app/models"
)

// PlatformRole is the internal role of a platform administrator. School roles
// live in the identity module and never grant platform access.
type PlatformRole string

const (
	PlatformRoleAdmin   PlatformRole = "admin"
	PlatformRoleSupport PlatformRole = "support"
)

// Valid reports whether r is a platform role the application recognizes.
func (r PlatformRole) Valid() bool {
	return r == PlatformRoleAdmin || r == PlatformRoleSupport
}

// PlatformAdmin grants one user a platform role. It carries no school: the
// platform and tenant access are separate.
type PlatformAdmin struct {
	ID        int64        `json:"id"`
	UserID    int64        `json:"user_id"`
	Role      PlatformRole `json:"role"`
	IsActive  bool         `json:"is_active"`
	CreatedAt time.Time    `json:"created_at"`
	UpdatedAt time.Time    `json:"updated_at"`

	User *appmodels.User `json:"user,omitzero" model:"belongs_to"`
}
