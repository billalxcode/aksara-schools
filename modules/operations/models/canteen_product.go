package models

import (
	"time"

	"go.laravel.com/numeric"

	platformmodels "app/modules/platform/models"
)

// CanteenProduct is one sellable item with its current price.
type CanteenProduct struct {
	ID        int64           `json:"id"`
	SchoolID  int64           `json:"school_id"`
	Name      string          `json:"name"`
	Price     numeric.Decimal `json:"price"`
	IsActive  bool            `json:"is_active"`
	CreatedAt time.Time       `json:"created_at"`
	UpdatedAt time.Time       `json:"updated_at"`

	School *platformmodels.School `json:"school,omitzero" model:"belongs_to"`
	Sales  []CanteenSale          `json:"sales,omitzero" model:"has_many,foreign_key=product_id"`
}
