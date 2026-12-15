package feature_test

import (
	"testing"

	testkit "app/tests"
)

func TestTeacherClassesRenders(t *testing.T) {
	client := testkit.New(t)
	tenant := newTenant(t, client, "demo.example.com")
	fixture := newTeacherPortalFixture(t, client, tenant)

	client.ActingAs(&tenant.user).
		Get("https://demo.example.com/teacher/classes").
		AssertOK().
		AssertInertia("Teacher/Classes/Index").
		AssertProp("stats.classes", 1).
		AssertProp("selected.students.0.name", fixture.student.Name)
}

func TestTeacherClassesRequiresLinkedTeacher(t *testing.T) {
	client := testkit.New(t)
	tenant := newTenant(t, client, "demo.example.com")

	client.ActingAs(&tenant.user).
		Get("https://demo.example.com/teacher/classes").
		AssertForbidden()
}
