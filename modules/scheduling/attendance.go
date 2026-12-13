package scheduling

import (
	"context"
	"net/http"
	"strings"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/web"

	academicsmodels "app/modules/academics/models"
	peoplemodels "app/modules/people/models"
	"app/modules/platform"
	schedmodels "app/modules/scheduling/models"
)

// PermissionAttendanceManage guards student attendance.
const PermissionAttendanceManage = "scheduling.attendance.manage"

// AttendanceInput describes one mark.
type AttendanceInput struct {
	StudentID  int64
	ClassID    int64
	Date       date.Date
	PeriodID   *int64
	Status     schedmodels.AttendanceStatus
	Note       string
	RecordedBy *int64
}

// RecordAttendance stores or replaces a student's mark for a date and
// optional period.
func RecordAttendance(ctx context.Context, in AttendanceInput) (*schedmodels.AttendanceRecord, error) {
	schoolID, err := platform.SchoolID(ctx)
	if err != nil {
		return nil, err
	}

	student, err := model.Query[peoplemodels.Student]().WhereEq("id", in.StudentID).WhereEq("school_id", schoolID).First(ctx)
	if err != nil {
		if db.IsNotFound(err) {
			return nil, web.Errorf(http.StatusNotFound, "Siswa tidak ditemukan.")
		}

		return nil, err
	}

	class, err := model.Query[academicsmodels.Class]().WhereEq("id", in.ClassID).WhereEq("school_id", schoolID).First(ctx)
	if err != nil {
		if db.IsNotFound(err) {
			return nil, web.Errorf(http.StatusNotFound, "Kelas tidak ditemukan.")
		}

		return nil, err
	}

	if in.PeriodID != nil {
		if _, err := model.Query[schedmodels.TimetablePeriod]().WhereEq("id", *in.PeriodID).WhereEq("school_id", schoolID).First(ctx); err != nil {
			if db.IsNotFound(err) {
				return nil, web.Errorf(http.StatusNotFound, "Period tidak ditemukan.")
			}

			return nil, err
		}
	}

	if !in.Status.Valid() {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "Status kehadiran tidak valid.")
	}
	if in.Date.IsZero() {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "Tanggal wajib diisi.")
	}

	note := strings.TrimSpace(in.Note)
	if len(note) > 255 {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "Catatan maksimal 255 karakter.")
	}
	var notePtr *string
	if note != "" {
		notePtr = &note
	}

	enrolled, err := model.Query[peoplemodels.Enrollment]().
		WhereEq("student_id", student.ID).
		WhereEq("class_id", class.ID).
		WhereNull("ended_on").
		Exists(ctx)
	if err != nil {
		return nil, err
	}
	if !enrolled {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "Siswa tidak terdaftar aktif di kelas ini.")
	}

	existing, err := attendanceRow(ctx, student.ID, in.Date, in.PeriodID)
	if err != nil {
		return nil, err
	}
	if existing != nil {
		if err := model.Update(ctx, existing, db.Values{
			"status":      in.Status,
			"note":        notePtr,
			"recorded_by": in.RecordedBy,
		}); err != nil {
			return nil, err
		}

		return existing, nil
	}

	row := &schedmodels.AttendanceRecord{
		SchoolID:       schoolID,
		StudentID:      student.ID,
		ClassID:        class.ID,
		AcademicYearID: class.AcademicYearID,
		Date:           in.Date,
		PeriodID:       in.PeriodID,
		Status:         in.Status,
		Note:           notePtr,
		RecordedBy:     in.RecordedBy,
	}
	if err := model.Create(ctx, row); err != nil {
		if db.IsUniqueViolation(err) {
			return nil, web.Errorf(http.StatusUnprocessableEntity, "Kehadiran sudah tercatat.")
		}

		return nil, err
	}

	return row, nil
}

// ClassAttendance lists one class's marks on a date.
func ClassAttendance(ctx context.Context, classID int64, on date.Date) ([]schedmodels.AttendanceRecord, error) {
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

	return model.Query[schedmodels.AttendanceRecord]().
		WhereEq("class_id", class.ID).
		WhereEq("date", on).
		OrderBy("student_id").
		Get(ctx)
}

// StudentAttendance lists a student's marks in a date range, newest first.
// Zero dates default to the last 30 days.
func StudentAttendance(ctx context.Context, studentID int64, from, to date.Date) ([]schedmodels.AttendanceRecord, error) {
	schoolID, err := platform.SchoolID(ctx)
	if err != nil {
		return nil, err
	}

	student, err := model.Query[peoplemodels.Student]().WhereEq("id", studentID).WhereEq("school_id", schoolID).First(ctx)
	if err != nil {
		if db.IsNotFound(err) {
			return nil, web.Errorf(http.StatusNotFound, "Siswa tidak ditemukan.")
		}

		return nil, err
	}

	from, to, err = attendanceRange(ctx, from, to)
	if err != nil {
		return nil, err
	}

	return model.Query[schedmodels.AttendanceRecord]().
		WhereEq("student_id", student.ID).
		WhereBetween("date", from, to).
		OrderByDesc("date").
		OrderByDesc("id").
		Get(ctx)
}

// AttendanceSummaryOf counts a student's marks per status in a date range.
func AttendanceSummaryOf(ctx context.Context, studentID int64, from, to date.Date) (map[schedmodels.AttendanceStatus]int, error) {
	records, err := StudentAttendance(ctx, studentID, from, to)
	if err != nil {
		return nil, err
	}

	summary := make(map[schedmodels.AttendanceStatus]int, len(records))
	for _, record := range records {
		summary[record.Status]++
	}

	return summary, nil
}

func attendanceRow(ctx context.Context, studentID int64, on date.Date, periodID *int64) (*schedmodels.AttendanceRecord, error) {
	query := model.Query[schedmodels.AttendanceRecord]().WhereEq("student_id", studentID).WhereEq("date", on)
	if periodID == nil {
		query = query.WhereNull("period_id")
	} else {
		query = query.WhereEq("period_id", *periodID)
	}

	row, err := query.First(ctx)
	if err != nil {
		if db.IsNotFound(err) {
			return nil, nil
		}

		return nil, err
	}

	return &row, nil
}

func attendanceRange(ctx context.Context, from, to date.Date) (date.Date, date.Date, error) {
	today := date.Of(date.Now(ctx))
	if to.IsZero() {
		to = today
	}
	if from.IsZero() {
		from = to.AddDays(-30)
	}
	if from.After(to) {
		return from, to, web.Errorf(http.StatusUnprocessableEntity, "Rentang tanggal tidak valid.")
	}

	return from, to, nil
}
