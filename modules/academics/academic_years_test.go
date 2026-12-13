package academics_test

import (
	"context"
	"testing"

	"go.laravel.com/auth"
	"go.laravel.com/date"

	"app/modules/academics"
	academicsmodels "app/modules/academics/models"
	"app/modules/platform"
	platformfactories "app/modules/platform/database/factories"
	"app/policies"
	testkit "app/tests"
)

func TestCreateAcademicYear(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)

	year, err := academics.CreateAcademicYear(ctx, academics.AcademicYearInput{
		Label:    " 2026/2027 ",
		StartsOn: mustDate(t, "2026-07-01"),
		EndsOn:   mustDate(t, "2027-06-30"),
	})
	if err != nil {
		t.Fatal(err)
	}

	if year.Label != "2026/2027" || year.Status != academicsmodels.AcademicYearStatusDraft {
		t.Fatalf("year = %+v, want the trimmed label and draft status", year)
	}

	years, err := academics.AcademicYears(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(years) != 1 {
		t.Fatalf("years = %d, want 1", len(years))
	}
}

func TestAcademicYearLabelValidation(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)

	for _, label := range []string{"2026-2027", "2026/2028", "26/27", "2026/2027/2028", ""} {
		_, err := academics.CreateAcademicYear(ctx, academics.AcademicYearInput{
			Label:    label,
			StartsOn: mustDate(t, "2026-07-01"),
			EndsOn:   mustDate(t, "2027-06-30"),
		})
		if !isStatus(err, 422) {
			t.Errorf("CreateAcademicYear(%q) error = %v, want 422", label, err)
		}
	}
}

func TestAcademicYearDateValidation(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)

	cases := []struct{ start, end string }{
		{"2026-07-01", "2026-07-01"},
		{"2027-06-30", "2026-07-01"},
	}
	for _, tc := range cases {
		_, err := academics.CreateAcademicYear(ctx, academics.AcademicYearInput{
			Label:    "2026/2027",
			StartsOn: mustDate(t, tc.start),
			EndsOn:   mustDate(t, tc.end),
		})
		if !isStatus(err, 422) {
			t.Errorf("dates %s..%s error = %v, want 422", tc.start, tc.end, err)
		}
	}
}

func TestAcademicYearDuplicateLabel(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)
	in := academics.AcademicYearInput{Label: "2026/2027", StartsOn: mustDate(t, "2026-07-01"), EndsOn: mustDate(t, "2027-06-30")}

	if _, err := academics.CreateAcademicYear(ctx, in); err != nil {
		t.Fatal(err)
	}
	if _, err := academics.CreateAcademicYear(ctx, in); !isStatus(err, 422) {
		t.Fatalf("duplicate error = %v, want 422", err)
	}
}

func TestOnlyOneActiveAcademicYear(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)

	first, err := academics.CreateAcademicYear(ctx, academics.AcademicYearInput{Label: "2026/2027", StartsOn: mustDate(t, "2026-07-01"), EndsOn: mustDate(t, "2027-06-30")})
	if err != nil {
		t.Fatal(err)
	}
	second, err := academics.CreateAcademicYear(ctx, academics.AcademicYearInput{Label: "2027/2028", StartsOn: mustDate(t, "2027-07-01"), EndsOn: mustDate(t, "2028-06-30")})
	if err != nil {
		t.Fatal(err)
	}

	if _, err := academics.SetAcademicYearStatus(ctx, first.ID, academicsmodels.AcademicYearStatusActive); err != nil {
		t.Fatal(err)
	}
	if _, err := academics.SetAcademicYearStatus(ctx, second.ID, academicsmodels.AcademicYearStatusActive); !isStatus(err, 422) {
		t.Fatalf("second active error = %v, want 422", err)
	}

	if _, err := academics.SetAcademicYearStatus(ctx, first.ID, academicsmodels.AcademicYearStatusCompleted); err != nil {
		t.Fatal(err)
	}
	if _, err := academics.SetAcademicYearStatus(ctx, second.ID, academicsmodels.AcademicYearStatusActive); err != nil {
		t.Fatal(err)
	}
}

func TestSetAcademicYearStatusValidates(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)

	year, err := academics.CreateAcademicYear(ctx, academics.AcademicYearInput{Label: "2026/2027", StartsOn: mustDate(t, "2026-07-01"), EndsOn: mustDate(t, "2027-06-30")})
	if err != nil {
		t.Fatal(err)
	}

	if _, err := academics.SetAcademicYearStatus(ctx, year.ID, "running"); !isStatus(err, 422) {
		t.Fatalf("invalid status error = %v, want 422", err)
	}
	if _, err := academics.SetAcademicYearStatus(ctx, 999999, academicsmodels.AcademicYearStatusActive); !isStatus(err, 404) {
		t.Fatalf("unknown year error = %v, want 404", err)
	}
}

