package models

import (
	"time"

	appmodels "app/models"
	platformmodels "app/modules/platform/models"
)

// AnnouncementStatus is the lifecycle of an announcement. Only the first
// three states are decided.
type AnnouncementStatus string

const (
	AnnouncementStatusDraft     AnnouncementStatus = "draft"
	AnnouncementStatusPublished AnnouncementStatus = "published"
	AnnouncementStatusArchived  AnnouncementStatus = "archived"
)

// Announcement is one school-wide or targeted notice. Recipients are a
// snapshot taken when it is created.
type Announcement struct {
	ID          int64              `json:"id"`
	SchoolID    int64              `json:"school_id"`
	AuthorID    *int64             `json:"author_id"`
	Title       string             `json:"title"`
	Body        string             `json:"body"`
	Status      AnnouncementStatus `json:"status" db:",default"`
	Pinned      bool               `json:"pinned"`
	Urgent      bool               `json:"urgent"`
	PublishedAt *time.Time         `json:"published_at"`
	ExpiresAt   *time.Time         `json:"expires_at"`
	CreatedAt   time.Time          `json:"created_at"`
	UpdatedAt   time.Time          `json:"updated_at"`

	School     *platformmodels.School  `json:"school,omitzero" model:"belongs_to"`
	Author     *appmodels.User         `json:"author,omitzero" model:"belongs_to"`
	Recipients []AnnouncementRecipient `json:"recipients,omitzero" model:"has_many"`
}
