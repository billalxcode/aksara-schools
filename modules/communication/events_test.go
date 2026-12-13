package communication_test

import (
	"context"
	"fmt"
	"testing"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/laraveltest"

	corefactories "app/database/factories"

	"app/modules/communication"
	communicationmodels "app/modules/communication/models"
	"app/modules/identity"
	identityfactories "app/modules/identity/database/factories"
	identitymodels "app/modules/identity/models"
	"app/modules/people"
	peoplemodels "app/modules/people/models"
	"app/modules/platform"
	platformfactories "app/modules/platform/database/factories"
	platformmodels "app/modules/platform/models"
	"app/policies"
	testkit "app/tests"
)

func TestCreateEvent(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)
	now := time.Now().UTC()

	event, err := communication.CreateEvent(ctx, communication.EventInput{
		Title: "  Rapat Orang Tua  ", StartsAt: now, EndsAt: now.Add(time.Hour), Location: "Aula",
	})
	if err != nil {
		t.Fatal(err)
	}
	if event.Title != "Rapat Orang Tua" || event.Status != communicationmodels.EventStatusDraft {
		t.Fatalf("event = %+v, want the trimmed title and draft status", event)
	}

	rows, err := communication.Events(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 1 {
		t.Fatalf("events = %d, want 1", len(rows))
	}
}

func TestCreateEventValidates(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)
	now := time.Now().UTC()
	capacityZero, capacityHuge := 0, 10001

	cases := map[string]communication.EventInput{
		"empty title":   {StartsAt: now, EndsAt: now.Add(time.Hour)},
		"zero time":     {Title: "Rapat"},
		"inverted time": {Title: "Rapat", StartsAt: now, EndsAt: now.Add(-time.Hour)},
		"zero capacity": {Title: "Rapat", StartsAt: now, EndsAt: now.Add(time.Hour), Capacity: &capacityZero},
		"huge capacity": {Title: "Rapat", StartsAt: now, EndsAt: now.Add(time.Hour), Capacity: &capacityHuge},
	}

	for name, in := range cases {
		t.Run(name, func(t *testing.T) {
			if _, err := communication.CreateEvent(ctx, in); !isStatus(err, 422) {
				t.Fatalf("error = %v, want 422", err)
			}
		})
	}
}

func TestPublishEvent(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)
	event := eventIn(t, ctx)

	published, err := communication.PublishEvent(ctx, event.ID)
	if err != nil {
		t.Fatal(err)
	}
	if published.Status != communicationmodels.EventStatusPublished {
		t.Fatalf("status = %q, want published", published.Status)
	}

	if _, err := communication.PublishEvent(ctx, event.ID); !isStatus(err, 422) {
		t.Fatalf("second publish error = %v, want 422", err)
	}
}

func TestRegisterEvent(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)
	event := publishedEvent(t, ctx)
	student := eventStudent(t, ctx)

	registration, err := communication.RegisterEvent(ctx, event.ID, communication.AttendeeInput{StudentID: &student.ID}, 2)
	if err != nil {
		t.Fatal(err)
	}
	if registration.TicketCount != 2 || registration.Status != communicationmodels.RegistrationRegistered {
		t.Fatalf("registration = %+v, want two registered tickets", registration)
	}
}

func TestRegisterRequiresPublished(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)
	event := eventIn(t, ctx)
	student := eventStudent(t, ctx)

	if _, err := communication.RegisterEvent(ctx, event.ID, communication.AttendeeInput{StudentID: &student.ID}, 1); !isStatus(err, 422) {
		t.Fatalf("error = %v, want 422", err)
	}
}

func TestRegisterRequiresExactlyOneAttendee(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)
	event := publishedEvent(t, ctx)
	student := eventStudent(t, ctx)
	teacher := eventTeacher(t, ctx)

	if _, err := communication.RegisterEvent(ctx, event.ID, communication.AttendeeInput{}, 1); !isStatus(err, 422) {
		t.Fatalf("none error = %v, want 422", err)
	}
	if _, err := communication.RegisterEvent(ctx, event.ID, communication.AttendeeInput{StudentID: &student.ID, TeacherID: &teacher.ID}, 1); !isStatus(err, 422) {
		t.Fatalf("two error = %v, want 422", err)
	}
}

