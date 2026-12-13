package wellbeing_test

import (
	"context"
	"errors"
	"testing"

	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/laraveltest"
	"go.laravel.com/web"

	corefactories "app/database/factories"
	"app/modules/identity"
	identityfactories "app/modules/identity/database/factories"
	identitymodels "app/modules/identity/models"
	"app/modules/people"
	peoplemodels "app/modules/people/models"
	"app/modules/platform"
	platformfactories "app/modules/platform/database/factories"
	platformmodels "app/modules/platform/models"
	"app/modules/wellbeing"
	wellbeingmodels "app/modules/wellbeing/models"
	"app/policies"
	testkit "app/tests"
)

func TestCreateCase(t *testing.T) {
	client := testkit.New(t)
	school, ctx, student, counselor := counselingFixtures(t, client, "7")

	row, err := wellbeing.CreateCase(ctx, wellbeing.CaseInput{
		StudentID:   student.ID,
		CounselorID: &counselor.ID,
		Category:    wellbeingmodels.CounselingAcademic,
		Urgency:     wellbeingmodels.CounselingUrgencyHigh,
		Summary:     "  Kesulitan belajar  ",
	})
	if err != nil {
		t.Fatal(err)
	}

	if row.SchoolID != school.ID || row.Status != wellbeingmodels.CounselingStatusOpen {
		t.Fatalf("case = %+v, want an open case for the school", row)
	}
	if row.Summary == nil || *row.Summary != "Kesulitan belajar" {
		t.Fatalf("summary = %v, want it trimmed", row.Summary)
	}

	rows, err := wellbeing.Cases(ctx, student.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 1 {
		t.Fatalf("cases = %d, want 1", len(rows))
	}
}

func TestCaseValidates(t *testing.T) {
	client := testkit.New(t)
	_, ctx, student, _ := counselingFixtures(t, client, "7")
	long := make([]byte, 5001)
	for i := range long {
		long[i] = 'a'
	}

	cases := []wellbeing.CaseInput{
		{StudentID: student.ID, Category: "unknown"},
		{StudentID: student.ID, Urgency: "urgent"},
		{StudentID: student.ID, Summary: string(long)},
	}
	for _, in := range cases {
		if _, err := wellbeing.CreateCase(ctx, in); !isStatus(err, 422) {
			t.Errorf("CreateCase(%+v) error = %v, want 422", in, err)
		}
	}
}

func TestCaseIsSchoolScoped(t *testing.T) {
	client := testkit.New(t)
	_, ctxA, studentA, _ := counselingFixtures(t, client, "7")
	_, ctxB, _, _ := counselingFixtures(t, client, "8")

	row, err := wellbeing.CreateCase(ctxA, wellbeing.CaseInput{StudentID: studentA.ID})
	if err != nil {
		t.Fatal(err)
	}

	if _, err := wellbeing.Case(ctxB, row.ID); !isStatus(err, 404) {
		t.Fatalf("error = %v, want 404", err)
	}
}

func TestCounselorIsSchoolScoped(t *testing.T) {
	client := testkit.New(t)
	_, _, _, counselorA := counselingFixtures(t, client, "7")
	_, ctxB, studentB, _ := counselingFixtures(t, client, "8")

	if _, err := wellbeing.CreateCase(ctxB, wellbeing.CaseInput{StudentID: studentB.ID, CounselorID: &counselorA.ID}); !isStatus(err, 404) {
		t.Fatalf("error = %v, want 404", err)
	}
}

func TestAddSession(t *testing.T) {
	client := testkit.New(t)
	_, ctx, student, counselor := counselingFixtures(t, client, "7")
	row, err := wellbeing.CreateCase(ctx, wellbeing.CaseInput{StudentID: student.ID})
	if err != nil {
		t.Fatal(err)
	}

	session, err := wellbeing.AddSession(ctx, row.ID, wellbeing.SessionInput{CounselorID: &counselor.ID, Notes: "  Sesi awal  "})
	if err != nil {
		t.Fatal(err)
	}

	if session.Status != wellbeingmodels.SessionScheduled || session.Notes == nil || *session.Notes != "Sesi awal" {
		t.Fatalf("session = %+v, want a scheduled session with trimmed notes", session)
	}
}

func TestCompleteSession(t *testing.T) {
	client := testkit.New(t)
	_, ctx, student, _ := counselingFixtures(t, client, "7")
	row, err := wellbeing.CreateCase(ctx, wellbeing.CaseInput{StudentID: student.ID})
	if err != nil {
		t.Fatal(err)
	}
	session, err := wellbeing.AddSession(ctx, row.ID, wellbeing.SessionInput{})
	if err != nil {
		t.Fatal(err)
	}

	completed, err := wellbeing.CompleteSession(ctx, session.ID, "  Hasil sesi  ")
	if err != nil {
		t.Fatal(err)
	}
	if completed.Status != wellbeingmodels.SessionCompleted || completed.HeldAt == nil {
		t.Fatalf("session = %+v, want completed with a time", completed)
	}
	if completed.Notes == nil || *completed.Notes != "Hasil sesi" {
		t.Fatalf("notes = %v, want the trimmed notes", completed.Notes)
	}

	if _, err := wellbeing.CompleteSession(ctx, session.ID, "lagi"); !isStatus(err, 422) {
		t.Fatalf("second complete error = %v, want 422", err)
	}
}

func TestSessionValidates(t *testing.T) {
	client := testkit.New(t)
	_, ctx, student, _ := counselingFixtures(t, client, "7")
	row, err := wellbeing.CreateCase(ctx, wellbeing.CaseInput{StudentID: student.ID})
	if err != nil {
		t.Fatal(err)
	}
	long := make([]byte, 5001)
	for i := range long {
		long[i] = 'a'
	}

	if _, err := wellbeing.AddSession(ctx, row.ID, wellbeing.SessionInput{Notes: string(long)}); !isStatus(err, 422) {
		t.Fatalf("error = %v, want 422", err)
	}
}

func TestSessionIsSchoolScoped(t *testing.T) {
	client := testkit.New(t)
	_, ctxA, studentA, _ := counselingFixtures(t, client, "7")
	_, ctxB, _, _ := counselingFixtures(t, client, "8")

	row, err := wellbeing.CreateCase(ctxA, wellbeing.CaseInput{StudentID: studentA.ID})
	if err != nil {
		t.Fatal(err)
	}
	session, err := wellbeing.AddSession(ctxA, row.ID, wellbeing.SessionInput{})
	if err != nil {
		t.Fatal(err)
	}

	if _, err := wellbeing.CompleteSession(ctxB, session.ID, "x"); !isStatus(err, 404) {
		t.Fatalf("error = %v, want 404", err)
	}
}

func TestCaseSessions(t *testing.T) {
	client := testkit.New(t)
	_, ctx, student, _ := counselingFixtures(t, client, "7")
	first, err := wellbeing.CreateCase(ctx, wellbeing.CaseInput{StudentID: student.ID})
	if err != nil {
		t.Fatal(err)
	}
	second, err := wellbeing.CreateCase(ctx, wellbeing.CaseInput{StudentID: student.ID})
	if err != nil {
		t.Fatal(err)
	}

	for range 2 {
		if _, err := wellbeing.AddSession(ctx, first.ID, wellbeing.SessionInput{}); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := wellbeing.AddSession(ctx, second.ID, wellbeing.SessionInput{}); err != nil {
		t.Fatal(err)
	}

	sessions, err := wellbeing.CaseSessions(ctx, first.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(sessions) != 2 {
		t.Fatalf("sessions = %d, want only the first case's two sessions", len(sessions))
	}
}

func TestCloseCase(t *testing.T) {
	client := testkit.New(t)
	_, ctx, student, _ := counselingFixtures(t, client, "7")
	row, err := wellbeing.CreateCase(ctx, wellbeing.CaseInput{StudentID: student.ID})
	if err != nil {
		t.Fatal(err)
	}

	closed, err := wellbeing.CloseCase(ctx, row.ID, "  Selesai  ")
	if err != nil {
		t.Fatal(err)
	}
	if closed.Status != wellbeingmodels.CounselingStatusClosed || closed.ClosedOn == nil {
		t.Fatalf("case = %+v, want closed with a date", closed)
	}
	if closed.Summary == nil || *closed.Summary != "Selesai" {
		t.Fatalf("summary = %v, want the closing summary", closed.Summary)
	}

	if _, err := wellbeing.CloseCase(ctx, row.ID, ""); !isStatus(err, 422) {
		t.Fatalf("second close error = %v, want 422", err)
	}
}

func TestViewCounselingPolicy(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	other := client.Create(platformfactories.School)
	ctx := permissionContext(t, client, school, wellbeing.PermissionCounselingView)

	if allowed, err := auth.Can(ctx, policies.ViewCounseling(&school)); err != nil || !allowed {
		t.Fatalf("Can() = (%v, %v), want (true, nil)", allowed, err)
	}
	if allowed, err := auth.Can(ctx, policies.ViewCounseling(&other)); err != nil || allowed {
		t.Fatalf("Can() for another school = (%v, %v), want (false, nil)", allowed, err)
	}
}

func TestManageCounselingPolicy(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := permissionContext(t, client, school, wellbeing.PermissionCounselingManage)

	if allowed, err := auth.Can(ctx, policies.ManageCounseling(&school)); err != nil || !allowed {
		t.Fatalf("Can() = (%v, %v), want (true, nil)", allowed, err)
	}
}

func counselingFixtures(t *testing.T, client *laraveltest.Client, gradeCode string) (platformmodels.School, context.Context, peoplemodels.Student, peoplemodels.Teacher) {
	t.Helper()

	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)

	student, err := people.CreateStudent(ctx, people.StudentInput{
		NIS: "2026" + gradeCode, Name: "Siswa " + gradeCode, Gender: peoplemodels.GenderMale, DateOfBirth: mustDate(t, "2012-05-01"),
	})
	if err != nil {
		t.Fatal(err)
	}
	counselor, err := people.CreateTeacher(ctx, people.TeacherInput{
		EmployeeNumber: "G-" + gradeCode, Name: "Konselor " + gradeCode, Gender: peoplemodels.GenderFemale,
	})
	if err != nil {
		t.Fatal(err)
	}

	return school, ctx, *student, *counselor
}

func permissionContext(t *testing.T, client *laraveltest.Client, school platformmodels.School, key string) context.Context {
	t.Helper()

	user := client.Create(corefactories.User)
	permission := client.Create(identityfactories.Permission, func(permission *identitymodels.Permission) {
		permission.Key = key
	})
	role := client.Create(identityfactories.Role.For("school", school))
	client.Create(identityfactories.RolePermission.For("role", role).For("permission", permission))
	membership := client.Create(identityfactories.SchoolMembership.For("school", school).For("user", user))
	membership.RoleID = &role.ID

	return auth.WithUser(identity.WithMembership(platform.WithSchool(client.Context(), &school), &membership), &user)
}

func mustDate(t *testing.T, value string) date.Date {
	t.Helper()

	parsed, err := date.Parse(value)
	if err != nil {
		t.Fatal(err)
	}

	return parsed
}

func isStatus(err error, status int) bool {
	var webErr *web.Error
	if !errors.As(err, &webErr) {
		return false
	}

	return webErr.Status == status
}
