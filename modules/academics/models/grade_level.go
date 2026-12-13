package models

import (
	"time"

	platformmodels "app/modules/platform/models"
)

// StructureStatus is whether a structure row is in use. It is shared by
// structure tables that only need active/inactive.
type StructureStatus string

const (
	StructureStatusActive   StructureStatus = "active"
	StructureStatusInactive StructureStatus = "inactive"
)

// GradeLevel is one grade of a school, ordered by sequence.
type GradeLevel struct {
	ID        int64           `json:"id"`
	SchoolID  int64           `json:"school_id"`
	Code      string          `json:"code"`
	Name      string          `json:"name"`
	Sequence  int             `json:"sequence"`
	Status    StructureStatus `json:"status"`
	CreatedAt time.Time       `json:"created_at"`
	UpdatedAt time.Time       `json:"updated_at"`

	School *platformmodels.School `json:"school,omitzero" model:"belongs_to"`
}
