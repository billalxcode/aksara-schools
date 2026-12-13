package communication

import (
	"context"
	"net/http"
	"strings"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/modules/communication/models"
	peoplemodels "app/modules/people/models"
	"app/modules/platform"
)

const (
	// PermissionEventsView guards reading events.
	PermissionEventsView = "communication.events.view"
	// PermissionEventsManage guards changing events and registrations.
	PermissionEventsManage = "communication.events.manage"
)

// EventInput describes a school event.
type EventInput struct {
	Title       string
	Description string
	StartsAt    time.Time
	EndsAt      time.Time
	Location    string
	IsPublic    bool
	Capacity    *int
	CreatedBy   *int64
}

// AttendeeInput names exactly one attendee.
type AttendeeInput struct {
	StudentID *int64
	TeacherID *int64
	StaffID   *int64
}

// CreateEvent stores a draft event for the school in ctx.
func CreateEvent(ctx context.Context, in EventInput) (*models.SchoolEvent, error) {
	schoolID, err := platform.SchoolID(ctx)
	if err != nil {
		return nil, err
	}

	title := strings.TrimSpace(in.Title)
	if title == "" || len(title) > 150 {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "Judul wajib diisi maksimal 150 karakter.")
	}

	description := strings.TrimSpace(in.Description)
	if len(description) > 5000 {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "Deskripsi maksimal 5000 karakter.")
	}
	var descriptionPtr *string
	if description != "" {
		descriptionPtr = &description
	}

	if in.StartsAt.IsZero() || in.EndsAt.IsZero() || !in.EndsAt.After(in.StartsAt) {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "Waktu event tidak valid.")
	}

	location := strings.TrimSpace(in.Location)
	if len(location) > 255 {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "Lokasi maksimal 255 karakter.")
	}
	var locationPtr *string
	if location != "" {
		locationPtr = &location
	}

	if in.Capacity != nil && (*in.Capacity < 1 || *in.Capacity > 10000) {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "Kapasitas harus 1 sampai 10000.")
	}

	row := &models.SchoolEvent{
		SchoolID:    schoolID,
		Title:       title,
		Description: descriptionPtr,
		StartsAt:    in.StartsAt.UTC(),
		EndsAt:      in.EndsAt.UTC(),
		Location:    locationPtr,
		IsPublic:    in.IsPublic,
		Capacity:    in.Capacity,
		Status:      models.EventStatusDraft,
		CreatedBy:   in.CreatedBy,
	}
	if err := model.Create(ctx, row); err != nil {
		return nil, err
	}

	return row, nil
}

// PublishEvent opens a draft event.
func PublishEvent(ctx context.Context, id int64) (*models.SchoolEvent, error) {
	row, err := eventRow(ctx, id)
	if err != nil {
		return nil, err
	}
	if row.Status != models.EventStatusDraft {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "Event tidak dapat diterbitkan.")
	}

	if err := model.Update(ctx, row, db.Values{"status": models.EventStatusPublished}); err != nil {
		return nil, err
	}

	return row, nil
}

// Events lists the school's events, newest first.
func Events(ctx context.Context) ([]models.SchoolEvent, error) {
	schoolID, err := platform.SchoolID(ctx)
	if err != nil {
		return nil, err
	}

	return model.Query[models.SchoolEvent]().WhereEq("school_id", schoolID).OrderByDesc("starts_at").OrderByDesc("id").Get(ctx)
}

