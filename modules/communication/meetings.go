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
	// PermissionMeetingsView guards reading meetings.
	PermissionMeetingsView = "communication.meetings.view"
	// PermissionMeetingsManage guards creating and booking meetings.
	PermissionMeetingsManage = "communication.meetings.manage"
)

// MeetingSlotInput describes a teacher's available slot.
type MeetingSlotInput struct {
	TeacherID int64
	StartsAt  time.Time
	EndsAt    time.Time
	Location  string
}

// MeetingBookingInput describes a parent's booking of a slot.
type MeetingBookingInput struct {
	StudentID int64
	BookedBy  *int64
	Agenda    string
}

// CreateMeetingSlot adds an available slot for the school in ctx.
func CreateMeetingSlot(ctx context.Context, in MeetingSlotInput) (*models.ParentTeacherMeeting, error) {
	schoolID, err := platform.SchoolID(ctx)
	if err != nil {
		return nil, err
	}

	teacher, err := model.Query[peoplemodels.Teacher]().WhereEq("id", in.TeacherID).WhereEq("school_id", schoolID).First(ctx)
	if err != nil {
		if db.IsNotFound(err) {
			return nil, web.Errorf(http.StatusNotFound, "Guru tidak ditemukan.")
		}

		return nil, err
	}
	if teacher.EmploymentStatus != peoplemodels.EmploymentStatusActive {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "Guru tidak aktif.")
	}

	if in.StartsAt.IsZero() || in.EndsAt.IsZero() || !in.EndsAt.After(in.StartsAt) {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "Waktu pertemuan tidak valid.")
	}

	location := strings.TrimSpace(in.Location)
	if len(location) > 255 {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "Lokasi maksimal 255 karakter.")
	}
	var locationPtr *string
	if location != "" {
		locationPtr = &location
	}

	overlap, err := model.Query[models.ParentTeacherMeeting]().
		WhereEq("teacher_id", teacher.ID).
		Where("starts_at", "<", in.EndsAt.UTC()).
		Where("ends_at", ">", in.StartsAt.UTC()).
		Exists(ctx)
	if err != nil {
		return nil, err
	}
	if overlap {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "Slot guru bertumpuk dengan slot lain.")
	}

	row := &models.ParentTeacherMeeting{
		SchoolID:  schoolID,
		TeacherID: teacher.ID,
		StartsAt:  in.StartsAt.UTC(),
		EndsAt:    in.EndsAt.UTC(),
		Location:  locationPtr,
		Status:    models.MeetingAvailable,
	}
	if err := model.Create(ctx, row); err != nil {
		if db.IsUniqueViolation(err) {
			return nil, web.Errorf(http.StatusUnprocessableEntity, "Slot pada waktu itu sudah ada.")
		}

		return nil, err
	}

	return row, nil
}

// MeetingSlots lists a teacher's slots.
func MeetingSlots(ctx context.Context, teacherID int64) ([]models.ParentTeacherMeeting, error) {
	schoolID, err := platform.SchoolID(ctx)
	if err != nil {
		return nil, err
	}

	teacher, err := model.Query[peoplemodels.Teacher]().WhereEq("id", teacherID).WhereEq("school_id", schoolID).First(ctx)
	if err != nil {
		if db.IsNotFound(err) {
			return nil, web.Errorf(http.StatusNotFound, "Guru tidak ditemukan.")
		}

		return nil, err
	}

	return model.Query[models.ParentTeacherMeeting]().WhereEq("teacher_id", teacher.ID).OrderBy("starts_at").Get(ctx)
}

// BookMeeting reserves an available slot for a student.
func BookMeeting(ctx context.Context, slotID int64, in MeetingBookingInput) (*models.ParentTeacherMeeting, error) {
	slot, err := meetingRow(ctx, slotID)
	if err != nil {
		return nil, err
	}
	if slot.Status != models.MeetingAvailable {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "Slot tidak tersedia.")
	}

	student, err := model.Query[peoplemodels.Student]().WhereEq("id", in.StudentID).WhereEq("school_id", slot.SchoolID).First(ctx)
	if err != nil {
		if db.IsNotFound(err) {
			return nil, web.Errorf(http.StatusNotFound, "Siswa tidak ditemukan.")
		}

		return nil, err
	}

	agenda := strings.TrimSpace(in.Agenda)
	if len(agenda) > 5000 {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "Agenda maksimal 5000 karakter.")
	}
	var agendaPtr *string
	if agenda != "" {
		agendaPtr = &agenda
	}

	if err := model.Update(ctx, slot, db.Values{
		"student_id": student.ID,
		"booked_by":  in.BookedBy,
		"agenda":     agendaPtr,
		"status":     models.MeetingBooked,
		"booked_at":  date.Now(ctx).UTC(),
	}); err != nil {
		return nil, err
	}

	return slot, nil
}

// CancelMeeting cancels a booked slot.
func CancelMeeting(ctx context.Context, slotID int64) (*models.ParentTeacherMeeting, error) {
	slot, err := meetingRow(ctx, slotID)
	if err != nil {
		return nil, err
	}
	if slot.Status != models.MeetingBooked {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "Pertemuan tidak dapat dibatalkan.")
	}

	if err := model.Update(ctx, slot, db.Values{"status": models.MeetingCancelled}); err != nil {
		return nil, err
	}

	return slot, nil
}

// CompleteMeeting closes a booked slot with notes.
func CompleteMeeting(ctx context.Context, slotID int64, notes string) (*models.ParentTeacherMeeting, error) {
	slot, err := meetingRow(ctx, slotID)
	if err != nil {
		return nil, err
	}
	if slot.Status != models.MeetingBooked {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "Pertemuan tidak dapat diselesaikan.")
	}

	notes = strings.TrimSpace(notes)
	if len(notes) > 5000 {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "Catatan maksimal 5000 karakter.")
	}
	var notesPtr *string
	if notes != "" {
		notesPtr = &notes
	}

	if err := model.Update(ctx, slot, db.Values{
		"notes":        notesPtr,
		"status":       models.MeetingCompleted,
		"completed_at": date.Now(ctx).UTC(),
	}); err != nil {
		return nil, err
	}

	return slot, nil
}

func meetingRow(ctx context.Context, id int64) (*models.ParentTeacherMeeting, error) {
	schoolID, err := platform.SchoolID(ctx)
	if err != nil {
		return nil, err
	}

	row, err := model.Query[models.ParentTeacherMeeting]().WhereEq("id", id).WhereEq("school_id", schoolID).First(ctx)
	if err != nil {
		if db.IsNotFound(err) {
			return nil, web.Errorf(http.StatusNotFound, "Pertemuan tidak ditemukan.")
		}

		return nil, err
	}

	return &row, nil
}
