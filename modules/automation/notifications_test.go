package automation_test

import (
	"testing"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/mail"
	"go.laravel.com/mailtest"
	"go.laravel.com/model"

	corefactories "app/database/factories"
	"app/modules/automation"
	automationfactories "app/modules/automation/database/factories"
	automationmodels "app/modules/automation/models"
	"app/modules/platform"
	platformfactories "app/modules/platform/database/factories"
	testkit "app/tests"
)

func TestNotifyInApp(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)
	userA := client.Create(corefactories.User)
	userB := client.Create(corefactories.User)

	created, err := automation.Notify(ctx, automation.NotificationInput{
		UserIDs: []int64{userA.ID, userB.ID},
		Type:    "academic.assignment_created",
		Title:   "Tugas baru",
		Body:    "Lihat detail tugas",
		Data:    map[string]any{"assignment_id": 3},
	})
	if err != nil {
		t.Fatal(err)
	}

	if len(created) != 2 {
		t.Fatalf("created %d notifications, want 2", len(created))
	}
	recipients := map[int64]bool{}
	for _, notification := range created {
		if notification.SchoolID != school.ID {
			t.Fatalf("school = %d, want %d", notification.SchoolID, school.ID)
		}
		if notification.ReadAt != nil {
			t.Fatal("a new notification is already read")
		}
		recipients[notification.UserID] = true
	}
	if !recipients[userA.ID] || !recipients[userB.ID] {
		t.Fatalf("recipients = %v, want both users", recipients)
	}

	deliveries, err := model.Query[automationmodels.NotificationDelivery]().Get(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(deliveries) != 2 {
		t.Fatalf("deliveries = %d, want one per notification", len(deliveries))
	}
	for _, delivery := range deliveries {
		if delivery.Channel != automationmodels.ChannelInApp || delivery.Status != automationmodels.DeliveryStatusSent || delivery.SentAt == nil {
			t.Fatalf("delivery = %+v, want a sent in-app delivery", delivery)
		}
	}
}

func TestNotifyEmail(t *testing.T) {
	client := testkit.New(t)
	emails := mailtest.New(client)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)
	user := client.Create(corefactories.User)

	created, err := automation.Notify(ctx, automation.NotificationInput{
		UserIDs:  []int64{user.ID},
		Type:     "academic.assignment_created",
		Title:    "Tugas baru",
		Body:     "Lihat detail tugas",
		Channels: []automationmodels.Channel{automationmodels.ChannelEmail},
	})
	if err != nil {
		t.Fatal(err)
	}

	emails.AssertSent(func(message mail.Message, email *mail.Email) bool {
		return message.Subject == "Tugas baru" && email.HasTo(user.Email)
	})

	delivery, err := model.Query[automationmodels.NotificationDelivery]().
		WhereEq("notification_id", created[0].ID).
		WhereEq("channel", automationmodels.ChannelEmail).
		First(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if delivery.Status != automationmodels.DeliveryStatusSent || delivery.SentAt == nil {
		t.Fatalf("delivery = %+v, want a sent email delivery", delivery)
	}
}

func TestNotifyRedactsData(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)
	user := client.Create(corefactories.User)

	created, err := automation.Notify(ctx, automation.NotificationInput{
		UserIDs: []int64{user.ID},
		Type:    "identity.user_updated",
		Title:   "Akun diperbarui",
		Body:    "Password berubah",
		Data:    map[string]any{"password": "rahasia", "city": "Bandung"},
	})
	if err != nil {
		t.Fatal(err)
	}

	data, ok := created[0].Data.V.(map[string]any)
	if !ok {
		t.Fatalf("data = %T, want a map", created[0].Data.V)
	}
	if data["password"] != "[REDACTED]" || data["city"] != "Bandung" {
		t.Fatalf("data = %+v, want the password redacted and city kept", data)
	}
}

