package feature_test

import (
	"testing"

	testkit "app/tests"
)

func TestSchoolDashboardRenders(t *testing.T) {
	client := testkit.New(t)
	tenant := newTenant(t, client, "demo.example.com")

	client.ActingAs(&tenant.user).
		Get("https://demo.example.com/school").
		AssertOK().
		AssertInertia("School/Admin/Dashboard").
		AssertProp("stats.students", 0).
		AssertProp("user.name", tenant.user.Name)
}

func TestSchoolDashboardRedirectsGuests(t *testing.T) {
	client := testkit.New(t)
	newTenant(t, client, "demo.example.com")

	client.WithoutRedirects().
		Get("https://demo.example.com/school").
		AssertRedirect("/login")
}
