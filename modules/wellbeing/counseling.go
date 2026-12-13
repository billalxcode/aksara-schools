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

	peoplemodels "app/modules/people/models"
	"app/modules/platform"
	wellbeingmodels "app/modules/wellbeing/models"
)

const (
	// PermissionCounselingView guards reading counseling records.
	PermissionCounselingView = "wellbeing.counseling.view"
	// PermissionCounselingManage guards changing counseling records.
	PermissionCounselingManage = "wellbeing.counseling.manage"
)

// CaseInput describes a counseling case.
type CaseInput struct {
	StudentID   int64
	CounselorID *int64
	Category    wellbeingmodels.CounselingCategory
	Urgency     wellbeingmodels.CounselingUrgency
	Summary     string
}

// SessionInput describes a counseling session.
type SessionInput struct {
	CounselorID *int64
	ScheduledAt *time.Time
	Notes       string
}

// CreateCase opens a counseling case for the school in ctx.
func CreateCase(ctx context.Context, in CaseInput) (*wellbeingmodels.CounselingCase, error) {
	schoolID, err := platform.SchoolID(ctx)
	if err != nil {
		return nil, err
	}

	student, err := studentOfSchool(ctx, schoolID, in.StudentID)
	if err != nil {
		return nil, err
	}

	if in.CounselorID != nil {
		if err := activeTeacher(ctx, schoolID, *in.CounselorID); err != nil {
			return nil, err
		}
	}

	category := in.Category
	if category == "" {
		category = wellbeingmodels.CounselingPersonal
	}
	if !category.Valid() {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "Kategori konseling tidak valid.")
	}

	urgency := in.Urgency
	if urgency == "" {
		urgency = wellbeingmodels.CounselingUrgencyNormal
	}
	if !urgency.Valid() {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "Urgensi tidak valid.")
	}

	summary := strings.TrimSpace(in.Summary)
	if len(summary) > 5000 {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "Ringkasan maksimal 5000 karakter.")
	}
	var summaryPtr *string
	if summary != "" {
		summaryPtr = &summary
	}

	row := &wellbeingmodels.CounselingCase{
		SchoolID:    schoolID,
		StudentID:   student.ID,
		CounselorID: in.CounselorID,
		Category:    category,
		Urgency:     urgency,
		Status:      wellbeingmodels.CounselingStatusOpen,
		OpenedOn:    date.Of(date.Now(ctx)),
		Summary:     summaryPtr,
	}
	if err := model.Create(ctx, row); err != nil {
		return nil, err
	}

	return row, nil
}

// Cases lists counseling cases, optionally for one student, newest first.
func Cases(ctx context.Context, studentID int64) ([]wellbeingmodels.CounselingCase, error) {
	schoolID, err := platform.SchoolID(ctx)
	if err != nil {
		return nil, err
	}

	query := model.Query[wellbeingmodels.CounselingCase]().WhereEq("school_id", schoolID)
	if studentID != 0 {
		student, err := studentOfSchool(ctx, schoolID, studentID)
		if err != nil {
			return nil, err
		}
		query = query.WhereEq("student_id", student.ID)
	}

	return query.OrderByDesc("id").Get(ctx)
}

// Case returns one case of the school in ctx.
func Case(ctx context.Context, id int64) (*wellbeingmodels.CounselingCase, error) {
	return caseRow(ctx, id)
}

// AddSession schedules a session for a case.
func AddSession(ctx context.Context, caseID int64, in SessionInput) (*wellbeingmodels.CounselingSession, error) {
	current, err := caseRow(ctx, caseID)
	if err != nil {
		return nil, err
	}

	if in.CounselorID != nil {
		if err := activeTeacher(ctx, current.SchoolID, *in.CounselorID); err != nil {
			return nil, err
		}
	}

	var scheduledAt *time.Time
	if in.ScheduledAt != nil {
		value := in.ScheduledAt.UTC()
		scheduledAt = &value
	}

	notes := strings.TrimSpace(in.Notes)
	if len(notes) > 5000 {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "Catatan maksimal 5000 karakter.")
	}
	var notesPtr *string
	if notes != "" {
		notesPtr = &notes
	}

	row := &wellbeingmodels.CounselingSession{
		SchoolID:    current.SchoolID,
		CaseID:      current.ID,
		CounselorID: in.CounselorID,
		ScheduledAt: scheduledAt,
		Notes:       notesPtr,
		Status:      wellbeingmodels.SessionScheduled,
	}
	if err := model.Create(ctx, row); err != nil {
		return nil, err
	}

	return row, nil
}

