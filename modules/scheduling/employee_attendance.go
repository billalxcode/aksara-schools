package scheduling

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
	schedmodels "app/modules/scheduling/models"
)

// EmployeeAttendanceInput describes one mark for a teacher or a staff member.
type EmployeeAttendanceInput struct {
	TeacherID  *int64
	StaffID    *int64
	Date       date.Date
	Status     schedmodels.AttendanceStatus
	CheckInAt  *time.Time
	CheckOutAt *time.Time
	Note       string
	RecordedBy *int64
}

// RecordEmployeeAttendance stores or replaces a teacher's or staff member's
// mark for a date.
func RecordEmployeeAttendance(ctx context.Context, in EmployeeAttendanceInput) (*schedmodels.EmployeeAttendance, error) {
	schoolID, err := platform.SchoolID(ctx)
	if err != nil {
		return nil, err
	}

	if (in.TeacherID == nil) == (in.StaffID == nil) {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "Isi tepat satu guru atau staff.")
	}

	if in.TeacherID != nil {
		if _, err := model.Query[peoplemodels.Teacher]().WhereEq("id", *in.TeacherID).WhereEq("school_id", schoolID).First(ctx); err != nil {
			if db.IsNotFound(err) {
				return nil, web.Errorf(http.StatusNotFound, "Guru tidak ditemukan.")
			}

			return nil, err
		}
	}
	if in.StaffID != nil {
		if _, err := model.Query[peoplemodels.Staff]().WhereEq("id", *in.StaffID).WhereEq("school_id", schoolID).First(ctx); err != nil {
			if db.IsNotFound(err) {
				return nil, web.Errorf(http.StatusNotFound, "Staff tidak ditemukan.")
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
	if in.CheckInAt != nil && in.CheckOutAt != nil && !in.CheckOutAt.After(*in.CheckInAt) {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "Jam keluar harus setelah jam masuk.")
	}

	note := strings.TrimSpace(in.Note)
	if len(note) > 255 {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "Catatan maksimal 255 karakter.")
	}
	var notePtr *string
	if note != "" {
		notePtr = &note
	}

	existing, err := employeeAttendanceRow(ctx, in.TeacherID, in.StaffID, in.Date)
	if err != nil {
		return nil, err
	}
	if existing != nil {
		if err := model.Update(ctx, existing, db.Values{
			"status":       in.Status,
			"check_in_at":  in.CheckInAt,
			"check_out_at": in.CheckOutAt,
			"note":         notePtr,
			"recorded_by":  in.RecordedBy,
		}); err != nil {
			return nil, err
		}

		return existing, nil
	}

	row := &schedmodels.EmployeeAttendance{
		SchoolID:   schoolID,
		TeacherID:  in.TeacherID,
		StaffID:    in.StaffID,
		Date:       in.Date,
		Status:     in.Status,
		CheckInAt:  in.CheckInAt,
		CheckOutAt: in.CheckOutAt,
		Note:       notePtr,
		RecordedBy: in.RecordedBy,
	}
	if err := model.Create(ctx, row); err != nil {
		if db.IsUniqueViolation(err) {
			return nil, web.Errorf(http.StatusUnprocessableEntity, "Kehadiran sudah tercatat.")
		}

		return nil, err
	}

	return row, nil
}

// EmployeeAttendance lists the school's marks on a date.
func EmployeeAttendance(ctx context.Context, on date.Date) ([]schedmodels.EmployeeAttendance, error) {
	schoolID, err := platform.SchoolID(ctx)
	if err != nil {
		return nil, err
	}
	if on.IsZero() {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "Tanggal wajib diisi.")
	}

	return model.Query[schedmodels.EmployeeAttendance]().
		WhereEq("school_id", schoolID).
		WhereEq("date", on).
		OrderBy("id").
		Get(ctx)
}

func employeeAttendanceRow(ctx context.Context, teacherID, staffID *int64, on date.Date) (*schedmodels.EmployeeAttendance, error) {
	query := model.Query[schedmodels.EmployeeAttendance]().WhereEq("date", on)
	if teacherID != nil {
		query = query.WhereEq("teacher_id", *teacherID)
	} else {
		query = query.WhereEq("staff_id", *staffID)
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
