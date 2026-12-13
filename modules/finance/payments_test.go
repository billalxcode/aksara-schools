package finance_test

import (
	"context"
	"testing"

	"go.laravel.com/auth"
	"go.laravel.com/model"
	"go.laravel.com/numeric"

	"app/modules/finance"
	financemodels "app/modules/finance/models"
	"app/modules/platform"
	platformfactories "app/modules/platform/database/factories"
	"app/policies"
	testkit "app/tests"
)

func TestRecordPartialPayment(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)
	invoice := issuedInvoiceForTest(t, ctx)

	payment, err := finance.RecordStudentPayment(ctx, finance.PaymentInput{InvoiceID: invoice.ID, Amount: numeric.MustParse("400"), Method: financemodels.PaymentMethodBankTransfer})
	if err != nil {
		t.Fatal(err)
	}
	if !payment.Amount.Equal(numeric.MustParse("400")) {
		t.Fatalf("amount = %s, want 400", payment.Amount)
	}

	stored := invoiceRowForTest(t, ctx, invoice.ID)
	if !stored.PaidAmount.Equal(numeric.MustParse("400")) {
		t.Fatalf("paid = %s, want 400", stored.PaidAmount)
	}
	if stored.Status != financemodels.InvoiceStatusIssued {
		t.Fatalf("status = %q, want issued until fully paid", stored.Status)
	}
}

func TestRecordFullPayment(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)
	invoice := issuedInvoiceForTest(t, ctx)

	if _, err := finance.RecordStudentPayment(ctx, finance.PaymentInput{InvoiceID: invoice.ID, Amount: invoice.Total}); err != nil {
		t.Fatal(err)
	}

	stored := invoiceRowForTest(t, ctx, invoice.ID)
	if stored.Status != financemodels.InvoiceStatusPaid {
		t.Fatalf("status = %q, want paid", stored.Status)
	}
	if !stored.PaidAmount.Equal(stored.Total) {
		t.Fatalf("paid = %s, want %s", stored.PaidAmount, stored.Total)
	}
}

func TestPaymentRejectsOverpayment(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)
	invoice := issuedInvoiceForTest(t, ctx)

	if _, err := finance.RecordStudentPayment(ctx, finance.PaymentInput{InvoiceID: invoice.ID, Amount: numeric.MustParse("1000.01")}); !isStatus(err, 422) {
		t.Fatalf("error = %v, want 422", err)
	}
}

func TestPaymentRejectsNonPositive(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)
	invoice := issuedInvoiceForTest(t, ctx)

	for _, amount := range []string{"0", "-1"} {
		if _, err := finance.RecordStudentPayment(ctx, finance.PaymentInput{InvoiceID: invoice.ID, Amount: numeric.MustParse(amount)}); !isStatus(err, 422) {
			t.Errorf("amount %s error = %v, want 422", amount, err)
		}
	}
}

func TestPaymentRejectsUnissuedInvoice(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)
	invoice := invoiceForTest(t, ctx)

	if _, err := finance.RecordStudentPayment(ctx, finance.PaymentInput{InvoiceID: invoice.ID, Amount: numeric.MustParse("100")}); !isStatus(err, 422) {
		t.Fatalf("error = %v, want 422", err)
	}
}

func TestPaymentRejectsCancelledInvoice(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)
	invoice := issuedInvoiceForTest(t, ctx)

	if _, err := finance.CancelStudentInvoice(ctx, invoice.ID); err != nil {
		t.Fatal(err)
	}

	if _, err := finance.RecordStudentPayment(ctx, finance.PaymentInput{InvoiceID: invoice.ID, Amount: numeric.MustParse("100")}); !isStatus(err, 422) {
		t.Fatalf("error = %v, want 422", err)
	}
}

func TestPaymentValidatesMethod(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)
	invoice := issuedInvoiceForTest(t, ctx)

	if _, err := finance.RecordStudentPayment(ctx, finance.PaymentInput{InvoiceID: invoice.ID, Amount: numeric.MustParse("100"), Method: "crypto"}); !isStatus(err, 422) {
		t.Fatalf("error = %v, want 422", err)
	}
}

