package models

import (
	"time"

	platformmodels "app/modules/platform/models"
)

// AssessmentCategory groups assessments such as daily tests or projects.
type AssessmentCategory struct {
	ID        int64     `json:"id"`
	SchoolID  int64     `json:"school_id"`
	Code      string    `json:"code"`
	Name      string    `json:"name"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`

	School *platformmodels.School `json:"school,omitzero" model:"belongs_to"`
}
