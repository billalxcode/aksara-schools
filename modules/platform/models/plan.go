package models

import (
	"time"

	"go.laravel.com/numeric"
)

// BillingPeriod is how often a plan is billed.
type BillingPeriod string

const (
	BillingPeriodMonthly BillingPeriod = "monthly"
	BillingPeriodYearly  BillingPeriod = "yearly"
	BillingPeriodCustom  BillingPeriod = "custom"
)

// Valid reports whether p is a billing period the application recognizes.
func (p BillingPeriod) Valid() bool {
	return p == BillingPeriodMonthly || p == BillingPeriodYearly || p == BillingPeriodCustom
}

// PlanStatus is whether a plan may be subscribed.
type PlanStatus string

const (
	PlanStatusActive   PlanStatus = "active"
	PlanStatusInactive PlanStatus = "inactive"
)

// Plan is a SaaS price list: a per-student, per-teacher, and per-staff price.
type Plan struct {
	ID              int64           `json:"id"`
	Code            string          `json:"code"`
	Name            string          `json:"name"`
	PricePerStudent numeric.Decimal `json:"price_per_student"`
	PricePerTeacher numeric.Decimal `json:"price_per_teacher"`
	PricePerStaff   numeric.Decimal `json:"price_per_staff"`
	Currency        string          `json:"currency" db:",default"`
	BillingPeriod   BillingPeriod   `json:"billing_period" db:",default"`
	IsCustom        bool            `json:"is_custom"`
	Status          PlanStatus      `json:"status" db:",default"`
	CreatedAt       time.Time       `json:"created_at"`
	UpdatedAt       time.Time       `json:"updated_at"`
}
