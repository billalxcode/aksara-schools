package models

import (
	"time"

	academicsmodels "app/modules/academics/models"
)

// PromotionDecisionType is what happens to one student.
type PromotionDecisionType string

const (
	PromotionDecisionPromote  PromotionDecisionType = "promote"
	PromotionDecisionRetain   PromotionDecisionType = "retain"
	PromotionDecisionGraduate PromotionDecisionType = "graduate"
)

// Valid reports whether d is a decision the application recognizes.
func (d PromotionDecisionType) Valid() bool {
	return d == PromotionDecisionPromote || d == PromotionDecisionRetain || d == PromotionDecisionGraduate
}

// PromotionDecision is one student's placement in a promotion batch.
type PromotionDecision struct {
	ID          int64                 `json:"id"`
	SchoolID    int64                 `json:"school_id"`
	BatchID     int64                 `json:"batch_id"`
	StudentID   int64                 `json:"student_id"`
	FromClassID int64                 `json:"from_class_id"`
	ToClassID   *int64                `json:"to_class_id"`
	Decision    PromotionDecisionType `json:"decision"`
	Note        *string               `json:"note"`
	AppliedAt   *time.Time            `json:"applied_at"`
	CreatedAt   time.Time             `json:"created_at"`
	UpdatedAt   time.Time             `json:"updated_at"`

	Batch     *PromotionBatch        `json:"batch,omitzero" model:"belongs_to"`
	Student   *Student               `json:"student,omitzero" model:"belongs_to"`
	FromClass *academicsmodels.Class `json:"from_class,omitzero" model:"belongs_to,foreign_key=from_class_id"`
	ToClass   *academicsmodels.Class `json:"to_class,omitzero" model:"belongs_to,foreign_key=to_class_id"`
}
