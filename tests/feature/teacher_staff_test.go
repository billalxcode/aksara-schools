package feature_test

import (
	"context"
	"net/url"
	"testing"

	"go.laravel.com/model"

	"app/modules/people"
	peoplemodels "app/modules/people/models"
	"app/modules/platform"
	testkit "app/tests"
)

func TestPeoplePagesRequireAuth(t *testing.T) {
	client := testkit.New(t)
	newTenant(t, client, "demo.example.com")

	for _, path := range []string{"/school/teachers", "/school/staff"} {
		client.WithoutRedirects().
			Get("https://demo.example.com" + path).
			AssertRedirect("/login")
	}
}

func TestTeacherIndexRenders(t *testing.T) {
	client := testkit.New(t)
	tenant := newTenant(t, client, "demo.example.com")

	client.ActingAs(&tenant.user).
		Get("https://demo.example.com/school/teachers").
		AssertOK().
		AssertInertia("School/Admin/People/Teachers/Index").
		AssertProp("pagination.total", 0)
}

func TestTeacherCanBeCreated(t *testing.T) {
	client := testkit.New(t)
	tenant := newTenant(t, client, "demo.example.com")

	client.ActingAs(&tenant.user).
		Post("https://demo.example.com/school/teachers", url.Values{
			"name":            {"Budi Guru"},
			"employee_number": {"198001"},
			"gender":          {"male"},
			"employment_type": {"permanent"},
		}).
		AssertOK().
		AssertInertia("School/Admin/People/Teachers/Index").
		AssertProp("pagination.total", 1)
}

func TestTeacherNIPIsUniquePerSchool(t *testing.T) {
	client := testkit.New(t)
	tenant := newTenant(t, client, "demo.example.com")

	form := url.Values{
		"name": {"Budi"}, "employee_number": {"198001"}, "gender": {"male"}, "employment_type": {"permanent"},
	}
	client.ActingAs(&tenant.user).Post("https://demo.example.com/school/teachers", form).AssertOK()
	client.ActingAs(&tenant.user).WithoutRedirects().Post("https://demo.example.com/school/teachers", form).AssertStatus(302)
}

func TestTeacherCanBeUpdatedAndArchived(t *testing.T) {
	client := testkit.New(t)
	tenant := newTenant(t, client, "demo.example.com")
	teacher := teacherForFeature(t, client, tenant)

	client.ActingAs(&tenant.user).WithoutRedirects().
		WithHeader("Referer", "https://demo.example.com/school/teachers").
		Put("https://demo.example.com/school/teachers/"+itoa(teacher.ID), url.Values{
			"name": {"Budi Baru"}, "employee_number": {"198001"}, "gender": {"male"}, "employment_type": {"permanent"},
		}).
		AssertStatus(302)

	updated, err := model.Query[peoplemodels.Teacher]().WhereEq("id", teacher.ID).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if updated.Name != "Budi Baru" {
		t.Fatalf("name = %q, want Budi Baru", updated.Name)
	}

	client.ActingAs(&tenant.user).
		Post("https://demo.example.com/school/teachers/"+itoa(teacher.ID)+"/archive", nil).
		AssertOK()

	archived, err := model.Query[peoplemodels.Teacher]().WhereEq("id", teacher.ID).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if archived.EmploymentStatus != peoplemodels.EmploymentStatusArchived || archived.ArchivedAt == nil {
		t.Fatalf("teacher = %+v, want archived with a date", archived)
	}
}

func TestStaffIndexAndCreate(t *testing.T) {
	client := testkit.New(t)
	tenant := newTenant(t, client, "demo.example.com")

	client.ActingAs(&tenant.user).
		Get("https://demo.example.com/school/staff").
		AssertOK().
		AssertInertia("School/Admin/People/Staff/Index").
		AssertProp("pagination.total", 0)

	client.ActingAs(&tenant.user).
		Post("https://demo.example.com/school/staff", url.Values{
			"name":            {"Siti Staff"},
			"employee_number": {"S-001"},
			"gender":          {"female"},
			"position":        {"Bendahara"},
			"employment_type": {"contract"},
		}).
		AssertOK().
		AssertInertia("School/Admin/People/Staff/Index").
		AssertProp("pagination.total", 1)
}

func TestStaffCanBeUpdatedAndArchived(t *testing.T) {
	client := testkit.New(t)
	tenant := newTenant(t, client, "demo.example.com")
	member := staffForFeature(t, client, tenant)

	client.ActingAs(&tenant.user).WithoutRedirects().
		WithHeader("Referer", "https://demo.example.com/school/staff").
		Put("https://demo.example.com/school/staff/"+itoa(member.ID), url.Values{
			"name": {"Siti Baru"}, "employee_number": {"S-001"}, "gender": {"female"}, "position": {"Kepala TU"}, "employment_type": {"permanent"},
		}).
		AssertStatus(302)

	updated, err := model.Query[peoplemodels.Staff]().WhereEq("id", member.ID).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if updated.Name != "Siti Baru" || updated.Position != "Kepala TU" {
		t.Fatalf("staff = %+v, want the updated fields", updated)
	}

	client.ActingAs(&tenant.user).
		Post("https://demo.example.com/school/staff/"+itoa(member.ID)+"/archive", nil).
		AssertOK()

	archived, err := model.Query[peoplemodels.Staff]().WhereEq("id", member.ID).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if archived.EmploymentStatus != peoplemodels.EmploymentStatusArchived {
		t.Fatalf("staff = %+v, want archived", archived)
	}
}

func TestPeopleAreTenantIsolated(t *testing.T) {
	client := testkit.New(t)
	first := newTenant(t, client, "satu.example.com")
	newTenant(t, client, "dua.example.com")
	teacher := teacherForFeature(t, client, first)

	// The second tenant's host rejects a non-member before the handler.
	client.ActingAs(&first.user).
		Post("https://dua.example.com/school/teachers/"+itoa(teacher.ID)+"/archive", nil).
		AssertForbidden()
}

func teacherForFeature(t *testing.T, client interface {
	Context() context.Context
}, tenantRow tenant) peoplemodels.Teacher {
	t.Helper()

	ctx := platform.WithSchool(client.Context(), &tenantRow.school)
	teacher, err := people.CreateTeacher(ctx, people.TeacherInput{
		EmployeeNumber: "198001",
		Name:           "Budi",
		Gender:         peoplemodels.GenderMale,
	})
	if err != nil {
		t.Fatal(err)
	}

	return *teacher
}

func staffForFeature(t *testing.T, client interface {
	Context() context.Context
}, tenantRow tenant) peoplemodels.Staff {
	t.Helper()

	ctx := platform.WithSchool(client.Context(), &tenantRow.school)
	member, err := people.CreateStaff(ctx, people.StaffInput{
		EmployeeNumber: "S-001",
		Name:           "Siti",
		Gender:         peoplemodels.GenderFemale,
		Position:       "Bendahara",
	})
	if err != nil {
		t.Fatal(err)
	}

	return *member
}
