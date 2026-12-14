package models

import "time"

// ReleaseStatus is the lifecycle of a platform release note.
type ReleaseStatus string

const (
	ReleaseDraft     ReleaseStatus = "draft"
	ReleasePublished ReleaseStatus = "published"
)

// Release is one platform release note. It is global catalog content, not
// tenant data.
type Release struct {
	ID         int64         `json:"id"`
	Version    string        `json:"version"`
	Title      string        `json:"title"`
	Notes      *string       `json:"notes"`
	Status     ReleaseStatus `json:"status" db:",default"`
	ReleasedAt *time.Time    `json:"released_at"`
	CreatedBy  *int64        `json:"created_by"`
	CreatedAt  time.Time     `json:"created_at"`
	UpdatedAt  time.Time     `json:"updated_at"`
}
