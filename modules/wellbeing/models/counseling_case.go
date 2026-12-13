package models

import (
	"time"

	"go.laravel.com/date"

	peoplemodels "app/modules/people/models"
)

// CounselingCategory is the topic of a counseling case.
type CounselingCategory string

const (
	CounselingAcademic        CounselingCategory = "academic"
	CounselingPersonal        CounselingCategory = "personal"
	CounselingCareer          CounselingCategory = "career"
	CounselingSocialEmotional CounselingCategory = "social_emotional"
	CounselingBehavior        CounselingCategory = "behavior"
	CounselingFamily          CounselingCategory = "family"
	CounselingCrisis          CounselingCategory = "crisis"
	CounselingGroup           CounselingCategory = "group"
	CounselingCustom          CounselingCategory = "custom"
)

// Valid reports whether c is a category the application recognizes.
func (c CounselingCategory) Valid() bool {
	switch c {
	case CounselingAcademic, CounselingPersonal, CounselingCareer, CounselingSocialEmotional,
		CounselingBehavior, CounselingFamily, CounselingCrisis, CounselingGroup, CounselingCustom:
		return true
	}

	return false
}

// CounselingUrgency is how soon a case needs attention.
type CounselingUrgency string

const (
	CounselingUrgencyLow      CounselingUrgency = "low"
	CounselingUrgencyNormal   CounselingUrgency = "normal"
	CounselingUrgencyHigh     CounselingUrgency = "high"
	CounselingUrgencyCritical CounselingUrgency = "critical"
)

// Valid reports whether u is an urgency the application recognizes.
func (u CounselingUrgency) Valid() bool {
	return u == CounselingUrgencyLow || u == CounselingUrgencyNormal || u == CounselingUrgencyHigh || u == CounselingUrgencyCritical
}

// CounselingStatus is the lifecycle of a case.
type CounselingStatus string

const (
	CounselingStatusOpen     CounselingStatus = "open"
	CounselingStatusActive   CounselingStatus = "active"
	CounselingStatusClosed   CounselingStatus = "closed"
	CounselingStatusReferred CounselingStatus = "referred"
)

// CounselingCase groups the sessions about one student. Summary and session
// notes are highly sensitive.
type CounselingCase struct {
	ID          int64              `json:"id"`
	SchoolID    int64              `json:"school_id"`
	StudentID   int64              `json:"student_id"`
	CounselorID *int64             `json:"counselor_id"`
	Category    CounselingCategory `json:"category"`
	Urgency     CounselingUrgency  `json:"urgency" db:",default"`
	Status      CounselingStatus   `json:"status" db:",default"`
	OpenedOn    date.Date          `json:"opened_on"`
	ClosedOn    *date.Date         `json:"closed_on"`
	Summary     *string            `json:"summary"`
	CreatedAt   time.Time          `json:"created_at"`
	UpdatedAt   time.Time          `json:"updated_at"`

	Student   *peoplemodels.Student `json:"student,omitzero" model:"belongs_to"`
	Counselor *peoplemodels.Teacher `json:"counselor,omitzero" model:"belongs_to"`
	Sessions  []CounselingSession   `json:"sessions,omitzero" model:"has_many,foreign_key=case_id"`
}
