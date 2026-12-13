package models

import (
	"time"

	peoplemodels "app/modules/people/models"
	platformmodels "app/modules/platform/models"
)

// ActivityStatus is whether an activity runs.
type ActivityStatus string

const (
	ActivityActive   ActivityStatus = "active"
	ActivityInactive ActivityStatus = "inactive"
)

// Extracurricular is a club, team, or student organization.
type Extracurricular struct {
	ID          int64          `json:"id"`
	SchoolID    int64          `json:"school_id"`
	Name        string         `json:"name"`
	Description *string        `json:"description"`
	Category    *string        `json:"category"`
	AdvisorID   *int64         `json:"advisor_id"`
	Status      ActivityStatus `json:"status" db:",default"`
	CreatedAt   time.Time      `json:"created_at"`
	UpdatedAt   time.Time      `json:"updated_at"`

	School  *platformmodels.School  `json:"school,omitzero" model:"belongs_to"`
	Advisor *peoplemodels.Teacher   `json:"advisor,omitzero" model:"belongs_to"`
	Members []ExtracurricularMember `json:"members,omitzero" model:"has_many"`
}
