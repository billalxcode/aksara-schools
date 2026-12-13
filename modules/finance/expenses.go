package finance

import (
	"context"
	"net/http"
	"net/mail"
	"regexp"
	"strings"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/numeric"
	"go.laravel.com/web"

	"app/modules/finance/models"
	"app/modules/platform"
)

const (
	// PermissionExpensesView guards reading expenses.
	PermissionExpensesView = "finance.expenses.view"
	// PermissionExpensesManage guards changing expenses.
	PermissionExpensesManage = "finance.expenses.manage"
)

var (
	vendorCodePattern  = regexp.MustCompile(`^[A-Za-z0-9_-]+$`)
	vendorPhonePattern = regexp.MustCompile(`^[0-9 +()-]+$`)
)

// VendorInput describes a supplier.
type VendorInput struct {
	Code        string
	Name        string
	ContactName string
	Phone       string
	Email       string
}

// ExpenseInput describes an expenditure.
type ExpenseInput struct {
	VendorID    *int64
	Category    string
	Description string
	Amount      numeric.Decimal
	ExpenseDate date.Date
	CreatedBy   *int64
}

// CreateVendor stores a vendor for the school in ctx.
func CreateVendor(ctx context.Context, in VendorInput) (*models.Vendor, error) {
	schoolID, err := platform.SchoolID(ctx)
	if err != nil {
		return nil, err
	}

	code := strings.TrimSpace(in.Code)
	if len(code) > 30 || !vendorCodePattern.MatchString(code) {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "Kode vendor tidak valid.")
	}
	name := strings.TrimSpace(in.Name)
	if name == "" || len(name) > 150 {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "Nama vendor wajib diisi maksimal 150 karakter.")
	}

	contactName, err := optionalVendorText(in.ContactName, 100, "Kontak")
	if err != nil {
		return nil, err
	}

	phoneValue := strings.TrimSpace(in.Phone)
	var phone *string
	if phoneValue != "" {
		if len(phoneValue) > 30 || !vendorPhonePattern.MatchString(phoneValue) {
			return nil, web.Errorf(http.StatusUnprocessableEntity, "Telepon vendor tidak valid.")
		}
		phone = &phoneValue
	}

	emailValue := strings.ToLower(strings.TrimSpace(in.Email))
	var email *string
	if emailValue != "" {
		address, err := mail.ParseAddress(emailValue)
		if err != nil || address.Address != emailValue || len(emailValue) > 150 {
			return nil, web.Errorf(http.StatusUnprocessableEntity, "Email vendor tidak valid.")
		}
		email = &emailValue
	}

	row := &models.Vendor{
		SchoolID: schoolID, Code: code, Name: name, ContactName: contactName, Phone: phone, Email: email, IsActive: true,
	}
	if err := model.Create(ctx, row); err != nil {
		if db.IsUniqueViolation(err) {
			return nil, web.Errorf(http.StatusUnprocessableEntity, "Kode vendor sudah dipakai.")
		}

		return nil, err
	}

	return row, nil
}

// Vendors lists the school's vendors.
func Vendors(ctx context.Context) ([]models.Vendor, error) {
	schoolID, err := platform.SchoolID(ctx)
	if err != nil {
		return nil, err
	}

	return model.Query[models.Vendor]().WhereEq("school_id", schoolID).OrderBy("name").Get(ctx)
}

