package people_test

import (
	"context"
	"fmt"
	"strings"
	"testing"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/model"

	"app/modules/academics"
	academicsmodels "app/modules/academics/models"
	"app/modules/people"
	peoplemodels "app/modules/people/models"
	"app/modules/platform"
	platformfactories "app/modules/platform/database/factories"
	"app/policies"
	testkit "app/tests"
)

func TestCreateAdmissionPeriod(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)
	year := academicYearRow(t, ctx)
	grade := gradeRow(t, ctx)

	period, err := people.CreateAdmissionPeriod(ctx, people.AdmissionPeriodInput{
		AcademicYearID: year.ID,
		GradeLevelID:   grade.ID,
		Name:           "  Pendaftaran 2026  ",
		OpensAt:        time.Now().UTC().Add(-time.Hour),
		ClosesAt:       time.Now().UTC().Add(time.Hour),
		Capacity:       2,
	})
	if err != nil {
		t.Fatal(err)
	}

	if period.Name != "Pendaftaran 2026" || period.Status != peoplemodels.PeriodStatusOpen {
		t.Fatalf("period = %+v, want the trimmed name and open status", period)
	}

	periods, err := people.AdmissionPeriods(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(periods) != 1 {
		t.Fatalf("periods = %d, want 1", len(periods))
	}
}

func TestAdmissionPeriodValidates(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)
	year := academicYearRow(t, ctx)
	grade := gradeRow(t, ctx)
	now := time.Now().UTC()

	valid := people.AdmissionPeriodInput{AcademicYearID: year.ID, GradeLevelID: grade.ID, Name: "Pendaftaran", OpensAt: now.Add(-time.Hour), ClosesAt: now.Add(time.Hour), Capacity: 2}
	cases := map[string]func(*people.AdmissionPeriodInput){
		"empty name":     func(in *people.AdmissionPeriodInput) { in.Name = " " },
		"inverted time":  func(in *people.AdmissionPeriodInput) { in.ClosesAt = in.OpensAt.Add(-time.Hour) },
		"zero time":      func(in *people.AdmissionPeriodInput) { in.OpensAt = time.Time{} },
		"zero capacity":  func(in *people.AdmissionPeriodInput) { in.Capacity = 0 },
		"large capacity": func(in *people.AdmissionPeriodInput) { in.Capacity = 1001 },
	}

	for name, change := range cases {
		t.Run(name, func(t *testing.T) {
			in := valid
			change(&in)

			if _, err := people.CreateAdmissionPeriod(ctx, in); !isStatus(err, 422) {
				t.Fatalf("error = %v, want 422", err)
			}
		})
	}
}

func TestAdmissionPeriodYearIsSchoolScoped(t *testing.T) {
	client := testkit.New(t)
	schoolA := client.Create(platformfactories.School)
	schoolB := client.Create(platformfactories.School)
	ctxA := platform.WithSchool(client.Context(), &schoolA)
	ctxB := platform.WithSchool(client.Context(), &schoolB)
	year := academicYearRow(t, ctxA)
	grade := gradeRow(t, ctxA)

	_, err := people.CreateAdmissionPeriod(ctxB, people.AdmissionPeriodInput{
		AcademicYearID: year.ID, GradeLevelID: grade.ID, Name: "Pendaftaran",
		OpensAt: time.Now().UTC(), ClosesAt: time.Now().UTC().Add(time.Hour), Capacity: 1,
	})
	if !isStatus(err, 404) {
		t.Fatalf("error = %v, want 404", err)
	}
}

func TestSubmitApplication(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)
	period := admissionPeriod(t, ctx, 2)

	application, err := people.SubmitApplication(ctx, period.ID, applicationInput(t))
	if err != nil {
		t.Fatal(err)
	}

	if application.ApplicationNumber == nil {
		t.Fatal("application_number is empty")
	}
	if !strings.HasPrefix(*application.ApplicationNumber, "ADM-2026-") {
		t.Fatalf("number = %q, want the year prefix", *application.ApplicationNumber)
	}
	if !strings.HasSuffix(*application.ApplicationNumber, fmt.Sprintf("%06d", application.ID)) {
		t.Fatalf("number = %q, want it to end with the ID", *application.ApplicationNumber)
	}
	if application.Status != peoplemodels.ApplicationDraft {
		t.Fatalf("status = %q, want draft", application.Status)
	}
	if application.GuardianEmail != "wali@example.com" {
		t.Fatalf("guardian email = %q, want it lowercased", application.GuardianEmail)
	}
}

