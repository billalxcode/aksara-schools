package models

import (
	"time"

	platformmodels "app/modules/platform/models"
)

// RoleType distinguishes platform-owned roles from roles a school creates.
type RoleType string

const (
	RoleTypeBuiltIn RoleType = "built_in"
	RoleTypeCustom  RoleType = "custom"
)

// Valid reports whether t is a role type the application recognizes.
func (t RoleType) Valid() bool {
	return t == RoleTypeBuiltIn || t == RoleTypeCustom
}

// Role groups permissions. Built-in roles have no school and are locked;
// custom roles belong to exactly one school.
type Role struct {
	ID        int64     `json:"id"`
	SchoolID  *int64    `json:"school_id"`
	Key       string    `json:"key"`
	Name      string    `json:"name"`
	Type      RoleType  `json:"type"`
	IsLocked  bool      `json:"is_locked" db:",default"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`

	School *platformmodels.School `json:"school,omitzero" model:"belongs_to"`
}
