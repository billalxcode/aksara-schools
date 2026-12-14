package school

import (
	"net/http"
	"strconv"
	"strings"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/numeric"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	academicsmodels "app/modules/academics/models"
	"app/modules/finance"
	financemodels "app/modules/finance/models"
	peoplemodels "app/modules/people/models"
	"app/modules/platform"
)

var paymentMethods = []string{"cash", "bank_transfer", "qris", "ewallet", "card"}

type invoiceIndexQuery struct {
	Status string `json:"status"`
	Search string `json:"search"`
	Page   int    `json:"page"`
}

// InvoiceLineForm is one charge in the create form.
type InvoiceLineForm struct {
	FeeTypeID   *int64 `json:"fee_type_id"`
	Description string `json:"description"`
	Amount      string `json:"amount"`
}

// InvoiceForm is the create body for an invoice.
type InvoiceForm struct {
	StudentID      int64             `json:"student_id"`
	AcademicYearID *int64            `json:"academic_year_id"`
	TermID         *int64            `json:"term_id"`
	IssuedOn       string            `json:"issued_on"`
	DueOn          string            `json:"due_on"`
	Notes          string            `json:"notes"`
	Lines          []InvoiceLineForm `json:"lines"`
}

// Rules validates the invoice header.
func (f *InvoiceForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.DueOn, rule.Required),
		rule.Field(&f.Notes, rule.Max(2000)),
	)
}

// InvoicePaymentForm records one payment.
type InvoicePaymentForm struct {
	Amount    string `json:"amount"`
	Method    string `json:"method"`
	Reference string `json:"reference"`
	PaidOn    string `json:"paid_on"`
	Notes     string `json:"notes"`
}

// Rules validates the payment body.
func (f *InvoicePaymentForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Amount, rule.Required),
		rule.Field(&f.Method, rule.Required, rule.In(paymentMethods...)),
		rule.Field(&f.Reference, rule.Max(100)),
		rule.Field(&f.Notes, rule.Max(255)),
	)
}

// Invoices renders the receivables overview.
func Invoices(r *web.Request) *web.Response {
	school, ok := platform.SchoolFrom(r)
	if !ok {
		return platform.AbortTenant(r, http.StatusNotFound, "tenant_not_found", "Sekolah tidak ditemukan.")
	}

	var params invoiceIndexQuery
	if err := r.QueryInto(&params); err != nil {
		return web.Fail(err)
	}

	perPage := 10
	page := params.Page
	if page < 1 {
		page = 1
	}

	query := model.Query[financemodels.StudentInvoice]().WhereEq("school_id", school.ID)
	if params.Status != "" {
		query = query.WhereEq("status", params.Status)
	}
	if search := strings.TrimSpace(params.Search); search != "" {
		query = query.WhereRaw("number ILIKE ?", "%"+search+"%")
	}

	total, err := query.Count(r)
	if err != nil {
		return web.Fail(err)
	}

	invoiceRows, err := query.With("student").OrderByDesc("id").Limit(perPage).Offset((page - 1) * perPage).Get(r)
	if err != nil {
		return web.Fail(err)
	}
	lastPage := (total + perPage - 1) / perPage
	if lastPage < 1 {
		lastPage = 1
	}

	invoices := make([]inertia.Props, 0, len(invoiceRows))
	for _, invoice := range invoiceRows {
		item := inertia.Props{
			"id":       invoice.ID,
			"total":    invoice.Total.String(),
			"paid":     invoice.PaidAmount.String(),
			"balance":  invoice.Total.Sub(invoice.PaidAmount).String(),
			"status":   invoice.Status,
			"issuedOn": invoice.IssuedOn.String(),
			"dueOn":    invoice.DueOn.String(),
		}
		if invoice.Number != nil {
			item["number"] = *invoice.Number
		}
		if invoice.Student != nil {
			item["student"] = invoice.Student.Name
		}
		invoices = append(invoices, item)
	}

	issuedInvoices, err := model.Query[financemodels.StudentInvoice]().
		WhereEq("school_id", school.ID).
		WhereEq("status", financemodels.InvoiceStatusIssued).
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	today := date.Of(time.Now())
	outstanding := numeric.Decimal{}
	buckets := []int{0, 0, 0, 0, 0}
	overdue := 0
	for _, invoice := range issuedInvoices {
		outstanding = outstanding.Add(invoice.Total.Sub(invoice.PaidAmount))
		days := invoice.DueOn.DaysUntil(today)
		switch {
		case days <= 0:
			buckets[0]++
		case days <= 30:
			buckets[1]++
		case days <= 60:
			buckets[2]++
		case days <= 90:
			buckets[3]++
		default:
			buckets[4]++
		}
		if days > 0 {
			overdue++
		}
	}

	students, err := model.Query[peoplemodels.Student]().
		WhereEq("school_id", school.ID).
		WhereEq("status", peoplemodels.StudentStatusActive).
		OrderBy("name").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}
	studentOptions := make([]inertia.Props, 0, len(students))
	for _, student := range students {
		studentOptions = append(studentOptions, inertia.Props{"id": student.ID, "name": student.Name, "nis": student.NIS})
	}

	feeTypes, err := model.Query[financemodels.StudentFeeType]().WhereEq("school_id", school.ID).OrderBy("code").Get(r)
	if err != nil {
		return web.Fail(err)
	}
	years, err := model.Query[academicsmodels.AcademicYear]().WhereEq("school_id", school.ID).OrderByDesc("starts_on").Get(r)
	if err != nil {
		return web.Fail(err)
	}
	terms, err := model.Query[academicsmodels.Term]().WhereEq("school_id", school.ID).OrderByDesc("starts_on").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("School/Admin/Finance/Invoices/Index", inertia.Props{
		"invoices":   invoices,
		"students":   studentOptions,
		"feeTypes":   feeTypes,
		"years":      years,
		"terms":      terms,
		"filters":    inertia.Props{"status": params.Status, "search": params.Search},
		"pagination": inertia.Props{"page": page, "perPage": perPage, "total": total, "lastPage": lastPage},
		"stats": inertia.Props{
			"outstanding": outstanding.String(),
			"overdue":     overdue,
			"aging":       buckets,
			"count":       len(issuedInvoices),
		},
	})
}

