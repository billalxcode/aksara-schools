package finance_test

import (
	"context"
	"strings"
	"testing"

	"go.laravel.com/auth"
	"go.laravel.com/numeric"

	"app/modules/finance"
	financemodels "app/modules/finance/models"
	"app/modules/platform"
	platformfactories "app/modules/platform/database/factories"
	"app/policies"
	testkit "app/tests"
)

func TestCreateScholarshipProgram(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)

	program, err := finance.CreateScholarshipProgram(ctx, finance.ScholarshipProgramInput{
		Code: "prestasi", Name: "  Beasiswa Prestasi  ", Percentage: decimalPtr(t, "25"),
	})
	if err != nil {
		t.Fatal(err)
	}
	if program.Name != "Beasiswa Prestasi" || program.Type != financemodels.ScholarshipTypeScholarship {
		t.Fatalf("program = %+v, want the trimmed name and scholarship default", program)
	}

	rows, err := finance.ScholarshipPrograms(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 1 {
		t.Fatalf("programs = %d, want 1", len(rows))
	}
}

func TestProgramValidates(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)

	cases := []finance.ScholarshipProgramInput{
		{Code: "Prestasi", Name: "Prestasi", Percentage: decimalPtr(t, "25")},
		{Code: "prestasi", Name: " ", Percentage: decimalPtr(t, "25")},
		{Code: "prestasi", Name: "Prestasi", Type: "grant", Percentage: decimalPtr(t, "25")},
		{Code: "prestasi", Name: "Prestasi", Percentage: decimalPtr(t, "0")},
		{Code: "prestasi", Name: "Prestasi", Percentage: decimalPtr(t, "101")},
		{Code: "prestasi", Name: "Prestasi", Amount: decimalPtr(t, "0")},
	}
	for _, in := range cases {
		if _, err := finance.CreateScholarshipProgram(ctx, in); !isStatus(err, 422) {
			t.Errorf("CreateScholarshipProgram(%+v) error = %v, want 422", in, err)
		}
	}
}

func TestProgramRequiresExactlyOneValue(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)

	if _, err := finance.CreateScholarshipProgram(ctx, finance.ScholarshipProgramInput{Code: "prestasi", Name: "Prestasi"}); !isStatus(err, 422) {
		t.Fatalf("none error = %v, want 422", err)
	}
	if _, err := finance.CreateScholarshipProgram(ctx, finance.ScholarshipProgramInput{Code: "prestasi", Name: "Prestasi", Percentage: decimalPtr(t, "10"), Amount: decimalPtr(t, "1000")}); !isStatus(err, 422) {
		t.Fatalf("both error = %v, want 422", err)
	}
}

func TestProgramDuplicate(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)

	in := finance.ScholarshipProgramInput{Code: "prestasi", Name: "Prestasi", Percentage: decimalPtr(t, "10")}
	if _, err := finance.CreateScholarshipProgram(ctx, in); err != nil {
		t.Fatal(err)
	}
	if _, err := finance.CreateScholarshipProgram(ctx, in); !isStatus(err, 422) {
		t.Fatalf("duplicate error = %v, want 422", err)
	}
}

func TestAwardScholarship(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)
	program := programIn(t, ctx, "prestasi")
	student := studentForTest(t, ctx, "2026001")
	year := yearForTest(t, ctx)

	award, err := finance.AwardScholarship(ctx, finance.AwardInput{
		ProgramID: program.ID, StudentID: student.ID, AcademicYearID: &year.ID, AwardedOn: parseDate(t, "2026-08-01"),
	})
	if err != nil {
		t.Fatal(err)
	}
	if award.Status != financemodels.AwardStatusActive || award.EndedOn != nil {
		t.Fatalf("award = %+v, want an active award", award)
	}
}

func TestAwardValidates(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)
	program := programIn(t, ctx, "prestasi")
	student := studentForTest(t, ctx, "2026001")

	if _, err := finance.AwardScholarship(ctx, finance.AwardInput{ProgramID: program.ID, StudentID: student.ID, AwardedOn: parseDate(t, "2999-01-01")}); !isStatus(err, 422) {
		t.Fatalf("future date error = %v, want 422", err)
	}
	if _, err := finance.AwardScholarship(ctx, finance.AwardInput{ProgramID: program.ID, StudentID: student.ID, Note: strings.Repeat("a", 256)}); !isStatus(err, 422) {
		t.Fatalf("long note error = %v, want 422", err)
	}
}

func TestAwardDuplicateActive(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)
	program := programIn(t, ctx, "prestasi")
	student := studentForTest(t, ctx, "2026001")

	in := finance.AwardInput{ProgramID: program.ID, StudentID: student.ID}
	if _, err := finance.AwardScholarship(ctx, in); err != nil {
		t.Fatal(err)
	}
	if _, err := finance.AwardScholarship(ctx, in); !isStatus(err, 422) {
		t.Fatalf("duplicate error = %v, want 422", err)
	}
}

