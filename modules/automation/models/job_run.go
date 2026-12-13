package models

import (
	"time"

	platformmodels "app/modules/platform/models"
)

// JobRunStatus is the state of one background job execution.
type JobRunStatus string

const (
	JobRunStarted   JobRunStatus = "started"
	JobRunSucceeded JobRunStatus = "succeeded"
	JobRunFailed    JobRunStatus = "failed"
	JobRunSkipped   JobRunStatus = "skipped"
)

// Valid reports whether s is a status the application recognizes.
func (s JobRunStatus) Valid() bool {
	return s == JobRunStarted || s == JobRunSucceeded || s == JobRunFailed || s == JobRunSkipped
}

// JobRun is one background job execution record. SchoolID is nil for platform
// jobs.
type JobRun struct {
	ID         int64        `json:"id"`
	SchoolID   *int64       `json:"school_id"`
	JobName    string       `json:"job_name"`
	Status     JobRunStatus `json:"status" db:",default"`
	StartedAt  time.Time    `json:"started_at"`
	FinishedAt *time.Time   `json:"finished_at"`
	Error      *string      `json:"error"`
	CreatedAt  time.Time    `json:"created_at"`
	UpdatedAt  time.Time    `json:"updated_at"`

	School *platformmodels.School `json:"school,omitzero" model:"belongs_to"`
}
