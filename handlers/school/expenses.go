package school

import (
	"net/http"
	"strconv"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/numeric"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/modules/finance"
	financemodels "app/modules/finance/models"
	"app/modules/platform"
)

type expenseIndexQuery struct {
	Status string `json:"status"`
	Page   int    `json:"page"`
}

// VendorForm creates a supplier.
type VendorForm struct {
	Code        string `json:"code"`
	Name        string `json:"name"`
	ContactName string `json:"contact_name"`
	Phone       string `json:"phone"`
	Email       string `json:"email"`
}

// Rules validates the vendor body.
func (f *VendorForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Code, rule.Required, rule.Max(30)),
		rule.Field(&f.Name, rule.Required, rule.Max(150)),
		rule.Field(&f.ContactName, rule.Max(100)),
		rule.Field(&f.Phone, rule.Max(30)),
		rule.Field(&f.Email, rule.Max(150)),
	)
}

// ExpenseForm creates an expenditure.
type ExpenseForm struct {
	VendorID    *int64 `json:"vendor_id"`
	Category    string `json:"category"`
	Description string `json:"description"`
	Amount      string `json:"amount"`
	ExpenseDate string `json:"expense_date"`
}

// Rules validates the expense body.
func (f *ExpenseForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Description, rule.Required, rule.Max(255)),
		rule.Field(&f.Category, rule.Max(60)),
		rule.Field(&f.Amount, rule.Required),
	)
}

