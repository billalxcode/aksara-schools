package learning

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"net/http"
	"strings"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/modules/learning/models"
	peoplemodels "app/modules/people/models"
	"app/modules/platform"
	platformmodels "app/modules/platform/models"
)

const (
	// PermissionCertificatesView guards reading certificates.
	PermissionCertificatesView = "learning.certificates.view"
	// PermissionCertificatesManage guards issuing and revoking certificates.
	PermissionCertificatesManage = "learning.certificates.manage"
)

// CertificateTypeInput describes a certificate type.
type CertificateTypeInput struct {
	Code        string
	Name        string
	Description string
}

// CertificateInput describes a certificate to issue.
type CertificateInput struct {
	CertificateTypeID int64
	StudentID         *int64
	Title             string
	Description       string
	IssuedOn          date.Date
	IssuedBy          *int64
}

// CertificateVerification is the limited public view of a certificate.
type CertificateVerification struct {
	Number        string
	Title         string
	SchoolName    string
	RecipientName string
	IssuedOn      date.Date
	Status        models.CertificateStatus
}

// CreateCertificateType stores a type for the school in ctx.
func CreateCertificateType(ctx context.Context, in CertificateTypeInput) (*models.CertificateType, error) {
	schoolID, err := platform.SchoolID(ctx)
	if err != nil {
		return nil, err
	}

	code := strings.TrimSpace(in.Code)
	if len(code) > 30 || !assessmentKeyPattern.MatchString(code) {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "Kode tipe sertifikat tidak valid.")
	}

	name := strings.TrimSpace(in.Name)
	if name == "" || len(name) > 100 {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "Nama tipe wajib diisi maksimal 100 karakter.")
	}

	description := strings.TrimSpace(in.Description)
	if len(description) > 500 {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "Deskripsi maksimal 500 karakter.")
	}
	var descriptionPtr *string
	if description != "" {
		descriptionPtr = &description
	}

	row := &models.CertificateType{SchoolID: schoolID, Code: code, Name: name, Description: descriptionPtr}
	if err := model.Create(ctx, row); err != nil {
		if db.IsUniqueViolation(err) {
			return nil, web.Errorf(http.StatusUnprocessableEntity, "Kode tipe sudah dipakai.")
		}

		return nil, err
	}

	return row, nil
}

// CertificateTypes lists the school's certificate types.
func CertificateTypes(ctx context.Context) ([]models.CertificateType, error) {
	schoolID, err := platform.SchoolID(ctx)
	if err != nil {
		return nil, err
	}

	return model.Query[models.CertificateType]().WhereEq("school_id", schoolID).OrderBy("code").Get(ctx)
}

// IssueCertificate records a certificate and assigns its number and
// verification code.
func IssueCertificate(ctx context.Context, in CertificateInput) (*models.Certificate, error) {
	schoolID, err := platform.SchoolID(ctx)
	if err != nil {
		return nil, err
	}

	certificateType, err := model.Query[models.CertificateType]().WhereEq("id", in.CertificateTypeID).WhereEq("school_id", schoolID).First(ctx)
	if err != nil {
		if db.IsNotFound(err) {
			return nil, web.Errorf(http.StatusNotFound, "Tipe sertifikat tidak ditemukan.")
		}

		return nil, err
	}

	if in.StudentID != nil {
		if _, err := model.Query[peoplemodels.Student]().WhereEq("id", *in.StudentID).WhereEq("school_id", schoolID).First(ctx); err != nil {
			if db.IsNotFound(err) {
				return nil, web.Errorf(http.StatusNotFound, "Siswa tidak ditemukan.")
			}

			return nil, err
		}
	}

	title := strings.TrimSpace(in.Title)
	if title == "" || len(title) > 150 {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "Judul wajib diisi maksimal 150 karakter.")
	}

	description := strings.TrimSpace(in.Description)
	if len(description) > 5000 {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "Deskripsi maksimal 5000 karakter.")
	}
	var descriptionPtr *string
	if description != "" {
		descriptionPtr = &description
	}

	issuedOn := in.IssuedOn
	if issuedOn.IsZero() {
		issuedOn = date.Of(date.Now(ctx))
	}
	if issuedOn.After(date.Of(date.Now(ctx))) {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "Tanggal terbit tidak boleh di masa depan.")
	}

	code, err := verificationCode()
	if err != nil {
		return nil, err
	}

	var certificate *models.Certificate
	err = db.Transaction(ctx, func(ctx context.Context) error {
		certificate = &models.Certificate{
			SchoolID:          schoolID,
			CertificateTypeID: certificateType.ID,
			StudentID:         in.StudentID,
			Title:             title,
			Description:       descriptionPtr,
			IssuedOn:          issuedOn,
			VerificationCode:  &code,
			Status:            models.CertificateStatusIssued,
			IssuedBy:          in.IssuedBy,
		}
		if err := model.Create(ctx, certificate); err != nil {
			return err
		}

		number := fmt.Sprintf("CERT-%d-%06d", issuedOn.Year, certificate.ID)

		return model.Update(ctx, certificate, db.Values{"number": number})
	})
	if err != nil {
		return nil, err
	}

	return certificate, nil
}

