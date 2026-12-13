package models

import (
	"time"

	appmodels "app/models"
	platformmodels "app/modules/platform/models"
)

// GuardianRelationship is how a guardian relates to a student.
type GuardianRelationship string

const (
	GuardianFather      GuardianRelationship = "father"
	GuardianMother      GuardianRelationship = "mother"
	GuardianGuardian    GuardianRelationship = "guardian"
	GuardianGrandparent GuardianRelationship = "grandparent"
	GuardianSibling     GuardianRelationship = "sibling"
	GuardianRelative    GuardianRelationship = "relative"
	GuardianFoster      GuardianRelationship = "foster"
	GuardianOther       GuardianRelationship = "other"
)

// Valid reports whether r is a relationship the application recognizes.
func (r GuardianRelationship) Valid() bool {
	switch r {
	case GuardianFather, GuardianMother, GuardianGuardian, GuardianGrandparent,
		GuardianSibling, GuardianRelative, GuardianFoster, GuardianOther:
		return true
	}

	return false
}

// Guardian is a parent or caregiver of one or more students of a school.
type Guardian struct {
	ID           int64                `json:"id"`
	SchoolID     int64                `json:"school_id"`
	UserID       *int64               `json:"user_id"`
	Name         string               `json:"name"`
	Relationship GuardianRelationship `json:"relationship"`
	Email        *string              `json:"email"`
	Phone        *string              `json:"phone"`
	VerifiedAt   *time.Time           `json:"verified_at"`
	CreatedAt    time.Time            `json:"created_at"`
	UpdatedAt    time.Time            `json:"updated_at"`

	School *platformmodels.School `json:"school,omitzero" model:"belongs_to"`
	User   *appmodels.User        `json:"user,omitzero" model:"belongs_to"`
}
