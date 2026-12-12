package models

import "time"

// FeatureFlag is a platform default (SchoolID nil) or a school override of a
// feature's availability. RolloutPercent lets a feature reach a stable share
// of schools.
type FeatureFlag struct {
	ID             int64     `json:"id"`
	SchoolID       *int64    `json:"school_id"`
	Key            string    `json:"key"`
	Enabled        bool      `json:"enabled"`
	RolloutPercent int       `json:"rollout_percent"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`

	School *School `json:"school,omitzero" model:"belongs_to"`
}