func TestNotifyDefaultsInApp(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)
	user := client.Create(corefactories.User)

	created, err := automation.Notify(ctx, automation.NotificationInput{
		UserIDs: []int64{user.ID},
		Type:    "academic.assignment_created",
		Title:   "Tugas",
		Body:    "Isi",
	})
	if err != nil {
		t.Fatal(err)
	}

	deliveries, err := model.Query[automationmodels.NotificationDelivery]().WhereEq("notification_id", created[0].ID).Get(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(deliveries) != 1 || deliveries[0].Channel != automationmodels.ChannelInApp {
		t.Fatalf("deliveries = %+v, want only in-app", deliveries)
	}
}

func TestNotifyValidatesUsers(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)

	_, err := automation.Notify(ctx, automation.NotificationInput{
		UserIDs: []int64{999999},
		Type:    "academic.assignment_created",
		Title:   "Tugas",
		Body:    "Isi",
	})
	if err == nil {
		t.Fatal("Notify() accepted an unknown user")
	}
}

func TestNotifyValidatesInput(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)
	user := client.Create(corefactories.User)

	valid := automation.NotificationInput{
		UserIDs: []int64{user.ID},
		Type:    "academic.assignment_created",
		Title:   "Tugas",
		Body:    "Isi",
	}

	cases := map[string]func(*automation.NotificationInput){
		"empty users":  func(in *automation.NotificationInput) { in.UserIDs = nil },
		"invalid type": func(in *automation.NotificationInput) { in.Type = "Tugas" },
		"empty title":  func(in *automation.NotificationInput) { in.Title = " " },
		"empty body":   func(in *automation.NotificationInput) { in.Body = " " },
		"invalid channel": func(in *automation.NotificationInput) {
			in.Channels = []automationmodels.Channel{"sms"}
		},
	}

	for name, change := range cases {
		t.Run(name, func(t *testing.T) {
			in := valid
			change(&in)

			if _, err := automation.Notify(ctx, in); err == nil {
				t.Fatal("Notify() accepted invalid input")
			}
		})
	}
}

func TestNotificationsAreUserScoped(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)
	userA := client.Create(corefactories.User)
	userB := client.Create(corefactories.User)

	if _, err := automation.Notify(ctx, automation.NotificationInput{UserIDs: []int64{userA.ID}, Type: "academic.assignment_created", Title: "A", Body: "A"}); err != nil {
		t.Fatal(err)
	}

	rows, err := automation.Notifications(auth.WithUser(ctx, &userA), automation.NotificationFilter{})
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 1 {
		t.Fatalf("user A notifications = %d, want 1", len(rows))
	}

	rows, err = automation.Notifications(auth.WithUser(ctx, &userB), automation.NotificationFilter{})
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 0 {
		t.Fatalf("user B notifications = %d, want 0", len(rows))
	}
}

func TestNotificationsAreSchoolScoped(t *testing.T) {
	client := testkit.New(t)
	schoolA := client.Create(platformfactories.School)
	schoolB := client.Create(platformfactories.School)
	ctxA := platform.WithSchool(client.Context(), &schoolA)
	ctxB := platform.WithSchool(client.Context(), &schoolB)
	user := client.Create(corefactories.User)

	if _, err := automation.Notify(ctxA, automation.NotificationInput{UserIDs: []int64{user.ID}, Type: "academic.assignment_created", Title: "A", Body: "A"}); err != nil {
		t.Fatal(err)
	}

	rows, err := automation.Notifications(auth.WithUser(ctxB, &user), automation.NotificationFilter{})
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 0 {
		t.Fatalf("school B saw %d notifications of school A", len(rows))
	}
}

