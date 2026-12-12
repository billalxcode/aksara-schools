package models

import "time"

// ModuleStatus is whether a school may use an installed module.
type ModuleStatus string

const (
	ModuleStatusEnabled  ModuleStatus = "enabled"
	ModuleStatusDisabled ModuleStatus = "disabled"
)

// SchoolModule is one school's activation of an installed module.
type SchoolModule struct {
	ID        int64        `json:"id"`
	SchoolID  int64        `json:"school_id"`
	ModuleKey string       `json:"module_key"`
	Status    ModuleStatus `json:"status" db:",default"`
	Reason    *string      `json:"reason"`
	CreatedAt time.Time    `json:"created_at"`
	UpdatedAt time.Time    `json:"updated_at"`

	School *School `json:"school,omitzero" model:"belongs_to"`
}