// CreateExpense stores a draft expense.
func CreateExpense(ctx context.Context, in ExpenseInput) (*models.Expense, error) {
	schoolID, err := platform.SchoolID(ctx)
	if err != nil {
		return nil, err
	}

	if in.VendorID != nil {
		if _, err := model.Query[models.Vendor]().WhereEq("id", *in.VendorID).WhereEq("school_id", schoolID).First(ctx); err != nil {
			if db.IsNotFound(err) {
				return nil, web.Errorf(http.StatusNotFound, "Vendor tidak ditemukan.")
			}

			return nil, err
		}
	}

	category, err := optionalVendorText(in.Category, 60, "Kategori")
	if err != nil {
		return nil, err
	}

	description := strings.TrimSpace(in.Description)
	if description == "" || len(description) > 255 {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "Deskripsi wajib diisi maksimal 255 karakter.")
	}

	if in.Amount.Sign() <= 0 || in.Amount.Cmp(numeric.MustParse(maxMoney)) > 0 {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "Nominal tidak valid.")
	}

	expenseDate := in.ExpenseDate
	if expenseDate.IsZero() {
		expenseDate = date.Of(date.Now(ctx))
	}
	if expenseDate.After(date.Of(date.Now(ctx))) {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "Tanggal pengeluaran tidak boleh di masa depan.")
	}

	row := &models.Expense{
		SchoolID:    schoolID,
		VendorID:    in.VendorID,
		Category:    category,
		Description: description,
		Amount:      in.Amount,
		ExpenseDate: expenseDate,
		Status:      models.ExpenseDraft,
		CreatedBy:   in.CreatedBy,
	}
	if err := model.Create(ctx, row); err != nil {
		return nil, err
	}

	return row, nil
}

// ApproveExpense approves a draft expense.
func ApproveExpense(ctx context.Context, id int64, approvedBy *int64) (*models.Expense, error) {
	row, err := expenseRow(ctx, id)
	if err != nil {
		return nil, err
	}
	if row.Status != models.ExpenseDraft {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "Pengeluaran tidak dapat disetujui.")
	}

	if err := model.Update(ctx, row, db.Values{
		"status":      models.ExpenseApproved,
		"approved_by": approvedBy,
		"approved_at": date.Now(ctx).UTC(),
	}); err != nil {
		return nil, err
	}

	return row, nil
}

// PayExpense marks an approved expense as paid.
func PayExpense(ctx context.Context, id int64) (*models.Expense, error) {
	row, err := expenseRow(ctx, id)
	if err != nil {
		return nil, err
	}
	if row.Status != models.ExpenseApproved {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "Pengeluaran belum disetujui.")
	}

	if err := model.Update(ctx, row, db.Values{"status": models.ExpensePaid, "paid_at": date.Now(ctx).UTC()}); err != nil {
		return nil, err
	}

	return row, nil
}

// CancelExpense cancels a draft or approved expense.
func CancelExpense(ctx context.Context, id int64) (*models.Expense, error) {
	row, err := expenseRow(ctx, id)
	if err != nil {
		return nil, err
	}
	if row.Status != models.ExpenseDraft && row.Status != models.ExpenseApproved {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "Pengeluaran tidak dapat dibatalkan.")
	}

	if err := model.Update(ctx, row, db.Values{"status": models.ExpenseCancelled}); err != nil {
		return nil, err
	}

	return row, nil
}

// Expenses lists the school's expenses, optionally by status, newest first.
func Expenses(ctx context.Context, status models.ExpenseStatus) ([]models.Expense, error) {
	schoolID, err := platform.SchoolID(ctx)
	if err != nil {
		return nil, err
	}

	query := model.Query[models.Expense]().WhereEq("school_id", schoolID)
	if status != "" {
		if !status.Valid() {
			return nil, web.Errorf(http.StatusUnprocessableEntity, "Status tidak valid.")
		}
		query = query.WhereEq("status", status)
	}

	return query.OrderByDesc("expense_date").OrderByDesc("id").Get(ctx)
}

func expenseRow(ctx context.Context, id int64) (*models.Expense, error) {
	schoolID, err := platform.SchoolID(ctx)
	if err != nil {
		return nil, err
	}

	row, err := model.Query[models.Expense]().WhereEq("id", id).WhereEq("school_id", schoolID).First(ctx)
	if err != nil {
		if db.IsNotFound(err) {
			return nil, web.Errorf(http.StatusNotFound, "Pengeluaran tidak ditemukan.")
		}

		return nil, err
	}

	return &row, nil
}

func optionalVendorText(value string, max int, label string) (*string, error) {
	value = strings.TrimSpace(value)
	if value == "" {
		return nil, nil
	}
	if len(value) > max {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "%s maksimal %d karakter.", label, max)
	}

	return &value, nil
}
