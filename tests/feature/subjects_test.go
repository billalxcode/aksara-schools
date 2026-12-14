package feature_test

import (
	"net/url"
	"testing"

	testkit "app/tests"
)

func TestSubjectPagesRequireAuth(t *testing.T) {
	client := testkit.New(t)
	newTenant(t, client, "demo.example.com")

	client.WithoutRedirects().
		Get("https://demo.example.com/school/subjects").
		AssertRedirect("/login")
}

func TestSubjectIndexRenders(t *testing.T) {
	client := testkit.New(t)
	tenant := newTenant(t, client, "demo.example.com")

	client.ActingAs(&tenant.user).
		Get("https://demo.example.com/school/subjects").
		AssertOK().
		AssertInertia("School/Admin/Academics/Subjects/Index").
		AssertProp("stats.total", 0)
}

func TestSubjectCanBeCreated(t *testing.T) {
	client := testkit.New(t)
	tenant := newTenant(t, client, "demo.example.com")
	_, grade := classFixtures(t, client, tenant)

	client.ActingAs(&tenant.user).
		Post("https://demo.example.com/school/subjects", url.Values{
			"code":              {"MTK-7"},
			"name":              {"Matematika"},
			"type":              {"core"},
			"weekly_periods":    {"4"},
			"grade_level_ids[]": {itoa(grade.ID)},
		}).
		AssertOK().
		AssertInertia("School/Admin/Academics/Subjects/Index").
		AssertProp("stats.total", 1)
}

func TestSubjectRequiresGradeScope(t *testing.T) {
	client := testkit.New(t)
	tenant := newTenant(t, client, "demo.example.com")

	client.ActingAs(&tenant.user).WithoutRedirects().
		Post("https://demo.example.com/school/subjects", url.Values{
			"code":           {"MTK-7"},
			"name":           {"Matematika"},
			"type":           {"core"},
			"weekly_periods": {"4"},
		}).
		AssertStatus(302)
}

func TestSubjectCodeIsUnique(t *testing.T) {
	client := testkit.New(t)
	tenant := newTenant(t, client, "demo.example.com")
	_, grade := classFixtures(t, client, tenant)

	form := url.Values{
		"code":              {"MTK-7"},
		"name":              {"Matematika"},
		"type":              {"core"},
		"weekly_periods":    {"4"},
		"grade_level_ids[]": {itoa(grade.ID)},
	}
	client.ActingAs(&tenant.user).Post("https://demo.example.com/school/subjects", form).AssertOK()
	client.ActingAs(&tenant.user).WithoutRedirects().Post("https://demo.example.com/school/subjects", form).AssertStatus(302)
}
