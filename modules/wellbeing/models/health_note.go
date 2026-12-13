package models

import (
	"time"

	"go.laravel.com/date"

	appmodels "app/models"
	peoplemodels "app/modules/people/models"
)

// HealthNoteCategory is the kind of health note.
type HealthNoteCategory string

const (
	HealthNoteAllergy      HealthNoteCategory = "allergy"
	HealthNoteCondition    HealthNoteCategory = "condition"
	HealthNoteMedication   HealthNoteCategory = "medication"
	HealthNoteImmunization HealthNoteCategory = "immunization"
	HealthNoteRestriction  HealthNoteCategory = "restriction"
	HealthNoteOther        HealthNoteCategory = "other"
)

// Valid reports whether c is a category the application recognizes.
func (c HealthNoteCategory) Valid() bool {
	switch c {
	case HealthNoteAllergy, HealthNoteCondition, HealthNoteMedication, HealthNoteImmunization, HealthNoteRestriction, HealthNoteOther:
		return true
	}

	return false
}

// HealthNote is one sensitive health record of a student.
type HealthNote struct {
	ID          int64              `json:"id"`
	SchoolID    int64              `json:"school_id"`
	StudentID   int64              `json:"student_id"`
	Category    HealthNoteCategory `json:"category"`
	Description string             `json:"description"`
	RecordedOn  date.Date          `json:"recorded_on"`
	RecordedBy  *int64             `json:"recorded_by"`
	CreatedAt   time.Time          `json:"created_at"`
	UpdatedAt   time.Time          `json:"updated_at"`

	Student  *peoplemodels.Student `json:"student,omitzero" model:"belongs_to"`
	Recorder *appmodels.User       `json:"recorder,omitzero" model:"belongs_to,foreign_key=recorded_by"`
}

// TableName keeps the table name from the schema plan.
func (HealthNote) TableName() string {
	return "student_health_notes"
}
