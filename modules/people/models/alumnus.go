package models

import (
	"time"

	"go.laravel.com/date"

	academicsmodels "app/modules/academics/models"
	platformmodels "app/modules/platform/models"
)

// AlumniStatus is the state of an alumni profile.
type AlumniStatus string

const (
	AlumniActive   AlumniStatus = "active"
	AlumniInactive AlumniStatus = "inactive"
	AlumniArchived AlumniStatus = "archived"
)

// Alumnus is a graduate's profile, either converted from a graduated student
// or imported.
type Alumnus struct {
	ID               int64        `json:"id"`
	SchoolID         int64        `json:"school_id"`
	StudentID        *int64       `json:"student_id"`
	GraduationYearID *int64       `json:"graduation_year_id"`
	Name             string       `json:"name"`
	NISN             *string      `json:"nisn"`
	Email            *string      `json:"email"`
	Phone            *string      `json:"phone"`
	GraduatedOn      *date.Date   `json:"graduated_on"`
	Status           AlumniStatus `json:"status" db:",default"`
	CreatedAt        time.Time    `json:"created_at"`
	UpdatedAt        time.Time    `json:"updated_at"`

	School         *platformmodels.School        `json:"school,omitzero" model:"belongs_to"`
	Student        *Student                      `json:"student,omitzero" model:"belongs_to"`
	GraduationYear *academicsmodels.AcademicYear `json:"graduation_year,omitzero" model:"belongs_to"`
}

// TableName keeps the table name from the schema plan.
func (Alumnus) TableName() string {
	return "alumni"
}
