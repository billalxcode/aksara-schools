package models

import (
	"time"

	"go.laravel.com/db"
)

// SchoolType is the level of education a school serves.
type SchoolType string

const (
	SchoolTypeSD  SchoolType = "sd"
	SchoolTypeSMP SchoolType = "smp"
	SchoolTypeSMA SchoolType = "sma"
	SchoolTypeSMK SchoolType = "smk"
)

// Valid reports whether t is a school type the application recognizes.
func (t SchoolType) Valid() bool {
	return t == SchoolTypeSD || t == SchoolTypeSMP || t == SchoolTypeSMA || t == SchoolTypeSMK
}

// SchoolStatus is the lifecycle state of a school. Only active schools serve
// tenant requests; the remaining states are not decided yet.
type SchoolStatus string

const (
	SchoolStatusActive SchoolStatus = "active"
)

type School struct {
	ID            int64                    `json:"id"`
	Name          string                   `json:"name"`
	ShortName     *string                  `json:"short_name"`
	Slug          string                   `json:"slug"`
	SchoolType    SchoolType               `json:"school_type"`
	LegalName     *string                  `json:"legal_name"`
	NPSN          *string                  `json:"npsn"`
	Accreditation *string                  `json:"accreditation"`
	Address       *db.JSON[map[string]any] `json:"address"`
	Phone         *string                  `json:"phone"`
	Email         *string                  `json:"email"`
	Status        SchoolStatus             `json:"status" db:",default"`
	Timezone      string                   `json:"timezone" db:",default"`
	Locale        string                   `json:"locale" db:",default"`
	StartedAt     *time.Time               `json:"started_at"`
	ClosedAt      *time.Time               `json:"closed_at"`
	CreatedAt     time.Time                `json:"created_at"`
	UpdatedAt     time.Time                `json:"updated_at"`
}
