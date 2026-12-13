package communication_test

import (
	"context"
	"testing"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	corefactories "app/database/factories"
	"app/modules/communication"
	communicationmodels "app/modules/communication/models"
	"app/modules/identity"
	identityfactories "app/modules/identity/database/factories"
	identitymodels "app/modules/identity/models"
	"app/modules/platform"
	platformfactories "app/modules/platform/database/factories"
	platformmodels "app/modules/platform/models"
	"app/policies"
	testkit "app/tests"
)

func TestCreateAnnouncement(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	creator := schoolMember(t, client, school)
	recipient := schoolMember(t, client, school)
	ctx := userContext(client, school, creator)

	announcement, err := communication.CreateAnnouncement(ctx, communication.AnnouncementInput{
		Title:        "  Rapat Guru  ",
		Body:         "  Besok pukul 9  ",
		RecipientIDs: []int64{recipient.ID},
	})
	if err != nil {
		t.Fatal(err)
	}

	if announcement.Status != communicationmodels.AnnouncementStatusDraft {
		t.Fatalf("status = %q, want draft", announcement.Status)
	}
	if announcement.Title != "Rapat Guru" || announcement.Body != "Besok pukul 9" {
		t.Fatalf("announcement = %+v, want trimmed content", announcement)
	}
	if announcement.AuthorID == nil || *announcement.AuthorID != creator.ID {
		t.Fatalf("author = %v, want %d", announcement.AuthorID, creator.ID)
	}

	recipients, err := model.Query[communicationmodels.AnnouncementRecipient]().
		WhereEq("announcement_id", announcement.ID).
		Count(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if recipients != 1 {
		t.Fatalf("recipients = %d, want 1", recipients)
	}
}

func TestCreateRejectsOtherSchoolRecipient(t *testing.T) {
	client := testkit.New(t)
	schoolA := client.Create(platformfactories.School)
	schoolB := client.Create(platformfactories.School)
	creator := schoolMember(t, client, schoolA)
	outsider := schoolMember(t, client, schoolB)
	ctx := userContext(client, schoolA, creator)

	_, err := communication.CreateAnnouncement(ctx, communication.AnnouncementInput{
		Title:        "Rapat",
		Body:         "Besok",
		RecipientIDs: []int64{outsider.ID},
	})
	if !isStatus(err, 422) {
		t.Fatalf("error = %v, want 422", err)
	}
}

func TestCreateValidatesContent(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	creator := schoolMember(t, client, school)
	recipient := schoolMember(t, client, school)
	ctx := userContext(client, school, creator)

	longTitle := make([]byte, 151)
	longBody := make([]byte, 10001)
	for i := range longTitle {
		longTitle[i] = 'a'
	}
	for i := range longBody {
		longBody[i] = 'a'
	}

	cases := map[string]communication.AnnouncementInput{
		"empty title":      {Body: "Isi", RecipientIDs: []int64{recipient.ID}},
		"long title":       {Title: string(longTitle), Body: "Isi", RecipientIDs: []int64{recipient.ID}},
		"empty body":       {Title: "Judul", RecipientIDs: []int64{recipient.ID}},
		"long body":        {Title: "Judul", Body: string(longBody), RecipientIDs: []int64{recipient.ID}},
		"empty recipients": {Title: "Judul", Body: "Isi"},
	}

	for name, in := range cases {
		t.Run(name, func(t *testing.T) {
			if _, err := communication.CreateAnnouncement(ctx, in); !isStatus(err, 422) {
				t.Fatalf("error = %v, want 422", err)
			}
		})
	}
}

func TestPublishAnnouncement(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	creator := schoolMember(t, client, school)
	recipient := schoolMember(t, client, school)
	ctx := userContext(client, school, creator)

	announcement, err := communication.CreateAnnouncement(ctx, communication.AnnouncementInput{
		Title: "Rapat", Body: "Besok", RecipientIDs: []int64{recipient.ID},
	})
	if err != nil {
		t.Fatal(err)
	}

	expires := time.Now().UTC().Add(24 * time.Hour)
	published, err := communication.PublishAnnouncement(ctx, announcement.ID, &expires)
	if err != nil {
		t.Fatal(err)
	}

	if published.Status != communicationmodels.AnnouncementStatusPublished || published.PublishedAt == nil {
		t.Fatalf("announcement = %+v, want published with a time", published)
	}
	if published.ExpiresAt == nil {
		t.Fatal("expires_at is empty")
	}

	if _, err := communication.PublishAnnouncement(ctx, announcement.ID, nil); !isStatus(err, 422) {
		t.Fatalf("second publish error = %v, want 422", err)
	}
}

func TestPublishRejectsPastExpiry(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	creator := schoolMember(t, client, school)
	recipient := schoolMember(t, client, school)
	ctx := userContext(client, school, creator)

	announcement, err := communication.CreateAnnouncement(ctx, communication.AnnouncementInput{
		Title: "Rapat", Body: "Besok", RecipientIDs: []int64{recipient.ID},
	})
	if err != nil {
		t.Fatal(err)
	}

	past := time.Now().UTC().Add(-time.Hour)
	if _, err := communication.PublishAnnouncement(ctx, announcement.ID, &past); !isStatus(err, 422) {
		t.Fatalf("error = %v, want 422", err)
	}
}

func TestAnnouncementsOnlyForRecipients(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	creator := schoolMember(t, client, school)
	recipient := schoolMember(t, client, school)
	outsider := schoolMember(t, client, school)
	ctx := userContext(client, school, creator)

	announcement, err := communication.CreateAnnouncement(ctx, communication.AnnouncementInput{
		Title: "Rapat", Body: "Besok", RecipientIDs: []int64{recipient.ID},
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := communication.PublishAnnouncement(ctx, announcement.ID, nil); err != nil {
		t.Fatal(err)
	}

	received, err := communication.Announcements(userContext(client, school, recipient))
	if err != nil {
		t.Fatal(err)
	}
	if len(received) != 1 {
		t.Fatalf("recipient announcements = %d, want 1", len(received))
	}

	none, err := communication.Announcements(userContext(client, school, outsider))
	if err != nil {
		t.Fatal(err)
	}
	if len(none) != 0 {
		t.Fatalf("outsider announcements = %d, want 0", len(none))
	}
}

func TestAnnouncementsHideExpired(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	creator := schoolMember(t, client, school)
	recipient := schoolMember(t, client, school)
	ctx := userContext(client, school, creator)

	announcement, err := communication.CreateAnnouncement(ctx, communication.AnnouncementInput{
		Title: "Rapat", Body: "Besok", RecipientIDs: []int64{recipient.ID},
	})
	if err != nil {
		t.Fatal(err)
	}
	expires := time.Now().UTC().Add(time.Hour)
	if _, err := communication.PublishAnnouncement(ctx, announcement.ID, &expires); err != nil {
		t.Fatal(err)
	}

	if _, err := model.Query[communicationmodels.Announcement]().WhereEq("id", announcement.ID).Update(ctx, db.Values{
		"expires_at": time.Now().UTC().Add(-time.Hour),
	}); err != nil {
		t.Fatal(err)
	}

	rows, err := communication.Announcements(userContext(client, school, recipient))
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 0 {
		t.Fatalf("announcements = %d, want the expired one hidden", len(rows))
	}
}

func TestAnnouncementsAreSchoolScoped(t *testing.T) {
	client := testkit.New(t)
	schoolA := client.Create(platformfactories.School)
	schoolB := client.Create(platformfactories.School)
	creator := schoolMember(t, client, schoolA)
	recipient := schoolMember(t, client, schoolA)
	ctx := userContext(client, schoolA, creator)

	announcement, err := communication.CreateAnnouncement(ctx, communication.AnnouncementInput{
		Title: "Rapat", Body: "Besok", RecipientIDs: []int64{recipient.ID},
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := communication.PublishAnnouncement(ctx, announcement.ID, nil); err != nil {
		t.Fatal(err)
	}

	rows, err := communication.Announcements(userContext(client, schoolB, recipient))
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 0 {
		t.Fatalf("school B saw %d announcements of school A", len(rows))
	}
}

func TestMarkAnnouncementRead(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	creator := schoolMember(t, client, school)
	recipient := schoolMember(t, client, school)
	ctx := userContext(client, school, creator)

	announcement, err := communication.CreateAnnouncement(ctx, communication.AnnouncementInput{
		Title: "Rapat", Body: "Besok", RecipientIDs: []int64{recipient.ID},
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := communication.PublishAnnouncement(ctx, announcement.ID, nil); err != nil {
		t.Fatal(err)
	}

	recipientCtx := userContext(client, school, recipient)
	read, err := communication.MarkAnnouncementRead(recipientCtx, announcement.ID)
	if err != nil {
		t.Fatal(err)
	}
	if read.ReadAt == nil {
		t.Fatal("read_at is empty")
	}

	if _, err := communication.MarkAnnouncementRead(recipientCtx, announcement.ID); err != nil {
		t.Fatalf("second read = %v, want a no-op", err)
	}
}

func TestMarkAnnouncementReadIsRecipientOnly(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	creator := schoolMember(t, client, school)
	recipient := schoolMember(t, client, school)
	outsider := schoolMember(t, client, school)
	ctx := userContext(client, school, creator)

	announcement, err := communication.CreateAnnouncement(ctx, communication.AnnouncementInput{
		Title: "Rapat", Body: "Besok", RecipientIDs: []int64{recipient.ID},
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := communication.PublishAnnouncement(ctx, announcement.ID, nil); err != nil {
		t.Fatal(err)
	}

	if _, err := communication.MarkAnnouncementRead(userContext(client, school, outsider), announcement.ID); !isStatus(err, 404) {
		t.Fatalf("error = %v, want 404", err)
	}
}

func TestManageAnnouncementsPolicy(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	other := client.Create(platformfactories.School)
	ctx := announcementManageContext(t, client, school)

	if allowed, err := auth.Can(ctx, policies.ManageAnnouncements(&school)); err != nil || !allowed {
		t.Fatalf("Can() = (%v, %v), want (true, nil)", allowed, err)
	}
	if allowed, err := auth.Can(ctx, policies.ManageAnnouncements(&other)); err != nil || allowed {
		t.Fatalf("Can() for another school = (%v, %v), want (false, nil)", allowed, err)
	}
}

func announcementManageContext(t *testing.T, client *laraveltest.Client, school platformmodels.School) context.Context {
	t.Helper()

	user := client.Create(corefactories.User)
	permission := client.Create(identityfactories.Permission, func(permission *identitymodels.Permission) {
		permission.Key = communication.PermissionAnnouncementsManage
	})
	role := client.Create(identityfactories.Role.For("school", school))
	client.Create(identityfactories.RolePermission.For("role", role).For("permission", permission))
	membership := client.Create(identityfactories.SchoolMembership.For("school", school).For("user", user))
	membership.RoleID = &role.ID

	return auth.WithUser(identity.WithMembership(platform.WithSchool(client.Context(), &school), &membership), &user)
}
