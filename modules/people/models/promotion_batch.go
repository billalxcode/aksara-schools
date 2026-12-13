package models

import (
	"time"

	academicsmodels "app/modules/academics/models"
	platformmodels "app/modules/platform/models"
)

// PromotionBatchStatus is the state of a promotion run.
type PromotionBatchStatus string

const (
	PromotionBatchDraft     PromotionBatchStatus = "draft"
	PromotionBatchFinalized PromotionBatchStatus = "finalized"
	PromotionBatchArchived  PromotionBatchStatus = "archived"
)

// Valid reports whether s is a status the application recognizes.
func (s PromotionBatchStatus) Valid() bool {
	return s == PromotionBatchDraft || s == PromotionBatchFinalized || s == PromotionBatchArchived
}

// PromotionBatch groups the promotion decisions between two academic years.
type PromotionBatch struct {
	ID                 int64                `json:"id"`
	SchoolID           int64                `json:"school_id"`
	FromAcademicYearID int64                `json:"from_academic_year_id"`
	ToAcademicYearID   *int64               `json:"to_academic_year_id"`
	Status             PromotionBatchStatus `json:"status" db:",default"`
	CreatedBy          *int64               `json:"created_by"`
	FinalizedAt        *time.Time           `json:"finalized_at"`
	CreatedAt          time.Time            `json:"created_at"`
	UpdatedAt          time.Time            `json:"updated_at"`

	School    *platformmodels.School        `json:"school,omitzero" model:"belongs_to"`
	FromYear  *academicsmodels.AcademicYear `json:"from_year,omitzero" model:"belongs_to,foreign_key=from_academic_year_id"`
	ToYear    *academicsmodels.AcademicYear `json:"to_year,omitzero" model:"belongs_to,foreign_key=to_academic_year_id"`
	Decisions []PromotionDecision           `json:"decisions,omitzero" model:"has_many,foreign_key=batch_id"`
}
