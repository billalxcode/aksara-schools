package feature_test

import (
	"context"
	"net/url"
	"testing"

	"app/modules/academics"
	academicsmodels "app/modules/academics/models"
	"app/modules/platform"
	testkit "app/tests"
)

func TestClassPagesRequireAuth(t *testing.T) {
	client := testkit.New(t)
	newTenant(t, client, "demo.example.com")

	client.WithoutRedirects().
		Get("https://demo.example.com/school/classes").
		AssertRedirect("/login")
}

func TestClassIndexRenders(t *testing.T) {
	client := testkit.New(t)
	tenant := newTenant(t, client, "demo.example.com")

	client.ActingAs(&tenant.user).
		Get("https://demo.example.com/school/classes").
		AssertOK().
		AssertInertia("School/Admin/Academics/Classes/Index").
		AssertProp("stats.classes", 0)
}

func TestClassCanBeCreated(t *testing.T) {
	client := testkit.New(t)
	tenant := newTenant(t, client, "demo.example.com")
	year, grade := classFixtures(t, client, tenant)

	client.ActingAs(&tenant.user).
		Post("https://demo.example.com/school/classes", url.Values{
			"academic_year_id": {itoa(year.ID)},
			"grade_level_id":   {itoa(grade.ID)},
			"section":          {"A"},
			"code":             {"7A"},
			"capacity":         {"32"},
		}).
		AssertOK().
		AssertInertia("School/Admin/Academics/Classes/Show").
		AssertProp("class.code", "7A")
}

func TestClassCodeIsUniquePerYear(t *testing.T) {
	client := testkit.New(t)
	tenant := newTenant(t, client, "demo.example.com")
	year, grade := classFixtures(t, client, tenant)

	form := url.Values{
		"academic_year_id": {itoa(year.ID)},
		"grade_level_id":   {itoa(grade.ID)},
		"section":          {"A"},
		"code":             {"7A"},
		"capacity":         {"32"},
	}
	client.ActingAs(&tenant.user).Post("https://demo.example.com/school/classes", form).AssertOK()
	client.ActingAs(&tenant.user).WithoutRedirects().Post("https://demo.example.com/school/classes", form).AssertStatus(302)
}

func TestClassIsTenantIsolated(t *testing.T) {
	client := testkit.New(t)
	first := newTenant(t, client, "satu.example.com")
	newTenant(t, client, "dua.example.com")
	year, grade := classFixtures(t, client, first)

	client.ActingAs(&first.user).
		Post("https://satu.example.com/school/classes", url.Values{
			"academic_year_id": {itoa(year.ID)},
			"grade_level_id":   {itoa(grade.ID)},
			"section":          {"A"},
			"code":             {"7A"},
			"capacity":         {"32"},
		}).AssertOK()

	client.ActingAs(&first.user).
		Get("https://dua.example.com/school/classes/1").
		AssertForbidden()
}

func classFixtures(t *testing.T, client interface {
	Context() context.Context
}, tenantRow tenant) (academicsmodels.AcademicYear, academicsmodels.GradeLevel) {
	t.Helper()

	ctx := platform.WithSchool(client.Context(), &tenantRow.school)

	year, err := academics.CreateAcademicYear(ctx, academics.AcademicYearInput{
		Label: "2026/2027", StartsOn: featureDate(t, "2026-07-01"), EndsOn: featureDate(t, "2027-06-30"),
	})
	if err != nil {
		t.Fatal(err)
	}
	grade, err := academics.CreateGradeLevel(ctx, academics.GradeLevelInput{Code: "7", Name: "Kelas 7"})
	if err != nil {
		t.Fatal(err)
	}

	return *year, *grade
}
