package academics_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/laraveltest"
	"go.laravel.com/web"

	corefactories "app/database/factories"
	appmodels "app/models"
	"app/modules/academics"
	academicsmodels "app/modules/academics/models"
	"app/modules/identity"
	identityfactories "app/modules/identity/database/factories"
	identitymodels "app/modules/identity/models"
	"app/modules/platform"
	platformfactories "app/modules/platform/database/factories"
	platformmodels "app/modules/platform/models"
	"app/policies"
	testkit "app/tests"
)

func TestCreateEvent(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	creator := schoolMember(t, client, school)
	ctx := userContext(client, school, creator)
	start := time.Now().UTC().Add(time.Hour)

	event, err := academics.CreateEvent(ctx, academics.EventInput{
		Title:    "  Rapat Guru  ",
		Type:     "meeting",
		StartsAt: start,
		EndsAt:   start.Add(time.Hour),
	})
	if err != nil {
		t.Fatal(err)
	}

	if event.Title != "Rapat Guru" || event.Type != "meeting" {
		t.Fatalf("event = %+v, want the trimmed title and type", event)
	}
	if event.CreatedBy == nil || *event.CreatedBy != creator.ID {
		t.Fatalf("creator = %v, want %d", event.CreatedBy, creator.ID)
	}
	if event.Visibility != academicsmodels.EventVisibilitySchool {
		t.Fatalf("visibility = %q, want the school default", event.Visibility)
	}
}

func TestSchoolEventVisibleToMember(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	creator := schoolMember(t, client, school)
	member := schoolMember(t, client, school)
	ctx := userContext(client, school, creator)

	event, err := academics.CreateEvent(ctx, academics.EventInput{
		Title: "Rapat", StartsAt: time.Now().UTC(), EndsAt: time.Now().UTC().Add(time.Hour),
	})
	if err != nil {
		t.Fatal(err)
	}

	seen, err := academics.Event(userContext(client, school, member), event.ID)
	if err != nil || seen.ID != event.ID {
		t.Fatalf("member read = (%+v, %v), want the school event", seen, err)
	}
}

func TestPrivateEventHiddenFromMember(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	creator := schoolMember(t, client, school)
	member := schoolMember(t, client, school)
	ctx := userContext(client, school, creator)

	event, err := academics.CreateEvent(ctx, academics.EventInput{
		Title:      "Catatan pribadi",
		StartsAt:   time.Now().UTC(),
		EndsAt:     time.Now().UTC().Add(time.Hour),
		Visibility: academicsmodels.EventVisibilityPrivate,
	})
	if err != nil {
		t.Fatal(err)
	}

	if _, err := academics.Event(userContext(client, school, member), event.ID); !isStatus(err, 404) {
		t.Fatalf("member read error = %v, want 404 for a private event", err)
	}
	if _, err := academics.Event(ctx, event.ID); err != nil {
		t.Fatalf("creator read error = %v, want access", err)
	}
}

func TestUpdateEvent(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	creator := schoolMember(t, client, school)
	ctx := userContext(client, school, creator)
	start := time.Now().UTC()

	event, err := academics.CreateEvent(ctx, academics.EventInput{Title: "Lama", StartsAt: start, EndsAt: start.Add(time.Hour)})
	if err != nil {
		t.Fatal(err)
	}

	updated, err := academics.UpdateEvent(ctx, event.ID, academics.EventInput{
		Title:      "Baru",
		StartsAt:   start.Add(2 * time.Hour),
		EndsAt:     start.Add(3 * time.Hour),
		Visibility: academicsmodels.EventVisibilityPrivate,
	})
	if err != nil {
		t.Fatal(err)
	}

	if updated.Title != "Baru" || updated.Visibility != academicsmodels.EventVisibilityPrivate {
		t.Fatalf("event = %+v, want the updated fields", updated)
	}
}

func TestUpdateEventByOtherMember(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	creator := schoolMember(t, client, school)
	member := schoolMember(t, client, school)
	ctx := userContext(client, school, creator)
	start := time.Now().UTC()

	event, err := academics.CreateEvent(ctx, academics.EventInput{Title: "Rapat", StartsAt: start, EndsAt: start.Add(time.Hour)})
	if err != nil {
		t.Fatal(err)
	}

	_, err = academics.UpdateEvent(userContext(client, school, member), event.ID, academics.EventInput{
		Title: "Diubah", StartsAt: start, EndsAt: start.Add(time.Hour),
	})
	if !isStatus(err, 404) {
		t.Fatalf("error = %v, want 404", err)
	}
}

