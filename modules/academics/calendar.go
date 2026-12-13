package academics

import (
	"context"
	"net/http"
	"regexp"
	"strings"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/web"

	appmodels "app/models"
	"app/modules/academics/models"
	identitymodels "app/modules/identity/models"
	"app/modules/platform"
)

// PermissionCalendarManage guards creating, changing, and deleting calendar
// events.
const PermissionCalendarManage = "academics.calendar.manage"

const maxEventRange = 366 * 24 * time.Hour

var eventTypePattern = regexp.MustCompile(`^[a-z][a-z0-9_]*$`)

// EventInput holds the editable calendar event fields.
type EventInput struct {
	Title       string
	Description string
	Location    string
	Type        string
	StartsAt    time.Time
	EndsAt      time.Time
	AllDay      bool
	Visibility  models.EventVisibility
}

// CreateEvent adds a calendar event for the school in ctx.
func CreateEvent(ctx context.Context, in EventInput) (*models.CalendarEvent, error) {
	schoolID, me, err := calendarActor(ctx)
	if err != nil {
		return nil, err
	}

	event, err := validateEvent(in)
	if err != nil {
		return nil, err
	}

	event.SchoolID = schoolID
	event.CreatedBy = &me.ID
	if err := model.Create(ctx, &event); err != nil {
		return nil, err
	}

	return &event, nil
}

// UpdateEvent changes an event the current user created.
func UpdateEvent(ctx context.Context, eventID int64, in EventInput) (*models.CalendarEvent, error) {
	schoolID, me, err := calendarActor(ctx)
	if err != nil {
		return nil, err
	}

	event, err := ownedEvent(ctx, schoolID, me.ID, eventID)
	if err != nil {
		return nil, err
	}

	validated, err := validateEvent(in)
	if err != nil {
		return nil, err
	}

	if err := model.Update(ctx, &event, db.Values{
		"title":       validated.Title,
		"description": validated.Description,
		"location":    validated.Location,
		"type":        validated.Type,
		"starts_at":   validated.StartsAt,
		"ends_at":     validated.EndsAt,
		"all_day":     validated.AllDay,
		"visibility":  validated.Visibility,
	}); err != nil {
		return nil, err
	}

	return &event, nil
}

// DeleteEvent removes an event the current user created.
func DeleteEvent(ctx context.Context, eventID int64) error {
	schoolID, me, err := calendarActor(ctx)
	if err != nil {
		return err
	}

	event, err := ownedEvent(ctx, schoolID, me.ID, eventID)
	if err != nil {
		return err
	}

	return model.Delete(ctx, &event)
}

// Event returns one event the current user may see.
func Event(ctx context.Context, eventID int64) (*models.CalendarEvent, error) {
	schoolID, me, err := calendarActor(ctx)
	if err != nil {
		return nil, err
	}

	event, err := visibleEvent(ctx, schoolID, me.ID, eventID)
	if err != nil {
		return nil, err
	}

	return &event, nil
}

// Events lists the events overlapping from and to that the current user may
// see, ordered by start. Zero times default to 30 days back and 90 days ahead.
func Events(ctx context.Context, from, to time.Time) ([]models.CalendarEvent, error) {
	schoolID, me, err := calendarActor(ctx)
	if err != nil {
		return nil, err
	}

	now := date.Now(ctx)
	if from.IsZero() {
		from = now.AddDate(0, 0, -30)
	}
	if to.IsZero() {
		to = now.AddDate(0, 0, 90)
	}
	from, to = from.UTC(), to.UTC()
	if !to.After(from) {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "Rentang waktu tidak valid.")
	}
	if to.Sub(from) > maxEventRange {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "Rentang waktu maksimal satu tahun.")
	}

	return model.Query[models.CalendarEvent]().
		WhereEq("school_id", schoolID).
		Where("starts_at", "<=", to).
		Where("ends_at", ">=", from).
		WhereRaw("(visibility = ? OR (visibility = ? AND created_by = ?))",
			models.EventVisibilitySchool, models.EventVisibilityPrivate, me.ID).
		OrderBy("starts_at").
		OrderBy("id").
		Get(ctx)
}

