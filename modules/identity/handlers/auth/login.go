package auth

import (
	"fmt"

	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/rate"
	"go.laravel.com/web"

	"app/modules/identity/forms"
	"app/modules/platform"
)

// loginLimit is how many failed attempts one email and address may make per
// minute.
var loginLimit = rate.PerMinute(5)

// ShowLogin renders the sign-in page, including the tenant's identity when
// the host resolves a school.
func ShowLogin(r *web.Request) *web.Response {
	props := inertia.Props{}
	if school, ok := platform.SchoolFrom(r); ok {
		props["school"] = platform.Summarize(school)
		props["branding"] = inertia.Props{
			"display_name": school.Name,
			"theme":        "default",
		}
	}

	return inertia.Render("Identity/Auth/Login", props)
}

// StoreLogin verifies the credentials, throttling failed attempts.
func StoreLogin(r *web.Request) *web.Response {
	form, err := r.Validate[forms.Login]()
	if err != nil {
		return web.Fail(err)
	}

	key := fmt.Sprintf("login:%s:%s", form.Email, r.IP())
	if _, err := rate.Check(r, key, loginLimit); err != nil {
		return web.Fail(err)
	}

	if err := auth.Attempt(r, form.Email, form.Password, form.Remember); err != nil {
		if hitErr := rate.Hit(r, key, loginLimit); hitErr != nil {
			return web.Fail(hitErr)
		}

		return web.Fail(err)
	}

	if err := rate.Clear(r, key); err != nil {
		return web.Fail(err)
	}

	return auth.RedirectIntendedRoute("home")
}