func TestRegisterAttendeeIsSchoolScoped(t *testing.T) {
	client := testkit.New(t)
	schoolA := client.Create(platformfactories.School)
	schoolB := client.Create(platformfactories.School)
	ctxA := platform.WithSchool(client.Context(), &schoolA)
	ctxB := platform.WithSchool(client.Context(), &schoolB)
	event := publishedEvent(t, ctxA)
	studentA := eventStudent(t, ctxA)

	if _, err := communication.RegisterEvent(ctxB, event.ID, communication.AttendeeInput{StudentID: &studentA.ID}, 1); !isStatus(err, 404) {
		t.Fatalf("error = %v, want 404", err)
	}
}

func TestRegisterCapacity(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)
	capacity := 1
	now := time.Now().UTC()
	event, err := communication.CreateEvent(ctx, communication.EventInput{Title: "Rapat", StartsAt: now, EndsAt: now.Add(time.Hour), Capacity: &capacity})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := communication.PublishEvent(ctx, event.ID); err != nil {
		t.Fatal(err)
	}

	first := eventStudent(t, ctx)
	second := eventStudent(t, ctx)
	if _, err := communication.RegisterEvent(ctx, event.ID, communication.AttendeeInput{StudentID: &first.ID}, 1); err != nil {
		t.Fatal(err)
	}
	if _, err := communication.RegisterEvent(ctx, event.ID, communication.AttendeeInput{StudentID: &second.ID}, 1); !isStatus(err, 422) {
		t.Fatalf("error = %v, want 422 when the event is full", err)
	}
}

func TestRegisterDuplicate(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)
	event := publishedEvent(t, ctx)
	student := eventStudent(t, ctx)

	if _, err := communication.RegisterEvent(ctx, event.ID, communication.AttendeeInput{StudentID: &student.ID}, 1); err != nil {
		t.Fatal(err)
	}
	if _, err := communication.RegisterEvent(ctx, event.ID, communication.AttendeeInput{StudentID: &student.ID}, 1); !isStatus(err, 422) {
		t.Fatalf("error = %v, want 422", err)
	}
}

func TestRegisterValidatesTickets(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)
	event := publishedEvent(t, ctx)
	student := eventStudent(t, ctx)

	for _, count := range []int{0, 11} {
		if _, err := communication.RegisterEvent(ctx, event.ID, communication.AttendeeInput{StudentID: &student.ID}, count); !isStatus(err, 422) {
			t.Errorf("tickets %d error = %v, want 422", count, err)
		}
	}
}

func TestCancelRegistration(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)
	event := publishedEvent(t, ctx)
	student := eventStudent(t, ctx)

	registration, err := communication.RegisterEvent(ctx, event.ID, communication.AttendeeInput{StudentID: &student.ID}, 1)
	if err != nil {
		t.Fatal(err)
	}

	cancelled, err := communication.CancelRegistration(ctx, registration.ID)
	if err != nil {
		t.Fatal(err)
	}
	if cancelled.Status != communicationmodels.RegistrationCancelled {
		t.Fatalf("status = %q, want cancelled", cancelled.Status)
	}

	if _, err := communication.CancelRegistration(ctx, registration.ID); !isStatus(err, 422) {
		t.Fatalf("second cancel error = %v, want 422", err)
	}
}

func TestMarkAttended(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)
	event := publishedEvent(t, ctx)
	student := eventStudent(t, ctx)

	registration, err := communication.RegisterEvent(ctx, event.ID, communication.AttendeeInput{StudentID: &student.ID}, 1)
	if err != nil {
		t.Fatal(err)
	}

	attended, err := communication.MarkAttended(ctx, registration.ID)
	if err != nil {
		t.Fatal(err)
	}
	if attended.Status != communicationmodels.RegistrationAttended {
		t.Fatalf("status = %q, want attended", attended.Status)
	}

	if _, err := communication.MarkAttended(ctx, registration.ID); !isStatus(err, 422) {
		t.Fatalf("second mark error = %v, want 422", err)
	}
}

func TestEventsAreSchoolScoped(t *testing.T) {
	client := testkit.New(t)
	schoolA := client.Create(platformfactories.School)
	schoolB := client.Create(platformfactories.School)
	ctxA := platform.WithSchool(client.Context(), &schoolA)
	ctxB := platform.WithSchool(client.Context(), &schoolB)
	event := publishedEvent(t, ctxA)
	studentA := eventStudent(t, ctxA)
	registration, err := communication.RegisterEvent(ctxA, event.ID, communication.AttendeeInput{StudentID: &studentA.ID}, 1)
	if err != nil {
		t.Fatal(err)
	}

	rows, err := communication.Events(ctxB)
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 0 {
		t.Fatalf("events = %+v, want none for school B", rows)
	}

	if _, err := communication.CancelRegistration(ctxB, registration.ID); !isStatus(err, 404) {
		t.Fatalf("cross-school cancel error = %v, want 404", err)
	}
}

