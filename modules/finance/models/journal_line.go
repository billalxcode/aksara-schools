package models

import (
	"time"

	"go.laravel.com/numeric"
)

// JournalLine is one debit or credit side of a journal.
type JournalLine struct {
	ID             int64           `json:"id"`
	SchoolID       int64           `json:"school_id"`
	JournalEntryID int64           `json:"journal_entry_id"`
	AccountID      int64           `json:"account_id"`
	Debit          numeric.Decimal `json:"debit"`
	Credit         numeric.Decimal `json:"credit"`
	Description    *string         `json:"description"`
	CreatedAt      time.Time       `json:"created_at"`
	UpdatedAt      time.Time       `json:"updated_at"`

	Entry   *JournalEntry      `json:"entry,omitzero" model:"belongs_to,foreign_key=journal_entry_id"`
	Account *AccountingAccount `json:"account,omitzero" model:"belongs_to"`
}
