package models

import (
	"time"

	appmodels "app/models"
)

// ConversationMember links one user to one conversation.
type ConversationMember struct {
	ID             int64     `json:"id"`
	ConversationID int64     `json:"conversation_id"`
	UserID         int64     `json:"user_id"`
	JoinedAt       time.Time `json:"joined_at"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`

	Conversation *Conversation   `json:"conversation,omitzero" model:"belongs_to"`
	User         *appmodels.User `json:"user,omitzero" model:"belongs_to"`
}
