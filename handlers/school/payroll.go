package school

import (
	"net/http"
	"strconv"
	"strings"

	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/numeric"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/modules/finance"
	financemodels "app/modules/finance/models"
	peoplemodels "app/modules/people/models"
	"app/modules/platform"
)

type payrollIndexQuery struct {
	RunID int64 `json:"run_id"`
}

// PayrollRunForm creates a payroll period.
type PayrollRunForm struct {
	Period string `json:"period"`
	Note   string `json:"note"`
}

// Rules validates the run body.
func (f *PayrollRunForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Period, rule.Required, rule.Max(20)),
		rule.Field(&f.Note, rule.Max(255)),
	)
}

// PayrollItemForm adds one employee to a run.
type PayrollItemForm struct {
	TeacherID  *int64 `json:"teacher_id"`
	StaffID    *int64 `json:"staff_id"`
	BaseSalary string `json:"base_salary"`
	Allowances string `json:"allowances"`
	Deductions string `json:"deductions"`
	Note       string `json:"note"`
}

// Rules validates the item body.
func (f *PayrollItemForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.BaseSalary, rule.Required),
		rule.Field(&f.Note, rule.Max(255)),
	)
}

// Payroll renders payroll periods and one run's items.
func Payroll(r *web.Request) *web.Response {
	school, ok := platform.SchoolFrom(r)
	if !ok {
		return platform.AbortTenant(r, http.StatusNotFound, "tenant_not_found", "Sekolah tidak ditemukan.")
	}

	var params payrollIndexQuery
	if err := r.QueryInto(&params); err != nil {
		return web.Fail(err)
	}

	runRows, err := finance.PayrollRuns(r)
	if err != nil {
		return web.Fail(err)
	}
	selected := params.RunID
	if selected == 0 && len(runRows) > 0 {
		selected = runRows[0].ID
	}

	runs := make([]inertia.Props, 0, len(runRows))
	counts := map[financemodels.PayrollStatus]int{}
	for _, run := range runRows {
		counts[run.Status]++
		net, err := model.Query[financemodels.PayrollItem]().WhereEq("payroll_run_id", run.ID).Sum[numeric.Decimal](r, "net_salary")
		if err != nil {
			return web.Fail(err)
		}
		items, err := model.Query[financemodels.PayrollItem]().WhereEq("payroll_run_id", run.ID).Count(r)
		if err != nil {
			return web.Fail(err)
		}
		runs = append(runs, inertia.Props{
			"id": run.ID, "period": run.Period, "status": run.Status, "items": items, "net": net.String(),
		})
	}

	var selectedRun inertia.Props
	if selected != 0 {
		run, err := finance.PayrollRun(r, selected)
		if err != nil {
			return web.Fail(err)
		}

		teacherIDs := make([]int64, 0, len(run.Items))
		staffIDs := make([]int64, 0, len(run.Items))
		for _, item := range run.Items {
			if item.TeacherID != nil {
				teacherIDs = append(teacherIDs, *item.TeacherID)
			}
			if item.StaffID != nil {
				staffIDs = append(staffIDs, *item.StaffID)
			}
		}
		teacherNames := map[int64]string{}
		if len(teacherIDs) > 0 {
			rows, err := model.Query[peoplemodels.Teacher]().WhereIn("id", teacherIDs).Get(r)
			if err != nil {
				return web.Fail(err)
			}
			for _, teacher := range rows {
				teacherNames[teacher.ID] = teacher.Name
			}
		}
		staffNames := map[int64]string{}
		if len(staffIDs) > 0 {
			rows, err := model.Query[peoplemodels.Staff]().WhereIn("id", staffIDs).Get(r)
			if err != nil {
				return web.Fail(err)
			}
			for _, member := range rows {
				staffNames[member.ID] = member.Name
			}
		}

		items := make([]inertia.Props, 0, len(run.Items))
		var totalBase, totalAllowances, totalDeductions, totalNet numeric.Decimal
		for _, item := range run.Items {
			employee := ""
			employeeType := ""
			if item.TeacherID != nil {
				employee = teacherNames[*item.TeacherID]
				employeeType = "guru"
			}
			if item.StaffID != nil {
				employee = staffNames[*item.StaffID]
				employeeType = "staff"
			}
			totalBase = totalBase.Add(item.BaseSalary)
			totalAllowances = totalAllowances.Add(item.Allowances)
			totalDeductions = totalDeductions.Add(item.Deductions)
			totalNet = totalNet.Add(item.NetSalary)
			items = append(items, inertia.Props{
				"id": item.ID, "employee": employee, "type": employeeType,
				"base": item.BaseSalary.String(), "allowances": item.Allowances.String(),
				"deductions": item.Deductions.String(), "net": item.NetSalary.String(),
			})
		}

		selectedRun = inertia.Props{
			"id": run.ID, "period": run.Period, "status": run.Status, "items": items,
			"totals": inertia.Props{
				"base": totalBase.String(), "allowances": totalAllowances.String(),
				"deductions": totalDeductions.String(), "net": totalNet.String(),
			},
		}
	}

	teachers, err := model.Query[peoplemodels.Teacher]().
		WhereEq("school_id", school.ID).
		WhereEq("employment_status", peoplemodels.EmploymentStatusActive).
		OrderBy("name").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}
	staff, err := model.Query[peoplemodels.Staff]().
		WhereEq("school_id", school.ID).
		WhereEq("employment_status", peoplemodels.EmploymentStatusActive).
		OrderBy("name").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	teacherOptions := make([]inertia.Props, 0, len(teachers))
	for _, teacher := range teachers {
		teacherOptions = append(teacherOptions, inertia.Props{"id": teacher.ID, "name": teacher.Name})
	}
	staffOptions := make([]inertia.Props, 0, len(staff))
	for _, member := range staff {
		staffOptions = append(staffOptions, inertia.Props{"id": member.ID, "name": member.Name})
	}

	return inertia.Render("School/Admin/Finance/Payroll/Index", inertia.Props{
		"runs":     runs,
		"run":      selectedRun,
		"teachers": teacherOptions,
		"staff":    staffOptions,
		"filters":  inertia.Props{"runId": selected},
		"stats": inertia.Props{
			"runs": len(runs), "draft": counts[financemodels.PayrollDraft],
			"processed": counts[financemodels.PayrollProcessed], "paid": counts[financemodels.PayrollPaid],
		},
	})
}

