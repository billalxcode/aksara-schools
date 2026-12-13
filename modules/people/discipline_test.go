package people_test

import (
	"context"
	"testing"

	"go.laravel.com/auth"
	"go.laravel.com/date"

	corefactories "app/database/factories"
	"app/modules/people"
	peoplemodels "app/modules/people/models"
	"app/modules/platform"
	platformfactories "app/modules/platform/database/factories"
	"app/policies"
	testkit "app/tests"
)

func TestCreateDisciplineCategory(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)

	category, err := people.CreateDisciplineCategory(ctx, people.DisciplineCategoryInput{Code: "terlambat", Name: "Terlambat", Severity: peoplemodels.IncidentSeverityMinor, Points: 5})
	if err != nil {
		t.Fatal(err)
	}
	if category.Points != 5 || category.Severity != peoplemodels.IncidentSeverityMinor {
		t.Fatalf("category = %+v, want the stored values", category)
	}

	rows, err := people.DisciplineCategories(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 1 {
		t.Fatalf("categories = %d, want 1", len(rows))
	}
}

func TestCategoryValidates(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)

	cases := []people.DisciplineCategoryInput{
		{Code: "Terlambat", Name: "Terlambat"},
		{Code: "terlambat", Name: " "},
		{Code: "terlambat", Name: "Terlambat", Severity: "critical"},
		{Code: "terlambat", Name: "Terlambat", Points: -1},
		{Code: "terlambat", Name: "Terlambat", Points: 1001},
	}
	for _, in := range cases {
		if _, err := people.CreateDisciplineCategory(ctx, in); !isStatus(err, 422) {
			t.Errorf("CreateDisciplineCategory(%+v) error = %v, want 422", in, err)
		}
	}
}

func TestCategoryDuplicate(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)

	in := people.DisciplineCategoryInput{Code: "terlambat", Name: "Terlambat"}
	if _, err := people.CreateDisciplineCategory(ctx, in); err != nil {
		t.Fatal(err)
	}
	if _, err := people.CreateDisciplineCategory(ctx, in); !isStatus(err, 422) {
		t.Fatalf("duplicate error = %v, want 422", err)
	}
}

func TestRecordIncident(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)
	student := studentAt(t, ctx, "2026001")
	category := categoryAt(t, ctx, 10)

	incident, err := people.RecordIncident(ctx, people.IncidentInput{
		StudentID:   student.ID,
		CategoryID:  category.ID,
		OccurredOn:  parseDate(t, "2026-08-01"),
		Description: "  Terlambat 15 menit  ",
	})
	if err != nil {
		t.Fatal(err)
	}

	if incident.Points != 10 {
		t.Fatalf("points = %d, want the category snapshot 10", incident.Points)
	}
	if incident.Status != peoplemodels.IncidentStatusOpen {
		t.Fatalf("status = %q, want open", incident.Status)
	}
	if incident.Description != "Terlambat 15 menit" {
		t.Fatalf("description = %q, want it trimmed", incident.Description)
	}
}

func TestIncidentValidates(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)
	student := studentAt(t, ctx, "2026001")
	category := categoryAt(t, ctx, 10)
	long := make([]byte, 5001)
	for i := range long {
		long[i] = 'a'
	}

	valid := people.IncidentInput{StudentID: student.ID, CategoryID: category.ID, OccurredOn: parseDate(t, "2026-08-01"), Description: "Terlambat"}
	cases := map[string]func(*people.IncidentInput){
		"empty description": func(in *people.IncidentInput) { in.Description = " " },
		"long description":  func(in *people.IncidentInput) { in.Description = string(long) },
		"zero date":         func(in *people.IncidentInput) { in.OccurredOn = dateZero() },
		"future date":       func(in *people.IncidentInput) { in.OccurredOn = parseDate(t, "2999-01-01") },
	}

	for name, change := range cases {
		t.Run(name, func(t *testing.T) {
			in := valid
			change(&in)

			if _, err := people.RecordIncident(ctx, in); !isStatus(err, 422) {
				t.Fatalf("error = %v, want 422", err)
			}
		})
	}
}

func TestIncidentRelationsAreSchoolScoped(t *testing.T) {
	client := testkit.New(t)
	schoolA := client.Create(platformfactories.School)
	schoolB := client.Create(platformfactories.School)
	ctxA := platform.WithSchool(client.Context(), &schoolA)
	ctxB := platform.WithSchool(client.Context(), &schoolB)
	studentA := studentAt(t, ctxA, "2026001")
	categoryA := categoryAt(t, ctxA, 10)
	studentB := studentAt(t, ctxB, "2026002")

	base := people.IncidentInput{OccurredOn: parseDate(t, "2026-08-01"), Description: "Terlambat"}

	studentCase := base
	studentCase.StudentID = studentA.ID
	studentCase.CategoryID = categoryA.ID
	if _, err := people.RecordIncident(ctxB, studentCase); !isStatus(err, 404) {
		t.Fatalf("student error = %v, want 404", err)
	}

	categoryCase := base
	categoryCase.StudentID = studentB.ID
	categoryCase.CategoryID = categoryA.ID
	if _, err := people.RecordIncident(ctxB, categoryCase); !isStatus(err, 404) {
		t.Fatalf("category error = %v, want 404", err)
	}
}