func TestAwardRelationsAreSchoolScoped(t *testing.T) {
	client := testkit.New(t)
	other := otherSchool(t, client)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)
	student := studentForTest(t, ctx, "2026001")
	program := programIn(t, ctx, "prestasi")
	otherProgram := programIn(t, other.ctx, "prestasi")

	if _, err := finance.AwardScholarship(ctx, finance.AwardInput{ProgramID: otherProgram.ID, StudentID: student.ID}); !isStatus(err, 404) {
		t.Fatalf("program error = %v, want 404", err)
	}
	if _, err := finance.AwardScholarship(ctx, finance.AwardInput{ProgramID: program.ID, StudentID: other.student.ID}); !isStatus(err, 404) {
		t.Fatalf("student error = %v, want 404", err)
	}
	if _, err := finance.AwardScholarship(ctx, finance.AwardInput{ProgramID: program.ID, StudentID: student.ID, AcademicYearID: &other.year.ID}); !isStatus(err, 404) {
		t.Fatalf("year error = %v, want 404", err)
	}
}

func TestEndScholarship(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)
	program := programIn(t, ctx, "prestasi")
	student := studentForTest(t, ctx, "2026001")

	award, err := finance.AwardScholarship(ctx, finance.AwardInput{ProgramID: program.ID, StudentID: student.ID, AwardedOn: parseDate(t, "2026-08-01")})
	if err != nil {
		t.Fatal(err)
	}

	ended, err := finance.EndScholarship(ctx, award.ID, parseDate(t, "2026-12-31"), financemodels.AwardStatusEnded)
	if err != nil {
		t.Fatal(err)
	}
	if ended.Status != financemodels.AwardStatusEnded || ended.EndedOn == nil {
		t.Fatalf("award = %+v, want ended with a date", ended)
	}

	if _, err := finance.EndScholarship(ctx, award.ID, parseDate(t, "2027-01-01"), financemodels.AwardStatusEnded); !isStatus(err, 422) {
		t.Fatalf("second end error = %v, want 422", err)
	}

	second, err := finance.AwardScholarship(ctx, finance.AwardInput{ProgramID: program.ID, StudentID: student.ID})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := finance.EndScholarship(ctx, second.ID, parseDate(t, "2020-01-01"), financemodels.AwardStatusEnded); !isStatus(err, 422) {
		t.Fatalf("date before award error = %v, want 422", err)
	}
	if _, err := finance.EndScholarship(ctx, second.ID, parseDate(t, "2028-01-01"), financemodels.AwardStatusActive); !isStatus(err, 422) {
		t.Fatalf("active target error = %v, want 422", err)
	}
}

func TestReawardAfterEnd(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)
	program := programIn(t, ctx, "prestasi")
	student := studentForTest(t, ctx, "2026001")

	award, err := finance.AwardScholarship(ctx, finance.AwardInput{ProgramID: program.ID, StudentID: student.ID})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := finance.EndScholarship(ctx, award.ID, parseDate(t, "2026-12-31"), financemodels.AwardStatusEnded); err != nil {
		t.Fatal(err)
	}

	if _, err := finance.AwardScholarship(ctx, finance.AwardInput{ProgramID: program.ID, StudentID: student.ID}); err != nil {
		t.Fatalf("re-award after end = %v, want it allowed", err)
	}
}

func TestStudentScholarships(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)
	first := programIn(t, ctx, "prestasi")
	second := programIn(t, ctx, "keluarga")
	student := studentForTest(t, ctx, "2026001")

	for _, programID := range []int64{first.ID, second.ID} {
		if _, err := finance.AwardScholarship(ctx, finance.AwardInput{ProgramID: programID, StudentID: student.ID}); err != nil {
			t.Fatal(err)
		}
	}

	rows, err := finance.StudentScholarships(ctx, student.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 2 {
		t.Fatalf("rows = %d, want 2", len(rows))
	}
}

func TestViewScholarshipsPolicy(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	other := client.Create(platformfactories.School)
	ctx := permissionContext(t, client, school, finance.PermissionScholarshipsView)

	if allowed, err := auth.Can(ctx, policies.ViewScholarships(&school)); err != nil || !allowed {
		t.Fatalf("Can() = (%v, %v), want (true, nil)", allowed, err)
	}
	if allowed, err := auth.Can(ctx, policies.ViewScholarships(&other)); err != nil || allowed {
		t.Fatalf("Can() for another school = (%v, %v), want (false, nil)", allowed, err)
	}
}

func TestManageScholarshipsPolicy(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := permissionContext(t, client, school, finance.PermissionScholarshipsManage)

	if allowed, err := auth.Can(ctx, policies.ManageScholarships(&school)); err != nil || !allowed {
		t.Fatalf("Can() = (%v, %v), want (true, nil)", allowed, err)
	}
}

func programIn(t *testing.T, ctx context.Context, code string) financemodels.ScholarshipProgram {
	t.Helper()

	row, err := finance.CreateScholarshipProgram(ctx, finance.ScholarshipProgramInput{Code: code, Name: code, Percentage: decimalPtr(t, "25")})
	if err != nil {
		t.Fatal(err)
	}

	return *row
}

func decimalPtr(t *testing.T, value string) *numeric.Decimal {
	t.Helper()

	decimal := numeric.MustParse(value)

	return &decimal
}
