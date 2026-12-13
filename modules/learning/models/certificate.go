package models

import (
	"time"

	"go.laravel.com/date"

	appmodels "app/models"
	peoplemodels "app/modules/people/models"
)

// CertificateStatus is whether an issued certificate is still valid.
type CertificateStatus string

const (
	CertificateStatusIssued  CertificateStatus = "issued"
	CertificateStatusRevoked CertificateStatus = "revoked"
)

// Certificate is one issued award or certificate. The verification code is a
// public capability that reveals only limited fields.
type Certificate struct {
	ID                int64             `json:"id"`
	SchoolID          int64             `json:"school_id"`
	CertificateTypeID int64             `json:"certificate_type_id"`
	StudentID         *int64            `json:"student_id"`
	Number            *string           `json:"number"`
	Title             string            `json:"title"`
	Description       *string           `json:"description"`
	IssuedOn          date.Date         `json:"issued_on"`
	VerificationCode  *string           `json:"verification_code"`
	Status            CertificateStatus `json:"status" db:",default"`
	RevokedAt         *time.Time        `json:"revoked_at"`
	RevokeReason      *string           `json:"revoke_reason"`
	IssuedBy          *int64            `json:"issued_by"`
	CreatedAt         time.Time         `json:"created_at"`
	UpdatedAt         time.Time         `json:"updated_at"`

	Type    *CertificateType      `json:"type,omitzero" model:"belongs_to"`
	Student *peoplemodels.Student `json:"student,omitzero" model:"belongs_to"`
	Issuer  *appmodels.User       `json:"issuer,omitzero" model:"belongs_to,foreign_key=issued_by"`
}
