package feature_test

import (
	"net/url"
	"testing"

	"go.laravel.com/model"

	"app/modules/finance"
	financemodels "app/modules/finance/models"
	"app/modules/platform"
	testkit "app/tests"
)

func TestScholarshipPageRequiresAuth(t *testing.T) {
	client := testkit.New(t)
	newTenant(t, client, "demo.example.com")

	client.WithoutRedirects().
		Get("https://demo.example.com/school/scholarships").
		AssertRedirect("/login")
}

func TestScholarshipIndexRenders(t *testing.T) {
	client := testkit.New(t)
	tenant := newTenant(t, client, "demo.example.com")

	client.ActingAs(&tenant.user).
		Get("https://demo.example.com/school/scholarships").
		AssertOK().
		AssertInertia("School/Admin/Finance/Scholarships/Index").
		AssertProp("stats.programs", 0)
}

func TestScholarshipProgramCanBeCreated(t *testing.T) {
	client := testkit.New(t)
	tenant := newTenant(t, client, "demo.example.com")

	client.ActingAs(&tenant.user).
		Post("https://demo.example.com/school/scholarships/programs", url.Values{
			"code": {"prestasi"}, "name": {"Beasiswa Prestasi"}, "type": {"scholarship"}, "value_type": {"percentage"}, "value": {"25"},
		}).
		AssertOK()

	client.ActingAs(&tenant.user).
		Get("https://demo.example.com/school/scholarships").
		AssertProp("stats.programs", 1)
}

func TestScholarshipAwardCanBeGivenAndEnded(t *testing.T) {
	client := testkit.New(t)
	tenant := newTenant(t, client, "demo.example.com")
	ctx := platform.WithSchool(client.Context(), &tenant.school)

	student := invoiceStudent(t, ctx)
	program, err := finance.CreateScholarshipProgram(ctx, finance.ScholarshipProgramInput{Code: "prestasi", Name: "Prestasi", Percentage: reportCardDecimal(t, "25")})
	if err != nil {
		t.Fatal(err)
	}

	form := url.Values{
		"program_id": {itoa(program.ID)},
		"student_id": {itoa(student.ID)},
		"awarded_on": {"2026-08-01"},
	}
	client.ActingAs(&tenant.user).Post("https://demo.example.com/school/scholarships/awards", form).AssertOK()
	client.ActingAs(&tenant.user).WithoutRedirects().Post("https://demo.example.com/school/scholarships/awards", form).AssertStatus(302)

	award, err := model.Query[financemodels.ScholarshipAward]().WhereEq("student_id", student.ID).First(ctx)
	if err != nil {
		t.Fatal(err)
	}

	client.ActingAs(&tenant.user).
		Post("https://demo.example.com/school/scholarships/awards/"+itoa(award.ID)+"/end", url.Values{
			"status": {"ended"}, "ended_on": {"2026-12-31"},
		}).
		AssertOK()

	ended, err := model.Query[financemodels.ScholarshipAward]().WhereEq("id", award.ID).First(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if ended.Status != financemodels.AwardStatusEnded || ended.EndedOn == nil {
		t.Fatalf("award = %+v, want ended with a date", ended)
	}
}

func TestScholarshipAwardIsTenantIsolated(t *testing.T) {
	client := testkit.New(t)
	first := newTenant(t, client, "satu.example.com")
	newTenant(t, client, "dua.example.com")
	ctx := platform.WithSchool(client.Context(), &first.school)

	student := invoiceStudent(t, ctx)
	program, err := finance.CreateScholarshipProgram(ctx, finance.ScholarshipProgramInput{Code: "prestasi", Name: "Prestasi", Percentage: reportCardDecimal(t, "25")})
	if err != nil {
		t.Fatal(err)
	}
	award, err := finance.AwardScholarship(ctx, finance.AwardInput{ProgramID: program.ID, StudentID: student.ID})
	if err != nil {
		t.Fatal(err)
	}

	client.ActingAs(&first.user).
		Post("https://dua.example.com/school/scholarships/awards/"+itoa(award.ID)+"/end", url.Values{"status": {"ended"}}).
		AssertForbidden()
}
