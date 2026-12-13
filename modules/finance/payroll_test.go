package finance_test

import (
	"context"
	"fmt"
	"strings"
	"testing"

	"go.laravel.com/auth"
	"go.laravel.com/numeric"

	"app/modules/finance"
	financemodels "app/modules/finance/models"
	"app/modules/people"
	peoplemodels "app/modules/people/models"
	"app/modules/platform"
	platformfactories "app/modules/platform/database/factories"
	"app/policies"
	testkit "app/tests"
)

func TestCreatePayrollRun(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)

	run, err := finance.CreatePayrollRun(ctx, finance.PayrollRunInput{Period: "2026-08", Note: "Agustus"})
	if err != nil {
		t.Fatal(err)
	}
	if run.Status != financemodels.PayrollDraft {
		t.Fatalf("status = %q, want draft", run.Status)
	}

	if _, err := finance.CreatePayrollRun(ctx, finance.PayrollRunInput{Period: "2026-08"}); !isStatus(err, 422) {
		t.Fatalf("duplicate error = %v, want 422", err)
	}
	if _, err := finance.CreatePayrollRun(ctx, finance.PayrollRunInput{Period: "2026-13"}); !isStatus(err, 422) {
		t.Fatalf("invalid period error = %v, want 422", err)
	}
}

func TestAddPayrollItem(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)
	run := payrollRunForTest(t, ctx, "2026-08")
	teacher := teacherForPayroll(t, ctx)
	staff := staffForPayroll(t, ctx)

	teacherItem, err := finance.AddPayrollItem(ctx, run.ID, finance.PayrollItemInput{
		TeacherID: &teacher.ID, BaseSalary: numeric.MustParse("5000000"), Allowances: numeric.MustParse("500000"), Deductions: numeric.MustParse("100000"),
	})
	if err != nil {
		t.Fatal(err)
	}
	if !teacherItem.NetSalary.Equal(numeric.MustParse("5400000")) {
		t.Fatalf("net = %s, want 5400000", teacherItem.NetSalary)
	}

	staffItem, err := finance.AddPayrollItem(ctx, run.ID, finance.PayrollItemInput{
		StaffID: &staff.ID, BaseSalary: numeric.MustParse("3000000"),
	})
	if err != nil {
		t.Fatal(err)
	}
	if !staffItem.NetSalary.Equal(numeric.MustParse("3000000")) {
		t.Fatalf("net = %s, want 3000000", staffItem.NetSalary)
	}
}

func TestPayrollItemValidates(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)
	run := payrollRunForTest(t, ctx, "2026-08")
	teacher := teacherForPayroll(t, ctx)

	valid := finance.PayrollItemInput{TeacherID: &teacher.ID, BaseSalary: numeric.MustParse("1000")}
	cases := map[string]func(*finance.PayrollItemInput){
		"no employee":        func(in *finance.PayrollItemInput) { in.TeacherID = nil },
		"zero base":          func(in *finance.PayrollItemInput) { in.BaseSalary = numeric.MustParse("0") },
		"negative allowance": func(in *finance.PayrollItemInput) { in.Allowances = numeric.MustParse("-1") },
		"deduction too high": func(in *finance.PayrollItemInput) { in.Deductions = numeric.MustParse("1001") },
		"long note":          func(in *finance.PayrollItemInput) { in.Note = strings.Repeat("a", 256) },
	}

	for name, change := range cases {
		t.Run(name, func(t *testing.T) {
			in := valid
			change(&in)

			if _, err := finance.AddPayrollItem(ctx, run.ID, in); !isStatus(err, 422) {
				t.Fatalf("error = %v, want 422", err)
			}
		})
	}
}

func TestPayrollItemDuplicateEmployee(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)
	run := payrollRunForTest(t, ctx, "2026-08")
	teacher := teacherForPayroll(t, ctx)
	in := finance.PayrollItemInput{TeacherID: &teacher.ID, BaseSalary: numeric.MustParse("1000")}

	if _, err := finance.AddPayrollItem(ctx, run.ID, in); err != nil {
		t.Fatal(err)
	}
	if _, err := finance.AddPayrollItem(ctx, run.ID, in); !isStatus(err, 422) {
		t.Fatalf("error = %v, want 422", err)
	}
}

func TestPayrollItemIsSchoolScoped(t *testing.T) {
	client := testkit.New(t)
	schoolA := client.Create(platformfactories.School)
	schoolB := client.Create(platformfactories.School)
	ctxA := platform.WithSchool(client.Context(), &schoolA)
	ctxB := platform.WithSchool(client.Context(), &schoolB)
	runA := payrollRunForTest(t, ctxA, "2026-08")
	teacherB := teacherForPayroll(t, ctxB)

	if _, err := finance.AddPayrollItem(ctxB, runA.ID, finance.PayrollItemInput{TeacherID: &teacherB.ID, BaseSalary: numeric.MustParse("1000")}); !isStatus(err, 404) {
		t.Fatalf("error = %v, want 404", err)
	}
}

func TestPayrollItemRequiresDraftRun(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)
	run := payrollRunForTest(t, ctx, "2026-08")
	teacher := teacherForPayroll(t, ctx)
	if _, err := finance.AddPayrollItem(ctx, run.ID, finance.PayrollItemInput{TeacherID: &teacher.ID, BaseSalary: numeric.MustParse("1000")}); err != nil {
		t.Fatal(err)
	}
	if _, err := finance.ProcessPayrollRun(ctx, run.ID); err != nil {
		t.Fatal(err)
	}

	if _, err := finance.AddPayrollItem(ctx, run.ID, finance.PayrollItemInput{StaffID: new(int64), BaseSalary: numeric.MustParse("1000")}); !isStatus(err, 422) {
		t.Fatalf("error = %v, want 422", err)
	}
}

