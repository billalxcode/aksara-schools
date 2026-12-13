package models

import (
	"time"

	appmodels "app/models"
	platformmodels "app/modules/platform/models"
)

// File is the metadata of one stored file. The bytes live on a storage disk at
// Path.
type File struct {
	ID           int64     `json:"id"`
	SchoolID     int64     `json:"school_id"`
	UploadedBy   *int64    `json:"uploaded_by"`
	Disk         string    `json:"disk"`
	Path         string    `json:"path"`
	OriginalName string    `json:"original_name"`
	MimeType     string    `json:"mime_type"`
	SizeBytes    int64     `json:"size_bytes"`
	Checksum     string    `json:"checksum"`
	Category     *string   `json:"category"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`

	School   *platformmodels.School `json:"school,omitzero" model:"belongs_to"`
	Uploader *appmodels.User        `json:"uploader,omitzero" model:"belongs_to"`
}