func TestSubmitApplicationValidates(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)
	period := admissionPeriod(t, ctx, 2)

	cases := map[string]func(*people.ApplicationInput){
		"empty student":  func(in *people.ApplicationInput) { in.StudentName = " " },
		"invalid gender": func(in *people.ApplicationInput) { in.Gender = "other" },
		"future dob":     func(in *people.ApplicationInput) { in.DateOfBirth = parseDate(t, "2999-01-01") },
		"empty guardian": func(in *people.ApplicationInput) { in.GuardianName = " " },
		"invalid email":  func(in *people.ApplicationInput) { in.GuardianEmail = "bukan-email" },
		"invalid phone":  func(in *people.ApplicationInput) { in.GuardianPhone = "0812 abc" },
	}

	for name, change := range cases {
		t.Run(name, func(t *testing.T) {
			in := applicationInput(t)
			change(&in)

			if _, err := people.SubmitApplication(ctx, period.ID, in); !isStatus(err, 422) {
				t.Fatalf("error = %v, want 422", err)
			}
		})
	}
}

func TestSubmitOutsidePeriod(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)
	period := admissionPeriod(t, ctx, 2)

	if _, err := model.Query[peoplemodels.AdmissionPeriod]().WhereEq("id", period.ID).Update(ctx, map[string]any{"status": peoplemodels.PeriodStatusClosed}); err != nil {
		t.Fatal(err)
	}
	if _, err := people.SubmitApplication(ctx, period.ID, applicationInput(t)); !isStatus(err, 422) {
		t.Fatalf("closed period error = %v, want 422", err)
	}

	if _, err := model.Query[peoplemodels.AdmissionPeriod]().WhereEq("id", period.ID).Update(ctx, map[string]any{
		"status":    peoplemodels.PeriodStatusOpen,
		"opens_at":  time.Now().UTC().Add(time.Hour),
		"closes_at": time.Now().UTC().Add(2 * time.Hour),
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := people.SubmitApplication(ctx, period.ID, applicationInput(t)); !isStatus(err, 422) {
		t.Fatalf("future period error = %v, want 422", err)
	}
}

func TestSubmitForAnotherSchoolPeriod(t *testing.T) {
	client := testkit.New(t)
	schoolA := client.Create(platformfactories.School)
	schoolB := client.Create(platformfactories.School)
	ctxA := platform.WithSchool(client.Context(), &schoolA)
	ctxB := platform.WithSchool(client.Context(), &schoolB)
	period := admissionPeriod(t, ctxA, 2)

	if _, err := people.SubmitApplication(ctxB, period.ID, applicationInput(t)); !isStatus(err, 404) {
		t.Fatalf("error = %v, want 404", err)
	}
}

func TestSetApplicationStatus(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)
	period := admissionPeriod(t, ctx, 2)

	application, err := people.SubmitApplication(ctx, period.ID, applicationInput(t))
	if err != nil {
		t.Fatal(err)
	}

	moveTo(t, ctx, application.ID, peoplemodels.ApplicationSubmitted)
	stored := applicationRow(t, ctx, application.ID)
	if stored.SubmittedAt == nil {
		t.Fatal("submitted_at is empty after submitting")
	}

	moveTo(t, ctx, application.ID, peoplemodels.ApplicationVerification, peoplemodels.ApplicationAccepted)
	stored = applicationRow(t, ctx, application.ID)
	if stored.DecidedAt == nil || stored.Status != peoplemodels.ApplicationAccepted {
		t.Fatalf("application = %+v, want accepted with a decision time", stored)
	}
}

func TestInvalidTransition(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)
	period := admissionPeriod(t, ctx, 2)

	application, err := people.SubmitApplication(ctx, period.ID, applicationInput(t))
	if err != nil {
		t.Fatal(err)
	}

	if _, err := people.SetApplicationStatus(ctx, application.ID, peoplemodels.ApplicationAccepted); !isStatus(err, 422) {
		t.Fatalf("error = %v, want 422", err)
	}
	if _, err := people.SetApplicationStatus(ctx, application.ID, "unknown"); !isStatus(err, 422) {
		t.Fatalf("invalid status error = %v, want 422", err)
	}
}

func TestCapacityFullRejectsAccepted(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)
	period := admissionPeriod(t, ctx, 1)

	first, err := people.SubmitApplication(ctx, period.ID, applicationInput(t))
	if err != nil {
		t.Fatal(err)
	}
	moveTo(t, ctx, first.ID, peoplemodels.ApplicationSubmitted, peoplemodels.ApplicationVerification, peoplemodels.ApplicationAccepted)

	secondInput := applicationInput(t)
	secondInput.StudentName = "Siti"
	second, err := people.SubmitApplication(ctx, period.ID, secondInput)
	if err != nil {
		t.Fatal(err)
	}
	moveTo(t, ctx, second.ID, peoplemodels.ApplicationSubmitted, peoplemodels.ApplicationVerification)

	if _, err := people.SetApplicationStatus(ctx, second.ID, peoplemodels.ApplicationAccepted); !isStatus(err, 422) {
		t.Fatalf("error = %v, want 422 when the period is full", err)
	}
}