// Certificates lists the school's certificates, optionally for one student.
func Certificates(ctx context.Context, studentID int64) ([]models.Certificate, error) {
	schoolID, err := platform.SchoolID(ctx)
	if err != nil {
		return nil, err
	}

	query := model.Query[models.Certificate]().WhereEq("school_id", schoolID)
	if studentID != 0 {
		student, err := model.Query[peoplemodels.Student]().WhereEq("id", studentID).WhereEq("school_id", schoolID).First(ctx)
		if err != nil {
			if db.IsNotFound(err) {
				return nil, web.Errorf(http.StatusNotFound, "Siswa tidak ditemukan.")
			}

			return nil, err
		}
		query = query.WhereEq("student_id", student.ID)
	}

	return query.OrderByDesc("id").Get(ctx)
}

// Certificate returns one certificate of the school in ctx.
func Certificate(ctx context.Context, id int64) (*models.Certificate, error) {
	schoolID, err := platform.SchoolID(ctx)
	if err != nil {
		return nil, err
	}

	row, err := model.Query[models.Certificate]().WhereEq("id", id).WhereEq("school_id", schoolID).First(ctx)
	if err != nil {
		if db.IsNotFound(err) {
			return nil, web.Errorf(http.StatusNotFound, "Sertifikat tidak ditemukan.")
		}

		return nil, err
	}

	return &row, nil
}

// RevokeCertificate invalidates an issued certificate but keeps the record.
func RevokeCertificate(ctx context.Context, id int64, reason string) (*models.Certificate, error) {
	certificate, err := Certificate(ctx, id)
	if err != nil {
		return nil, err
	}
	if certificate.Status == models.CertificateStatusRevoked {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "Sertifikat sudah dicabut.")
	}

	reason = strings.TrimSpace(reason)
	if reason == "" || len(reason) > 255 {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "Alasan wajib diisi maksimal 255 karakter.")
	}

	if err := model.Update(ctx, certificate, db.Values{
		"status":        models.CertificateStatusRevoked,
		"revoked_at":    date.Now(ctx).UTC(),
		"revoke_reason": &reason,
	}); err != nil {
		return nil, err
	}

	return certificate, nil
}

// VerifyCertificate looks up a certificate by its public code and returns only
// non-sensitive fields. It needs no tenant context.
func VerifyCertificate(ctx context.Context, code string) (*CertificateVerification, error) {
	code = strings.TrimSpace(code)
	if code == "" {
		return nil, web.Errorf(http.StatusNotFound, "Sertifikat tidak ditemukan.")
	}

	certificate, err := model.Query[models.Certificate]().WhereEq("verification_code", code).First(ctx)
	if err != nil {
		if db.IsNotFound(err) {
			return nil, web.Errorf(http.StatusNotFound, "Sertifikat tidak ditemukan.")
		}

		return nil, err
	}

	verification := &CertificateVerification{
		Title:    certificate.Title,
		IssuedOn: certificate.IssuedOn,
		Status:   certificate.Status,
	}
	if certificate.Number != nil {
		verification.Number = *certificate.Number
	}

	if school, err := model.Query[platformmodels.School]().WhereEq("id", certificate.SchoolID).First(ctx); err == nil {
		verification.SchoolName = school.Name
	}
	if certificate.StudentID != nil {
		if student, err := model.Query[peoplemodels.Student]().WhereEq("id", *certificate.StudentID).First(ctx); err == nil {
			verification.RecipientName = student.Name
		}
	}

	return verification, nil
}

func verificationCode() (string, error) {
	buf := make([]byte, 20)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}

	return hex.EncodeToString(buf), nil
}
