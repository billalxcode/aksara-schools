package models

import "time"

// RolePermission links a role to one permission it grants.
type RolePermission struct {
	ID           int64     `json:"id"`
	RoleID       int64     `json:"role_id"`
	PermissionID int64     `json:"permission_id"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`

	Role       *Role       `json:"role,omitzero" model:"belongs_to"`
	Permission *Permission `json:"permission,omitzero" model:"belongs_to"`
}
