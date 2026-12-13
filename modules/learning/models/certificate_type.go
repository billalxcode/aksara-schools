package models

import (
	"time"

	platformmodels "app/modules/platform/models"
)

// CertificateType is a school-defined kind of certificate or award.
type CertificateType struct {
	ID          int64     `json:"id"`
	SchoolID    int64     `json:"school_id"`
	Code        string    `json:"code"`
	Name        string    `json:"name"`
	Description *string   `json:"description"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`

	School       *platformmodels.School `json:"school,omitzero" model:"belongs_to"`
	Certificates []Certificate          `json:"certificates,omitzero" model:"has_many"`
}
