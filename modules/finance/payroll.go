package finance

import (
	"context"
	"net/http"
	"regexp"
	"strings"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/numeric"
	"go.laravel.com/web"

	"app/modules/finance/models"
	peoplemodels "app/modules/people/models"
	"app/modules/platform"
)

const (
	// PermissionPayrollView guards reading payroll.
	PermissionPayrollView = "finance.payroll.view"
	// PermissionPayrollManage guards changing payroll.
	PermissionPayrollManage = "finance.payroll.manage"
)

var payrollPeriodPattern = regexp.MustCompile(`^[0-9]{4}-(0[1-9]|1[0-2])$`)

// PayrollRunInput describes a payroll period.
type PayrollRunInput struct {
	Period string
	Note   string
}

// PayrollItemInput describes one employee's pay.
type PayrollItemInput struct {
	TeacherID  *int64
	StaffID    *int64
	BaseSalary numeric.Decimal
	Allowances numeric.Decimal
	Deductions numeric.Decimal
	Note       string
}

// CreatePayrollRun stores a draft run for the school in ctx.
func CreatePayrollRun(ctx context.Context, in PayrollRunInput) (*models.PayrollRun, error) {
	schoolID, err := platform.SchoolID(ctx)
	if err != nil {
		return nil, err
	}

	period := strings.TrimSpace(in.Period)
	if !payrollPeriodPattern.MatchString(period) {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "Periode harus berformat YYYY-MM.")
	}

	note := strings.TrimSpace(in.Note)
	if len(note) > 255 {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "Catatan maksimal 255 karakter.")
	}
	var notePtr *string
	if note != "" {
		notePtr = &note
	}

	row := &models.PayrollRun{SchoolID: schoolID, Period: period, Status: models.PayrollDraft, Note: notePtr}
	if err := model.Create(ctx, row); err != nil {
		if db.IsUniqueViolation(err) {
			return nil, web.Errorf(http.StatusUnprocessableEntity, "Periode payroll sudah ada.")
		}

		return nil, err
	}

	return row, nil
}

// PayrollRuns lists the school's runs, newest period first.
func PayrollRuns(ctx context.Context) ([]models.PayrollRun, error) {
	schoolID, err := platform.SchoolID(ctx)
	if err != nil {
		return nil, err
	}

	return model.Query[models.PayrollRun]().WhereEq("school_id", schoolID).OrderByDesc("period").OrderByDesc("id").Get(ctx)
}

// AddPayrollItem adds one employee's pay to a draft run.
func AddPayrollItem(ctx context.Context, runID int64, in PayrollItemInput) (*models.PayrollItem, error) {
	schoolID, err := platform.SchoolID(ctx)
	if err != nil {
		return nil, err
	}

	run, err := payrollRunRow(ctx, schoolID, runID)
	if err != nil {
		return nil, err
	}
	if run.Status != models.PayrollDraft {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "Payroll sudah diproses.")
	}

	if (in.TeacherID == nil) == (in.StaffID == nil) {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "Isi tepat satu guru atau staff.")
	}
	if in.TeacherID != nil {
		if _, err := model.Query[peoplemodels.Teacher]().WhereEq("id", *in.TeacherID).WhereEq("school_id", schoolID).First(ctx); err != nil {
			return nil, payrollEmployeeError(err, "Guru")
		}
	}
	if in.StaffID != nil {
		if _, err := model.Query[peoplemodels.Staff]().WhereEq("id", *in.StaffID).WhereEq("school_id", schoolID).First(ctx); err != nil {
			return nil, payrollEmployeeError(err, "Staff")
		}
	}

	if in.BaseSalary.Sign() <= 0 {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "Gaji pokok harus lebih dari 0.")
	}
	if in.Allowances.Sign() < 0 || in.Deductions.Sign() < 0 {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "Tunjangan dan potongan tidak boleh negatif.")
	}

	net := in.BaseSalary.Add(in.Allowances).Sub(in.Deductions)
	if net.Sign() < 0 {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "Gaji bersih tidak boleh negatif.")
	}

	note := strings.TrimSpace(in.Note)
	if len(note) > 255 {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "Catatan maksimal 255 karakter.")
	}
	var notePtr *string
	if note != "" {
		notePtr = &note
	}

	duplicate := false
	if in.TeacherID != nil {
		duplicate, err = model.Query[models.PayrollItem]().WhereEq("payroll_run_id", run.ID).WhereEq("teacher_id", *in.TeacherID).Exists(ctx)
	} else {
		duplicate, err = model.Query[models.PayrollItem]().WhereEq("payroll_run_id", run.ID).WhereEq("staff_id", *in.StaffID).Exists(ctx)
	}
	if err != nil {
		return nil, err
	}
	if duplicate {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "Pegawai sudah ada pada payroll ini.")
	}

	row := &models.PayrollItem{
		SchoolID:     schoolID,
		PayrollRunID: run.ID,
		TeacherID:    in.TeacherID,
		StaffID:      in.StaffID,
		BaseSalary:   in.BaseSalary,
		Allowances:   in.Allowances,
		Deductions:   in.Deductions,
		NetSalary:    net,
		Note:         notePtr,
	}
	if err := model.Create(ctx, row); err != nil {
		if db.IsUniqueViolation(err) {
			return nil, web.Errorf(http.StatusUnprocessableEntity, "Pegawai sudah ada pada payroll ini.")
		}

		return nil, err
	}

	return row, nil
}