// StorePayrollRun creates a payroll period.
func StorePayrollRun(r *web.Request) *web.Response {
	form, err := r.Validate[PayrollRunForm]()
	if err != nil {
		return web.Fail(err)
	}

	if _, err := finance.CreatePayrollRun(r, finance.PayrollRunInput{Period: form.Period, Note: form.Note}); err != nil {
		if isUnprocessable(err) {
			return fieldError("period", unprocessableMessage(err))
		}

		return web.Fail(err)
	}

	return web.Back().With("status", "Periode payroll dibuat.")
}

// StorePayrollItem adds one employee to a draft run.
func StorePayrollItem(r *web.Request) *web.Response {
	runID, err := strconv.ParseInt(r.PathValue("run"), 10, 64)
	if err != nil {
		return web.Abort(http.StatusNotFound)
	}

	form, err := r.Validate[PayrollItemForm]()
	if err != nil {
		return web.Fail(err)
	}

	base, err := numeric.Parse(strings.TrimSpace(form.BaseSalary))
	if err != nil {
		return fieldError("base_salary", "Gaji pokok harus angka.")
	}
	allowances := numeric.Decimal{}
	if strings.TrimSpace(form.Allowances) != "" {
		if allowances, err = numeric.Parse(strings.TrimSpace(form.Allowances)); err != nil {
			return fieldError("allowances", "Tunjangan harus angka.")
		}
	}
	deductions := numeric.Decimal{}
	if strings.TrimSpace(form.Deductions) != "" {
		if deductions, err = numeric.Parse(strings.TrimSpace(form.Deductions)); err != nil {
			return fieldError("deductions", "Potongan harus angka.")
		}
	}

	if _, err := finance.AddPayrollItem(r, runID, finance.PayrollItemInput{
		TeacherID: form.TeacherID, StaffID: form.StaffID,
		BaseSalary: base, Allowances: allowances, Deductions: deductions, Note: form.Note,
	}); err != nil {
		if isUnprocessable(err) {
			return fieldError("base_salary", unprocessableMessage(err))
		}

		return web.Fail(err)
	}

	return web.Back().With("status", "Item payroll ditambahkan.")
}

// ProcessPayroll locks a run.
func ProcessPayroll(r *web.Request) *web.Response {
	runID, err := strconv.ParseInt(r.PathValue("run"), 10, 64)
	if err != nil {
		return web.Abort(http.StatusNotFound)
	}

	if _, err := finance.ProcessPayrollRun(r, runID); err != nil {
		if isUnprocessable(err) {
			return web.Back().With("error", unprocessableMessage(err))
		}

		return web.Fail(err)
	}

	return web.Back().With("status", "Payroll diproses.")
}

// PayPayroll marks a processed run as paid.
func PayPayroll(r *web.Request) *web.Response {
	runID, err := strconv.ParseInt(r.PathValue("run"), 10, 64)
	if err != nil {
		return web.Abort(http.StatusNotFound)
	}

	if _, err := finance.PayPayrollRun(r, runID); err != nil {
		if isUnprocessable(err) {
			return web.Back().With("error", unprocessableMessage(err))
		}

		return web.Fail(err)
	}

	return web.Back().With("status", "Payroll dibayar.")
}
