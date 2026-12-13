package models

import (
	"time"

	"go.laravel.com/numeric"

	academicsmodels "app/modules/academics/models"
)

// TranscriptLine is one subject's aggregate on a transcript.
type TranscriptLine struct {
	ID           int64            `json:"id"`
	SchoolID     int64            `json:"school_id"`
	TranscriptID int64            `json:"transcript_id"`
	SubjectID    int64            `json:"subject_id"`
	NumericScore *numeric.Decimal `json:"numeric_score"`
	LetterGrade  *string          `json:"letter_grade"`
	Narrative    *string          `json:"narrative"`
	CreatedAt    time.Time        `json:"created_at"`
	UpdatedAt    time.Time        `json:"updated_at"`

	Transcript *Transcript              `json:"transcript,omitzero" model:"belongs_to"`
	Subject    *academicsmodels.Subject `json:"subject,omitzero" model:"belongs_to"`
}