func TestApplicationsFilters(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)
	period := admissionPeriod(t, ctx, 2)

	first, err := people.SubmitApplication(ctx, period.ID, applicationInput(t))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := people.SubmitApplication(ctx, period.ID, applicationInput(t)); err != nil {
		t.Fatal(err)
	}
	moveTo(t, ctx, first.ID, peoplemodels.ApplicationSubmitted)

	submitted, err := people.Applications(ctx, period.ID, peoplemodels.ApplicationSubmitted)
	if err != nil {
		t.Fatal(err)
	}
	if len(submitted) != 1 || submitted[0].ID != first.ID {
		t.Fatalf("submitted = %+v, want only the first application", submitted)
	}

	all, err := people.Applications(ctx, period.ID, "")
	if err != nil {
		t.Fatal(err)
	}
	if len(all) != 2 {
		t.Fatalf("all = %d, want 2", len(all))
	}
}

func TestApplicationsAreSchoolScoped(t *testing.T) {
	client := testkit.New(t)
	schoolA := client.Create(platformfactories.School)
	schoolB := client.Create(platformfactories.School)
	ctxA := platform.WithSchool(client.Context(), &schoolA)
	ctxB := platform.WithSchool(client.Context(), &schoolB)
	period := admissionPeriod(t, ctxA, 2)

	if _, err := people.SubmitApplication(ctxA, period.ID, applicationInput(t)); err != nil {
		t.Fatal(err)
	}

	rows, err := people.Applications(ctxB, 0, "")
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 0 {
		t.Fatalf("rows = %+v, want none for school B", rows)
	}
}

func TestManageAdmissionsPolicy(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	other := client.Create(platformfactories.School)
	ctx := permissionContext(t, client, school, people.PermissionAdmissionsManage)

	if allowed, err := auth.Can(ctx, policies.ManageAdmissions(&school)); err != nil || !allowed {
		t.Fatalf("Can() = (%v, %v), want (true, nil)", allowed, err)
	}
	if allowed, err := auth.Can(ctx, policies.ManageAdmissions(&other)); err != nil || allowed {
		t.Fatalf("Can() for another school = (%v, %v), want (false, nil)", allowed, err)
	}
}

func academicYearRow(t *testing.T, ctx context.Context) academicsmodels.AcademicYear {
	t.Helper()

	year, err := academics.CreateAcademicYear(ctx, academics.AcademicYearInput{
		Label: "2026/2027", StartsOn: parseDate(t, "2026-07-01"), EndsOn: parseDate(t, "2027-06-30"),
	})
	if err != nil {
		t.Fatal(err)
	}

	return *year
}

func gradeRow(t *testing.T, ctx context.Context) academicsmodels.GradeLevel {
	t.Helper()

	grade, err := academics.CreateGradeLevel(ctx, academics.GradeLevelInput{Code: "7", Name: "Kelas 7"})
	if err != nil {
		t.Fatal(err)
	}

	return *grade
}

func admissionPeriod(t *testing.T, ctx context.Context, capacity int) peoplemodels.AdmissionPeriod {
	t.Helper()

	year := academicYearRow(t, ctx)
	grade := gradeRow(t, ctx)
	period, err := people.CreateAdmissionPeriod(ctx, people.AdmissionPeriodInput{
		AcademicYearID: year.ID,
		GradeLevelID:   grade.ID,
		Name:           "Pendaftaran 2026",
		OpensAt:        time.Now().UTC().Add(-time.Hour),
		ClosesAt:       time.Now().UTC().Add(time.Hour),
		Capacity:       capacity,
	})
	if err != nil {
		t.Fatal(err)
	}

	return *period
}

func applicationInput(t *testing.T) people.ApplicationInput {
	t.Helper()

	return people.ApplicationInput{
		StudentName:   "Budi Santoso",
		Gender:        peoplemodels.GenderMale,
		DateOfBirth:   parseDate(t, "2012-05-01"),
		GuardianName:  "Siti",
		GuardianEmail: "Wali@Example.COM",
		GuardianPhone: "0812-3456",
	}
}

func moveTo(t *testing.T, ctx context.Context, id int64, statuses ...peoplemodels.ApplicationStatus) {
	t.Helper()

	for _, status := range statuses {
		if _, err := people.SetApplicationStatus(ctx, id, status); err != nil {
			t.Fatalf("moving to %s: %v", status, err)
		}
	}
}

func applicationRow(t *testing.T, ctx context.Context, id int64) peoplemodels.AdmissionApplication {
	t.Helper()

	application, err := model.Query[peoplemodels.AdmissionApplication]().WhereEq("id", id).First(ctx)
	if err != nil {
		t.Fatal(err)
	}

	return application
}
