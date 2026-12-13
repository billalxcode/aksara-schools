package models

import "time"

// SubjectGrade scopes a subject to a grade level and optionally a track.
type SubjectGrade struct {
	ID           int64     `json:"id"`
	SchoolID     int64     `json:"school_id"`
	SubjectID    int64     `json:"subject_id"`
	GradeLevelID int64     `json:"grade_level_id"`
	TrackID      *int64    `json:"track_id"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`

	Subject    *Subject    `json:"subject,omitzero" model:"belongs_to"`
	GradeLevel *GradeLevel `json:"grade_level,omitzero" model:"belongs_to"`
	Track      *Track      `json:"track,omitzero" model:"belongs_to"`
}
