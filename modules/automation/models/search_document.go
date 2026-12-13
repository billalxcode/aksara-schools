package models

import (
	"time"

	"go.laravel.com/db"

	platformmodels "app/modules/platform/models"
)

// SearchDocument is the search projection of one domain row. The domain table
// stays the source of truth.
type SearchDocument struct {
	ID                 int64         `json:"id"`
	SchoolID           int64         `json:"school_id"`
	EntityType         string        `json:"entity_type"`
	EntityID           string        `json:"entity_id"`
	Title              string        `json:"title"`
	Content            string        `json:"content"`
	RequiredPermission *string       `json:"required_permission"`
	Metadata           *db.JSON[any] `json:"metadata"`
	CreatedAt          time.Time     `json:"created_at"`
	UpdatedAt          time.Time     `json:"updated_at"`

	School *platformmodels.School `json:"school,omitzero" model:"belongs_to"`
}
