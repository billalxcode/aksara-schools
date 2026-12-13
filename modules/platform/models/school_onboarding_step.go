package models

import "time"

// OnboardingStatus is the state of one checklist step. A missing row counts as
// pending.
type OnboardingStatus string

const (
	OnboardingStatusPending   OnboardingStatus = "pending"
	OnboardingStatusCompleted OnboardingStatus = "completed"
	OnboardingStatusSkipped   OnboardingStatus = "skipped"
)

// SchoolOnboardingStep records that a school completed or skipped one step.
type SchoolOnboardingStep struct {
	ID          int64            `json:"id"`
	SchoolID    int64            `json:"school_id"`
	StepKey     string           `json:"step_key"`
	Status      OnboardingStatus `json:"status" db:",default"`
	CompletedAt *time.Time       `json:"completed_at"`
	CompletedBy *int64           `json:"completed_by"`
	CreatedAt   time.Time        `json:"created_at"`
	UpdatedAt   time.Time        `json:"updated_at"`

	School *School `json:"school,omitzero" model:"belongs_to"`
}