// ExpensesPage renders vendors and the expense ledger.
func ExpensesPage(r *web.Request) *web.Response {
	school, ok := platform.SchoolFrom(r)
	if !ok {
		return platform.AbortTenant(r, http.StatusNotFound, "tenant_not_found", "Sekolah tidak ditemukan.")
	}

	var params expenseIndexQuery
	if err := r.QueryInto(&params); err != nil {
		return web.Fail(err)
	}

	perPage := 10
	page := params.Page
	if page < 1 {
		page = 1
	}

	query := model.Query[financemodels.Expense]().WhereEq("school_id", school.ID)
	if params.Status != "" {
		query = query.WhereEq("status", params.Status)
	}

	total, err := query.Count(r)
	if err != nil {
		return web.Fail(err)
	}
	rows, err := query.With("vendor").OrderByDesc("expense_date").OrderByDesc("id").Limit(perPage).Offset((page - 1) * perPage).Get(r)
	if err != nil {
		return web.Fail(err)
	}
	lastPage := (total + perPage - 1) / perPage
	if lastPage < 1 {
		lastPage = 1
	}

	expenses := make([]inertia.Props, 0, len(rows))
	for _, expense := range rows {
		item := inertia.Props{
			"id": expense.ID, "description": expense.Description, "amount": expense.Amount.String(),
			"expenseDate": expense.ExpenseDate.String(), "status": expense.Status,
		}
		if expense.Vendor != nil {
			item["vendor"] = expense.Vendor.Name
		}
		if expense.Category != nil {
			item["category"] = *expense.Category
		}
		expenses = append(expenses, item)
	}

	vendors, err := finance.Vendors(r)
	if err != nil {
		return web.Fail(err)
	}
	vendorOptions := make([]inertia.Props, 0, len(vendors))
	for _, vendor := range vendors {
		item := inertia.Props{"id": vendor.ID, "code": vendor.Code, "name": vendor.Name}
		if vendor.Phone != nil {
			item["phone"] = *vendor.Phone
		}
		if vendor.Email != nil {
			item["email"] = *vendor.Email
		}
		vendorOptions = append(vendorOptions, item)
	}

	monthStart := time.Date(time.Now().Year(), time.Now().Month(), 1, 0, 0, 0, 0, time.UTC)
	monthTotal, err := model.Query[financemodels.Expense]().
		WhereEq("school_id", school.ID).
		Where("status", "!=", financemodels.ExpenseCancelled).
		Where("expense_date", ">=", date.Of(monthStart)).
		Sum[numeric.Decimal](r, "amount")
	if err != nil {
		return web.Fail(err)
	}
	pending, err := model.Query[financemodels.Expense]().WhereEq("school_id", school.ID).WhereEq("status", financemodels.ExpenseDraft).Count(r)
	if err != nil {
		return web.Fail(err)
	}
	approved, err := model.Query[financemodels.Expense]().WhereEq("school_id", school.ID).WhereEq("status", financemodels.ExpenseApproved).Count(r)
	if err != nil {
		return web.Fail(err)
	}
	paid, err := model.Query[financemodels.Expense]().WhereEq("school_id", school.ID).WhereEq("status", financemodels.ExpensePaid).Count(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("School/Admin/Finance/Expenses/Index", inertia.Props{
		"expenses": expenses,
		"vendors":  vendorOptions,
		"filters":  inertia.Props{"status": params.Status},
		"pagination": inertia.Props{
			"page": page, "perPage": perPage, "total": total, "lastPage": lastPage,
		},
		"stats": inertia.Props{
			"monthTotal": monthTotal.String(), "pending": pending, "approved": approved, "paid": paid,
		},
	})
}

// StoreVendor creates a vendor.
func StoreVendor(r *web.Request) *web.Response {
	form, err := r.Validate[VendorForm]()
	if err != nil {
		return web.Fail(err)
	}

	if _, err := finance.CreateVendor(r, finance.VendorInput{
		Code: form.Code, Name: form.Name, ContactName: form.ContactName, Phone: form.Phone, Email: form.Email,
	}); err != nil {
		if isUnprocessable(err) {
			return fieldError("code", unprocessableMessage(err))
		}

		return web.Fail(err)
	}

	return web.Back().With("status", "Vendor ditambahkan.")
}

// StoreExpense creates a draft expense.
func StoreExpense(r *web.Request) *web.Response {
	form, err := r.Validate[ExpenseForm]()
	if err != nil {
		return web.Fail(err)
	}

	amount, err := numeric.Parse(form.Amount)
	if err != nil {
		return fieldError("amount", "Nominal harus angka.")
	}
	expenseDate, failure := parseOptionalDate(r, "expense_date", form.ExpenseDate)
	if failure != nil {
		return failure
	}

	if _, err := finance.CreateExpense(r, finance.ExpenseInput{
		VendorID:    form.VendorID,
		Category:    form.Category,
		Description: form.Description,
		Amount:      amount,
		ExpenseDate: expenseDate,
		CreatedBy:   currentUserID(r),
	}); err != nil {
		if isUnprocessable(err) {
			return fieldError("amount", unprocessableMessage(err))
		}

		return web.Fail(err)
	}

	return web.Back().With("status", "Pengeluaran dibuat.")
}

// ApproveExpense approves a draft.
func ApproveExpense(r *web.Request) *web.Response {
	id, err := strconv.ParseInt(r.PathValue("expense"), 10, 64)
	if err != nil {
		return web.Abort(http.StatusNotFound)
	}

	if _, err := finance.ApproveExpense(r, id, currentUserID(r)); err != nil {
		if isUnprocessable(err) {
			return web.Back().With("error", unprocessableMessage(err))
		}

		return web.Fail(err)
	}

	return web.Back().With("status", "Pengeluaran disetujui.")
}

// PayExpense marks an approved expense paid.
func PayExpense(r *web.Request) *web.Response {
	id, err := strconv.ParseInt(r.PathValue("expense"), 10, 64)
	if err != nil {
		return web.Abort(http.StatusNotFound)
	}

	if _, err := finance.PayExpense(r, id); err != nil {
		if isUnprocessable(err) {
			return web.Back().With("error", unprocessableMessage(err))
		}

		return web.Fail(err)
	}

	return web.Back().With("status", "Pengeluaran dibayar.")
}

// CancelExpense cancels a draft or approved expense.
func CancelExpense(r *web.Request) *web.Response {
	id, err := strconv.ParseInt(r.PathValue("expense"), 10, 64)
	if err != nil {
		return web.Abort(http.StatusNotFound)
	}

	if _, err := finance.CancelExpense(r, id); err != nil {
		if isUnprocessable(err) {
			return web.Back().With("error", unprocessableMessage(err))
		}

		return web.Fail(err)
	}

	return web.Back().With("status", "Pengeluaran dibatalkan.")
}
