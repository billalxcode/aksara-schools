package models

import "time"

// InventoryCondition is the physical state of an item.
type InventoryCondition string

const (
	InventoryGood    InventoryCondition = "good"
	InventoryFair    InventoryCondition = "fair"
	InventoryDamaged InventoryCondition = "damaged"
	InventoryRetired InventoryCondition = "retired"
)

// InventoryItem is a stock-kept supply or asset type with a running quantity.
type InventoryItem struct {
	ID              int64              `json:"id"`
	SchoolID        int64              `json:"school_id"`
	CategoryID      *int64             `json:"category_id"`
	Code            string             `json:"code"`
	Name            string             `json:"name"`
	Unit            string             `json:"unit" db:",default"`
	Quantity        int                `json:"quantity"`
	MinimumQuantity int                `json:"minimum_quantity"`
	Condition       InventoryCondition `json:"condition" db:",default"`
	Location        *string            `json:"location"`
	CreatedAt       time.Time          `json:"created_at"`
	UpdatedAt       time.Time          `json:"updated_at"`

	Category  *InventoryCategory  `json:"category,omitzero" model:"belongs_to"`
	Movements []InventoryMovement `json:"movements,omitzero" model:"has_many,foreign_key=item_id"`
}
