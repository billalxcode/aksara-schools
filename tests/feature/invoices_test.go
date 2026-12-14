package feature_test

import (
	"context"
	"net/url"
	"testing"

	"go.laravel.com/model"

	"app/modules/finance"
	financemodels "app/modules/finance/models"
	"app/modules/people"
	peoplemodels "app/modules/people/models"
	"app/modules/platform"
	testkit "app/tests"
)

func TestInvoicePagesRequireAuth(t *testing.T) {
	client := testkit.New(t)
	newTenant(t, client, "demo.example.com")

	client.WithoutRedirects().
		Get("https://demo.example.com/school/invoices").
		AssertRedirect("/login")
}

func TestInvoiceIndexRenders(t *testing.T) {
	client := testkit.New(t)
	tenant := newTenant(t, client, "demo.example.com")

	client.ActingAs(&tenant.user).
		Get("https://demo.example.com/school/invoices").
		AssertOK().
		AssertInertia("School/Admin/Finance/Invoices/Index").
		AssertProp("pagination.total", 0)
}

func TestInvoiceCanBeCreated(t *testing.T) {
	client := testkit.New(t)
	tenant := newTenant(t, client, "demo.example.com")
	ctx := platform.WithSchool(client.Context(), &tenant.school)
	student := invoiceStudent(t, ctx)
	feeType := invoiceFeeType(t, ctx)

	client.ActingAs(&tenant.user).
		PostJSON("https://demo.example.com/school/invoices", map[string]any{
			"student_id": student.ID,
			"issued_on":  "2026-08-01",
			"due_on":     "2026-08-15",
			"notes":      "SPP Agustus",
			"lines": []map[string]any{
				{"fee_type_id": feeType.ID, "description": "SPP", "amount": "100000"},
				{"description": "Kegiatan", "amount": "25000"},
			},
		}).
		AssertOK()

	invoice, err := model.Query[financemodels.StudentInvoice]().WhereEq("student_id", student.ID).First(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if !invoice.Total.Equal(featureDecimal(t, "125000")) {
		t.Fatalf("total = %s, want 125000", invoice.Total)
	}
	if invoice.Status != financemodels.InvoiceStatusDraft {
		t.Fatalf("status = %q, want draft", invoice.Status)
	}
}

func TestInvoiceCanBeIssuedAndPaid(t *testing.T) {
	client := testkit.New(t)
	tenant := newTenant(t, client, "demo.example.com")
	ctx := platform.WithSchool(client.Context(), &tenant.school)
	invoice := invoiceForFeature(t, ctx)

	client.ActingAs(&tenant.user).
		Post("https://demo.example.com/school/invoices/"+itoa(invoice.ID)+"/issue", nil).
		AssertOK()

	issued, err := model.Query[financemodels.StudentInvoice]().WhereEq("id", invoice.ID).First(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if issued.Status != financemodels.InvoiceStatusIssued || issued.Number == nil {
		t.Fatalf("invoice = %+v, want issued with a number", issued)
	}

	client.ActingAs(&tenant.user).
		Post("https://demo.example.com/school/invoices/"+itoa(invoice.ID)+"/payments", url.Values{
			"amount": {"400"},
			"method": {"cash"},
		}).
		AssertOK()

	paid, err := model.Query[financemodels.StudentInvoice]().WhereEq("id", invoice.ID).First(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if !paid.PaidAmount.Equal(featureDecimal(t, "400")) {
		t.Fatalf("paid = %s, want 400", paid.PaidAmount)
	}

	receipt, err := model.Query[financemodels.StudentReceipt]().WhereEq("school_id", tenant.school.ID).First(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if receipt.Number == nil {
		t.Fatal("the receipt has no number")
	}
}

func TestInvoiceIsTenantIsolated(t *testing.T) {
	client := testkit.New(t)
	first := newTenant(t, client, "satu.example.com")
	newTenant(t, client, "dua.example.com")
	ctx := platform.WithSchool(client.Context(), &first.school)
	invoice := invoiceForFeature(t, ctx)

	client.ActingAs(&first.user).
		Get("https://dua.example.com/school/invoices/" + itoa(invoice.ID)).
		AssertForbidden()
}

func invoiceStudent(t *testing.T, ctx context.Context) peoplemodels.Student {
	t.Helper()

	invoiceSeq++
	student, err := people.CreateStudent(ctx, people.StudentInput{
		NIS: "I" + itoa(int64(invoiceSeq)), Name: "Siswa " + itoa(int64(invoiceSeq)), Gender: peoplemodels.GenderMale,
		DateOfBirth: featureDate(t, "2012-05-01"),
	})
	if err != nil {
		t.Fatal(err)
	}

	return *student
}

func invoiceFeeType(t *testing.T, ctx context.Context) financemodels.StudentFeeType {
	t.Helper()

	invoiceSeq++
	feeType, err := finance.CreateStudentFeeType(ctx, finance.FeeTypeInput{Code: "fee_" + itoa(int64(invoiceSeq)), Name: "SPP", DefaultAmount: featureDecimal(t, "100")})
	if err != nil {
		t.Fatal(err)
	}

	return *feeType
}

func invoiceForFeature(t *testing.T, ctx context.Context) financemodels.StudentInvoice {
	t.Helper()

	student := invoiceStudent(t, ctx)
	invoice, err := finance.CreateStudentInvoice(ctx, finance.InvoiceInput{
		StudentID: student.ID,
		IssuedOn:  featureDate(t, "2026-08-01"),
		DueOn:     featureDate(t, "2026-08-15"),
		Lines:     []finance.InvoiceLineInput{{Description: "SPP", Amount: featureDecimal(t, "400")}},
	})
	if err != nil {
		t.Fatal(err)
	}

	return *invoice
}

var invoiceSeq int
