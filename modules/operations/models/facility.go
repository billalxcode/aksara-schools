package models

import (
	"time"

	platformmodels "app/modules/platform/models"
)

// FacilityType is what a room is for.
type FacilityType string

const (
	FacilityClassroom FacilityType = "classroom"
	FacilityLab       FacilityType = "lab"
	FacilityLibrary   FacilityType = "library"
	FacilityHall      FacilityType = "hall"
	FacilityGym       FacilityType = "gym"
	FacilityStudio    FacilityType = "studio"
	FacilityOffice    FacilityType = "office"
	FacilityMeeting   FacilityType = "meeting"
	FacilityCanteen   FacilityType = "canteen"
	FacilityDormitory FacilityType = "dormitory"
	FacilityOther     FacilityType = "other"
)

// Valid reports whether t is a type the application recognizes.
func (t FacilityType) Valid() bool {
	switch t {
	case FacilityClassroom, FacilityLab, FacilityLibrary, FacilityHall, FacilityGym,
		FacilityStudio, FacilityOffice, FacilityMeeting, FacilityCanteen, FacilityDormitory, FacilityOther:
		return true
	}

	return false
}

// FacilityStatus is whether a room is usable.
type FacilityStatus string

const (
	FacilityActive      FacilityStatus = "active"
	FacilityMaintenance FacilityStatus = "maintenance"
	FacilityInactive    FacilityStatus = "inactive"
)

// Facility is one reservable room or space.
type Facility struct {
	ID        int64          `json:"id"`
	SchoolID  int64          `json:"school_id"`
	Code      string         `json:"code"`
	Name      string         `json:"name"`
	Type      FacilityType   `json:"type"`
	Capacity  int            `json:"capacity"`
	Location  *string        `json:"location"`
	Status    FacilityStatus `json:"status" db:",default"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`

	School       *platformmodels.School `json:"school,omitzero" model:"belongs_to"`
	Reservations []FacilityReservation  `json:"reservations,omitzero" model:"has_many"`
}
