package scheduling

import (
	"context"
	"net/http"
	"regexp"
	"strings"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/web"

	peoplemodels "app/modules/people/models"
	"app/modules/platform"
	schedmodels "app/modules/scheduling/models"
)

// PermissionLeaveManage guards leave types and requests.
const PermissionLeaveManage = "scheduling.leave.manage"

var leaveCodePattern = regexp.MustCompile(`^[a-z][a-z0-9_]*$`)

// LeaveTypeInput describes a school leave type.
type LeaveTypeInput struct {
	Code   string
	Name   string
	IsPaid bool
}

// LeaveRequestInput describes one leave or permission request for exactly one
// person.
type LeaveRequestInput struct {
	LeaveTypeID int64
	StudentID   *int64
	TeacherID   *int64
	StaffID     *int64
	StartsOn    date.Date
	EndsOn      date.Date
	Reason      string
}

// CreateLeaveType stores a leave type for the school in ctx.
func CreateLeaveType(ctx context.Context, in LeaveTypeInput) (*schedmodels.LeaveType, error) {
	schoolID, err := platform.SchoolID(ctx)
	if err != nil {
		return nil, err
	}

	code := strings.TrimSpace(in.Code)
	if len(code) > 30 || !leaveCodePattern.MatchString(code) {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "Kode tipe cuti tidak valid.")
	}
	name := strings.TrimSpace(in.Name)
	if name == "" || len(name) > 100 {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "Nama tipe cuti wajib diisi maksimal 100 karakter.")
	}

	row := &schedmodels.LeaveType{SchoolID: schoolID, Code: code, Name: name, IsPaid: in.IsPaid}
	if err := model.Create(ctx, row); err != nil {
		if db.IsUniqueViolation(err) {
			return nil, web.Errorf(http.StatusUnprocessableEntity, "Kode tipe cuti sudah dipakai.")
		}

		return nil, err
	}

	return row, nil
}

// LeaveTypes lists the school's leave types.
func LeaveTypes(ctx context.Context) ([]schedmodels.LeaveType, error) {
	schoolID, err := platform.SchoolID(ctx)
	if err != nil {
		return nil, err
	}

	return model.Query[schedmodels.LeaveType]().WhereEq("school_id", schoolID).OrderBy("code").Get(ctx)
}

// RequestLeave records a pending request after checking for overlaps.
func RequestLeave(ctx context.Context, in LeaveRequestInput) (*schedmodels.LeaveRequest, error) {
	schoolID, err := platform.SchoolID(ctx)
	if err != nil {
		return nil, err
	}

	leaveType, err := model.Query[schedmodels.LeaveType]().WhereEq("id", in.LeaveTypeID).WhereEq("school_id", schoolID).First(ctx)
	if err != nil {
		if db.IsNotFound(err) {
			return nil, web.Errorf(http.StatusNotFound, "Tipe cuti tidak ditemukan.")
		}

		return nil, err
	}

	requesters := 0
	if in.StudentID != nil {
		if _, err := model.Query[peoplemodels.Student]().WhereEq("id", *in.StudentID).WhereEq("school_id", schoolID).First(ctx); err != nil {
			return nil, requesterError(err, "Siswa")
		}
		requesters++
	}
	if in.TeacherID != nil {
		if _, err := model.Query[peoplemodels.Teacher]().WhereEq("id", *in.TeacherID).WhereEq("school_id", schoolID).First(ctx); err != nil {
			return nil, requesterError(err, "Guru")
		}
		requesters++
	}
	if in.StaffID != nil {
		if _, err := model.Query[peoplemodels.Staff]().WhereEq("id", *in.StaffID).WhereEq("school_id", schoolID).First(ctx); err != nil {
			return nil, requesterError(err, "Staff")
		}
		requesters++
	}
	if requesters != 1 {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "Isi tepat satu siswa, guru, atau staff.")
	}

	if in.StartsOn.IsZero() || in.EndsOn.IsZero() || in.StartsOn.After(in.EndsOn) {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "Tanggal cuti tidak valid.")
	}
	if in.StartsOn.DaysUntil(in.EndsOn) > 366 {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "Rentang cuti maksimal 366 hari.")
	}

	reason := strings.TrimSpace(in.Reason)
	if reason == "" || len(reason) > 2000 {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "Alasan wajib diisi maksimal 2000 karakter.")
	}

	overlapQuery := model.Query[schedmodels.LeaveRequest]().
		WhereEq("school_id", schoolID).
		WhereIn("status", []schedmodels.LeaveStatus{schedmodels.LeaveStatusPending, schedmodels.LeaveStatusApproved}).
		Where("starts_on", "<=", in.EndsOn).
		Where("ends_on", ">=", in.StartsOn)
	switch {
	case in.StudentID != nil:
		overlapQuery = overlapQuery.WhereEq("student_id", *in.StudentID)
	case in.TeacherID != nil:
		overlapQuery = overlapQuery.WhereEq("teacher_id", *in.TeacherID)
	case in.StaffID != nil:
		overlapQuery = overlapQuery.WhereEq("staff_id", *in.StaffID)
	}

	overlap, err := overlapQuery.Exists(ctx)
	if err != nil {
		return nil, err
	}
	if overlap {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "Sudah ada pengajuan cuti aktif pada rentang ini.")
	}

	row := &schedmodels.LeaveRequest{
		SchoolID:    schoolID,
		LeaveTypeID: leaveType.ID,
		StudentID:   in.StudentID,
		TeacherID:   in.TeacherID,
		StaffID:     in.StaffID,
		StartsOn:    in.StartsOn,
		EndsOn:      in.EndsOn,
		Reason:      reason,
		Status:      schedmodels.LeaveStatusPending,
	}
	if err := model.Create(ctx, row); err != nil {
		return nil, err
	}

	return row, nil
}

