package models

import (
	"time"

	platformmodels "app/modules/platform/models"
)

// IntegrationStatus is whether a configured integration is active.
type IntegrationStatus string

const (
	IntegrationStatusEnabled  IntegrationStatus = "enabled"
	IntegrationStatusDisabled IntegrationStatus = "disabled"
)

// SchoolIntegration is one provider's configuration for a school. Config
// holds encrypted JSON and is never serialized.
type SchoolIntegration struct {
	ID        int64             `json:"id"`
	SchoolID  int64             `json:"school_id"`
	Provider  string            `json:"provider"`
	Category  string            `json:"category"`
	Config    string            `json:"-"`
	Status    IntegrationStatus `json:"status" db:",default"`
	CreatedAt time.Time         `json:"created_at"`
	UpdatedAt time.Time         `json:"updated_at"`

	School *platformmodels.School `json:"school,omitzero" model:"belongs_to"`
}
