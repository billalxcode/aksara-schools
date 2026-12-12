package models

import (
	"time"

	"go.laravel.com/db"
)

// SchoolSetting is one configuration value a school overrides. Rows locked by
// the platform cannot be changed by the school.
type SchoolSetting struct {
	ID        int64        `json:"id"`
	SchoolID  int64        `json:"school_id"`
	Group     string       `json:"group"`
	Key       string       `json:"key"`
	Value     db.JSON[any] `json:"value"`
	IsLocked  bool         `json:"is_locked" db:",default"`
	CreatedAt time.Time    `json:"created_at"`
	UpdatedAt time.Time    `json:"updated_at"`

	School *School `json:"school,omitzero" model:"belongs_to"`
}
