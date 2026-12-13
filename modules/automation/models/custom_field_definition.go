package models

import (
	"time"

	"go.laravel.com/db"

	platformmodels "app/modules/platform/models"
)

// CustomFieldType is the value type of a custom field.
type CustomFieldType string

const (
	CustomFieldText        CustomFieldType = "text"
	CustomFieldLongText    CustomFieldType = "long_text"
	CustomFieldNumber      CustomFieldType = "number"
	CustomFieldBoolean     CustomFieldType = "boolean"
	CustomFieldDate        CustomFieldType = "date"
	CustomFieldSelect      CustomFieldType = "select"
	CustomFieldMultiSelect CustomFieldType = "multi_select"
)

// Valid reports whether t is a field type the application recognizes.
func (t CustomFieldType) Valid() bool {
	switch t {
	case CustomFieldText, CustomFieldLongText, CustomFieldNumber, CustomFieldBoolean, CustomFieldDate, CustomFieldSelect, CustomFieldMultiSelect:
		return true
	}

	return false
}

// UsesOptions reports whether t is chosen from an option list.
func (t CustomFieldType) UsesOptions() bool {
	return t == CustomFieldSelect || t == CustomFieldMultiSelect
}

// CustomFieldDefinition declares one extra field for an entity type of a
// school.
type CustomFieldDefinition struct {
	ID         int64              `json:"id"`
	SchoolID   int64              `json:"school_id"`
	EntityType string             `json:"entity_type"`
	Key        string             `json:"key"`
	Label      string             `json:"label"`
	FieldType  CustomFieldType    `json:"field_type"`
	IsRequired bool               `json:"is_required" db:",default"`
	Options    *db.JSON[[]string] `json:"options"`
	CreatedAt  time.Time          `json:"created_at"`
	UpdatedAt  time.Time          `json:"updated_at"`

	School *platformmodels.School `json:"school,omitzero" model:"belongs_to"`
}