func TestResolveIncident(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)
	student := studentAt(t, ctx, "2026001")
	category := categoryAt(t, ctx, 10)
	resolver := client.Create(corefactories.User)

	incident, err := people.RecordIncident(ctx, people.IncidentInput{StudentID: student.ID, CategoryID: category.ID, OccurredOn: parseDate(t, "2026-08-01"), Description: "Terlambat"})
	if err != nil {
		t.Fatal(err)
	}

	resolved, err := people.ResolveIncident(ctx, incident.ID, "Pembinaan", &resolver.ID)
	if err != nil {
		t.Fatal(err)
	}
	if resolved.Status != peoplemodels.IncidentStatusResolved || resolved.ResolvedAt == nil || resolved.ResolvedBy == nil {
		t.Fatalf("incident = %+v, want resolved with metadata", resolved)
	}

	if _, err := people.ResolveIncident(ctx, incident.ID, "Lagi", nil); !isStatus(err, 422) {
		t.Fatalf("second resolve error = %v, want 422", err)
	}
}

func TestIncidentsFilter(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)
	first := studentAt(t, ctx, "2026001")
	second := studentAt(t, ctx, "2026002")
	category := categoryAt(t, ctx, 5)

	open, err := people.RecordIncident(ctx, people.IncidentInput{StudentID: first.ID, CategoryID: category.ID, OccurredOn: parseDate(t, "2026-08-01"), Description: "A"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := people.RecordIncident(ctx, people.IncidentInput{StudentID: second.ID, CategoryID: category.ID, OccurredOn: parseDate(t, "2026-08-02"), Description: "B"}); err != nil {
		t.Fatal(err)
	}
	if _, err := people.ResolveIncident(ctx, open.ID, "Selesai", nil); err != nil {
		t.Fatal(err)
	}

	byStudent, err := people.Incidents(ctx, first.ID, "")
	if err != nil {
		t.Fatal(err)
	}
	if len(byStudent) != 1 || byStudent[0].StudentID != first.ID {
		t.Fatalf("by student = %+v, want only the first student", byStudent)
	}

	byStatus, err := people.Incidents(ctx, 0, peoplemodels.IncidentStatusOpen)
	if err != nil {
		t.Fatal(err)
	}
	if len(byStatus) != 1 || byStatus[0].StudentID != second.ID {
		t.Fatalf("by status = %+v, want only the second student's open incident", byStatus)
	}
}

func TestIncidentsAreSchoolScoped(t *testing.T) {
	client := testkit.New(t)
	schoolA := client.Create(platformfactories.School)
	schoolB := client.Create(platformfactories.School)
	ctxA := platform.WithSchool(client.Context(), &schoolA)
	ctxB := platform.WithSchool(client.Context(), &schoolB)
	student := studentAt(t, ctxA, "2026001")
	category := categoryAt(t, ctxA, 5)

	if _, err := people.RecordIncident(ctxA, people.IncidentInput{StudentID: student.ID, CategoryID: category.ID, OccurredOn: parseDate(t, "2026-08-01"), Description: "A"}); err != nil {
		t.Fatal(err)
	}

	rows, err := people.Incidents(ctxB, 0, "")
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 0 {
		t.Fatalf("rows = %+v, want none for school B", rows)
	}
}

func TestDisciplineSummary(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)
	student := studentAt(t, ctx, "2026001")
	ten := categoryAt(t, ctx, 10)
	five := categoryAtWithCode(t, ctx, "ringan", 5)

	first, err := people.RecordIncident(ctx, people.IncidentInput{StudentID: student.ID, CategoryID: ten.ID, OccurredOn: parseDate(t, "2026-08-01"), Description: "A"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := people.RecordIncident(ctx, people.IncidentInput{StudentID: student.ID, CategoryID: five.ID, OccurredOn: parseDate(t, "2026-08-02"), Description: "B"}); err != nil {
		t.Fatal(err)
	}
	if _, err := people.ResolveIncident(ctx, first.ID, "Selesai", nil); err != nil {
		t.Fatal(err)
	}

	summary, err := people.DisciplineSummaryOf(ctx, student.ID)
	if err != nil {
		t.Fatal(err)
	}
	if summary.Points != 15 || summary.Open != 1 || summary.Total != 2 {
		t.Fatalf("summary = %+v, want 15 points, 1 open, 2 total", summary)
	}
}

func TestViewDisciplinePolicy(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	other := client.Create(platformfactories.School)
	ctx := permissionContext(t, client, school, people.PermissionDisciplineView)

	if allowed, err := auth.Can(ctx, policies.ViewDiscipline(&school)); err != nil || !allowed {
		t.Fatalf("Can() = (%v, %v), want (true, nil)", allowed, err)
	}
	if allowed, err := auth.Can(ctx, policies.ViewDiscipline(&other)); err != nil || allowed {
		t.Fatalf("Can() for another school = (%v, %v), want (false, nil)", allowed, err)
	}
}

func TestManageDisciplinePolicy(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := permissionContext(t, client, school, people.PermissionDisciplineManage)

	if allowed, err := auth.Can(ctx, policies.ManageDiscipline(&school)); err != nil || !allowed {
		t.Fatalf("Can() = (%v, %v), want (true, nil)", allowed, err)
	}
}

func categoryAt(t *testing.T, ctx context.Context, points int) peoplemodels.DisciplineCategory {
	t.Helper()

	return categoryAtWithCode(t, ctx, "terlambat", points)
}

func categoryAtWithCode(t *testing.T, ctx context.Context, code string, points int) peoplemodels.DisciplineCategory {
	t.Helper()

	category, err := people.CreateDisciplineCategory(ctx, people.DisciplineCategoryInput{Code: code, Name: code, Points: points})
	if err != nil {
		t.Fatal(err)
	}

	return *category
}

func dateZero() date.Date {
	return date.Date{}
}
