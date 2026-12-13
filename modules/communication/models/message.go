package models

import (
	"time"

	appmodels "app/models"
)

// Message is one text message in a conversation. Body is plain text, never
// HTML.
type Message struct {
	ID             int64      `json:"id"`
	ConversationID int64      `json:"conversation_id"`
	SenderID       *int64     `json:"sender_id"`
	Body           string     `json:"body"`
	ReplyToID      *int64     `json:"reply_to_id"`
	EditedAt       *time.Time `json:"edited_at"`
	CreatedAt      time.Time  `json:"created_at"`
	UpdatedAt      time.Time  `json:"updated_at"`

	Conversation *Conversation   `json:"conversation,omitzero" model:"belongs_to"`
	Sender       *appmodels.User `json:"sender,omitzero" model:"belongs_to"`
	ReplyTo      *Message        `json:"reply_to,omitzero" model:"belongs_to"`
}
