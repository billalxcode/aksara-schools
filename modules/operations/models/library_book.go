package models

import (
	"time"

	platformmodels "app/modules/platform/models"
)

// LibraryBook is one catalog title.
type LibraryBook struct {
	ID        int64     `json:"id"`
	SchoolID  int64     `json:"school_id"`
	Title     string    `json:"title"`
	Author    *string   `json:"author"`
	ISBN      *string   `json:"isbn"`
	Category  *string   `json:"category"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`

	School *platformmodels.School `json:"school,omitzero" model:"belongs_to"`
	Copies []LibraryCopy          `json:"copies,omitzero" model:"has_many,foreign_key=book_id"`
}
