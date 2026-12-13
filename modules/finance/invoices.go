package finance

import (
	"context"
	"fmt"
	"net/http"
	"regexp"
	"strings"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/numeric"
	"go.laravel.com/web"

	academicsmodels "app/modules/academics/models"
	"app/modules/finance/models"
	peoplemodels "app/modules/people/models"
	"app/modules/platform"
)

const (
	// PermissionInvoicesView guards reading student invoices.
	PermissionInvoicesView = "finance.invoices.view"
	// PermissionInvoicesManage guards changing student invoices.
	PermissionInvoicesManage = "finance.invoices.manage"
)

var financeKeyPattern = regexp.MustCompile(`^[a-z][a-z0-9_]*$`)

const maxMoney = "999999999.99"

// FeeTypeInput describes a charge type.
type FeeTypeInput struct {
	Code          string
	Name          string
	DefaultAmount numeric.Decimal
}

// InvoiceLineInput describes one charge on an invoice.
type InvoiceLineInput struct {
	FeeTypeID   *int64
	Description string
	Amount      numeric.Decimal
}

// InvoiceInput describes a student invoice.
type InvoiceInput struct {
	StudentID      int64
	AcademicYearID *int64
	TermID         *int64
	IssuedOn       date.Date
	DueOn          date.Date
	Notes          string
	Lines          []InvoiceLineInput
}

// CreateStudentFeeType stores a fee type for the school in ctx.
func CreateStudentFeeType(ctx context.Context, in FeeTypeInput) (*models.StudentFeeType, error) {
	schoolID, err := platform.SchoolID(ctx)
	if err != nil {
		return nil, err
	}

	code := strings.TrimSpace(in.Code)
	if len(code) > 30 || !financeKeyPattern.MatchString(code) {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "Kode tipe biaya tidak valid.")
	}
	name := strings.TrimSpace(in.Name)
	if name == "" || len(name) > 100 {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "Nama tipe biaya wajib diisi maksimal 100 karakter.")
	}
	if in.DefaultAmount.Sign() < 0 || in.DefaultAmount.Cmp(numeric.MustParse(maxMoney)) > 0 {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "Nominal default tidak valid.")
	}

	row := &models.StudentFeeType{SchoolID: schoolID, Code: code, Name: name, DefaultAmount: in.DefaultAmount}
	if err := model.Create(ctx, row); err != nil {
		if db.IsUniqueViolation(err) {
			return nil, web.Errorf(http.StatusUnprocessableEntity, "Kode tipe biaya sudah dipakai.")
		}

		return nil, err
	}

	return row, nil
}

// StudentFeeTypes lists the school's fee types.
func StudentFeeTypes(ctx context.Context) ([]models.StudentFeeType, error) {
	schoolID, err := platform.SchoolID(ctx)
	if err != nil {
		return nil, err
	}

	return model.Query[models.StudentFeeType]().WhereEq("school_id", schoolID).OrderBy("code").Get(ctx)
}

// CreateStudentInvoice stores a draft invoice with its lines and server-side
// total.
func CreateStudentInvoice(ctx context.Context, in InvoiceInput) (*models.StudentInvoice, error) {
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

	if in.AcademicYearID != nil {
		if _, err := model.Query[academicsmodels.AcademicYear]().WhereEq("id", *in.AcademicYearID).WhereEq("school_id", schoolID).First(ctx); err != nil {
			if db.IsNotFound(err) {
				return nil, web.Errorf(http.StatusNotFound, "Tahun ajaran tidak ditemukan.")
			}

			return nil, err
		}
	}
	if in.TermID != nil {
		term, err := model.Query[academicsmodels.Term]().WhereEq("id", *in.TermID).WhereEq("school_id", schoolID).First(ctx)
		if err != nil {
			if db.IsNotFound(err) {
				return nil, web.Errorf(http.StatusNotFound, "Semester tidak ditemukan.")
			}

			return nil, err
		}
		if in.AcademicYearID != nil && term.AcademicYearID != *in.AcademicYearID {
			return nil, web.Errorf(http.StatusUnprocessableEntity, "Semester bukan milik tahun ajaran.")
		}
	}

	issued := in.IssuedOn
	if issued.IsZero() {
		issued = date.Of(date.Now(ctx))
	}
	if in.DueOn.IsZero() || in.DueOn.Before(issued) {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "Tanggal jatuh tempo tidak valid.")
	}

	notes := strings.TrimSpace(in.Notes)
	if len(notes) > 2000 {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "Catatan maksimal 2000 karakter.")
	}
	var notesPtr *string
	if notes != "" {
		notesPtr = &notes
	}

	if len(in.Lines) == 0 || len(in.Lines) > 50 {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "Invoice harus memiliki 1 sampai 50 baris.")
	}

	total := numeric.Decimal{}
	lines := make([]models.StudentInvoiceLine, 0, len(in.Lines))
	for _, line := range in.Lines {
		if line.FeeTypeID != nil {
			if _, err := model.Query[models.StudentFeeType]().WhereEq("id", *line.FeeTypeID).WhereEq("school_id", schoolID).First(ctx); err != nil {
				if db.IsNotFound(err) {
					return nil, web.Errorf(http.StatusNotFound, "Tipe biaya tidak ditemukan.")
				}

				return nil, err
			}
		}

		description := strings.TrimSpace(line.Description)
		if description == "" || len(description) > 150 {
			return nil, web.Errorf(http.StatusUnprocessableEntity, "Deskripsi baris wajib diisi maksimal 150 karakter.")
		}
		if line.Amount.Sign() <= 0 || line.Amount.Cmp(numeric.MustParse(maxMoney)) > 0 {
			return nil, web.Errorf(http.StatusUnprocessableEntity, "Nominal baris tidak valid.")
		}

		total = total.Add(line.Amount)
		lines = append(lines, models.StudentInvoiceLine{
			FeeTypeID:   line.FeeTypeID,
			Description: description,
			Amount:      line.Amount,
		})
	}

	var invoice *models.StudentInvoice
	err = db.Transaction(ctx, func(ctx context.Context) error {
		invoice = &models.StudentInvoice{
			SchoolID:       schoolID,
			StudentID:      student.ID,
			AcademicYearID: in.AcademicYearID,
			TermID:         in.TermID,
			IssuedOn:       issued,
			DueOn:          in.DueOn,
			Status:         models.InvoiceStatusDraft,
			Total:          total,
			Notes:          notesPtr,
		}
		if err := model.Create(ctx, invoice); err != nil {
			return err
		}

		for i := range lines {
			lines[i].SchoolID = schoolID
			lines[i].InvoiceID = invoice.ID
			if err := model.Create(ctx, &lines[i]); err != nil {
				return err
			}
		}

		return nil
	})
	if err != nil {
		return nil, err
	}

	return invoice, nil
}

