package models

import (
	"time"

	platformmodels "app/modules/platform/models"
)

// InventoryCategory groups items.
type InventoryCategory struct {
	ID        int64     `json:"id"`
	SchoolID  int64     `json:"school_id"`
	Code      string    `json:"code"`
	Name      string    `json:"name"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`

	School *platformmodels.School `json:"school,omitzero" model:"belongs_to"`
	Items  []InventoryItem        `json:"items,omitzero" model:"has_many,foreign_key=category_id"`
}
