package auth

import (
	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	appmodels "app/models"
	"app/modules/identity/forms"
)

// ShowForgotPassword renders the reset-link request page.
func ShowForgotPassword(*web.Request) *web.Response {
	return inertia.Render("Identity/Auth/ForgotPassword", inertia.Props{})
}

// SendResetLink emails a reset link when the address belongs to an account.
func SendResetLink(r *web.Request) *web.Response {
	form, err := r.Validate[forms.ForgotPassword]()
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.SendResetLink[appmodels.User](r, form.Email); err != nil {
		return web.Fail(err)
	}

	return web.Back().With("status", "Tautan reset password sudah dikirim bila email terdaftar.")
}

// ShowResetPassword renders the new-password form for a reset token.
func ShowResetPassword(r *web.Request) *web.Response {
	return inertia.Render("Identity/Auth/ResetPassword", inertia.Props{
		"token": r.PathValue("token"),
		"email": r.URL.Query().Get("email"),
	})
}

// ResetPassword stores the new password and returns to the sign-in page.
func ResetPassword(r *web.Request) *web.Response {
	form, err := r.Validate[forms.ResetPassword]()
	if err != nil {
		return web.Fail(err)
	}

	if _, err := auth.ResetPassword[appmodels.User](r, form.Email, form.Token, form.Password); err != nil {
		return web.Fail(err)
	}

	return web.RedirectRoute("login").With("status", "Password sudah diperbarui. Silakan masuk kembali.")
}
