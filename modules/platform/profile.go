package platform

import (
	"context"
	"net/http"
	"net/mail"
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/modules/platform/models"
)

// PermissionSchoolUpdate guards changes to a school's identity profile.
const PermissionSchoolUpdate = "platform.schools.update"

// SchoolProfileInput holds the editable identity fields of a school.
type SchoolProfileInput struct {
	Name          string
	ShortName     string
	LegalName     string
	NPSN          string
	Accreditation string
	Phone         string
	Email         string
}

// UpdateSchoolProfile updates the identity profile of the school in ctx.
// Slug, status, type, timezone, locale, and address never change here.
func UpdateSchoolProfile(ctx context.Context, in SchoolProfileInput) (*models.School, error) {
	current, err := RequireSchool(ctx)
	if err != nil {
		return nil, err
	}

	name := strings.TrimSpace(in.Name)
	if name == "" {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "Nama sekolah wajib diisi.")
	}
	if len(name) > 150 {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "Nama sekolah maksimal 150 karakter.")
	}

	shortName := strings.TrimSpace(in.ShortName)
	if len(shortName) > 50 {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "Nama pendek maksimal 50 karakter.")
	}

	legalName := strings.TrimSpace(in.LegalName)
	if len(legalName) > 150 {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "Nama legal maksimal 150 karakter.")
	}

	npsn := strings.TrimSpace(in.NPSN)
	if len(npsn) > 20 {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "NPSN maksimal 20 karakter.")
	}

	accreditation := strings.TrimSpace(in.Accreditation)
	if len(accreditation) > 10 {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "Akreditasi maksimal 10 karakter.")
	}

	phone := strings.TrimSpace(in.Phone)
	if phone != "" {
		if len(phone) > 20 {
			return nil, web.Errorf(http.StatusUnprocessableEntity, "Nomor telepon maksimal 20 karakter.")
		}
		if strings.Trim(phone, "0123456789 +-()") != "" || !strings.ContainsAny(phone, "0123456789") {
			return nil, web.Errorf(http.StatusUnprocessableEntity, "Nomor telepon tidak valid.")
		}
	}

	email := strings.ToLower(strings.TrimSpace(in.Email))
	if email != "" {
		address, err := mail.ParseAddress(email)
		if err != nil || address.Address != email || len(email) > 150 {
			return nil, web.Errorf(http.StatusUnprocessableEntity, "Email sekolah tidak valid.")
		}
	}

	school, err := model.Query[models.School]().WhereEq("id", current.ID).First(ctx)
	if err != nil {
		return nil, err
	}

	if err := model.Update(ctx, &school, db.Values{
		"name":          name,
		"short_name":    nullableString(shortName),
		"legal_name":    nullableString(legalName),
		"npsn":          nullableString(npsn),
		"accreditation": nullableString(accreditation),
		"phone":         nullableString(phone),
		"email":         nullableString(email),
	}); err != nil {
		return nil, err
	}

	return &school, nil
}

func nullableString(value string) *string {
	if value == "" {
		return nil
	}

	return &value
}
