package identity

import (
	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/middleware"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/modules/identity/handlers/account"
	authhandlers "app/modules/identity/handlers/auth"
	"app/modules/platform"
)

// WebRoutes registers the identity module's web routes. Routes the framework
// resolves by name keep its exact names: login, password.reset,
// verification.notice, and verification.verify.
func WebRoutes(route *routing.Router, _ *config.Config) {
	route.Middleware(auth.RedirectIfAuthenticated{}).Group(func(route *routing.Router) {
		route.Get("/login", authhandlers.ShowLogin).Name("login")
		route.Get("/forgot-password", authhandlers.ShowForgotPassword).Name("identity.password.request")
		route.Get("/reset-password/{token}", authhandlers.ShowResetPassword).Name("password.reset")
	})
	route.Post("/login", authhandlers.StoreLogin)

	route.Middleware(middleware.ThrottlePerMinute(6)).Group(func(route *routing.Router) {
		route.Post("/forgot-password", authhandlers.SendResetLink)
		route.Post("/reset-password", authhandlers.ResetPassword)
	})

	route.Middleware(auth.Authenticate{}).Group(func(route *routing.Router) {
		route.Get("/home", home).Name("home")
		route.Post("/logout", authhandlers.Logout).Name("identity.logout")
		route.Get("/email/verify", authhandlers.Notice).Name("verification.notice")
		route.Get("/email/verify/{id}/{hash}", authhandlers.Verify).Name("verification.verify")
		route.Post("/email/verification-notification", authhandlers.Resend).
			Middleware(middleware.ThrottlePerMinute(6)).
			Name("identity.verification.send")
	})

	route.Name("identity.").Middleware(
		platform.RequireTenant{},
		auth.Authenticate{},
		auth.RequireVerifiedEmail{},
		RequireMembership{},
		ShareAccess{},
		platform.ShareTenant{},
	).Get("/account/school", func(r *web.Request) *web.Response {
		membership, _ := MembershipFrom(r)

		return account.ShowSchool(r, membership)
	}).Name("account.school")
}

// home is where the framework sends a signed-in user. The root route has no
// path segment, so redirecting there directly would produce a host without a
// trailing slash; this route always has a real path.
func home(r *web.Request) *web.Response {
	if _, ok := platform.SchoolFrom(r); ok {
		return web.RedirectRoute("identity.account.school")
	}

	return web.Redirect("/")
}
