package models

import (
	"time"

	platformmodels "app/modules/platform/models"
)

// LeaveType is a school-defined kind of leave or permission.
type LeaveType struct {
	ID        int64     `json:"id"`
	SchoolID  int64     `json:"school_id"`
	Code      string    `json:"code"`
	Name      string    `json:"name"`
	IsPaid    bool      `json:"is_paid"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`

	School *platformmodels.School `json:"school,omitzero" model:"belongs_to"`
}
