package auth

import (
	"errors"

	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	appmodels "app/models"
)

// Notice asks an unverified user to open the link in their email.
func Notice(*web.Request) *web.Response {
	return inertia.Render("Identity/Auth/VerifyEmail", inertia.Props{})
}

// Verify checks the signed link and marks the email verified.
func Verify(r *web.Request) *web.Response {
	if _, err := auth.VerifyEmail[appmodels.User](r); err != nil {
		if errors.Is(err, auth.ErrInvalidVerificationLink) {
			return web.RedirectRoute("verification.notice")
		}

		return web.Fail(err)
	}

	return auth.RedirectIntendedRoute("home")
}

// Resend sends another verification link.
func Resend(r *web.Request) *web.Response {
	user := appmodels.CurrentUser(r)
	if err := auth.SendVerificationLink(r, user); err != nil {
		return web.Fail(err)
	}

	return web.Back().With("status", "Tautan verifikasi baru sudah dikirim.")
}
