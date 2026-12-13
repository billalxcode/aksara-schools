package models

import (
	"time"

	platformmodels "app/modules/platform/models"
)

// CurriculumType is the curriculum family.
type CurriculumType string

const (
	CurriculumTypeMerdeka CurriculumType = "merdeka"
	CurriculumTypeCustom  CurriculumType = "custom"
	CurriculumTypeOthers  CurriculumType = "others"
)

// Valid reports whether t is a curriculum type the application recognizes.
func (t CurriculumType) Valid() bool {
	return t == CurriculumTypeMerdeka || t == CurriculumTypeCustom || t == CurriculumTypeOthers
}

// CurriculumStatus is the lifecycle of a curriculum version.
type CurriculumStatus string

const (
	CurriculumStatusDraft     CurriculumStatus = "draft"
	CurriculumStatusPublished CurriculumStatus = "published"
	CurriculumStatusArchived  CurriculumStatus = "archived"
)

// Curriculum is one version of a school's curriculum for one academic year.
type Curriculum struct {
	ID               int64            `json:"id"`
	SchoolID         int64            `json:"school_id"`
	AcademicYearID   int64            `json:"academic_year_id"`
	Name             string           `json:"name"`
	Type             CurriculumType   `json:"type"`
	SourceTemplateID *int64           `json:"source_template_id"`
	Status           CurriculumStatus `json:"status" db:",default"`
	CreatedAt        time.Time        `json:"created_at"`
	UpdatedAt        time.Time        `json:"updated_at"`

	School         *platformmodels.School `json:"school,omitzero" model:"belongs_to"`
	AcademicYear   *AcademicYear          `json:"academic_year,omitzero" model:"belongs_to"`
	SourceTemplate *Curriculum            `json:"source_template,omitzero" model:"belongs_to,foreign_key=source_template_id"`
}
