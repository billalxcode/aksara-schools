package feature_test

import (
	"net/url"
	"strconv"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/model"

	identitymodels "app/modules/identity/models"
	testkit "app/tests"
)

func TestMemberSeesSchool(t *testing.T) {
	client := testkit.New(t)
	tenant := newTenant(t, client, "demo.example.com")

	client.ActingAs(&tenant.user).
		Get("https://demo.example.com/account/school").
		AssertOK().
		AssertProp("school.name", tenant.school.Name).
		AssertProp("membership.school_id", tenant.school.ID)
}

func TestUserCannotEnterOtherSchool(t *testing.T) {
	client := testkit.New(t)
	member := newTenant(t, client, "satu.example.com")
	newTenant(t, client, "dua.example.com")

	client.ActingAs(&member.user).
		Get("https://dua.example.com/account/school").
		AssertForbidden()
}

func TestSameUserCannotJoinTwoSchools(t *testing.T) {
	client := testkit.New(t)
	member := newTenant(t, client, "satu.example.com")
	other := newTenant(t, client, "dua.example.com")

	second := identitymodels.SchoolMembership{
		SchoolID: other.school.ID,
		UserID:   member.user.ID,
		Status:   identitymodels.MembershipStatusActive,
	}

	if err := model.Create(client.Context(), &second); !db.IsUniqueViolation(err) {
		t.Fatalf("joining a second school error = %v, want a unique violation", err)
	}
}

func TestQueryParameterCannotChangeTenant(t *testing.T) {
	client := testkit.New(t)
	tenant := newTenant(t, client, "satu.example.com")
	other := newTenant(t, client, "dua.example.com")

	client.ActingAs(&tenant.user).
		Get("https://satu.example.com/account/school?school_id="+itoa(other.school.ID)).
		AssertOK().
		AssertProp("school.name", tenant.school.Name)
}

func TestBodySchoolIDIgnored(t *testing.T) {
	client := testkit.New(t)
	newTenant(t, client, "demo.example.com")
	other := newTenant(t, client, "dua.example.com")

	client.Post("https://demo.example.com/account/school", url.Values{
		"school_id": {itoa(other.school.ID)},
	}).AssertStatus(405)
}

func TestNoContextLeakBetweenRequests(t *testing.T) {
	client := testkit.New(t)
	first := newTenant(t, client, "satu.example.com")
	second := newTenant(t, client, "dua.example.com")

	client.ActingAs(&first.user).
		Get("https://satu.example.com/account/school").
		AssertOK().
		AssertProp("school.name", first.school.Name)

	client.ActingAs(&second.user).
		Get("https://dua.example.com/account/school").
		AssertOK().
		AssertProp("school.name", second.school.Name)
}

func itoa(id int64) string {
	return strconv.FormatInt(id, 10)
}
