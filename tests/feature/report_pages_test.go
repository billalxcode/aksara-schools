package feature_test

import (
	"testing"

	testkit "app/tests"
)

func TestReportPagesRequireAuth(t *testing.T) {
	client := testkit.New(t)
	newTenant(t, client, "demo.example.com")

	client.WithoutRedirects().
		Get("https://demo.example.com/school/reports").
		AssertRedirect("/login")
}

func TestReportIndexRenders(t *testing.T) {
	client := testkit.New(t)
	tenant := newTenant(t, client, "demo.example.com")

	client.ActingAs(&tenant.user).
		Get("https://demo.example.com/school/reports").
		AssertOK().
		AssertInertia("School/Admin/Reports/Index").
		AssertProp("reports.0.key", "calendar.events")
}

func TestReportCanBeRun(t *testing.T) {
	client := testkit.New(t)
	tenant := newTenant(t, client, "demo.example.com")

	client.ActingAs(&tenant.user).
		Get("https://demo.example.com/school/reports?report=calendar.events&from=2026-07-01&to=2026-12-31").
		AssertOK().
		AssertProp("result.key", "calendar.events")
}

func TestUnknownReportIsIgnored(t *testing.T) {
	client := testkit.New(t)
	tenant := newTenant(t, client, "demo.example.com")

	client.ActingAs(&tenant.user).
		Get("https://demo.example.com/school/reports?report=missing.report").
		AssertOK().
		AssertProp("filters.report", "")
}

func TestReportCanBeExported(t *testing.T) {
	client := testkit.New(t)
	tenant := newTenant(t, client, "demo.example.com")

	client.ActingAs(&tenant.user).
		Get("https://demo.example.com/school/reports/export?report=calendar.events").
		AssertOK().
		AssertSee("Judul")
}
