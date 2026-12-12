package platform

import (
	"net/http"
	"strconv"
	"strings"

	"go.laravel.com/config"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/modules/platform/models"
)

// ResolveTenant resolves the school from the request host and attaches it to
// the request context. Unknown hosts never reach a handler.
type ResolveTenant struct{}

func (ResolveTenant) Handle(r *web.Request, next web.Next) *web.Response {
	cfg := config.From(r)
	baseHost := BaseHost(cfg)
	host := CanonicalHost(r.Hostname())

	if IsPlatformHost(host, baseHost, cfg.App.Env) {
		return next(r)
	}

	domain, err := model.Query[models.SchoolDomain]().
		WhereEq("domain", host).
		First(r)
	if err != nil {
		if db.IsNotFound(err) {
			if IsSubdomainOf(host, baseHost) {
				return AbortTenant(r, http.StatusNotFound, "tenant_not_found", "Sekolah tidak ditemukan.")
			}

			return AbortTenant(r, http.StatusBadRequest, "untrusted_host", "Host tidak dikenal.")
		}

		return web.Fail(err)
	}

	if domain.Type == models.DomainTypeCustom && domain.VerifiedAt == nil {
		return AbortTenant(r, http.StatusNotFound, "tenant_not_found", "Domain sekolah belum diverifikasi.")
	}

	school, err := model.Query[models.School]().
		WhereEq("id", domain.SchoolID).
		First(r)
	if err != nil {
		if db.IsNotFound(err) {
			return AbortTenant(r, http.StatusNotFound, "tenant_not_found", "Sekolah tidak ditemukan.")
		}

		return web.Fail(err)
	}

	if school.Status != models.SchoolStatusActive {
		return AbortTenant(r, http.StatusForbidden, "school_unavailable", "Sekolah tidak aktif.")
	}

	if raw := strings.TrimSpace(r.Header.Get(HeaderSchoolID)); raw != "" {
		id, err := strconv.ParseInt(raw, 10, 64)
		if err != nil || id <= 0 {
			return AbortTenant(r, http.StatusBadRequest, "invalid_tenant_header", "Header sekolah tidak valid.")
		}
		if id != school.ID {
			return AbortTenant(r, http.StatusConflict, "tenant_conflict", "Host dan header sekolah berbeda.")
		}
	}

	return next(r.WithContext(WithSchool(r.Context(), &school)))
}

// ResolveAPITenant resolves the tenant of an API request from the host
// context or the X-School-ID header. The header is not authentication.
type ResolveAPITenant struct{}

func (ResolveAPITenant) Handle(r *web.Request, next web.Next) *web.Response {
	school, hasSchool := SchoolFrom(r)

	raw := strings.TrimSpace(r.Header.Get(HeaderSchoolID))
	if raw == "" {
		if hasSchool {
			return next(r)
		}

		return AbortTenant(r, http.StatusBadRequest, "tenant_required", "Header sekolah wajib diisi.")
	}

	id, err := strconv.ParseInt(raw, 10, 64)
	if err != nil || id <= 0 {
		return AbortTenant(r, http.StatusBadRequest, "invalid_tenant_header", "Header sekolah tidak valid.")
	}

	if hasSchool {
		if school.ID != id {
			return AbortTenant(r, http.StatusConflict, "tenant_conflict", "Host dan header sekolah berbeda.")
		}

		return next(r)
	}

	headerSchool, err := model.Query[models.School]().
		WhereEq("id", id).
		First(r)
	if err != nil {
		if db.IsNotFound(err) {
			return AbortTenant(r, http.StatusNotFound, "tenant_not_found", "Sekolah tidak ditemukan.")
		}

		return web.Fail(err)
	}

	if headerSchool.Status != models.SchoolStatusActive {
		return AbortTenant(r, http.StatusForbidden, "school_unavailable", "Sekolah tidak aktif.")
	}

	return next(r.WithContext(WithSchool(r.Context(), &headerSchool)))
}

// RequireTenant rejects requests whose route needs a tenant but whose host
// did not resolve one.
type RequireTenant struct{}

func (RequireTenant) Handle(r *web.Request, next web.Next) *web.Response {
	if _, ok := SchoolFrom(r); !ok {
		return AbortTenant(r, http.StatusNotFound, "tenant_not_found", "Sekolah tidak ditemukan.")
	}

	return next(r)
}

// ShareTenant adds the public tenant shape and branding to Inertia
// responses.
type ShareTenant struct{}

func (ShareTenant) Handle(r *web.Request, next web.Next) *web.Response {
	school, ok := SchoolFrom(r)
	if !ok {
		return next(r)
	}

	branding, err := Branding(r)
	if err != nil {
		return web.Fail(err)
	}

	inertia.Share(r, "school", Summarize(school))
	inertia.Share(r, "branding", branding)

	return next(r)
}

// AbortRequest renders a coded error as JSON for clients that expect it and
// as an HTML error page for browsers.
func AbortRequest(r *web.Request, status int, code, message string) *web.Response {
	if r.ExpectsJSON() {
		return web.JSON(map[string]string{
			"error":   code,
			"message": message,
		}).WithStatus(status)
	}

	return web.Abortf(status, "%s", message)
}

// AbortTenant is the tenant-specific form of AbortRequest.
func AbortTenant(r *web.Request, status int, code, message string) *web.Response {
	return AbortRequest(r, status, code, message)
}
