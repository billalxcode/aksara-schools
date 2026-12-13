package models

import (
	"time"

	platformmodels "app/modules/platform/models"
)

// AccountType is a chart-of-accounts class.
type AccountType string

const (
	AccountAsset     AccountType = "asset"
	AccountLiability AccountType = "liability"
	AccountEquity    AccountType = "equity"
	AccountRevenue   AccountType = "revenue"
	AccountExpense   AccountType = "expense"
)

// Valid reports whether t is an account type the application recognizes.
func (t AccountType) Valid() bool {
	switch t {
	case AccountAsset, AccountLiability, AccountEquity, AccountRevenue, AccountExpense:
		return true
	}

	return false
}

// AccountingAccount is one ledger account.
type AccountingAccount struct {
	ID        int64       `json:"id"`
	SchoolID  int64       `json:"school_id"`
	Code      string      `json:"code"`
	Name      string      `json:"name"`
	Type      AccountType `json:"type"`
	IsActive  bool        `json:"is_active"`
	CreatedAt time.Time   `json:"created_at"`
	UpdatedAt time.Time   `json:"updated_at"`

	School *platformmodels.School `json:"school,omitzero" model:"belongs_to"`
	Lines  []JournalLine          `json:"lines,omitzero" model:"has_many,foreign_key=account_id"`
}
