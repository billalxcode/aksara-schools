package feature_test

import (
	"net/url"
	"testing"

	"go.laravel.com/model"

	"app/modules/finance"
	financemodels "app/modules/finance/models"
	"app/modules/people"
	peoplemodels "app/modules/people/models"
	"app/modules/platform"
	testkit "app/tests"
)

func TestPayrollPageRequiresAuth(t *testing.T) {
	client := testkit.New(t)
	newTenant(t, client, "demo.example.com")

	client.WithoutRedirects().
		Get("https://demo.example.com/school/payroll").
		AssertRedirect("/login")
}

func TestPayrollIndexRenders(t *testing.T) {
	client := testkit.New(t)
	tenant := newTenant(t, client, "demo.example.com")

	client.ActingAs(&tenant.user).
		Get("https://demo.example.com/school/payroll").
		AssertOK().
		AssertInertia("School/Admin/Finance/Payroll/Index").
		AssertProp("stats.runs", 0)
}

func TestPayrollRunCanBeCreatedWithItemAndPaid(t *testing.T) {
	client := testkit.New(t)
	tenant := newTenant(t, client, "demo.example.com")
	ctx := platform.WithSchool(client.Context(), &tenant.school)

	run, err := finance.CreatePayrollRun(ctx, finance.PayrollRunInput{Period: "2026-08"})
	if err != nil {
		t.Fatal(err)
	}
	teacher, err := people.CreateTeacher(ctx, people.TeacherInput{EmployeeNumber: "T-001", Name: "Budi", Gender: peoplemodels.GenderMale})
	if err != nil {
		t.Fatal(err)
	}

	client.ActingAs(&tenant.user).
		Post("https://demo.example.com/school/payroll/"+itoa(run.ID)+"/items", url.Values{
			"teacher_id":  {itoa(teacher.ID)},
			"base_salary": {"5000000"},
			"allowances":  {"500000"},
			"deductions":  {"100000"},
		}).
		AssertOK()

	item, err := model.Query[financemodels.PayrollItem]().WhereEq("payroll_run_id", run.ID).First(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if item.NetSalary.String() != "5400000.00" {
		t.Fatalf("net = %s, want 5400000.00", item.NetSalary)
	}

	client.ActingAs(&tenant.user).Post("https://demo.example.com/school/payroll/"+itoa(run.ID)+"/process", nil).AssertOK()
	processed, err := model.Query[financemodels.PayrollRun]().WhereEq("id", run.ID).First(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if processed.Status != financemodels.PayrollProcessed {
		t.Fatalf("status = %q, want processed", processed.Status)
	}

	client.ActingAs(&tenant.user).Post("https://demo.example.com/school/payroll/"+itoa(run.ID)+"/pay", nil).AssertOK()
	paid, err := model.Query[financemodels.PayrollRun]().WhereEq("id", run.ID).First(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if paid.Status != financemodels.PayrollPaid {
		t.Fatalf("status = %q, want paid", paid.Status)
	}
}

func TestPayrollIsTenantIsolated(t *testing.T) {
	client := testkit.New(t)
	first := newTenant(t, client, "satu.example.com")
	newTenant(t, client, "dua.example.com")
	ctx := platform.WithSchool(client.Context(), &first.school)

	run, err := finance.CreatePayrollRun(ctx, finance.PayrollRunInput{Period: "2026-08"})
	if err != nil {
		t.Fatal(err)
	}

	client.ActingAs(&first.user).
		Post("https://dua.example.com/school/payroll/"+itoa(run.ID)+"/process", nil).
		AssertForbidden()
}
