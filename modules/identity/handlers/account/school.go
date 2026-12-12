package account

import (
	"net/http"

	"go.laravel.com/inertia"
	"go.laravel.com/web"

	identitymodels "app/modules/identity/models"
	"app/modules/platform"
)

// ShowSchool renders the authenticated member's school. It is a probe that
// proves host resolution, membership, and shared props until portals exist.
func ShowSchool(r *web.Request, membership *identitymodels.SchoolMembership) *web.Response {
	if membership == nil {
		return platform.AbortRequest(r, http.StatusForbidden, "forbidden", "Anda bukan anggota aktif sekolah ini.")
	}

	return inertia.Render("Identity/Account/School", inertia.Props{
		"membership": membership,
	})
}