// CompleteSession records a held session with its notes.
func CompleteSession(ctx context.Context, sessionID int64, notes string) (*wellbeingmodels.CounselingSession, error) {
	schoolID, err := platform.SchoolID(ctx)
	if err != nil {
		return nil, err
	}

	row, err := model.Query[wellbeingmodels.CounselingSession]().WhereEq("id", sessionID).WhereEq("school_id", schoolID).First(ctx)
	if err != nil {
		if db.IsNotFound(err) {
			return nil, web.Errorf(http.StatusNotFound, "Sesi tidak ditemukan.")
		}

		return nil, err
	}
	if row.Status != wellbeingmodels.SessionScheduled {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "Sesi sudah selesai.")
	}

	notes = strings.TrimSpace(notes)
	if len(notes) > 5000 {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "Catatan maksimal 5000 karakter.")
	}

	values := db.Values{
		"status":  wellbeingmodels.SessionCompleted,
		"held_at": date.Now(ctx).UTC(),
	}
	if notes != "" {
		values["notes"] = &notes
	}

	if err := model.Update(ctx, &row, values); err != nil {
		return nil, err
	}

	return &row, nil
}

// CaseSessions lists a case's sessions.
func CaseSessions(ctx context.Context, caseID int64) ([]wellbeingmodels.CounselingSession, error) {
	current, err := caseRow(ctx, caseID)
	if err != nil {
		return nil, err
	}

	return model.Query[wellbeingmodels.CounselingSession]().WhereEq("case_id", current.ID).OrderBy("id").Get(ctx)
}

// CloseCase ends an open or active case.
func CloseCase(ctx context.Context, caseID int64, summary string) (*wellbeingmodels.CounselingCase, error) {
	row, err := caseRow(ctx, caseID)
	if err != nil {
		return nil, err
	}
	if row.Status == wellbeingmodels.CounselingStatusClosed {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "Kasus sudah ditutup.")
	}

	summary = strings.TrimSpace(summary)
	if len(summary) > 5000 {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "Ringkasan maksimal 5000 karakter.")
	}

	values := db.Values{
		"status":    wellbeingmodels.CounselingStatusClosed,
		"closed_on": date.Of(date.Now(ctx)),
	}
	if summary != "" {
		values["summary"] = &summary
	}

	if err := model.Update(ctx, row, values); err != nil {
		return nil, err
	}

	return row, nil
}

func caseRow(ctx context.Context, id int64) (*wellbeingmodels.CounselingCase, error) {
	schoolID, err := platform.SchoolID(ctx)
	if err != nil {
		return nil, err
	}

	row, err := model.Query[wellbeingmodels.CounselingCase]().WhereEq("id", id).WhereEq("school_id", schoolID).First(ctx)
	if err != nil {
		if db.IsNotFound(err) {
			return nil, web.Errorf(http.StatusNotFound, "Kasus konseling tidak ditemukan.")
		}

		return nil, err
	}

	return &row, nil
}

func studentOfSchool(ctx context.Context, schoolID, id int64) (peoplemodels.Student, error) {
	student, err := model.Query[peoplemodels.Student]().WhereEq("id", id).WhereEq("school_id", schoolID).First(ctx)
	if err != nil {
		if db.IsNotFound(err) {
			return student, web.Errorf(http.StatusNotFound, "Siswa tidak ditemukan.")
		}

		return student, err
	}

	return student, nil
}

func activeTeacher(ctx context.Context, schoolID, id int64) error {
	teacher, err := model.Query[peoplemodels.Teacher]().WhereEq("id", id).WhereEq("school_id", schoolID).First(ctx)
	if err != nil {
		if db.IsNotFound(err) {
			return web.Errorf(http.StatusNotFound, "Konselor tidak ditemukan.")
		}

		return err
	}
	if teacher.EmploymentStatus != peoplemodels.EmploymentStatusActive {
		return web.Errorf(http.StatusUnprocessableEntity, "Konselor tidak aktif.")
	}

	return nil
}
