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

	schoolRoutes := route.Name("school.").Middleware(
		platform.RequireTenant{},
		auth.Authenticate{},
		auth.RequireVerifiedEmail{},
		identity.RequireMembership{},
		identity.ShareAccess{},
		platform.ShareTenant{},
	)

	schoolRoutes.Get("/school", school.Dashboard).Name("dashboard")
	schoolRoutes.Get("/school/students", school.Students).Name("students.index")
	schoolRoutes.Post("/school/students", school.StoreStudent).Name("students.store")
	schoolRoutes.Get("/school/students/{student}", school.ShowStudent).Name("students.show")
	schoolRoutes.Put("/school/students/{student}", school.UpdateStudent).Name("students.update")
	schoolRoutes.Post("/school/students/{student}/archive", school.ArchiveStudent).Name("students.archive")

	route.Fallback(func(*web.Request) *web.Response {
		return web.Abort(http.StatusNotFound)
	})
}
