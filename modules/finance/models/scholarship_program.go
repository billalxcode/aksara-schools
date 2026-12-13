package models

import (
	"time"

	"go.laravel.com/numeric"

	platformmodels "app/modules/platform/models"
)

// ScholarshipType is what a program grants.
type ScholarshipType string

const (
	ScholarshipTypeScholarship ScholarshipType = "scholarship"
	ScholarshipTypeDiscount    ScholarshipType = "discount"
	ScholarshipTypeWaiver      ScholarshipType = "waiver"
)

// Valid reports whether t is a type the application recognizes.
func (t ScholarshipType) Valid() bool {
	return t == ScholarshipTypeScholarship || t == ScholarshipTypeDiscount || t == ScholarshipTypeWaiver
}

// ScholarshipProgram is a school's scholarship or discount scheme. Exactly one
// of Percentage and Amount is set.
type ScholarshipProgram struct {
	ID         int64            `json:"id"`
	SchoolID   int64            `json:"school_id"`
	Code       string           `json:"code"`
	Name       string           `json:"name"`
	Type       ScholarshipType  `json:"type" db:",default"`
	Percentage *numeric.Decimal `json:"percentage"`
	Amount     *numeric.Decimal `json:"amount"`
	IsActive   bool             `json:"is_active"`
	CreatedAt  time.Time        `json:"created_at"`
	UpdatedAt  time.Time        `json:"updated_at"`

	School *platformmodels.School `json:"school,omitzero" model:"belongs_to"`
	Awards []ScholarshipAward     `json:"awards,omitzero" model:"has_many,foreign_key=program_id"`
}
