package models

import (
	"time"

	"go.laravel.com/db"
)

// AuditLog is one append-only record of a sensitive change or access. It has
// no updated_at: the application never updates or deletes a row.
type AuditLog struct {
	ID            int64              `json:"id"`
	SchoolID      *int64             `json:"school_id"`
	ActorID       *int64             `json:"actor_id"`
	ActorType     string             `json:"actor_type" db:",default"`
	Action        string             `json:"action"`
	EntityType    *string            `json:"entity_type"`
	EntityID      *string            `json:"entity_id"`
	Before        *db.JSON[any]      `json:"before"`
	After         *db.JSON[any]      `json:"after"`
	ChangedFields *db.JSON[[]string] `json:"changed_fields"`
	Reason        *string            `json:"reason"`
	IPAddress     *string            `json:"ip_address"`
	UserAgent     *string            `json:"user_agent"`
	CorrelationID *string            `json:"correlation_id"`
	Source        string             `json:"source" db:",default"`
	CreatedAt     time.Time          `json:"created_at"`

	School *School `json:"school,omitzero" model:"belongs_to"`
}