func TestProcessPayrollRun(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)
	run := payrollRunForTest(t, ctx, "2026-08")

	if _, err := finance.ProcessPayrollRun(ctx, run.ID); !isStatus(err, 422) {
		t.Fatalf("empty run error = %v, want 422", err)
	}

	teacher := teacherForPayroll(t, ctx)
	if _, err := finance.AddPayrollItem(ctx, run.ID, finance.PayrollItemInput{TeacherID: &teacher.ID, BaseSalary: numeric.MustParse("1000")}); err != nil {
		t.Fatal(err)
	}

	processed, err := finance.ProcessPayrollRun(ctx, run.ID)
	if err != nil {
		t.Fatal(err)
	}
	if processed.Status != financemodels.PayrollProcessed || processed.ProcessedAt == nil {
		t.Fatalf("run = %+v, want processed with a time", processed)
	}

	if _, err := finance.ProcessPayrollRun(ctx, run.ID); !isStatus(err, 422) {
		t.Fatalf("second process error = %v, want 422", err)
	}
}

func TestPayPayrollRun(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)
	run := payrollRunForTest(t, ctx, "2026-08")

	if _, err := finance.PayPayrollRun(ctx, run.ID); !isStatus(err, 422) {
		t.Fatalf("draft pay error = %v, want 422", err)
	}

	teacher := teacherForPayroll(t, ctx)
	if _, err := finance.AddPayrollItem(ctx, run.ID, finance.PayrollItemInput{TeacherID: &teacher.ID, BaseSalary: numeric.MustParse("1000")}); err != nil {
		t.Fatal(err)
	}
	if _, err := finance.ProcessPayrollRun(ctx, run.ID); err != nil {
		t.Fatal(err)
	}

	paid, err := finance.PayPayrollRun(ctx, run.ID)
	if err != nil {
		t.Fatal(err)
	}
	if paid.Status != financemodels.PayrollPaid {
		t.Fatalf("status = %q, want paid", paid.Status)
	}

	if _, err := finance.PayPayrollRun(ctx, run.ID); !isStatus(err, 422) {
		t.Fatalf("second pay error = %v, want 422", err)
	}
}

func TestPayrollRunDetailLoadsItems(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)
	run := payrollRunForTest(t, ctx, "2026-08")
	teacher := teacherForPayroll(t, ctx)
	if _, err := finance.AddPayrollItem(ctx, run.ID, finance.PayrollItemInput{TeacherID: &teacher.ID, BaseSalary: numeric.MustParse("1000")}); err != nil {
		t.Fatal(err)
	}

	detail, err := finance.PayrollRun(ctx, run.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(detail.Items) != 1 {
		t.Fatalf("items = %d, want 1", len(detail.Items))
	}
}

func TestPayrollRunsAreSchoolScoped(t *testing.T) {
	client := testkit.New(t)
	schoolA := client.Create(platformfactories.School)
	schoolB := client.Create(platformfactories.School)
	ctxA := platform.WithSchool(client.Context(), &schoolA)
	ctxB := platform.WithSchool(client.Context(), &schoolB)
	payrollRunForTest(t, ctxA, "2026-08")

	rows, err := finance.PayrollRuns(ctxB)
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 0 {
		t.Fatalf("rows = %+v, want none for school B", rows)
	}
}

func TestViewPayrollPolicy(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	other := client.Create(platformfactories.School)
	ctx := permissionContext(t, client, school, finance.PermissionPayrollView)

	if allowed, err := auth.Can(ctx, policies.ViewPayroll(&school)); err != nil || !allowed {
		t.Fatalf("Can() = (%v, %v), want (true, nil)", allowed, err)
	}
	if allowed, err := auth.Can(ctx, policies.ViewPayroll(&other)); err != nil || allowed {
		t.Fatalf("Can() for another school = (%v, %v), want (false, nil)", allowed, err)
	}
}

func TestManagePayrollPolicy(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := permissionContext(t, client, school, finance.PermissionPayrollManage)

	if allowed, err := auth.Can(ctx, policies.ManagePayroll(&school)); err != nil || !allowed {
		t.Fatalf("Can() = (%v, %v), want (true, nil)", allowed, err)
	}
}

var payrollPersonSeq int

func teacherForPayroll(t *testing.T, ctx context.Context) peoplemodels.Teacher {
	t.Helper()

	payrollPersonSeq++
	teacher, err := people.CreateTeacher(ctx, people.TeacherInput{
		EmployeeNumber: fmt.Sprintf("T%04d", payrollPersonSeq), Name: "Guru", Gender: peoplemodels.GenderMale,
	})
	if err != nil {
		t.Fatal(err)
	}

	return *teacher
}

func staffForPayroll(t *testing.T, ctx context.Context) peoplemodels.Staff {
	t.Helper()

	payrollPersonSeq++
	staff, err := people.CreateStaff(ctx, people.StaffInput{
		EmployeeNumber: fmt.Sprintf("S%04d", payrollPersonSeq), Name: "Staff", Gender: peoplemodels.GenderFemale, Position: "TU",
	})
	if err != nil {
		t.Fatal(err)
	}

	return *staff
}

func payrollRunForTest(t *testing.T, ctx context.Context, period string) financemodels.PayrollRun {
	t.Helper()

	row, err := finance.CreatePayrollRun(ctx, finance.PayrollRunInput{Period: period})
	if err != nil {
		t.Fatal(err)
	}

	return *row
}
