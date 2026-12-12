package models

import "time"

// DomainType says whether a domain is platform-managed or customer-owned.
type DomainType string

const (
	DomainTypeSubdomain DomainType = "subdomain"
	DomainTypeCustom    DomainType = "custom"
)

// Valid reports whether t is a domain type the application recognizes.
func (t DomainType) Valid() bool {
	return t == DomainTypeSubdomain || t == DomainTypeCustom
}

type SchoolDomain struct {
	ID                int64      `json:"id"`
	SchoolID          int64      `json:"school_id"`
	Domain            string     `json:"domain"`
	Type              DomainType `json:"type"`
	IsPrimary         bool       `json:"is_primary" db:",default"`
	VerifiedAt        *time.Time `json:"verified_at"`
	DNSStatus         *string    `json:"dns_status"`
	VerificationToken *string    `json:"verification_token"`
	CreatedAt         time.Time  `json:"created_at"`
	UpdatedAt         time.Time  `json:"updated_at"`

	School *School `json:"school,omitzero" model:"belongs_to"`
}
