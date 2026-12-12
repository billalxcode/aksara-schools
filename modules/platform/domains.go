package platform

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"net"
	"net/http"
	"strings"

	"go.laravel.com/config"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/modules/platform/models"
)

// PermissionDomainsManage guards changes to a school's domains.
const PermissionDomainsManage = "platform.domains.manage"

// TXTResolver looks up TXT records, so tests can verify domains without DNS.
type TXTResolver interface {
	LookupTXT(ctx context.Context, name string) ([]string, error)
}

// NetResolver resolves TXT records with the system resolver.
type NetResolver struct{}

func (NetResolver) LookupTXT(ctx context.Context, name string) ([]string, error) {
	return net.DefaultResolver.LookupTXT(ctx, name)
}

// VerificationRecord returns the TXT record name that proves ownership of
// domain.
func VerificationRecord(domain string) string {
	return "_aksara-verification." + domain
}

// AddCustomDomain registers an unverified custom domain for the school in ctx.
func AddCustomDomain(ctx context.Context, domain string) (*models.SchoolDomain, error) {
	schoolID, err := SchoolID(ctx)
	if err != nil {
		return nil, err
	}

	normalized := CanonicalHost(domain)
	if err := validateDomain(normalized); err != nil {
		return nil, err
	}

	cfg := config.From(ctx)
	if IsPlatformHost(normalized, BaseHost(cfg), cfg.App.Env) {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "Domain tersebut dipakai platform.")
	}

	token, err := verificationToken()
	if err != nil {
		return nil, err
	}

	pending := "pending"
	row := &models.SchoolDomain{
		SchoolID:          schoolID,
		Domain:            normalized,
		Type:              models.DomainTypeCustom,
		IsPrimary:         false,
		DNSStatus:         &pending,
		VerificationToken: &token,
	}
	if err := model.Create(ctx, row); err != nil {
		if db.IsUniqueViolation(err) {
			return nil, web.Errorf(http.StatusUnprocessableEntity, "Domain sudah dipakai.")
		}

		return nil, err
	}

	return row, nil
}

// VerifyDomain checks the domain's TXT record and marks it verified.
func VerifyDomain(ctx context.Context, domainID int64, resolver TXTResolver) (*models.SchoolDomain, error) {
	schoolID, err := SchoolID(ctx)
	if err != nil {
		return nil, err
	}
	if resolver == nil {
		return nil, web.Errorf(http.StatusInternalServerError, "Resolver DNS tidak tersedia.")
	}

	domain, err := model.Query[models.SchoolDomain]().
		WhereEq("id", domainID).
		WhereEq("school_id", schoolID).
		First(ctx)
	if err != nil {
		if db.IsNotFound(err) {
			return nil, web.Errorf(http.StatusNotFound, "Domain tidak ditemukan.")
		}

		return nil, err
	}

	if domain.VerifiedAt != nil {
		return &domain, nil
	}
	if domain.Type != models.DomainTypeCustom {
		return &domain, nil
	}
	if domain.VerificationToken == nil || *domain.VerificationToken == "" {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "Tambahkan ulang domain untuk membuat token verifikasi.")
	}

	records, err := resolver.LookupTXT(ctx, VerificationRecord(domain.Domain))
	if err != nil {
		return nil, err
	}

	verified := false
	for _, record := range records {
		if strings.TrimSpace(record) == *domain.VerificationToken {
			verified = true

			break
		}
	}

	if !verified {
		if err := model.Update(ctx, &domain, db.Values{"dns_status": "pending"}); err != nil {
			return nil, err
		}

		return nil, web.Errorf(http.StatusUnprocessableEntity, "Record TXT verifikasi belum ditemukan pada %s.", VerificationRecord(domain.Domain))
	}

	now := date.Now(ctx).UTC()
	if err := model.Update(ctx, &domain, db.Values{
		"verified_at": now,
		"dns_status":  "verified",
	}); err != nil {
		return nil, err
	}

	return &domain, nil
}

// RemoveDomain deletes a non-primary domain of the school in ctx.
func RemoveDomain(ctx context.Context, domainID int64) error {
	schoolID, err := SchoolID(ctx)
	if err != nil {
		return err
	}

	domain, err := model.Query[models.SchoolDomain]().
		WhereEq("id", domainID).
		WhereEq("school_id", schoolID).
		First(ctx)
	if err != nil {
		if db.IsNotFound(err) {
			return web.Errorf(http.StatusNotFound, "Domain tidak ditemukan.")
		}

		return err
	}
	if domain.IsPrimary {
		return web.Errorf(http.StatusUnprocessableEntity, "Domain utama tidak dapat dihapus.")
	}

	return model.Delete(ctx, &domain)
}

// Domains lists the domains of the school in ctx, primary first.
func Domains(ctx context.Context) ([]models.SchoolDomain, error) {
	schoolID, err := SchoolID(ctx)
	if err != nil {
		return nil, err
	}

	return model.Query[models.SchoolDomain]().
		WhereEq("school_id", schoolID).
		OrderByDesc("is_primary").
		OrderBy("id").
		Get(ctx)
}

func verificationToken() (string, error) {
	buf := make([]byte, 16)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}

	return hex.EncodeToString(buf), nil
}
