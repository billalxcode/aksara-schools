package routes

import (
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/handlers/school"
	"app/handlers/welcome"
	"app/modules/identity"
	"app/modules/platform"
)

func Web(route *routing.Router, cfg *config.Config) {
	route.Get("/", welcome.Show)

	route.Name("school.").Middleware(
		platform.RequireTenant{},
		auth.Authenticate{},
		auth.RequireVerifiedEmail{},
		identity.RequireMembership{},
		identity.ShareAccess{},
		platform.ShareTenant{},
	).Get("/school", school.Dashboard).Name("dashboard")

	route.Fallback(func(*web.Request) *web.Response {
		return web.Abort(http.StatusNotFound)
	})
}
