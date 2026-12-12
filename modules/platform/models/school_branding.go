package models

import "time"

// SchoolBranding is one school's identity and theme. Assets and their files
// wait for the documents module.
type SchoolBranding struct {
	ID          int64     `json:"id"`
	SchoolID    int64     `json:"school_id"`
	DisplayName *string   `json:"display_name"`
	Tagline     *string   `json:"tagline"`
	Motto       *string   `json:"motto"`
	Theme       string    `json:"theme" db:",default"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`

	School *School `json:"school,omitzero" model:"belongs_to"`
}

// TableName keeps the singular table name recorded in the schema plan.
func (SchoolBranding) TableName() string {
	return "school_branding"
}
