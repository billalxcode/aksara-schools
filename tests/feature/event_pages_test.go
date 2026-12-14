package feature_test

import (
	"net/url"
	"testing"
	"time"

	"go.laravel.com/model"

	"app/modules/communication"
	communicationmodels "app/modules/communication/models"
	"app/modules/people"
	peoplemodels "app/modules/people/models"
	"app/modules/platform"
	testkit "app/tests"
)

func TestEventPageRequiresAuth(t *testing.T) {
	client := testkit.New(t)
	newTenant(t, client, "demo.example.com")

	client.WithoutRedirects().
		Get("https://demo.example.com/school/events").
		AssertRedirect("/login")
}

func TestEventIndexRenders(t *testing.T) {
	client := testkit.New(t)
	tenant := newTenant(t, client, "demo.example.com")

	client.ActingAs(&tenant.user).
		Get("https://demo.example.com/school/events").
		AssertOK().
		AssertInertia("School/Admin/Communication/Events/Index").
		AssertProp("stats.draft", 0)
}

func TestEventCanBeCreatedPublishedAndRegistered(t *testing.T) {
	client := testkit.New(t)
	tenant := newTenant(t, client, "demo.example.com")
	ctx := platform.WithSchool(client.Context(), &tenant.school)

	student, err := people.CreateStudent(ctx, people.StudentInput{
		NIS: "E-001", Name: "Siti", Gender: peoplemodels.GenderFemale, DateOfBirth: featureDate(t, "2012-05-01"),
	})
	if err != nil {
		t.Fatal(err)
	}

	client.ActingAs(&tenant.user).
		Post("https://demo.example.com/school/events", url.Values{
			"title": {"Pekan Seni"}, "starts_at": {"2026-08-01T09:00"}, "ends_at": {"2026-08-01T11:00"}, "location": {"Aula"},
		}).
		AssertOK()

	event, err := model.Query[communicationmodels.SchoolEvent]().WhereEq("school_id", tenant.school.ID).First(ctx)
	if err != nil {
		t.Fatal(err)
	}

	client.ActingAs(&tenant.user).Post("https://demo.example.com/school/events/"+itoa(event.ID)+"/publish", nil).AssertOK()

	client.ActingAs(&tenant.user).
		Post("https://demo.example.com/school/events/"+itoa(event.ID)+"/registrations", url.Values{
			"student_id": {itoa(student.ID)}, "ticket_count": {"2"},
		}).
		AssertOK()

	registration, err := model.Query[communicationmodels.EventRegistration]().WhereEq("event_id", event.ID).First(ctx)
	if err != nil {
		t.Fatal(err)
	}

	client.ActingAs(&tenant.user).
		Post("https://demo.example.com/school/events/registrations/"+itoa(registration.ID)+"/attend", nil).
		AssertOK()

	attended, err := model.Query[communicationmodels.EventRegistration]().WhereEq("id", registration.ID).First(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if attended.Status != communicationmodels.RegistrationAttended {
		t.Fatalf("status = %q, want attended", attended.Status)
	}
}

func TestEventIsTenantIsolated(t *testing.T) {
	client := testkit.New(t)
	first := newTenant(t, client, "satu.example.com")
	newTenant(t, client, "dua.example.com")
	ctx := platform.WithSchool(client.Context(), &first.school)

	event, err := communication.CreateEvent(ctx, communication.EventInput{
		Title: "Rapat", StartsAt: time.Now().UTC(), EndsAt: time.Now().UTC().Add(time.Hour),
	})
	if err != nil {
		t.Fatal(err)
	}

	client.ActingAs(&first.user).
		Post("https://dua.example.com/school/events/"+itoa(event.ID)+"/publish", nil).
		AssertForbidden()
}
