package models

import "time"

// BackupType is what a backup covers.
type BackupType string

const (
	BackupTypeFull   BackupType = "full"
	BackupTypeTenant BackupType = "tenant"
)

// Valid reports whether t is a backup type the application recognizes.
func (t BackupType) Valid() bool {
	return t == BackupTypeFull || t == BackupTypeTenant
}

// BackupStatus is the state of one backup run.
type BackupStatus string

const (
	BackupStatusQueued     BackupStatus = "queued"
	BackupStatusProcessing BackupStatus = "processing"
	BackupStatusCompleted  BackupStatus = "completed"
	BackupStatusFailed     BackupStatus = "failed"
	BackupStatusCancelled  BackupStatus = "cancelled"
)

// BackupRun is the ledger row of one backup attempt. It stores no backup
// contents, only where the driver put them.
type BackupRun struct {
	ID          int64        `json:"id"`
	SchoolID    *int64       `json:"school_id"`
	Type        BackupType   `json:"type"`
	StoragePath *string      `json:"storage_path"`
	Status      BackupStatus `json:"status" db:",default"`
	StartedAt   *time.Time   `json:"started_at"`
	FinishedAt  *time.Time   `json:"finished_at"`
	SizeBytes   *int64       `json:"size_bytes"`
	CreatedAt   time.Time    `json:"created_at"`
	UpdatedAt   time.Time    `json:"updated_at"`

	School *School `json:"school,omitzero" model:"belongs_to"`
}
