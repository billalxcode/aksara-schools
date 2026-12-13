package models

import (
	"time"

	"go.laravel.com/numeric"

	academicsmodels "app/modules/academics/models"
)

// ReportCardLine is one subject's frozen result on a report card.
type ReportCardLine struct {
	ID           int64            `json:"id"`
	SchoolID     int64            `json:"school_id"`
	ReportCardID int64            `json:"report_card_id"`
	SubjectID    int64            `json:"subject_id"`
	NumericScore *numeric.Decimal `json:"numeric_score"`
	LetterGrade  *string          `json:"letter_grade"`
	Competency   *string          `json:"competency"`
	Narrative    *string          `json:"narrative"`
	CreatedAt    time.Time        `json:"created_at"`
	UpdatedAt    time.Time        `json:"updated_at"`

	ReportCard *ReportCard              `json:"report_card,omitzero" model:"belongs_to"`
	Subject    *academicsmodels.Subject `json:"subject,omitzero" model:"belongs_to"`
}
