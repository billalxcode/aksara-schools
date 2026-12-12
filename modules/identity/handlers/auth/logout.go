package auth

import (
	"go.laravel.com/auth"
	"go.laravel.com/web"
)

// Logout revokes the session and returns to the sign-in page.
func Logout(r *web.Request) *web.Response {
	if err := auth.Logout(r); err != nil {
		return web.Fail(err)
	}

	return web.RedirectRoute("login")
}
