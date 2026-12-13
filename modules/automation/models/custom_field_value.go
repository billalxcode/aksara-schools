package models

import (
	"time"

	"go.laravel.com/db"
	"go.laravel.com/numeric"
)

// CustomFieldValue is one typed value of a definition for an entity. Exactly
// one value column is filled, matching the definition's type.
type CustomFieldValue struct {
	ID           int64            `json:"id"`
	SchoolID     int64            `json:"school_id"`
	DefinitionID int64            `json:"definition_id"`
	EntityType   string           `json:"entity_type"`
	EntityID     string           `json:"entity_id"`
	ValueText    *string          `json:"value_text"`
	ValueNumber  *numeric.Decimal `json:"value_number"`
	ValueDate    *time.Time       `json:"value_date"`
	ValueJSON    *db.JSON[any]    `json:"value_json"`
	CreatedAt    time.Time        `json:"created_at"`
	UpdatedAt    time.Time        `json:"updated_at"`

	Definition *CustomFieldDefinition `json:"definition,omitzero" model:"belongs_to"`
}