// StoreInvoice creates a draft invoice with its lines.
func StoreInvoice(r *web.Request) *web.Response {
	form, err := r.Validate[InvoiceForm]()
	if err != nil {
		return web.Fail(err)
	}
	if form.StudentID == 0 {
		return fieldError("student_id", "Siswa wajib dipilih.")
	}
	if len(form.Lines) == 0 {
		return fieldError("lines", "Tambahkan minimal satu baris biaya.")
	}

	lines := make([]finance.InvoiceLineInput, 0, len(form.Lines))
	for _, line := range form.Lines {
		amount, err := numeric.Parse(strings.TrimSpace(line.Amount))
		if err != nil {
			return fieldError("lines", "Nominal baris harus angka.")
		}
		lines = append(lines, finance.InvoiceLineInput{
			FeeTypeID:   line.FeeTypeID,
			Description: line.Description,
			Amount:      amount,
		})
	}

	issuedOn, failure := parseOptionalDate(r, "issued_on", form.IssuedOn)
	if failure != nil {
		return failure
	}
	dueOn, failure := parseOptionalDate(r, "due_on", form.DueOn)
	if failure != nil {
		return failure
	}

	invoice, err := finance.CreateStudentInvoice(r, finance.InvoiceInput{
		StudentID:      form.StudentID,
		AcademicYearID: form.AcademicYearID,
		TermID:         form.TermID,
		IssuedOn:       issuedOn,
		DueOn:          dueOn,
		Notes:          form.Notes,
		Lines:          lines,
	})
	if err != nil {
		if isUnprocessable(err) {
			return fieldError("lines", unprocessableMessage(err))
		}

		return web.Fail(err)
	}

	return web.RedirectRoute("school.invoices.show", "invoice", invoice.ID).With("status", "Tagihan dibuat.")
}

