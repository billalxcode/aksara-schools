package scheduling

import (
	"context"
	"net/http"
	"strings"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/web"

	peoplemodels "app/modules/people/models"
	"app/modules/platform"
	schedmodels "app/modules/scheduling/models"
)

// PermissionSubstitutesManage guards substitute assignments.
const PermissionSubstitutesManage = "scheduling.substitutes.manage"

// SubstituteInput describes a cover for one schedule slot on one date.
type SubstituteInput struct {
	ScheduleID          int64
	SubstituteTeacherID int64
	Date                date.Date
	Reason              string
}

// AssignSubstitute covers a schedule slot with another active teacher.
func AssignSubstitute(ctx context.Context, in SubstituteInput) (*schedmodels.SubstituteAssignment, error) {
	schoolID, err := platform.SchoolID(ctx)
	if err != nil {
		return nil, err
	}

	schedule, err := model.Query[schedmodels.Schedule]().WhereEq("id", in.ScheduleID).WhereEq("school_id", schoolID).First(ctx)
	if err != nil {
		if db.IsNotFound(err) {
			return nil, web.Errorf(http.StatusNotFound, "Jadwal tidak ditemukan.")
		}

		return nil, err
	}

	substitute, err := model.Query[peoplemodels.Teacher]().WhereEq("id", in.SubstituteTeacherID).WhereEq("school_id", schoolID).First(ctx)
	if err != nil {
		if db.IsNotFound(err) {
			return nil, web.Errorf(http.StatusNotFound, "Guru pengganti tidak ditemukan.")
		}

		return nil, err
	}
	if substitute.EmploymentStatus != peoplemodels.EmploymentStatusActive {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "Guru pengganti tidak aktif.")
	}
	if substitute.ID == schedule.TeacherID {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "Guru pengganti harus berbeda dari guru asli.")
	}

	if in.Date.IsZero() {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "Tanggal wajib diisi.")
	}

	reason := strings.TrimSpace(in.Reason)
	if reason == "" || len(reason) > 255 {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "Alasan wajib diisi maksimal 255 karakter.")
	}

	busy, err := model.Query[schedmodels.Schedule]().
		WhereEq("teacher_id", substitute.ID).
		WhereEq("day_of_week", schedule.DayOfWeek).
		WhereEq("period_id", schedule.PeriodID).
		Exists(ctx)
	if err != nil {
		return nil, err
	}
	if busy {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "Guru pengganti sudah memiliki jadwal pada slot ini.")
	}

	existing, err := model.Query[schedmodels.SubstituteAssignment]().
		WhereEq("schedule_id", schedule.ID).
		WhereEq("date", in.Date).
		Exists(ctx)
	if err != nil {
		return nil, err
	}
	if existing {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "Slot sudah memiliki guru pengganti pada tanggal ini.")
	}

	row := &schedmodels.SubstituteAssignment{
		SchoolID:            schoolID,
		ScheduleID:          schedule.ID,
		OriginalTeacherID:   schedule.TeacherID,
		SubstituteTeacherID: substitute.ID,
		Date:                in.Date,
		Reason:              reason,
		Status:              schedmodels.SubstituteStatusAssigned,
	}
	if err := model.Create(ctx, row); err != nil {
		if db.IsUniqueViolation(err) {
			return nil, web.Errorf(http.StatusUnprocessableEntity, "Slot sudah memiliki guru pengganti pada tanggal ini.")
		}

		return nil, err
	}

	return row, nil
}

// CompleteSubstitute marks an assigned cover as taught.
func CompleteSubstitute(ctx context.Context, id int64) (*schedmodels.SubstituteAssignment, error) {
	row, err := substituteRow(ctx, id)
	if err != nil {
		return nil, err
	}
	if row.Status != schedmodels.SubstituteStatusAssigned {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "Penugasan tidak aktif.")
	}

	if err := model.Update(ctx, row, db.Values{"status": schedmodels.SubstituteStatusCompleted}); err != nil {
		return nil, err
	}

	return row, nil
}

// CancelSubstitute cancels an assigned cover.
func CancelSubstitute(ctx context.Context, id int64) error {
	row, err := substituteRow(ctx, id)
	if err != nil {
		return err
	}
	if row.Status != schedmodels.SubstituteStatusAssigned {
		return web.Errorf(http.StatusUnprocessableEntity, "Penugasan tidak aktif.")
	}

	return model.Update(ctx, row, db.Values{"status": schedmodels.SubstituteStatusCancelled})
}

// SubstituteAssignments lists covers, optionally for one date, newest first.
func SubstituteAssignments(ctx context.Context, on date.Date) ([]schedmodels.SubstituteAssignment, error) {
	schoolID, err := platform.SchoolID(ctx)
	if err != nil {
		return nil, err
	}

	query := model.Query[schedmodels.SubstituteAssignment]().WhereEq("school_id", schoolID)
	if !on.IsZero() {
		query = query.WhereEq("date", on)
	}

	return query.OrderByDesc("date").OrderByDesc("id").Get(ctx)
}

func substituteRow(ctx context.Context, id int64) (*schedmodels.SubstituteAssignment, error) {
	schoolID, err := platform.SchoolID(ctx)
	if err != nil {
		return nil, err
	}

	row, err := model.Query[schedmodels.SubstituteAssignment]().WhereEq("id", id).WhereEq("school_id", schoolID).First(ctx)
	if err != nil {
		if db.IsNotFound(err) {
			return nil, web.Errorf(http.StatusNotFound, "Penugasan tidak ditemukan.")
		}

		return nil, err
	}

	return &row, nil
}
