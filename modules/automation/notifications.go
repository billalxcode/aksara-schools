package automation

import (
	"context"
	"net/http"
	"regexp"
	"strings"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/mail"
	"go.laravel.com/model"
	"go.laravel.com/web"

	appmodels "app/models"
	"app/modules/automation/models"
	"app/modules/platform"
)

var notificationTypePattern = regexp.MustCompile(`^[a-z][a-z0-9_]*(\.[a-z][a-z0-9_]*)+$`)

// NotificationInput describes one notification for several recipients.
type NotificationInput struct {
	UserIDs  []int64
	Type     string
	Title    string
	Body     string
	Data     any
	Channels []models.Channel
}

// Notify creates an in-app notification per recipient and delivers it on each
// channel. Email failures are recorded on the delivery instead of aborting the
// batch.
func Notify(ctx context.Context, in NotificationInput) ([]models.Notification, error) {
	schoolID, err := platform.SchoolID(ctx)
	if err != nil {
		return nil, err
	}

	userIDs := uniqueIDs(in.UserIDs)
	if len(userIDs) == 0 || len(userIDs) > 100 {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "Penerima harus 1 sampai 100 user.")
	}

	users, err := model.Query[appmodels.User]().WhereIn("id", userIDs).Get(ctx)
	if err != nil {
		return nil, err
	}
	if len(users) != len(userIDs) {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "Sebagian penerima tidak ditemukan.")
	}
	byID := make(map[int64]appmodels.User, len(users))
	for _, user := range users {
		byID[user.ID] = user
	}

	eventType := strings.TrimSpace(in.Type)
	if len(eventType) > 100 || !notificationTypePattern.MatchString(eventType) {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "Tipe notifikasi tidak valid.")
	}

	title := strings.TrimSpace(in.Title)
	if title == "" || len(title) > 150 {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "Judul notifikasi wajib diisi maksimal 150 karakter.")
	}

	body := strings.TrimSpace(in.Body)
	if body == "" || len(body) > 5000 {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "Isi notifikasi wajib diisi maksimal 5000 karakter.")
	}

	channels := make([]models.Channel, 0, len(in.Channels))
	seen := make(map[models.Channel]bool, len(in.Channels))
	for _, channel := range in.Channels {
		if !channel.Valid() {
			return nil, web.Errorf(http.StatusUnprocessableEntity, "Channel notifikasi tidak valid.")
		}
		if !seen[channel] {
			seen[channel] = true
			channels = append(channels, channel)
		}
	}
	if len(channels) == 0 {
		channels = []models.Channel{models.ChannelInApp}
	}

	data, err := platform.RedactJSON(in.Data)
	if err != nil {
		return nil, err
	}

	created := make([]models.Notification, 0, len(userIDs))
	for _, userID := range userIDs {
		notification := &models.Notification{
			SchoolID: schoolID,
			UserID:   userID,
			Type:     eventType,
			Title:    title,
			Body:     body,
			Data:     optionalJSON(data),
		}
		if err := model.Create(ctx, notification); err != nil {
			return nil, err
		}
		created = append(created, *notification)

		for _, channel := range channels {
			delivery := &models.NotificationDelivery{
				NotificationID: notification.ID,
				Channel:        channel,
				Status:         models.DeliveryStatusQueued,
			}
			if err := model.Create(ctx, delivery); err != nil {
				return nil, err
			}

			if channel == models.ChannelInApp {
				sent := date.Now(ctx).UTC()
				if err := model.Update(ctx, delivery, db.Values{"status": models.DeliveryStatusSent, "sent_at": sent}); err != nil {
					return nil, err
				}

				continue
			}

			user := byID[userID]
			if err := mail.To(user).Send(ctx, mail.Message{Subject: title, Text: body}); err != nil {
				message := err.Error()
				if len(message) > 255 {
					message = message[:255]
				}
				if updateErr := model.Update(ctx, delivery, db.Values{"status": models.DeliveryStatusFailed, "error": message}); updateErr != nil {
					return nil, updateErr
				}

				continue
			}

			sent := date.Now(ctx).UTC()
			if err := model.Update(ctx, delivery, db.Values{"status": models.DeliveryStatusSent, "sent_at": sent}); err != nil {
				return nil, err
			}
		}
	}

	return created, nil
}

// NotificationFilter narrows a user's inbox.
type NotificationFilter struct {
	UnreadOnly bool
	Limit      int
}

// Notifications lists the current user's notifications in the school of ctx.
func Notifications(ctx context.Context, filter NotificationFilter) ([]models.Notification, error) {
	schoolID, err := platform.SchoolID(ctx)
	if err != nil {
		return nil, err
	}

	user := appmodels.CurrentUser(ctx)
	query := model.Query[models.Notification]().
		WhereEq("school_id", schoolID).
		WhereEq("user_id", user.ID)
	if filter.UnreadOnly {
		query = query.WhereNull("read_at")
	}

	limit := filter.Limit
	if limit <= 0 {
		limit = 50
	}
	if limit > 200 {
		limit = 200
	}

	return query.OrderByDesc("id").Limit(limit).Get(ctx)
}

// UnreadCount counts the current user's unread notifications.
func UnreadCount(ctx context.Context) (int, error) {
	schoolID, err := platform.SchoolID(ctx)
	if err != nil {
		return 0, err
	}

	user := appmodels.CurrentUser(ctx)

	return model.Query[models.Notification]().
		WhereEq("school_id", schoolID).
		WhereEq("user_id", user.ID).
		WhereNull("read_at").
		Count(ctx)
}

// MarkRead marks one of the current user's notifications as read. Marking an
// already read notification is a no-op.
func MarkRead(ctx context.Context, notificationID int64) (*models.Notification, error) {
	schoolID, err := platform.SchoolID(ctx)
	if err != nil {
		return nil, err
	}

	user := appmodels.CurrentUser(ctx)
	notification, err := model.Query[models.Notification]().
		WhereEq("id", notificationID).
		WhereEq("school_id", schoolID).
		WhereEq("user_id", user.ID).
		First(ctx)
	if err != nil {
		if db.IsNotFound(err) {
			return nil, web.Errorf(http.StatusNotFound, "Notifikasi tidak ditemukan.")
		}

		return nil, err
	}

	if notification.ReadAt == nil {
		if err := model.Update(ctx, &notification, db.Values{"read_at": date.Now(ctx).UTC()}); err != nil {
			return nil, err
		}
	}

	return &notification, nil
}

func uniqueIDs(ids []int64) []int64 {
	seen := make(map[int64]bool, len(ids))
	unique := make([]int64, 0, len(ids))
	for _, id := range ids {
		if id <= 0 || seen[id] {
			continue
		}
		seen[id] = true
		unique = append(unique, id)
	}

	return unique
}

func optionalJSON(value any) *db.JSON[any] {
	if value == nil {
		return nil
	}
	column := db.NewJSON[any](value)

	return &column
}