// RegisterEvent registers exactly one attendee for a published event within
// its capacity.
func RegisterEvent(ctx context.Context, eventID int64, attendee AttendeeInput, ticketCount int) (*models.EventRegistration, error) {
	schoolID, err := platform.SchoolID(ctx)
	if err != nil {
		return nil, err
	}

	event, err := model.Query[models.SchoolEvent]().WhereEq("id", eventID).WhereEq("school_id", schoolID).First(ctx)
	if err != nil {
		if db.IsNotFound(err) {
			return nil, web.Errorf(http.StatusNotFound, "Event tidak ditemukan.")
		}

		return nil, err
	}
	if event.Status != models.EventStatusPublished {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "Event belum diterbitkan.")
	}

	count := 0
	column := ""
	personID := int64(0)
	if attendee.StudentID != nil {
		if _, err := model.Query[peoplemodels.Student]().WhereEq("id", *attendee.StudentID).WhereEq("school_id", schoolID).First(ctx); err != nil {
			return nil, attendeeError(err, "Siswa")
		}
		count++
		column, personID = "student_id", *attendee.StudentID
	}
	if attendee.TeacherID != nil {
		if _, err := model.Query[peoplemodels.Teacher]().WhereEq("id", *attendee.TeacherID).WhereEq("school_id", schoolID).First(ctx); err != nil {
			return nil, attendeeError(err, "Guru")
		}
		count++
		column, personID = "teacher_id", *attendee.TeacherID
	}
	if attendee.StaffID != nil {
		if _, err := model.Query[peoplemodels.Staff]().WhereEq("id", *attendee.StaffID).WhereEq("school_id", schoolID).First(ctx); err != nil {
			return nil, attendeeError(err, "Staff")
		}
		count++
		column, personID = "staff_id", *attendee.StaffID
	}
	if count != 1 {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "Isi tepat satu peserta.")
	}

	if ticketCount < 1 || ticketCount > 10 {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "Jumlah tiket harus 1 sampai 10.")
	}

	duplicate, err := model.Query[models.EventRegistration]().
		WhereEq("event_id", event.ID).
		WhereEq(column, personID).
		WhereIn("status", []models.RegistrationStatus{
			models.RegistrationRegistered, models.RegistrationAttended, models.RegistrationWaitlisted,
		}).
		Exists(ctx)
	if err != nil {
		return nil, err
	}
	if duplicate {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "Peserta sudah terdaftar pada event ini.")
	}

	if event.Capacity != nil {
		used, err := model.Query[models.EventRegistration]().
			WhereEq("event_id", event.ID).
			WhereIn("status", []models.RegistrationStatus{models.RegistrationRegistered, models.RegistrationAttended}).
			Sum[int](ctx, "ticket_count")
		if err != nil {
			return nil, err
		}
		if used+ticketCount > *event.Capacity {
			return nil, web.Errorf(http.StatusUnprocessableEntity, "Kapasitas event penuh.")
		}
	}

	row := &models.EventRegistration{
		SchoolID:     schoolID,
		EventID:      event.ID,
		StudentID:    attendee.StudentID,
		TeacherID:    attendee.TeacherID,
		StaffID:      attendee.StaffID,
		TicketCount:  ticketCount,
		Status:       models.RegistrationRegistered,
		RegisteredAt: date.Now(ctx).UTC(),
	}
	if err := model.Create(ctx, row); err != nil {
		return nil, err
	}

	return row, nil
}

// CancelRegistration cancels a registered attendee.
func CancelRegistration(ctx context.Context, id int64) (*models.EventRegistration, error) {
	row, err := registrationRow(ctx, id)
	if err != nil {
		return nil, err
	}
	if row.Status != models.RegistrationRegistered {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "Registrasi tidak dapat dibatalkan.")
	}

	if err := model.Update(ctx, row, db.Values{"status": models.RegistrationCancelled}); err != nil {
		return nil, err
	}

	return row, nil
}

// MarkAttended records that a registered attendee came.
func MarkAttended(ctx context.Context, id int64) (*models.EventRegistration, error) {
	row, err := registrationRow(ctx, id)
	if err != nil {
		return nil, err
	}
	if row.Status != models.RegistrationRegistered {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "Registrasi tidak dapat ditandai hadir.")
	}

	if err := model.Update(ctx, row, db.Values{"status": models.RegistrationAttended}); err != nil {
		return nil, err
	}

	return row, nil
}

// EventRegistrations lists an event's registrations.
func EventRegistrations(ctx context.Context, eventID int64) ([]models.EventRegistration, error) {
	schoolID, err := platform.SchoolID(ctx)
	if err != nil {
		return nil, err
	}

	event, err := model.Query[models.SchoolEvent]().WhereEq("id", eventID).WhereEq("school_id", schoolID).First(ctx)
	if err != nil {
		if db.IsNotFound(err) {
			return nil, web.Errorf(http.StatusNotFound, "Event tidak ditemukan.")
		}

		return nil, err
	}

	return model.Query[models.EventRegistration]().WhereEq("event_id", event.ID).OrderBy("id").Get(ctx)
}

func eventRow(ctx context.Context, id int64) (*models.SchoolEvent, error) {
	schoolID, err := platform.SchoolID(ctx)
	if err != nil {
		return nil, err
	}

	row, err := model.Query[models.SchoolEvent]().WhereEq("id", id).WhereEq("school_id", schoolID).First(ctx)
	if err != nil {
		if db.IsNotFound(err) {
			return nil, web.Errorf(http.StatusNotFound, "Event tidak ditemukan.")
		}

		return nil, err
	}

	return &row, nil
}

func registrationRow(ctx context.Context, id int64) (*models.EventRegistration, error) {
	schoolID, err := platform.SchoolID(ctx)
	if err != nil {
		return nil, err
	}

	row, err := model.Query[models.EventRegistration]().WhereEq("id", id).WhereEq("school_id", schoolID).First(ctx)
	if err != nil {
		if db.IsNotFound(err) {
			return nil, web.Errorf(http.StatusNotFound, "Registrasi tidak ditemukan.")
		}

		return nil, err
	}

	return &row, nil
}

func attendeeError(err error, label string) error {
	if db.IsNotFound(err) {
		return web.Errorf(http.StatusNotFound, "%s tidak ditemukan.", label)
	}

	return err
}