// ShowInvoice renders one invoice with lines and payments.
func ShowInvoice(r *web.Request) *web.Response {
	school, ok := platform.SchoolFrom(r)
	if !ok {
		return platform.AbortTenant(r, http.StatusNotFound, "tenant_not_found", "Sekolah tidak ditemukan.")
	}

	id, err := strconv.ParseInt(r.PathValue("invoice"), 10, 64)
	if err != nil {
		return web.Abort(http.StatusNotFound)
	}

	invoice, err := model.Query[financemodels.StudentInvoice]().
		WhereEq("id", id).
		WhereEq("school_id", school.ID).
		With("student", "lines", "term", "academic_year").
		First(r)
	if err != nil {
		return web.Fail(err)
	}

	payments, err := model.Query[financemodels.StudentPayment]().
		WhereEq("invoice_id", invoice.ID).
		With("receipt").
		OrderBy("id").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	lines := make([]inertia.Props, 0, len(invoice.Lines))
	for _, line := range invoice.Lines {
		lines = append(lines, inertia.Props{
			"id": line.ID, "description": line.Description, "amount": line.Amount.String(),
		})
	}
	paymentProps := make([]inertia.Props, 0, len(payments))
	for _, payment := range payments {
		item := inertia.Props{
			"id": payment.ID, "amount": payment.Amount.String(), "method": payment.Method,
			"paidOn": payment.PaidOn.String(),
		}
		if payment.Reference != nil {
			item["reference"] = *payment.Reference
		}
		if payment.Receipt != nil && payment.Receipt.Number != nil {
			item["receipt"] = *payment.Receipt.Number
		}
		paymentProps = append(paymentProps, item)
	}

	student := ""
	if invoice.Student != nil {
		student = invoice.Student.Name
	}
	number := ""
	if invoice.Number != nil {
		number = *invoice.Number
	}
	term := ""
	if invoice.Term != nil {
		term = invoice.Term.Name
	}
	year := ""
	if invoice.AcademicYear != nil {
		year = invoice.AcademicYear.Label
	}

	return inertia.Render("School/Admin/Finance/Invoices/Show", inertia.Props{
		"invoice": inertia.Props{
			"id": invoice.ID, "number": number, "student": student, "status": invoice.Status,
			"issuedOn": invoice.IssuedOn.String(), "dueOn": invoice.DueOn.String(),
			"total": invoice.Total.String(), "paid": invoice.PaidAmount.String(),
			"balance": invoice.Total.Sub(invoice.PaidAmount).String(),
			"term":    term, "year": year,
		},
		"lines":          lines,
		"payments":       paymentProps,
		"paymentMethods": paymentMethods,
	})
}

// IssueInvoice assigns the number.
func IssueInvoice(r *web.Request) *web.Response {
	id, err := strconv.ParseInt(r.PathValue("invoice"), 10, 64)
	if err != nil {
		return web.Abort(http.StatusNotFound)
	}

	if _, err := finance.IssueStudentInvoice(r, id); err != nil {
		if isUnprocessable(err) {
			return web.Back().With("error", unprocessableMessage(err))
		}

		return web.Fail(err)
	}

	return web.Back().With("status", "Tagihan diterbitkan.")
}

// CancelInvoice voids an invoice.
func CancelInvoice(r *web.Request) *web.Response {
	id, err := strconv.ParseInt(r.PathValue("invoice"), 10, 64)
	if err != nil {
		return web.Abort(http.StatusNotFound)
	}

	if _, err := finance.CancelStudentInvoice(r, id); err != nil {
		if isUnprocessable(err) {
			return web.Back().With("error", unprocessableMessage(err))
		}

		return web.Fail(err)
	}

	return web.Back().With("status", "Tagihan dibatalkan.")
}

// RecordInvoicePayment stores a payment against the invoice.
func RecordInvoicePayment(r *web.Request) *web.Response {
	id, err := strconv.ParseInt(r.PathValue("invoice"), 10, 64)
	if err != nil {
		return web.Abort(http.StatusNotFound)
	}

	form, err := r.Validate[InvoicePaymentForm]()
	if err != nil {
		return web.Fail(err)
	}

	amount, err := numeric.Parse(strings.TrimSpace(form.Amount))
	if err != nil {
		return fieldError("amount", "Jumlah harus angka.")
	}
	paidOn, failure := parseOptionalDate(r, "paid_on", form.PaidOn)
	if failure != nil {
		return failure
	}

	if _, err := finance.RecordStudentPayment(r, finance.PaymentInput{
		InvoiceID:  id,
		Amount:     amount,
		Method:     financemodels.PaymentMethod(form.Method),
		Reference:  form.Reference,
		PaidOn:     paidOn,
		Notes:      form.Notes,
		RecordedBy: currentUserID(r),
	}); err != nil {
		if isUnprocessable(err) {
			return fieldError("amount", unprocessableMessage(err))
		}

		return web.Fail(err)
	}

	return web.Back().With("status", "Pembayaran dicatat.")
}

func parseOptionalDate(r *web.Request, field, value string) (date.Date, *web.Response) {
	value = strings.TrimSpace(value)
	if value == "" {
		return date.Date{}, nil
	}

	parsed, err := date.Parse(value)
	if err != nil {
		return date.Date{}, fieldError(field, "Tanggal tidak valid.")
	}

	return parsed, nil
}
