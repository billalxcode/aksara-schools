package feature_test

import (
	"net/url"
	"testing"

	"go.laravel.com/auth"

	"go.laravel.com/model"

	"app/modules/communication"
	communicationmodels "app/modules/communication/models"
	"app/modules/platform"
	testkit "app/tests"
)

func TestAnnouncementPageRequiresAuth(t *testing.T) {
	client := testkit.New(t)
	newTenant(t, client, "demo.example.com")

	client.WithoutRedirects().
		Get("https://demo.example.com/school/announcements").
		AssertRedirect("/login")
}

func TestAnnouncementIndexRenders(t *testing.T) {
	client := testkit.New(t)
	tenant := newTenant(t, client, "demo.example.com")

	client.ActingAs(&tenant.user).
		Get("https://demo.example.com/school/announcements").
		AssertOK().
		AssertInertia("School/Admin/Communication/Announcements/Index").
		AssertProp("stats.draft", 0)
}

func TestAnnouncementCanBeCreatedAndPublished(t *testing.T) {
	client := testkit.New(t)
	tenant := newTenant(t, client, "demo.example.com")
	ctx := platform.WithSchool(client.Context(), &tenant.school)

	client.ActingAs(&tenant.user).
		Post("https://demo.example.com/school/announcements", url.Values{
			"title":           {"Rapat Orang Tua"},
			"body":            {"Besok pukul 9 di aula."},
			"recipient_ids[]": {itoa(tenant.user.ID)},
		}).
		AssertOK()

	announcement, err := model.Query[communicationmodels.Announcement]().WhereEq("school_id", tenant.school.ID).First(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if announcement.Status != communicationmodels.AnnouncementStatusDraft {
		t.Fatalf("status = %q, want draft", announcement.Status)
	}

	client.ActingAs(&tenant.user).
		Post("https://demo.example.com/school/announcements/"+itoa(announcement.ID)+"/publish", nil).
		AssertOK()

	published, err := model.Query[communicationmodels.Announcement]().WhereEq("id", announcement.ID).First(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if published.Status != communicationmodels.AnnouncementStatusPublished || published.PublishedAt == nil {
		t.Fatalf("announcement = %+v, want published with a time", published)
	}
}

func TestAnnouncementIsTenantIsolated(t *testing.T) {
	client := testkit.New(t)
	first := newTenant(t, client, "satu.example.com")
	newTenant(t, client, "dua.example.com")
	ctx := auth.WithUser(platform.WithSchool(client.Context(), &first.school), &first.user)

	announcement, err := communication.CreateAnnouncement(ctx, communication.AnnouncementInput{
		Title: "Rapat", Body: "Besok", RecipientIDs: []int64{first.user.ID},
	})
	if err != nil {
		t.Fatal(err)
	}

	client.ActingAs(&first.user).
		Post("https://dua.example.com/school/announcements/"+itoa(announcement.ID)+"/publish", nil).
		AssertForbidden()
}
