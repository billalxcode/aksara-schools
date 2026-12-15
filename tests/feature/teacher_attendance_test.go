package feature_test

import (
	"fmt"
	"net/url"
	"testing"

	"go.laravel.com/model"

	"app/modules/academics"
	"app/modules/platform"
	schedmodels "app/modules/scheduling/models"
	testkit "app/tests"
)

func TestTeacherAttendanceRenders(t *testing.T) {
	client := testkit.New(t)
	tenant := newTenant(t, client, "demo.example.com")
	fixture := newTeacherPortalFixture(t, client, tenant)

	client.ActingAs(&tenant.user).
		Get("https://demo.example.com/teacher/attendance").
		AssertOK().
		AssertInertia("Teacher/Attendance/Index").
		AssertProp("students.0.name", fixture.student.Name)
}

func TestTeacherAttendanceCanBeSaved(t *testing.T) {
	client := testkit.New(t)
	tenant := newTenant(t, client, "demo.example.com")
	fixture := newTeacherPortalFixture(t, client, tenant)

	client.ActingAs(&tenant.user).
		Post("https://demo.example.com/teacher/attendance", url.Values{
			"class_id": {itoa(fixture.class.ID)},
			"date":     {"2026-08-03"},
			"note":     {"Semua hadir"},
			fmt.Sprintf("statuses[%d]", fixture.student.ID): {"present"},
		}).
		AssertOK()

	ctx := platform.WithSchool(client.Context(), &tenant.school)
	record, err := model.Query[schedmodels.AttendanceRecord]().WhereEq("student_id", fixture.student.ID).First(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if record.Status != schedmodels.AttendancePresent {
		t.Fatalf("status = %q, want present", record.Status)
	}
}

func TestTeacherAttendanceRejectsClassNotTaught(t *testing.T) {
	client := testkit.New(t)
	tenant := newTenant(t, client, "demo.example.com")
	fixture := newTeacherPortalFixture(t, client, tenant)
	ctx := platform.WithSchool(client.Context(), &tenant.school)

	other, err := academics.CreateClass(ctx, academics.ClassInput{
		AcademicYearID: fixture.class.AcademicYearID,
		GradeLevelID:   fixture.class.GradeLevelID,
		Section:        "B",
		Code:           "7B",
		Capacity:       32,
	})
	if err != nil {
		t.Fatal(err)
	}

	client.ActingAs(&tenant.user).WithoutRedirects().
		Post("https://demo.example.com/teacher/attendance", url.Values{
			"class_id": {itoa(other.ID)},
			"date":     {"2026-08-03"},
		}).
		AssertStatus(302)
}
