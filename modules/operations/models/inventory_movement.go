package models

import "time"

// MovementType is how a stock count changed.
type MovementType string

const (
	MovementIn         MovementType = "in"
	MovementOut        MovementType = "out"
	MovementAdjustment MovementType = "adjustment"
)

// Valid reports whether t is a movement type the application recognizes.
func (t MovementType) Valid() bool {
	return t == MovementIn || t == MovementOut || t == MovementAdjustment
}

// InventoryMovement is one stock change. Adjustment quantities are signed;
// in and out quantities are positive.
type InventoryMovement struct {
	ID         int64        `json:"id"`
	SchoolID   int64        `json:"school_id"`
	ItemID     int64        `json:"item_id"`
	Type       MovementType `json:"type"`
	Quantity   int          `json:"quantity"`
	Note       *string      `json:"note"`
	RecordedBy *int64       `json:"recorded_by"`
	OccurredAt time.Time    `json:"occurred_at"`
	CreatedAt  time.Time    `json:"created_at"`
	UpdatedAt  time.Time    `json:"updated_at"`

	Item *InventoryItem `json:"item,omitzero" model:"belongs_to"`
}
