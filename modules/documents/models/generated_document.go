package models

import (
	"time"

	"go.laravel.com/db"

	appmodels "app/models"
)

// GeneratedDocument is the immutable output of rendering a template: it keeps
// the data and template version used, so later template edits cannot rewrite it.
type GeneratedDocument struct {
	ID              int64                   `json:"id"`
	SchoolID        int64                   `json:"school_id"`
	TemplateID      *int64                  `json:"template_id"`
	TemplateKey     string                  `json:"template_key"`
	TemplateVersion int                     `json:"template_version"`
	EntityType      *string                 `json:"entity_type"`
	EntityID        *string                 `json:"entity_id"`
	Data            db.JSON[map[string]any] `json:"data"`
	RenderedHTML    string                  `json:"rendered_html"`
	RenderedAt      time.Time               `json:"rendered_at"`
	CreatedBy       *int64                  `json:"created_by"`
	CreatedAt       time.Time               `json:"created_at"`
	UpdatedAt       time.Time               `json:"updated_at"`

	Template *DocumentTemplate `json:"template,omitzero" model:"belongs_to"`
	Creator  *appmodels.User   `json:"creator,omitzero" model:"belongs_to,foreign_key=created_by"`
}
