package models

import (
	"time"

	"go.laravel.com/date"

	academicsmodels "app/modules/academics/models"
	documentsmodels "app/modules/documents/models"
	platformmodels "app/modules/platform/models"
)

// Gender is the student's recorded gender.
type Gender string

const (
	GenderMale   Gender = "male"
	GenderFemale Gender = "female"
)

// Valid reports whether g is a gender the application recognizes.
func (g Gender) Valid() bool {
	return g == GenderMale || g == GenderFemale
}

// StudentStatus is the student's lifecycle state. Transition rules are not
// decided yet.
type StudentStatus string

const (
	StudentStatusProspective    StudentStatus = "prospective"
	StudentStatusApplicant      StudentStatus = "applicant"
	StudentStatusAccepted       StudentStatus = "accepted"
	StudentStatusEnrolled       StudentStatus = "enrolled"
	StudentStatusActive         StudentStatus = "active"
	StudentStatusInactive       StudentStatus = "inactive"
	StudentStatusSuspended      StudentStatus = "suspended"
	StudentStatusTransferredIn  StudentStatus = "transferred_in"
	StudentStatusTransferredOut StudentStatus = "transferred_out"
	StudentStatusWithdrawn      StudentStatus = "withdrawn"
	StudentStatusGraduated      StudentStatus = "graduated"
	StudentStatusAlumni         StudentStatus = "alumni"
	StudentStatusArchived       StudentStatus = "archived"
)

// Valid reports whether s is a status the application recognizes.
func (s StudentStatus) Valid() bool {
	switch s {
	case StudentStatusProspective, StudentStatusApplicant, StudentStatusAccepted, StudentStatusEnrolled,
		StudentStatusActive, StudentStatusInactive, StudentStatusSuspended, StudentStatusTransferredIn,
		StudentStatusTransferredOut, StudentStatusWithdrawn, StudentStatusGraduated, StudentStatusAlumni,
		StudentStatusArchived:
		return true
	}

	return false
}

// Student is a school's record of a pupil. A login account and guardians are
// separate.
type Student struct {
	ID            int64         `json:"id"`
	SchoolID      int64         `json:"school_id"`
	ClassID       *int64        `json:"class_id"`
	PhotoFileID   *int64        `json:"photo_file_id"`
	NIS           string        `json:"nis"`
	NISN          *string       `json:"nisn"`
	Name          string        `json:"name"`
	PreferredName *string       `json:"preferred_name"`
	Gender        Gender        `json:"gender"`
	DateOfBirth   date.Date     `json:"date_of_birth"`
	AdmissionDate *date.Date    `json:"admission_date"`
	Status        StudentStatus `json:"status" db:",default"`
	ArchivedAt    *time.Time    `json:"archived_at"`
	CreatedAt     time.Time     `json:"created_at"`
	UpdatedAt     time.Time     `json:"updated_at"`

	School *platformmodels.School `json:"school,omitzero" model:"belongs_to"`
	Class  *academicsmodels.Class `json:"class,omitzero" model:"belongs_to"`
	Photo  *documentsmodels.File  `json:"photo,omitzero" model:"belongs_to,foreign_key=photo_file_id"`
}
