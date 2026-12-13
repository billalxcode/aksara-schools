package scheduling

import (
	"context"
	"net/http"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/web"

	academicsmodels "app/modules/academics/models"
	peoplemodels "app/modules/people/models"
	"app/modules/platform"
	schedmodels "app/modules/scheduling/models"
)

// PermissionTimetableManage guards timetable periods and schedule entries.
const PermissionTimetableManage = "scheduling.timetable.manage"

// PeriodInput describes one timetable period.
type PeriodInput struct {
	Name           string
	Sequence       int
	StartsAtMinute int
	EndsAtMinute   int
	IsBreak        bool
}

// ScheduleInput describes one lesson slot.
type ScheduleInput struct {
	ClassID   int64
	SubjectID int64
	TeacherID int64
	PeriodID  int64
	DayOfWeek int
	TermID    *int64
}

// CreatePeriod stores a period for the school in ctx.
func CreatePeriod(ctx context.Context, in PeriodInput) (*schedmodels.TimetablePeriod, error) {
	schoolID, err := platform.SchoolID(ctx)
	if err != nil {
		return nil, err
	}

	name := in.Name
	if name == "" || len(name) > 50 {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "Nama period wajib diisi maksimal 50 karakter.")
	}
	if in.Sequence < 1 {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "Urutan period minimal 1.")
	}
	if in.StartsAtMinute < 0 || in.StartsAtMinute > 1439 || in.EndsAtMinute < 0 || in.EndsAtMinute > 1439 || in.EndsAtMinute <= in.StartsAtMinute {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "Waktu period tidak valid.")
	}

	row := &schedmodels.TimetablePeriod{
		SchoolID:       schoolID,
		Name:           name,
		Sequence:       in.Sequence,
		StartsAtMinute: in.StartsAtMinute,
		EndsAtMinute:   in.EndsAtMinute,
		IsBreak:        in.IsBreak,
	}
	if err := model.Create(ctx, row); err != nil {
		if db.IsUniqueViolation(err) {
			return nil, web.Errorf(http.StatusUnprocessableEntity, "Urutan period sudah dipakai.")
		}

		return nil, err
	}

	return row, nil
}

// Periods lists the school's periods in order.
func Periods(ctx context.Context) ([]schedmodels.TimetablePeriod, error) {
	schoolID, err := platform.SchoolID(ctx)
	if err != nil {
		return nil, err
	}

	return model.Query[schedmodels.TimetablePeriod]().WhereEq("school_id", schoolID).OrderBy("sequence").Get(ctx)
}

// CreateSchedule places a subject and teacher in a class's slot. Class and
// teacher conflicts are refused.
func CreateSchedule(ctx context.Context, in ScheduleInput) (*schedmodels.Schedule, error) {
	schoolID, err := platform.SchoolID(ctx)
	if err != nil {
		return nil, err
	}

	class, err := model.Query[academicsmodels.Class]().WhereEq("id", in.ClassID).WhereEq("school_id", schoolID).First(ctx)
	if err != nil {
		if db.IsNotFound(err) {
			return nil, web.Errorf(http.StatusNotFound, "Kelas tidak ditemukan.")
		}

		return nil, err
	}

	if _, err := model.Query[academicsmodels.Subject]().WhereEq("id", in.SubjectID).WhereEq("school_id", schoolID).First(ctx); err != nil {
		if db.IsNotFound(err) {
			return nil, web.Errorf(http.StatusNotFound, "Mapel tidak ditemukan.")
		}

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

	period, err := model.Query[schedmodels.TimetablePeriod]().WhereEq("id", in.PeriodID).WhereEq("school_id", schoolID).First(ctx)
	if err != nil {
		if db.IsNotFound(err) {
			return nil, web.Errorf(http.StatusNotFound, "Period tidak ditemukan.")
		}

		return nil, err
	}

	if in.DayOfWeek < 1 || in.DayOfWeek > 7 {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "Hari tidak valid.")
	}

	if in.TermID != nil {
		term, err := model.Query[academicsmodels.Term]().WhereEq("id", *in.TermID).WhereEq("school_id", schoolID).First(ctx)
		if err != nil {
			if db.IsNotFound(err) {
				return nil, web.Errorf(http.StatusNotFound, "Semester tidak ditemukan.")
			}

			return nil, err
		}
		if term.AcademicYearID != class.AcademicYearID {
			return nil, web.Errorf(http.StatusUnprocessableEntity, "Semester bukan milik tahun ajaran kelas.")
		}
	}

	classBusy, err := model.Query[schedmodels.Schedule]().
		WhereEq("class_id", class.ID).
		WhereEq("day_of_week", in.DayOfWeek).
		WhereEq("period_id", period.ID).
		Exists(ctx)
	if err != nil {
		return nil, err
	}
	if classBusy {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "Kelas sudah memiliki jadwal pada slot ini.")
	}

	teacherBusy, err := model.Query[schedmodels.Schedule]().
		WhereEq("teacher_id", teacher.ID).
		WhereEq("day_of_week", in.DayOfWeek).
		WhereEq("period_id", period.ID).
		Exists(ctx)
	if err != nil {
		return nil, err
	}
	if teacherBusy {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "Guru sudah memiliki jadwal pada slot ini.")
	}

	row := &schedmodels.Schedule{
		SchoolID:       schoolID,
		AcademicYearID: class.AcademicYearID,
		TermID:         in.TermID,
		ClassID:        class.ID,
		SubjectID:      in.SubjectID,
		TeacherID:      teacher.ID,
		PeriodID:       period.ID,
		DayOfWeek:      in.DayOfWeek,
	}
	if err := model.Create(ctx, row); err != nil {
		if db.IsUniqueViolation(err) {
			return nil, web.Errorf(http.StatusUnprocessableEntity, "Slot sudah dipakai.")
		}

		return nil, err
	}

	return row, nil
}

// Schedules lists one class's schedule by day and period.
func Schedules(ctx context.Context, classID int64) ([]schedmodels.Schedule, error) {
	schoolID, err := platform.SchoolID(ctx)
	if err != nil {
		return nil, err
	}

	class, err := model.Query[academicsmodels.Class]().WhereEq("id", classID).WhereEq("school_id", schoolID).First(ctx)
	if err != nil {
		if db.IsNotFound(err) {
			return nil, web.Errorf(http.StatusNotFound, "Kelas tidak ditemukan.")
		}

		return nil, err
	}

	return model.Query[schedmodels.Schedule]().
		WhereEq("class_id", class.ID).
		OrderBy("day_of_week").
		OrderBy("period_id").
		Get(ctx)
}

// DeleteSchedule removes one schedule entry.
func DeleteSchedule(ctx context.Context, id int64) error {
	schoolID, err := platform.SchoolID(ctx)
	if err != nil {
		return err
	}

	row, err := model.Query[schedmodels.Schedule]().WhereEq("id", id).WhereEq("school_id", schoolID).First(ctx)
	if err != nil {
		if db.IsNotFound(err) {
			return web.Errorf(http.StatusNotFound, "Jadwal tidak ditemukan.")
		}

		return err
	}

	return model.Delete(ctx, &row)
}
