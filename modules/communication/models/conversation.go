package models

import (
	"time"

	appmodels "app/models"
	platformmodels "app/modules/platform/models"
)

// ConversationType is the shape of a conversation. Only direct and group are
// decided.
type ConversationType string

const (
	ConversationTypeDirect ConversationType = "direct"
	ConversationTypeGroup  ConversationType = "group"
)

// Valid reports whether t is a conversation type the application recognizes.
func (t ConversationType) Valid() bool {
	return t == ConversationTypeDirect || t == ConversationTypeGroup
}

// Conversation is one thread of messages among members of a school.
type Conversation struct {
	ID            int64            `json:"id"`
	SchoolID      int64            `json:"school_id"`
	Type          ConversationType `json:"type"`
	Title         *string          `json:"title"`
	CreatedBy     *int64           `json:"created_by"`
	LastMessageAt *time.Time       `json:"last_message_at"`
	CreatedAt     time.Time        `json:"created_at"`
	UpdatedAt     time.Time        `json:"updated_at"`

	School   *platformmodels.School `json:"school,omitzero" model:"belongs_to"`
	Creator  *appmodels.User        `json:"creator,omitzero" model:"belongs_to,foreign_key=created_by"`
	Members  []ConversationMember   `json:"members,omitzero" model:"has_many"`
	Messages []Message              `json:"messages,omitzero" model:"has_many"`
}