func TestPaymentValidatesDate(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)
	invoice := issuedInvoiceForTest(t, ctx)

	if _, err := finance.RecordStudentPayment(ctx, finance.PaymentInput{InvoiceID: invoice.ID, Amount: numeric.MustParse("100"), PaidOn: parseDate(t, "2999-01-01")}); !isStatus(err, 422) {
		t.Fatalf("error = %v, want 422", err)
	}
}

func TestPaymentInvoiceIsSchoolScoped(t *testing.T) {
	client := testkit.New(t)
	other := otherSchool(t, client)
	invoice, err := finance.CreateStudentInvoice(other.ctx, finance.InvoiceInput{
		StudentID: other.student.ID,
		IssuedOn:  parseDate(t, "2026-08-01"),
		DueOn:     parseDate(t, "2026-08-10"),
		Lines:     []finance.InvoiceLineInput{{Description: "SPP", Amount: numeric.MustParse("1000")}},
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := finance.IssueStudentInvoice(other.ctx, invoice.ID); err != nil {
		t.Fatal(err)
	}

	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)
	if _, err := finance.RecordStudentPayment(ctx, finance.PaymentInput{InvoiceID: invoice.ID, Amount: numeric.MustParse("100")}); !isStatus(err, 404) {
		t.Fatalf("error = %v, want 404", err)
	}
}

func TestPaymentCreatesReceipt(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)
	invoice := issuedInvoiceForTest(t, ctx)

	payment, err := finance.RecordStudentPayment(ctx, finance.PaymentInput{InvoiceID: invoice.ID, Amount: numeric.MustParse("100")})
	if err != nil {
		t.Fatal(err)
	}

	receipt, err := model.Query[financemodels.StudentReceipt]().WhereEq("payment_id", payment.ID).First(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if receipt.Number == nil || len(*receipt.Number) < 4 || (*receipt.Number)[:4] != "RCP-" {
		t.Fatalf("number = %v, want the RCP- prefix", receipt.Number)
	}
}

func TestPaymentsFilterInvoice(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)
	first := issuedInvoiceForTest(t, ctx)
	second := issuedInvoiceForTest(t, ctx)

	for range 2 {
		if _, err := finance.RecordStudentPayment(ctx, finance.PaymentInput{InvoiceID: first.ID, Amount: numeric.MustParse("100")}); err != nil {
			t.Fatal(err)
		}
	}

	rows, err := finance.StudentPayments(ctx, first.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 2 {
		t.Fatalf("rows = %d, want 2", len(rows))
	}

	empty, err := finance.StudentPayments(ctx, second.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(empty) != 0 {
		t.Fatalf("empty = %d, want 0", len(empty))
	}
}

func TestViewPaymentsPolicy(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	other := client.Create(platformfactories.School)
	ctx := permissionContext(t, client, school, finance.PermissionPaymentsView)

	if allowed, err := auth.Can(ctx, policies.ViewPayments(&school)); err != nil || !allowed {
		t.Fatalf("Can() = (%v, %v), want (true, nil)", allowed, err)
	}
	if allowed, err := auth.Can(ctx, policies.ViewPayments(&other)); err != nil || allowed {
		t.Fatalf("Can() for another school = (%v, %v), want (false, nil)", allowed, err)
	}
}

func TestManagePaymentsPolicy(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := permissionContext(t, client, school, finance.PermissionPaymentsManage)

	if allowed, err := auth.Can(ctx, policies.ManagePayments(&school)); err != nil || !allowed {
		t.Fatalf("Can() = (%v, %v), want (true, nil)", allowed, err)
	}
}

func issuedInvoiceForTest(t *testing.T, ctx context.Context) financemodels.StudentInvoice {
	t.Helper()

	invoice := invoiceForTest(t, ctx)
	issued, err := finance.IssueStudentInvoice(ctx, invoice.ID)
	if err != nil {
		t.Fatal(err)
	}

	return *issued
}

func invoiceRowForTest(t *testing.T, ctx context.Context, id int64) financemodels.StudentInvoice {
	t.Helper()

	row, err := model.Query[financemodels.StudentInvoice]().WhereEq("id", id).First(ctx)
	if err != nil {
		t.Fatal(err)
	}

	return row
}
