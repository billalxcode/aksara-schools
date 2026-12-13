package models

import (
	"time"

	"go.laravel.com/date"

	platformmodels "app/modules/platform/models"
)

// JournalStatus is the lifecycle of a journal entry.
type JournalStatus string

const (
	JournalDraft    JournalStatus = "draft"
	JournalPosted   JournalStatus = "posted"
	JournalReversed JournalStatus = "reversed"
)

// Valid reports whether s is a status the application recognizes.
func (s JournalStatus) Valid() bool {
	return s == JournalDraft || s == JournalPosted || s == JournalReversed
}

// JournalEntry is a balanced double-entry journal.
type JournalEntry struct {
	ID          int64         `json:"id"`
	SchoolID    int64         `json:"school_id"`
	Number      *string       `json:"number"`
	EntryDate   date.Date     `json:"entry_date"`
	Description string        `json:"description"`
	Status      JournalStatus `json:"status" db:",default"`
	PostedAt    *time.Time    `json:"posted_at"`
	CreatedBy   *int64        `json:"created_by"`
	CreatedAt   time.Time     `json:"created_at"`
	UpdatedAt   time.Time     `json:"updated_at"`

	School *platformmodels.School `json:"school,omitzero" model:"belongs_to"`
	Lines  []JournalLine          `json:"lines,omitzero" model:"has_many"`
}