func TestDeleteEvent(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	creator := schoolMember(t, client, school)
	member := schoolMember(t, client, school)
	ctx := userContext(client, school, creator)
	start := time.Now().UTC()

	event, err := academics.CreateEvent(ctx, academics.EventInput{Title: "Rapat", StartsAt: start, EndsAt: start.Add(time.Hour)})
	if err != nil {
		t.Fatal(err)
	}

	if err := academics.DeleteEvent(userContext(client, school, member), event.ID); !isStatus(err, 404) {
		t.Fatalf("delete by another member = %v, want 404", err)
	}
	if err := academics.DeleteEvent(ctx, event.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := academics.Event(ctx, event.ID); !isStatus(err, 404) {
		t.Fatalf("event still exists: %v", err)
	}
}

func TestEventsRange(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	creator := schoolMember(t, client, school)
	ctx := userContext(client, school, creator)
	base := time.Now().UTC().Truncate(time.Minute)

	for _, offset := range []time.Duration{-48 * time.Hour, 0, 48 * time.Hour} {
		if _, err := academics.CreateEvent(ctx, academics.EventInput{
			Title: "Event", StartsAt: base.Add(offset), EndsAt: base.Add(offset + time.Hour),
		}); err != nil {
			t.Fatal(err)
		}
	}

	from, to := base.Add(-time.Hour), base.Add(time.Hour)
	events, err := academics.Events(ctx, from, to)
	if err != nil {
		t.Fatal(err)
	}
	if len(events) != 1 {
		t.Fatalf("events = %d, want the one in range", len(events))
	}

	all, err := academics.Events(ctx, time.Time{}, time.Time{})
	if err != nil {
		t.Fatal(err)
	}
	if len(all) != 3 {
		t.Fatalf("events = %d, want all in the default range", len(all))
	}
	for i := 1; i < len(all); i++ {
		if all[i].StartsAt.Before(all[i-1].StartsAt) {
			t.Fatal("events are not ordered by start")
		}
	}

	if _, err := academics.Events(ctx, to, from); !isStatus(err, 422) {
		t.Fatalf("inverted range error = %v, want 422", err)
	}
	if _, err := academics.Events(ctx, base, base.AddDate(2, 0, 0)); !isStatus(err, 422) {
		t.Fatalf("oversized range error = %v, want 422", err)
	}
}

func TestEventIsSchoolScoped(t *testing.T) {
	client := testkit.New(t)
	schoolA := client.Create(platformfactories.School)
	schoolB := client.Create(platformfactories.School)
	creator := schoolMember(t, client, schoolA)
	memberB := schoolMember(t, client, schoolB)
	ctxA := userContext(client, schoolA, creator)
	start := time.Now().UTC()

	event, err := academics.CreateEvent(ctxA, academics.EventInput{Title: "Rapat", StartsAt: start, EndsAt: start.Add(time.Hour)})
	if err != nil {
		t.Fatal(err)
	}

	if _, err := academics.Event(userContext(client, schoolB, memberB), event.ID); !isStatus(err, 404) {
		t.Fatalf("error = %v, want 404", err)
	}
}

func TestCreateEventRejectsNonMember(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	outsider := client.Create(corefactories.User)
	start := time.Now().UTC()

	_, err := academics.CreateEvent(userContext(client, school, outsider), academics.EventInput{
		Title: "Rapat", StartsAt: start, EndsAt: start.Add(time.Hour),
	})
	if !isStatus(err, 403) {
		t.Fatalf("error = %v, want 403", err)
	}
}

func TestCreateEventValidates(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	creator := schoolMember(t, client, school)
	ctx := userContext(client, school, creator)
	start := time.Now().UTC()

	valid := academics.EventInput{Title: "Rapat", StartsAt: start, EndsAt: start.Add(time.Hour)}
	cases := map[string]func(*academics.EventInput){
		"empty title":        func(in *academics.EventInput) { in.Title = " " },
		"long title":         func(in *academics.EventInput) { in.Title = string(make([]byte, 151)) },
		"invalid type":       func(in *academics.EventInput) { in.Type = "Rapat Umum" },
		"invalid visibility": func(in *academics.EventInput) { in.Visibility = "public" },
		"end before start":   func(in *academics.EventInput) { in.EndsAt = in.StartsAt.Add(-time.Hour) },
		"zero start":         func(in *academics.EventInput) { in.StartsAt = time.Time{} },
	}

	for name, change := range cases {
		t.Run(name, func(t *testing.T) {
			in := valid
			change(&in)

			if _, err := academics.CreateEvent(ctx, in); !isStatus(err, 422) {
				t.Fatalf("error = %v, want 422", err)
			}
		})
	}
}

func TestManageCalendarPolicy(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	other := client.Create(platformfactories.School)
	ctx := permissionContext(t, client, school, academics.PermissionCalendarManage)

	if allowed, err := auth.Can(ctx, policies.ManageCalendar(&school)); err != nil || !allowed {
		t.Fatalf("Can() = (%v, %v), want (true, nil)", allowed, err)
	}
	if allowed, err := auth.Can(ctx, policies.ManageCalendar(&other)); err != nil || allowed {
		t.Fatalf("Can() for another school = (%v, %v), want (false, nil)", allowed, err)
	}
}

func schoolMember(t *testing.T, client *laraveltest.Client, school platformmodels.School) appmodels.User {
	t.Helper()

	user := client.Create(corefactories.User)
	client.Create(identityfactories.SchoolMembership.For("school", school).For("user", user))

	return user
}

func userContext(client *laraveltest.Client, school platformmodels.School, user appmodels.User) context.Context {
	return auth.WithUser(platform.WithSchool(client.Context(), &school), &user)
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

func isStatus(err error, status int) bool {
	var webErr *web.Error
	if !errors.As(err, &webErr) {
		return false
	}

	return webErr.Status == status
}
