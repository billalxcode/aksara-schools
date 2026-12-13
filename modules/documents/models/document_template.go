package models

import (
	"time"

	platformmodels "app/modules/platform/models"
)

// DocumentTemplate is one school's HTML template for a document type. Body is
// Go html/template source; Version grows on every change.
type DocumentTemplate struct {
	ID        int64     `json:"id"`
	SchoolID  int64     `json:"school_id"`
	Key       string    `json:"key"`
	Name      string    `json:"name"`
	Type      string    `json:"type" db:",default"`
	Body      string    `json:"body"`
	Version   int       `json:"version" db:",default"`
	IsActive  bool      `json:"is_active"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`

	School *platformmodels.School `json:"school,omitzero" model:"belongs_to"`
}
