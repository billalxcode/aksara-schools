package platform

import (
	"context"
	"net/http"
	"regexp"
	"strings"
	"time"

	"go.laravel.com/config"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/modules/platform/models"
)

// CreateSchoolInput describes a school during provisioning.
type CreateSchoolInput struct {
	Name      string
	ShortName string
	Slug      string
	Type      models.SchoolType
	Timezone  string
	Locale    string
}

// CreateSchool inserts a school and its primary platform subdomain in one
// transaction. It does not create users or memberships; provisioning does that
// through the identity module.
func CreateSchool(ctx context.Context, in CreateSchoolInput) (*models.School, error) {
	name := strings.TrimSpace(in.Name)
	if name == "" {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "Nama sekolah wajib diisi.")
	}

	slug := strings.ToLower(strings.TrimSpace(in.Slug))
	if err := validateSlug(slug); err != nil {
		return nil, err
	}
	if !in.Type.Valid() {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "Tipe sekolah tidak dikenal.")
	}

	timezone := strings.TrimSpace(in.Timezone)
	if timezone == "" {
		timezone = "Asia/Jakarta"
	}
	if _, err := time.LoadLocation(timezone); err != nil {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "Timezone tidak dikenal.")
	}

	locale := strings.TrimSpace(in.Locale)
	if locale == "" {
		locale = "id"
	}

	var shortName *string
	if value := strings.TrimSpace(in.ShortName); value != "" {
		shortName = &value
	}

	baseHost := BaseHost(config.From(ctx))
	domain := slug + "." + baseHost

	var school *models.School
	err := db.Transaction(ctx, func(ctx context.Context) error {
		school = &models.School{
			Name:       name,
			ShortName:  shortName,
			Slug:       slug,
			SchoolType: in.Type,
			Status:     models.SchoolStatusActive,
			Timezone:   timezone,
			Locale:     locale,
		}
		if err := model.Create(ctx, school); err != nil {
			return err
		}

		verified := time.Now().UTC()
		primary := &models.SchoolDomain{
			SchoolID:   school.ID,
			Domain:     domain,
			Type:       models.DomainTypeSubdomain,
			IsPrimary:  true,
			VerifiedAt: &verified,
		}

		return model.Create(ctx, primary)
	})
	if err != nil {
		if db.IsUniqueViolation(err) {
			return nil, web.Errorf(http.StatusUnprocessableEntity, "Slug sekolah atau domain sudah dipakai.")
		}

		return nil, err
	}

	return school, nil
}

// AddDomain attaches a domain to an existing school. Subdomains are verified
// immediately because the platform owns their DNS; custom domains stay
// unverified until the custom domain flow proves ownership.
func AddDomain(ctx context.Context, schoolID int64, domain string, typ models.DomainType) (*models.SchoolDomain, error) {
	if !typ.Valid() {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "Tipe domain tidak dikenal.")
	}

	if _, err := model.Query[models.School]().WhereEq("id", schoolID).First(ctx); err != nil {
		if db.IsNotFound(err) {
			return nil, web.Errorf(http.StatusNotFound, "Sekolah tidak ditemukan.")
		}

		return nil, err
	}

	normalized := CanonicalHost(domain)
	if err := validateDomain(normalized); err != nil {
		return nil, err
	}

	if typ == models.DomainTypeSubdomain {
		baseHost := BaseHost(config.From(ctx))
		label, ok := strings.CutSuffix(normalized, "."+baseHost)
		if !ok || label == "" || strings.Contains(label, ".") {
			return nil, web.Errorf(http.StatusUnprocessableEntity, "Subdomain harus berada di bawah domain platform.")
		}
		if IsReservedSubdomain(label) {
			return nil, web.Errorf(http.StatusUnprocessableEntity, "Subdomain tersebut dicadangkan platform.")
		}
	}

	hasPrimary, err := model.Query[models.SchoolDomain]().
		WhereEq("school_id", schoolID).
		WhereEq("is_primary", true).
		Exists(ctx)
	if err != nil {
		return nil, err
	}

	row := &models.SchoolDomain{
		SchoolID:  schoolID,
		Domain:    normalized,
		Type:      typ,
		IsPrimary: !hasPrimary,
	}
	if typ == models.DomainTypeSubdomain {
		verified := time.Now().UTC()
		row.VerifiedAt = &verified
	}

	if err := model.Create(ctx, row); err != nil {
		if db.IsUniqueViolation(err) {
			return nil, web.Errorf(http.StatusUnprocessableEntity, "Domain sudah dipakai.")
		}

		return nil, err
	}

	return row, nil
}

func validateSlug(slug string) error {
	if len(slug) < 3 || len(slug) > 32 {
		return web.Errorf(http.StatusUnprocessableEntity, "Slug sekolah harus 3 sampai 32 karakter.")
	}
	if strings.HasPrefix(slug, "-") || strings.HasSuffix(slug, "-") {
		return web.Errorf(http.StatusUnprocessableEntity, "Slug sekolah tidak boleh diawali atau diakhiri tanda hubung.")
	}
	for _, char := range slug {
		if (char < 'a' || char > 'z') && (char < '0' || char > '9') && char != '-' {
			return web.Errorf(http.StatusUnprocessableEntity, "Slug sekolah hanya boleh berisi huruf kecil, angka, dan tanda hubung.")
		}
	}

	return nil
}

var hostLabel = regexp.MustCompile(`^[a-z0-9](?:[a-z0-9-]*[a-z0-9])?$`)

func validateDomain(domain string) error {
	if len(domain) < 3 || len(domain) > 253 {
		return web.Errorf(http.StatusUnprocessableEntity, "Domain tidak valid.")
	}
	if strings.ContainsAny(domain, "/:@ ") {
		return web.Errorf(http.StatusUnprocessableEntity, "Domain tidak boleh memuat skema, port, atau path.")
	}

	labels := strings.Split(domain, ".")
	if len(labels) < 2 {
		return web.Errorf(http.StatusUnprocessableEntity, "Domain harus memuat titik.")
	}
	for _, label := range labels {
		if label == "" || len(label) > 63 || !hostLabel.MatchString(label) {
			return web.Errorf(http.StatusUnprocessableEntity, "Domain tidak valid.")
		}
	}

	return nil
}
