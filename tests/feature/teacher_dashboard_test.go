package feature_test

import (
	"testing"

	"app/modules/people"
	peoplemodels "app/modules/people/models"
	"app/modules/platform"
	testkit "app/tests"
)

func TestTeacherDashboardRequiresAuth(t *testing.T) {
	client := testkit.New(t)
	newTenant(t, client, "demo.example.com")

	client.WithoutRedirects().
		Get("https://demo.example.com/teacher").
		AssertRedirect("/login")
}

func TestTeacherDashboardRequiresLinkedTeacher(t *testing.T) {
	client := testkit.New(t)
	tenant := newTenant(t, client, "demo.example.com")

	client.ActingAs(&tenant.user).
		Get("https://demo.example.com/teacher").
		AssertForbidden()
}

func TestTeacherDashboardRenders(t *testing.T) {
	client := testkit.New(t)
	tenant := newTenant(t, client, "demo.example.com")
	ctx := platform.WithSchool(client.Context(), &tenant.school)

	if _, err := people.CreateTeacher(ctx, people.TeacherInput{
		EmployeeNumber: "T-001",
		Name:           "Budi Guru",
		Gender:         peoplemodels.GenderMale,
		UserID:         &tenant.user.ID,
	}); err != nil {
		t.Fatal(err)
	}

	client.ActingAs(&tenant.user).
		Get("https://demo.example.com/teacher").
		AssertOK().
		AssertInertia("Teacher/Dashboard").
		AssertProp("teacher.name", "Budi Guru").
		AssertProp("stats.slots", 0)
}

func TestTeacherDashboardIsTenantIsolated(t *testing.T) {
	client := testkit.New(t)
	first := newTenant(t, client, "satu.example.com")
	newTenant(t, client, "dua.example.com")
	ctx := platform.WithSchool(client.Context(), &first.school)

	if _, err := people.CreateTeacher(ctx, people.TeacherInput{
		EmployeeNumber: "T-001",
		Name:           "Budi Guru",
		Gender:         peoplemodels.GenderMale,
		UserID:         &first.user.ID,
	}); err != nil {
		t.Fatal(err)
	}

	client.ActingAs(&first.user).
		Get("https://dua.example.com/teacher").
		AssertForbidden()
}
