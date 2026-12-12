package identity

import (
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/web"

	appmodels "app/models"
	identitymodels "app/modules/identity/models"
	"app/modules/platform"
)

// RequireMembership verifies that the authenticated user is an active member
// of the school resolved from the request host. It must run behind an
// authentication guard.
type RequireMembership struct{}

func (RequireMembership) Handle(r *web.Request, next web.Next) *web.Response {
	if err := auth.Authenticated(r); err != nil {
		return platform.AbortRequest(r, http.StatusUnauthorized, "unauthenticated", "Silakan masuk terlebih dahulu.")
	}

	school, ok := platform.SchoolFrom(r)
	if !ok {
		return platform.AbortTenant(r, http.StatusNotFound, "tenant_not_found", "Sekolah tidak ditemukan.")
	}

	user := appmodels.CurrentUser(r)
	membership, err := model.Query[identitymodels.SchoolMembership]().
		WhereEq("school_id", school.ID).
		WhereEq("user_id", user.ID).
		WhereEq("status", identitymodels.MembershipStatusActive).
		First(r)
	if err != nil {
		if db.IsNotFound(err) {
			return platform.AbortRequest(r, http.StatusForbidden, "forbidden", "Anda bukan anggota aktif sekolah ini.")
		}

		return web.Fail(err)
	}

	return next(r.WithContext(WithMembership(r.Context(), &membership)))
}