// ProcessPayrollRun locks the run's items.
func ProcessPayrollRun(ctx context.Context, id int64) (*models.PayrollRun, error) {
	run, err := payrollRunRow(ctx, 0, id)
	if err != nil {
		return nil, err
	}
	if run.Status != models.PayrollDraft {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "Payroll tidak dapat diproses.")
	}

	count, err := model.Query[models.PayrollItem]().WhereEq("payroll_run_id", run.ID).Count(ctx)
	if err != nil {
		return nil, err
	}
	if count == 0 {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "Payroll belum memiliki item.")
	}

	now := date.Now(ctx).UTC()
	if err := model.Update(ctx, run, db.Values{"status": models.PayrollProcessed, "processed_at": now}); err != nil {
		return nil, err
	}

	return run, nil
}

// PayPayrollRun marks a processed run as paid.
func PayPayrollRun(ctx context.Context, id int64) (*models.PayrollRun, error) {
	run, err := payrollRunRow(ctx, 0, id)
	if err != nil {
		return nil, err
	}
	if run.Status != models.PayrollProcessed {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "Payroll belum diproses.")
	}

	if err := model.Update(ctx, run, db.Values{"status": models.PayrollPaid}); err != nil {
		return nil, err
	}

	return run, nil
}

// PayrollRun returns one run with its items.
func PayrollRun(ctx context.Context, id int64) (*models.PayrollRun, error) {
	schoolID, err := platform.SchoolID(ctx)
	if err != nil {
		return nil, err
	}

	row, err := model.Query[models.PayrollRun]().WhereEq("id", id).WhereEq("school_id", schoolID).With("items").First(ctx)
	if err != nil {
		if db.IsNotFound(err) {
			return nil, web.Errorf(http.StatusNotFound, "Payroll tidak ditemukan.")
		}

		return nil, err
	}

	return &row, nil
}

func payrollRunRow(ctx context.Context, schoolID, id int64) (*models.PayrollRun, error) {
	if schoolID == 0 {
		resolved, err := platform.SchoolID(ctx)
		if err != nil {
			return nil, err
		}
		schoolID = resolved
	}

	row, err := model.Query[models.PayrollRun]().WhereEq("id", id).WhereEq("school_id", schoolID).First(ctx)
	if err != nil {
		if db.IsNotFound(err) {
			return nil, web.Errorf(http.StatusNotFound, "Payroll tidak ditemukan.")
		}

		return nil, err
	}

	return &row, nil
}

func payrollEmployeeError(err error, label string) error {
	if db.IsNotFound(err) {
		return web.Errorf(http.StatusNotFound, "%s tidak ditemukan.", label)
	}

	return err
}
