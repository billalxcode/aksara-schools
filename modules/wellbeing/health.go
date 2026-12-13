package wellbeing

import (
	"context"
	"net/http"
	"strings"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/modules/platform"
	wellbeingmodels "app/modules/wellbeing/models"
)

const (
	// PermissionHealthView guards reading student health records.
	PermissionHealthView = "wellbeing.health.view"
	// PermissionHealthManage guards changing student health records.
	PermissionHealthManage = "wellbeing.health.manage"
)

// HealthNoteInput describes a health note.
type HealthNoteInput struct {
	StudentID   int64
	Category    wellbeingmodels.HealthNoteCategory
	Description string
	RecordedOn  date.Date
	RecordedBy  *int64
}

// HealthVisitInput describes a clinic visit.
type HealthVisitInput struct {
	StudentID  int64
	VisitedAt  time.Time
	Complaint  string
	AttendedBy *int64
}

// AddHealthNote stores a health note for the school in ctx.
func AddHealthNote(ctx context.Context, in HealthNoteInput) (*wellbeingmodels.HealthNote, error) {
	schoolID, err := platform.SchoolID(ctx)
	if err != nil {
		return nil, err
	}

	student, err := studentOfSchool(ctx, schoolID, in.StudentID)
	if err != nil {
		return nil, err
	}

	category := in.Category
	if category == "" {
		category = wellbeingmodels.HealthNoteOther
	}
	if !category.Valid() {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "Kategori kesehatan tidak valid.")
	}

	description := strings.TrimSpace(in.Description)
	if description == "" || len(description) > 5000 {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "Deskripsi wajib diisi maksimal 5000 karakter.")
	}

	recordedOn := in.RecordedOn
	if recordedOn.IsZero() {
		recordedOn = date.Of(date.Now(ctx))
	}
	if recordedOn.After(date.Of(date.Now(ctx))) {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "Tanggal catatan tidak boleh di masa depan.")
	}

	row := &wellbeingmodels.HealthNote{
		SchoolID:    schoolID,
		StudentID:   student.ID,
		Category:    category,
		Description: description,
		RecordedOn:  recordedOn,
		RecordedBy:  in.RecordedBy,
	}
	if err := model.Create(ctx, row); err != nil {
		return nil, err
	}

	return row, nil
}

// HealthNotes lists a student's health notes, newest first.
func HealthNotes(ctx context.Context, studentID int64) ([]wellbeingmodels.HealthNote, error) {
	schoolID, err := platform.SchoolID(ctx)
	if err != nil {
		return nil, err
	}

	student, err := studentOfSchool(ctx, schoolID, studentID)
	if err != nil {
		return nil, err
	}

	return model.Query[wellbeingmodels.HealthNote]().
		WhereEq("student_id", student.ID).
		OrderByDesc("recorded_on").
		OrderByDesc("id").
		Get(ctx)
}

// RecordHealthVisit records an open clinic visit.
func RecordHealthVisit(ctx context.Context, in HealthVisitInput) (*wellbeingmodels.HealthVisit, error) {
	schoolID, err := platform.SchoolID(ctx)
	if err != nil {
		return nil, err
	}

	student, err := studentOfSchool(ctx, schoolID, in.StudentID)
	if err != nil {
		return nil, err
	}

	visitedAt := in.VisitedAt
	if visitedAt.IsZero() {
		visitedAt = date.Now(ctx).UTC()
	}
	if visitedAt.After(date.Now(ctx)) {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "Waktu kunjungan tidak boleh di masa depan.")
	}

	complaint := strings.TrimSpace(in.Complaint)
	if complaint == "" || len(complaint) > 2000 {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "Keluhan wajib diisi maksimal 2000 karakter.")
	}

	row := &wellbeingmodels.HealthVisit{
		SchoolID:   schoolID,
		StudentID:  student.ID,
		VisitedAt:  visitedAt.UTC(),
		Complaint:  complaint,
		AttendedBy: in.AttendedBy,
		Status:     wellbeingmodels.HealthVisitOpen,
	}
	if err := model.Create(ctx, row); err != nil {
		return nil, err
	}

	return row, nil
}

// ResolveHealthVisit records the action and closes an open visit.
func ResolveHealthVisit(ctx context.Context, id int64, status wellbeingmodels.HealthVisitStatus, action string) (*wellbeingmodels.HealthVisit, error) {
	schoolID, err := platform.SchoolID(ctx)
	if err != nil {
		return nil, err
	}

	row, err := model.Query[wellbeingmodels.HealthVisit]().WhereEq("id", id).WhereEq("school_id", schoolID).First(ctx)
	if err != nil {
		if db.IsNotFound(err) {
			return nil, web.Errorf(http.StatusNotFound, "Kunjungan tidak ditemukan.")
		}

		return nil, err
	}
	if row.Status != wellbeingmodels.HealthVisitOpen {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "Kunjungan sudah diselesaikan.")
	}
	if !status.Valid() || status == wellbeingmodels.HealthVisitOpen {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "Status penyelesaian tidak valid.")
	}

	action = strings.TrimSpace(action)
	if len(action) > 2000 {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "Tindakan maksimal 2000 karakter.")
	}

	values := db.Values{
		"status":      status,
		"resolved_at": date.Now(ctx).UTC(),
	}
	if action != "" {
		values["action"] = &action
	}

	if err := model.Update(ctx, &row, values); err != nil {
		return nil, err
	}

	return &row, nil
}

// HealthVisits lists a student's clinic visits, newest first.
func HealthVisits(ctx context.Context, studentID int64) ([]wellbeingmodels.HealthVisit, error) {
	schoolID, err := platform.SchoolID(ctx)
	if err != nil {
		return nil, err
	}

	student, err := studentOfSchool(ctx, schoolID, studentID)
	if err != nil {
		return nil, err
	}

	return model.Query[wellbeingmodels.HealthVisit]().
		WhereEq("student_id", student.ID).
		OrderByDesc("visited_at").
		OrderByDesc("id").
		Get(ctx)
}
