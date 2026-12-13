package models

import (
	"time"

	appmodels "app/models"
)

// ReservationStatus is the state of a room booking.
type ReservationStatus string

const (
	ReservationScheduled ReservationStatus = "scheduled"
	ReservationCompleted ReservationStatus = "completed"
	ReservationCancelled ReservationStatus = "cancelled"
)

// FacilityReservation books a facility for a time range.
type FacilityReservation struct {
	ID         int64             `json:"id"`
	SchoolID   int64             `json:"school_id"`
	FacilityID int64             `json:"facility_id"`
	BookedBy   *int64            `json:"booked_by"`
	Title      string            `json:"title"`
	Purpose    *string           `json:"purpose"`
	StartsAt   time.Time         `json:"starts_at"`
	EndsAt     time.Time         `json:"ends_at"`
	Status     ReservationStatus `json:"status" db:",default"`
	CreatedAt  time.Time         `json:"created_at"`
	UpdatedAt  time.Time         `json:"updated_at"`

	Facility     *Facility       `json:"facility,omitzero" model:"belongs_to"`
	BookedByUser *appmodels.User `json:"booked_by_user,omitzero" model:"belongs_to,foreign_key=booked_by"`
}
