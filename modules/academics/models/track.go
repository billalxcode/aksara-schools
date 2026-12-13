package models

import (
	"time"

	platformmodels "app/modules/platform/models"
)

// TrackLevel is the school level a track belongs to.
type TrackLevel string

const (
	TrackLevelSMA TrackLevel = "sma"
	TrackLevelSMK TrackLevel = "smk"
)

// Valid reports whether l is a track level the application recognizes.
func (l TrackLevel) Valid() bool {
	return l == TrackLevelSMA || l == TrackLevelSMK
}

// TrackType is the kind of track.
type TrackType string

const (
	TrackTypeScience    TrackType = "science"
	TrackTypeSocial     TrackType = "social"
	TrackTypeLanguage   TrackType = "language"
	TrackTypeReligious  TrackType = "religious"
	TrackTypeSportsArts TrackType = "sports_arts"
	TrackTypeVocational TrackType = "vocational"
	TrackTypeCustom     TrackType = "custom"
)

// Valid reports whether t is a track type the application recognizes.
func (t TrackType) Valid() bool {
	switch t {
	case TrackTypeScience, TrackTypeSocial, TrackTypeLanguage, TrackTypeReligious, TrackTypeSportsArts, TrackTypeVocational, TrackTypeCustom:
		return true
	}

	return false
}

// Track is a major or stream, such as IPA, IPS, or RPL.
type Track struct {
	ID        int64      `json:"id"`
	SchoolID  int64      `json:"school_id"`
	Code      string     `json:"code"`
	Name      string     `json:"name"`
	Level     TrackLevel `json:"level"`
	Type      TrackType  `json:"type"`
	CreatedAt time.Time  `json:"created_at"`
	UpdatedAt time.Time  `json:"updated_at"`

	School *platformmodels.School `json:"school,omitzero" model:"belongs_to"`
}
