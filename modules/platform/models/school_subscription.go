package models

import (
	"time"

	"go.laravel.com/db"
	"go.laravel.com/numeric"
)

// SubscriptionStatus is the state of a school's SaaS subscription. Only the
// first two states are decided.
type SubscriptionStatus string

const (
	SubscriptionStatusActive    SubscriptionStatus = "active"
	SubscriptionStatusCancelled SubscriptionStatus = "cancelled"
)

// BillingSnapshot freezes the price basis of a subscription so later plan
// changes do not rewrite an existing contract.
type BillingSnapshot struct {
	PlanCode        string          `json:"plan_code"`
	Currency        string          `json:"currency"`
	BillingPeriod   BillingPeriod   `json:"billing_period"`
	Students        int             `json:"students"`
	Teachers        int             `json:"teachers"`
	Staff           int             `json:"staff"`
	PricePerStudent numeric.Decimal `json:"price_per_student"`
	PricePerTeacher numeric.Decimal `json:"price_per_teacher"`
	PricePerStaff   numeric.Decimal `json:"price_per_staff"`
	Total           numeric.Decimal `json:"total"`
}

// SchoolSubscription is one school's contract for one plan. Invoices and
// payments are not built yet.
type SchoolSubscription struct {
	ID            int64                    `json:"id"`
	SchoolID      int64                    `json:"school_id"`
	PlanID        int64                    `json:"plan_id"`
	ContractNo    *string                  `json:"contract_no"`
	Status        SubscriptionStatus       `json:"status" db:",default"`
	StartsAt      time.Time                `json:"starts_at"`
	EndsAt        *time.Time               `json:"ends_at"`
	PriceSnapshot db.JSON[BillingSnapshot] `json:"price_snapshot"`
	CreatedAt     time.Time                `json:"created_at"`
	UpdatedAt     time.Time                `json:"updated_at"`

	School *School `json:"school,omitzero" model:"belongs_to"`
	Plan   *Plan   `json:"plan,omitzero" model:"belongs_to"`
}
