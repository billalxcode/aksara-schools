package models

import (
	"time"

	platformmodels "app/modules/platform/models"
)

// HostelGender is who a room may house. Matching students is not decided yet.
type HostelGender string

const (
	HostelMale   HostelGender = "male"
	HostelFemale HostelGender = "female"
	HostelMixed  HostelGender = "mixed"
)

// Valid reports whether g is a gender the application recognizes.
func (g HostelGender) Valid() bool {
	return g == HostelMale || g == HostelFemale || g == HostelMixed
}

// HostelRoom is one dormitory room with a capacity.
type HostelRoom struct {
	ID        int64        `json:"id"`
	SchoolID  int64        `json:"school_id"`
	Code      string       `json:"code"`
	Name      string       `json:"name"`
	Capacity  int          `json:"capacity"`
	Gender    HostelGender `json:"gender" db:",default"`
	IsActive  bool         `json:"is_active"`
	CreatedAt time.Time    `json:"created_at"`
	UpdatedAt time.Time    `json:"updated_at"`

	School    *platformmodels.School `json:"school,omitzero" model:"belongs_to"`
	Residents []HostelResident       `json:"residents,omitzero" model:"has_many,foreign_key=room_id"`
}
