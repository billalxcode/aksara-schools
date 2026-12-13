package models

import "time"

// TransportStop is one ordered stop on a route.
type TransportStop struct {
	ID        int64     `json:"id"`
	SchoolID  int64     `json:"school_id"`
	RouteID   int64     `json:"route_id"`
	Name      string    `json:"name"`
	Sequence  int       `json:"sequence"`
	Address   *string   `json:"address"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`

	Route *TransportRoute `json:"route,omitzero" model:"belongs_to"`
}
