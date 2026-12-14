package models

import (
	"time"

	"go.laravel.com/db"

	appmodels "app/models"
	documentsmodels "app/modules/documents/models"
	platformmodels "app/modules/platform/models"
)

// DataMigrationStatus is the state of one migration run.
type DataMigrationStatus string

const (
	DataMigrationPending   DataMigrationStatus = "pending"
	DataMigrationRunning   DataMigrationStatus = "running"
	DataMigrationCompleted DataMigrationStatus = "completed"
	DataMigrationFailed    DataMigrationStatus = "failed"
)

// Valid reports whether s is a status the application recognizes.
func (s DataMigrationStatus) Valid() bool {
	return s == DataMigrationPending || s == DataMigrationRunning || s == DataMigrationCompleted || s == DataMigrationFailed
}

// DataMigrationRun is the ledger row of one migration from an external source.
type DataMigrationRun struct {
	ID           int64                       `json:"id"`
	SchoolID     int64                       `json:"school_id"`
	SourceSystem string                      `json:"source_system"`
	SourceFileID *int64                      `json:"source_file_id"`
	Mapping      *db.JSON[map[string]string] `json:"mapping"`
	Status       DataMigrationStatus         `json:"status" db:",default"`
	Counts       *db.JSON[map[string]int]    `json:"counts"`
	StartedAt    *time.Time                  `json:"started_at"`
	FinishedAt   *time.Time                  `json:"finished_at"`
	Error        *string                     `json:"error"`
	CreatedBy    *int64                      `json:"created_by"`
	CreatedAt    time.Time                   `json:"created_at"`
	UpdatedAt    time.Time                   `json:"updated_at"`

	School     *platformmodels.School `json:"school,omitzero" model:"belongs_to"`
	SourceFile *documentsmodels.File  `json:"source_file,omitzero" model:"belongs_to,foreign_key=source_file_id"`
	Creator    *appmodels.User        `json:"creator,omitzero" model:"belongs_to,foreign_key=created_by"`
}