// IssueStudentInvoice assigns the document number and marks the invoice
// issued.
func IssueStudentInvoice(ctx context.Context, id int64) (*models.StudentInvoice, error) {
	invoice, err := invoiceRow(ctx, id)
	if err != nil {
		return nil, err
	}
	if invoice.Status != models.InvoiceStatusDraft {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "Invoice tidak dapat diterbitkan.")
	}

	err = db.Transaction(ctx, func(ctx context.Context) error {
		number := fmt.Sprintf("INV-%d-%06d", invoice.IssuedOn.Year, invoice.ID)

		return model.Update(ctx, invoice, db.Values{"status": models.InvoiceStatusIssued, "number": number})
	})
	if err != nil {
		return nil, err
	}

	return invoice, nil
}

// CancelStudentInvoice voids a draft or issued invoice.
func CancelStudentInvoice(ctx context.Context, id int64) (*models.StudentInvoice, error) {
	invoice, err := invoiceRow(ctx, id)
	if err != nil {
		return nil, err
	}
	if invoice.Status != models.InvoiceStatusDraft && invoice.Status != models.InvoiceStatusIssued {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "Invoice tidak dapat dibatalkan.")
	}

	if err := model.Update(ctx, invoice, db.Values{"status": models.InvoiceStatusCancelled}); err != nil {
		return nil, err
	}

	return invoice, nil
}

// StudentInvoices lists the school's invoices, optionally for one student
// and status, newest first.
func StudentInvoices(ctx context.Context, studentID int64, status models.InvoiceStatus) ([]models.StudentInvoice, error) {
	schoolID, err := platform.SchoolID(ctx)
	if err != nil {
		return nil, err
	}

	query := model.Query[models.StudentInvoice]().WhereEq("school_id", schoolID)
	if studentID != 0 {
		student, err := model.Query[peoplemodels.Student]().WhereEq("id", studentID).WhereEq("school_id", schoolID).First(ctx)
		if err != nil {
			if db.IsNotFound(err) {
				return nil, web.Errorf(http.StatusNotFound, "Siswa tidak ditemukan.")
			}

			return nil, err
		}
		query = query.WhereEq("student_id", student.ID)
	}
	if status != "" {
		if !status.Valid() {
			return nil, web.Errorf(http.StatusUnprocessableEntity, "Status invoice tidak valid.")
		}
		query = query.WhereEq("status", status)
	}

	return query.OrderByDesc("id").Get(ctx)
}

// StudentInvoice returns one invoice of the school in ctx with its lines.
func StudentInvoice(ctx context.Context, id int64) (*models.StudentInvoice, error) {
	schoolID, err := platform.SchoolID(ctx)
	if err != nil {
		return nil, err
	}

	row, err := model.Query[models.StudentInvoice]().WhereEq("id", id).WhereEq("school_id", schoolID).With("lines").First(ctx)
	if err != nil {
		if db.IsNotFound(err) {
			return nil, web.Errorf(http.StatusNotFound, "Invoice tidak ditemukan.")
		}

		return nil, err
	}

	return &row, nil
}

func invoiceRow(ctx context.Context, id int64) (*models.StudentInvoice, error) {
	schoolID, err := platform.SchoolID(ctx)
	if err != nil {
		return nil, err
	}

	row, err := model.Query[models.StudentInvoice]().WhereEq("id", id).WhereEq("school_id", schoolID).First(ctx)
	if err != nil {
		if db.IsNotFound(err) {
			return nil, web.Errorf(http.StatusNotFound, "Invoice tidak ditemukan.")
		}

		return nil, err
	}

	return &row, nil
}