func TestCreateTerm(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)
	year := academicYear(t, ctx)

	for _, in := range []academics.TermInput{
		{Name: "Semester Genap", Sequence: 2, StartsOn: mustDate(t, "2027-01-05"), EndsOn: mustDate(t, "2027-06-20")},
		{Name: "Semester Ganjil", Sequence: 1, StartsOn: mustDate(t, "2026-07-15"), EndsOn: mustDate(t, "2026-12-20")},
	} {
		if _, err := academics.CreateTerm(ctx, year.ID, in); err != nil {
			t.Fatal(err)
		}
	}

	terms, err := academics.Terms(ctx, year.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(terms) != 2 || terms[0].Sequence != 1 || terms[1].Sequence != 2 {
		t.Fatalf("terms = %+v, want them ordered by sequence", terms)
	}
}

func TestTermMustBeInsideYear(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)
	year := academicYear(t, ctx)

	cases := []academics.TermInput{
		{Name: "Awal", Sequence: 1, StartsOn: mustDate(t, "2026-06-01"), EndsOn: mustDate(t, "2026-12-20")},
		{Name: "Akhir", Sequence: 2, StartsOn: mustDate(t, "2027-01-05"), EndsOn: mustDate(t, "2027-07-05")},
	}
	for _, in := range cases {
		if _, err := academics.CreateTerm(ctx, year.ID, in); !isStatus(err, 422) {
			t.Errorf("CreateTerm(%s) error = %v, want 422", in.Name, err)
		}
	}
}

func TestTermDateValidation(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)
	year := academicYear(t, ctx)

	if _, err := academics.CreateTerm(ctx, year.ID, academics.TermInput{
		Name: "Invalid", Sequence: 1, StartsOn: mustDate(t, "2026-12-20"), EndsOn: mustDate(t, "2026-07-15"),
	}); !isStatus(err, 422) {
		t.Fatalf("error = %v, want 422", err)
	}
}

func TestTermSequenceUnique(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)
	year := academicYear(t, ctx)

	in := academics.TermInput{Name: "Semester Ganjil", Sequence: 1, StartsOn: mustDate(t, "2026-07-15"), EndsOn: mustDate(t, "2026-12-20")}
	if _, err := academics.CreateTerm(ctx, year.ID, in); err != nil {
		t.Fatal(err)
	}
	if _, err := academics.CreateTerm(ctx, year.ID, in); !isStatus(err, 422) {
		t.Fatalf("duplicate sequence error = %v, want 422", err)
	}
}

func TestTermForAnotherSchoolYear(t *testing.T) {
	client := testkit.New(t)
	schoolA := client.Create(platformfactories.School)
	schoolB := client.Create(platformfactories.School)
	ctxA := platform.WithSchool(client.Context(), &schoolA)
	ctxB := platform.WithSchool(client.Context(), &schoolB)
	year := academicYear(t, ctxA)

	_, err := academics.CreateTerm(ctxB, year.ID, academics.TermInput{Name: "Semester Ganjil", Sequence: 1, StartsOn: mustDate(t, "2026-07-15"), EndsOn: mustDate(t, "2026-12-20")})
	if !isStatus(err, 404) {
		t.Fatalf("error = %v, want 404", err)
	}
}

func TestAcademicYearsAreSchoolScoped(t *testing.T) {
	client := testkit.New(t)
	schoolA := client.Create(platformfactories.School)
	schoolB := client.Create(platformfactories.School)
	ctxA := platform.WithSchool(client.Context(), &schoolA)
	ctxB := platform.WithSchool(client.Context(), &schoolB)
	academicYear(t, ctxA)

	years, err := academics.AcademicYears(ctxB)
	if err != nil {
		t.Fatal(err)
	}
	if len(years) != 0 {
		t.Fatalf("years = %+v, want none for school B", years)
	}
}

func TestManageAcademicYearsPolicy(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	other := client.Create(platformfactories.School)
	ctx := permissionContext(t, client, school, academics.PermissionAcademicYearsManage)

	if allowed, err := auth.Can(ctx, policies.ManageAcademicYears(&school)); err != nil || !allowed {
		t.Fatalf("Can() = (%v, %v), want (true, nil)", allowed, err)
	}
	if allowed, err := auth.Can(ctx, policies.ManageAcademicYears(&other)); err != nil || allowed {
		t.Fatalf("Can() for another school = (%v, %v), want (false, nil)", allowed, err)
	}
}

func mustDate(t *testing.T, value string) date.Date {
	t.Helper()

	parsed, err := date.Parse(value)
	if err != nil {
		t.Fatal(err)
	}

	return parsed
}

func academicYear(t *testing.T, ctx context.Context) academicsmodels.AcademicYear {
	t.Helper()

	year, err := academics.CreateAcademicYear(ctx, academics.AcademicYearInput{
		Label:    "2026/2027",
		StartsOn: mustDate(t, "2026-07-01"),
		EndsOn:   mustDate(t, "2027-06-30"),
	})
	if err != nil {
		t.Fatal(err)
	}

	return *year
}