// ApproveLeave accepts a pending request.
func ApproveLeave(ctx context.Context, id int64, decidedBy *int64, note string) (*schedmodels.LeaveRequest, error) {
	return decideLeave(ctx, id, schedmodels.LeaveStatusApproved, decidedBy, note)
}

// RejectLeave declines a pending request.
func RejectLeave(ctx context.Context, id int64, decidedBy *int64, note string) (*schedmodels.LeaveRequest, error) {
	return decideLeave(ctx, id, schedmodels.LeaveStatusRejected, decidedBy, note)
}

// CancelLeave cancels a pending or approved request.
func CancelLeave(ctx context.Context, id int64) (*schedmodels.LeaveRequest, error) {
	schoolID, err := platform.SchoolID(ctx)
	if err != nil {
		return nil, err
	}

	row, err := leaveRow(ctx, schoolID, id)
	if err != nil {
		return nil, err
	}
	if row.Status != schedmodels.LeaveStatusPending && row.Status != schedmodels.LeaveStatusApproved {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "Cuti tidak dapat dibatalkan.")
	}

	if err := model.Update(ctx, row, db.Values{"status": schedmodels.LeaveStatusCancelled}); err != nil {
		return nil, err
	}

	return row, nil
}

// LeaveRequests lists the school's requests, optionally by status, newest
// first.
func LeaveRequests(ctx context.Context, status schedmodels.LeaveStatus) ([]schedmodels.LeaveRequest, error) {
	schoolID, err := platform.SchoolID(ctx)
	if err != nil {
		return nil, err
	}

	query := model.Query[schedmodels.LeaveRequest]().WhereEq("school_id", schoolID)
	if status != "" {
		if !status.Valid() {
			return nil, web.Errorf(http.StatusUnprocessableEntity, "Status cuti tidak valid.")
		}
		query = query.WhereEq("status", status)
	}

	return query.OrderByDesc("id").Get(ctx)
}

func decideLeave(ctx context.Context, id int64, status schedmodels.LeaveStatus, decidedBy *int64, note string) (*schedmodels.LeaveRequest, error) {
	schoolID, err := platform.SchoolID(ctx)
	if err != nil {
		return nil, err
	}

	row, err := leaveRow(ctx, schoolID, id)
	if err != nil {
		return nil, err
	}
	if row.Status != schedmodels.LeaveStatusPending {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "Cuti sudah diputuskan.")
	}

	note = strings.TrimSpace(note)
	if len(note) > 255 {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "Catatan keputusan maksimal 255 karakter.")
	}
	var notePtr *string
	if note != "" {
		notePtr = &note
	}

	if err := model.Update(ctx, row, db.Values{
		"status":        status,
		"decided_by":    decidedBy,
		"decided_at":    date.Now(ctx).UTC(),
		"decision_note": notePtr,
	}); err != nil {
		return nil, err
	}

	return row, nil
}

func leaveRow(ctx context.Context, schoolID, id int64) (*schedmodels.LeaveRequest, error) {
	row, err := model.Query[schedmodels.LeaveRequest]().WhereEq("id", id).WhereEq("school_id", schoolID).First(ctx)
	if err != nil {
		if db.IsNotFound(err) {
			return nil, web.Errorf(http.StatusNotFound, "Pengajuan cuti tidak ditemukan.")
		}

		return nil, err
	}

	return &row, nil
}

func requesterError(err error, label string) error {
	if db.IsNotFound(err) {
		return web.Errorf(http.StatusNotFound, "%s tidak ditemukan.", label)
	}

	return err
}