func TestEventRegistrations(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)
	event := publishedEvent(t, ctx)
	otherEvent := publishedEvent(t, ctx)

	student := eventStudent(t, ctx)
	if _, err := communication.RegisterEvent(ctx, event.ID, communication.AttendeeInput{StudentID: &student.ID}, 1); err != nil {
		t.Fatal(err)
	}
	teacher := eventTeacher(t, ctx)
	if _, err := communication.RegisterEvent(ctx, event.ID, communication.AttendeeInput{TeacherID: &teacher.ID}, 1); err != nil {
		t.Fatal(err)
	}
	staff := eventStaff(t, ctx)
	if _, err := communication.RegisterEvent(ctx, otherEvent.ID, communication.AttendeeInput{StaffID: &staff.ID}, 1); err != nil {
		t.Fatal(err)
	}

	rows, err := communication.EventRegistrations(ctx, event.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 2 {
		t.Fatalf("rows = %d, want 2", len(rows))
	}
}

func TestViewEventsPolicy(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	other := client.Create(platformfactories.School)
	ctx := eventPermissionContext(t, client, school, communication.PermissionEventsView)

	if allowed, err := auth.Can(ctx, policies.ViewEvents(&school)); err != nil || !allowed {
		t.Fatalf("Can() = (%v, %v), want (true, nil)", allowed, err)
	}
	if allowed, err := auth.Can(ctx, policies.ViewEvents(&other)); err != nil || allowed {
		t.Fatalf("Can() for another school = (%v, %v), want (false, nil)", allowed, err)
	}
}

func TestManageEventsPolicy(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := eventPermissionContext(t, client, school, communication.PermissionEventsManage)

	if allowed, err := auth.Can(ctx, policies.ManageEvents(&school)); err != nil || !allowed {
		t.Fatalf("Can() = (%v, %v), want (true, nil)", allowed, err)
	}
}

var eventPersonSeq int

func eventStudent(t *testing.T, ctx context.Context) peoplemodels.Student {
	t.Helper()

	eventPersonSeq++
	student, err := people.CreateStudent(ctx, people.StudentInput{
		NIS: fmt.Sprintf("E%04d", eventPersonSeq), Name: "Siswa", Gender: peoplemodels.GenderMale,
		DateOfBirth: date.Of(time.Now().UTC().AddDate(-12, 0, 0)),
	})
	if err != nil {
		t.Fatal(err)
	}

	return *student
}

func eventTeacher(t *testing.T, ctx context.Context) peoplemodels.Teacher {
	t.Helper()

	eventPersonSeq++
	teacher, err := people.CreateTeacher(ctx, people.TeacherInput{
		EmployeeNumber: fmt.Sprintf("G%04d", eventPersonSeq), Name: "Guru", Gender: peoplemodels.GenderFemale,
	})
	if err != nil {
		t.Fatal(err)
	}

	return *teacher
}

func eventStaff(t *testing.T, ctx context.Context) peoplemodels.Staff {
	t.Helper()

	eventPersonSeq++
	staff, err := people.CreateStaff(ctx, people.StaffInput{
		EmployeeNumber: fmt.Sprintf("S%04d", eventPersonSeq), Name: "Staff", Gender: peoplemodels.GenderFemale, Position: "Tata Usaha",
	})
	if err != nil {
		t.Fatal(err)
	}

	return *staff
}

func eventIn(t *testing.T, ctx context.Context) communicationmodels.SchoolEvent {
	t.Helper()

	now := time.Now().UTC()
	event, err := communication.CreateEvent(ctx, communication.EventInput{Title: "Rapat", StartsAt: now, EndsAt: now.Add(time.Hour)})
	if err != nil {
		t.Fatal(err)
	}

	return *event
}

func publishedEvent(t *testing.T, ctx context.Context) communicationmodels.SchoolEvent {
	t.Helper()

	event := eventIn(t, ctx)
	if _, err := communication.PublishEvent(ctx, event.ID); err != nil {
		t.Fatal(err)
	}

	return event
}

func eventPermissionContext(t *testing.T, client *laraveltest.Client, school platformmodels.School, key string) context.Context {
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