func TestNotificationsFilters(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)
	user := client.Create(corefactories.User)
	userCtx := auth.WithUser(ctx, &user)

	for range 2 {
		if _, err := automation.Notify(ctx, automation.NotificationInput{UserIDs: []int64{user.ID}, Type: "academic.assignment_created", Title: "Tugas", Body: "Isi"}); err != nil {
			t.Fatal(err)
		}
	}

	rows, err := automation.Notifications(userCtx, automation.NotificationFilter{Limit: 1})
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 1 {
		t.Fatalf("limited rows = %d, want 1", len(rows))
	}

	if _, err := automation.MarkRead(userCtx, rows[0].ID); err != nil {
		t.Fatal(err)
	}

	unread, err := automation.Notifications(userCtx, automation.NotificationFilter{UnreadOnly: true})
	if err != nil {
		t.Fatal(err)
	}
	if len(unread) != 1 {
		t.Fatalf("unread rows = %d, want 1", len(unread))
	}
}

func TestMarkRead(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)
	user := client.Create(corefactories.User)
	userCtx := auth.WithUser(ctx, &user)

	created, err := automation.Notify(ctx, automation.NotificationInput{UserIDs: []int64{user.ID}, Type: "academic.assignment_created", Title: "Tugas", Body: "Isi"})
	if err != nil {
		t.Fatal(err)
	}

	read, err := automation.MarkRead(userCtx, created[0].ID)
	if err != nil {
		t.Fatal(err)
	}
	if read.ReadAt == nil {
		t.Fatal("read_at is empty")
	}

	if _, err := automation.MarkRead(userCtx, created[0].ID); err != nil {
		t.Fatalf("marking an already read notification = %v, want a no-op", err)
	}
}

func TestMarkReadIsScoped(t *testing.T) {
	client := testkit.New(t)
	schoolA := client.Create(platformfactories.School)
	schoolB := client.Create(platformfactories.School)
	ctxA := platform.WithSchool(client.Context(), &schoolA)
	ctxB := platform.WithSchool(client.Context(), &schoolB)
	userA := client.Create(corefactories.User)
	userB := client.Create(corefactories.User)

	created, err := automation.Notify(ctxA, automation.NotificationInput{UserIDs: []int64{userA.ID}, Type: "academic.assignment_created", Title: "Tugas", Body: "Isi"})
	if err != nil {
		t.Fatal(err)
	}

	if _, err := automation.MarkRead(auth.WithUser(ctxA, &userB), created[0].ID); err == nil {
		t.Fatal("another user marked the notification read")
	}
	if _, err := automation.MarkRead(auth.WithUser(ctxB, &userA), created[0].ID); err == nil {
		t.Fatal("another school marked the notification read")
	}
}

func TestUnreadCount(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)
	user := client.Create(corefactories.User)
	userCtx := auth.WithUser(ctx, &user)

	for range 2 {
		if _, err := automation.Notify(ctx, automation.NotificationInput{UserIDs: []int64{user.ID}, Type: "academic.assignment_created", Title: "Tugas", Body: "Isi"}); err != nil {
			t.Fatal(err)
		}
	}

	count, err := automation.UnreadCount(userCtx)
	if err != nil || count != 2 {
		t.Fatalf("UnreadCount() = (%d, %v), want 2", count, err)
	}

	rows, err := automation.Notifications(userCtx, automation.NotificationFilter{Limit: 1})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := automation.MarkRead(userCtx, rows[0].ID); err != nil {
		t.Fatal(err)
	}

	count, err = automation.UnreadCount(userCtx)
	if err != nil || count != 1 {
		t.Fatalf("UnreadCount() = (%d, %v), want 1", count, err)
	}
}

func TestDeliveryIsUniquePerChannel(t *testing.T) {
	client := testkit.New(t)
	notification := client.Create(automationfactories.Notification)
	client.Create(automationfactories.NotificationDelivery.For("notification", notification))

	duplicate := automationmodels.NotificationDelivery{
		NotificationID: notification.ID,
		Channel:        automationmodels.ChannelInApp,
		Status:         automationmodels.DeliveryStatusQueued,
	}
	if err := model.Create(client.Context(), &duplicate); !db.IsUniqueViolation(err) {
		t.Fatalf("duplicate delivery error = %v, want a unique violation", err)
	}
}
