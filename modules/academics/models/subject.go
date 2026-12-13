package models

import (
	"time"

	platformmodels "app/modules/platform/models"
)

// SubjectType classifies a subject.
type SubjectType string

const (
	SubjectTypeCore            SubjectType = "core"
	SubjectTypeElective        SubjectType = "elective"
	SubjectTypeTrack           SubjectType = "track"
	SubjectTypeReligious       SubjectType = "religious"
	SubjectTypeRemedial        SubjectType = "remedial"
	SubjectTypeEnrichment      SubjectType = "enrichment"
	SubjectTypeExtracurricular SubjectType = "extracurricular"
	SubjectTypePractice        SubjectType = "practice"
	SubjectTypeCustom          SubjectType = "custom"
)

// Valid reports whether t is a subject type the application recognizes.
func (t SubjectType) Valid() bool {
	switch t {
	case SubjectTypeCore, SubjectTypeElective, SubjectTypeTrack, SubjectTypeReligious,
		SubjectTypeRemedial, SubjectTypeEnrichment, SubjectTypeExtracurricular, SubjectTypePractice, SubjectTypeCustom:
		return true
	}

	return false
}

// Subject is one course taught at a school, optionally tied to a curriculum
// and department.
type Subject struct {
	ID                   int64           `json:"id"`
	SchoolID             int64           `json:"school_id"`
	CurriculumID         *int64          `json:"curriculum_id"`
	DepartmentID         *int64          `json:"department_id"`
	Code                 string          `json:"code"`
	Name                 string          `json:"name"`
	ShortName            *string         `json:"short_name"`
	Description          *string         `json:"description"`
	Type                 SubjectType     `json:"type"`
	WeeklyPeriods        int             `json:"weekly_periods" db:",default"`
	RequiresDoublePeriod bool            `json:"requires_double_period"`
	RequiresLab          bool            `json:"requires_lab"`
	RoomType             *string         `json:"room_type"`
	Status               StructureStatus `json:"status" db:",default"`
	CreatedAt            time.Time       `json:"created_at"`
	UpdatedAt            time.Time       `json:"updated_at"`

	School     *platformmodels.School `json:"school,omitzero" model:"belongs_to"`
	Curriculum *Curriculum            `json:"curriculum,omitzero" model:"belongs_to"`
	Department *Department            `json:"department,omitzero" model:"belongs_to"`
	Grades     []SubjectGrade         `json:"grades,omitzero" model:"has_many"`
}
