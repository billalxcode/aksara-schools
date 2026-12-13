package models

import (
	"time"

	platformmodels "app/modules/platform/models"
)

// Department groups teachers and subjects, optionally under a parent.
type Department struct {
	ID        int64     `json:"id"`
	SchoolID  int64     `json:"school_id"`
	Name      string    `json:"name"`
	ParentID  *int64    `json:"parent_id"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`

	School *platformmodels.School `json:"school,omitzero" model:"belongs_to"`
	Parent *Department            `json:"parent,omitzero" model:"belongs_to"`
}
