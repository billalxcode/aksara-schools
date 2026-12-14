package feature_test

import (
	"context"
	"net/url"
	"testing"

	"go.laravel.com/date"
	"go.laravel.com/model"

	"app/modules/people"
	peoplemodels "app/modules/people/models"
	"app/modules/platform"
	testkit "app/tests"
)

func TestStudentPagesRequireAuth(t *testing.T) {
	client := testkit.New(t)
	newTenant(t, client, "demo.example.com")

	client.WithoutRedirects().
		Get("https://demo.example.com/school/students").
		AssertRedirect("/login")
}

func TestStudentIndexRenders(t *testing.T) {
	client := testkit.New(t)
	tenant := newTenant(t, client, "demo.example.com")

	client.ActingAs(&tenant.user).
		Get("https://demo.example.com/school/students").
		AssertOK().
		AssertInertia("School/Admin/Students/Index").
		AssertProp("pagination.total", 0)
}

func TestStudentCanBeCreated(t *testing.T) {
	client := testkit.New(t)
	tenant := newTenant(t, client, "demo.example.com")

	client.ActingAs(&tenant.user).
		Post("https://demo.example.com/school/students", url.Values{
			"name":          {"Budi Santoso"},
			"nis":           {"2026001"},
			"gender":        {"male"},
			"date_of_birth": {"2012-05-01"},
		}).
		AssertOK().
		AssertInertia("School/Admin/Students/Show").
		AssertProp("student.name", "Budi Santoso")

	client.ActingAs(&tenant.user).
		Get("https://demo.example.com/school/students").
		AssertProp("pagination.total", 1)
}

func TestStudentNISIsUniquePerSchool(t *testing.T) {
	client := testkit.New(t)
	tenant := newTenant(t, client, "demo.example.com")
	other := newTenant(t, client, "lain.example.com")

	client.ActingAs(&tenant.user).
		Post("https://demo.example.com/school/students", url.Values{
			"name": {"Budi"}, "nis": {"2026001"}, "gender": {"male"}, "date_of_birth": {"2012-05-01"},
		}).AssertOK()

	client.ActingAs(&tenant.user).WithoutRedirects().
		Post("https://demo.example.com/school/students", url.Values{
			"name": {"Budi Lain"}, "nis": {"2026001"}, "gender": {"male"}, "date_of_birth": {"2012-06-01"},
		}).AssertStatus(302)

	// The same NIS is allowed in another school.
	client.ActingAs(&other.user).
		Post("https://lain.example.com/school/students", url.Values{
			"name": {"Siti"}, "nis": {"2026001"}, "gender": {"female"}, "date_of_birth": {"2012-07-01"},
		}).AssertOK()
}

func TestStudentCanBeUpdated(t *testing.T) {
	client := testkit.New(t)
	tenant := newTenant(t, client, "demo.example.com")
	student := studentForFeature(t, client, tenant)

	client.ActingAs(&tenant.user).WithoutRedirects().
		WithHeader("Referer", "https://demo.example.com/school/students").
		Put("https://demo.example.com/school/students/"+itoa(student.ID), url.Values{
			"name": {"Budi Baru"}, "nis": {"2026001"}, "gender": {"male"}, "date_of_birth": {"2012-05-01"},
		}).
		AssertStatus(302)

	updated, err := model.Query[peoplemodels.Student]().WhereEq("id", student.ID).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if updated.Name != "Budi Baru" {
		t.Fatalf("name = %q, want Budi Baru", updated.Name)
	}
}

func TestStudentCanBeArchived(t *testing.T) {
	client := testkit.New(t)
	tenant := newTenant(t, client, "demo.example.com")
	student := studentForFeature(t, client, tenant)

	client.ActingAs(&tenant.user).
		Post("https://demo.example.com/school/students/"+itoa(student.ID)+"/archive", nil).
		AssertOK()

	archived, err := model.Query[peoplemodels.Student]().WhereEq("id", student.ID).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if archived.Status != peoplemodels.StudentStatusArchived || archived.ArchivedAt == nil {
		t.Fatalf("student = %+v, want archived with a date", archived)
	}
}

func TestStudentIsSchoolScoped(t *testing.T) {
	client := testkit.New(t)
	tenantA := newTenant(t, client, "satu.example.com")
	newTenant(t, client, "dua.example.com")
	student := studentForFeature(t, client, tenantA)

	// The second tenant's host rejects a non-member before the handler.
	client.ActingAs(&tenantA.user).
		Get("https://dua.example.com/school/students/" + itoa(student.ID)).
		AssertForbidden()
}

func studentForFeature(t *testing.T, client interface {
	Context() context.Context
}, tenantRow tenant) peoplemodels.Student {
	t.Helper()

	ctx := platform.WithSchool(client.Context(), &tenantRow.school)
	student, err := people.CreateStudent(ctx, people.StudentInput{
		NIS:         "2026001",
		Name:        "Budi",
		Gender:      peoplemodels.GenderMale,
		DateOfBirth: featureDate(t, "2012-05-01"),
	})
	if err != nil {
		t.Fatal(err)
	}

	return *student
}

func featureDate(t *testing.T, value string) date.Date {
	t.Helper()

	parsed, err := date.Parse(value)
	if err != nil {
		t.Fatal(err)
	}

	return parsed
}