// ValidateEvent reports whether in describes a valid event without saving it.
func ValidateEvent(in EventInput) error {
	_, err := validateEvent(in)

	return err
}

func validateEvent(in EventInput) (models.CalendarEvent, error) {
	var event models.CalendarEvent

	title := strings.TrimSpace(in.Title)
	if title == "" || len(title) > 150 {
		return event, web.Errorf(http.StatusUnprocessableEntity, "Judul wajib diisi maksimal 150 karakter.")
	}
	event.Title = title

	description := strings.TrimSpace(in.Description)
	if len(description) > 5000 {
		return event, web.Errorf(http.StatusUnprocessableEntity, "Deskripsi maksimal 5000 karakter.")
	}
	if description != "" {
		event.Description = &description
	}

	location := strings.TrimSpace(in.Location)
	if len(location) > 255 {
		return event, web.Errorf(http.StatusUnprocessableEntity, "Lokasi maksimal 255 karakter.")
	}
	if location != "" {
		event.Location = &location
	}

	eventType := strings.TrimSpace(in.Type)
	if eventType == "" {
		eventType = "event"
	}
	if len(eventType) > 40 || !eventTypePattern.MatchString(eventType) {
		return event, web.Errorf(http.StatusUnprocessableEntity, "Tipe event tidak valid.")
	}
	event.Type = eventType

	if in.StartsAt.IsZero() || in.EndsAt.IsZero() {
		return event, web.Errorf(http.StatusUnprocessableEntity, "Waktu mulai dan selesai wajib diisi.")
	}
	event.StartsAt, event.EndsAt = in.StartsAt.UTC(), in.EndsAt.UTC()
	if event.EndsAt.Before(event.StartsAt) {
		return event, web.Errorf(http.StatusUnprocessableEntity, "Waktu selesai tidak boleh sebelum mulai.")
	}
	event.AllDay = in.AllDay

	visibility := in.Visibility
	if visibility == "" {
		visibility = models.EventVisibilitySchool
	}
	if !visibility.Valid() {
		return event, web.Errorf(http.StatusUnprocessableEntity, "Visibilitas tidak valid.")
	}
	event.Visibility = visibility

	return event, nil
}

// calendarActor requires an active member of the school in ctx.
func calendarActor(ctx context.Context) (int64, *appmodels.User, error) {
	schoolID, err := platform.SchoolID(ctx)
	if err != nil {
		return 0, nil, err
	}

	me := appmodels.CurrentUser(ctx)
	if me == nil {
		return 0, nil, web.Errorf(http.StatusUnauthorized, "Silakan masuk terlebih dahulu.")
	}

	active, err := model.Query[identitymodels.SchoolMembership]().
		WhereEq("school_id", schoolID).
		WhereEq("user_id", me.ID).
		WhereEq("status", identitymodels.MembershipStatusActive).
		Exists(ctx)
	if err != nil {
		return 0, nil, err
	}
	if !active {
		return 0, nil, web.Errorf(http.StatusForbidden, "Anda bukan anggota aktif sekolah ini.")
	}

	return schoolID, me, nil
}

func visibleEvent(ctx context.Context, schoolID, userID, eventID int64) (models.CalendarEvent, error) {
	event, err := model.Query[models.CalendarEvent]().
		WhereEq("id", eventID).
		WhereEq("school_id", schoolID).
		First(ctx)
	if err != nil {
		if db.IsNotFound(err) {
			return event, web.Errorf(http.StatusNotFound, "Event tidak ditemukan.")
		}

		return event, err
	}

	if event.Visibility == models.EventVisibilityPrivate && (event.CreatedBy == nil || *event.CreatedBy != userID) {
		return event, web.Errorf(http.StatusNotFound, "Event tidak ditemukan.")
	}

	return event, nil
}

func ownedEvent(ctx context.Context, schoolID, userID, eventID int64) (models.CalendarEvent, error) {
	event, err := visibleEvent(ctx, schoolID, userID, eventID)
	if err != nil {
		return event, err
	}
	if event.CreatedBy == nil || *event.CreatedBy != userID {
		return event, web.Errorf(http.StatusNotFound, "Event tidak ditemukan.")
	}

	return event, nil
}
