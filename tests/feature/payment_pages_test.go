package feature_test

import (
	"testing"

	"app/modules/finance"
	"app/modules/platform"
	testkit "app/tests"
)

func TestPaymentPageRequiresAuth(t *testing.T) {
	client := testkit.New(t)
	newTenant(t, client, "demo.example.com")

	client.WithoutRedirects().
		Get("https://demo.example.com/school/payments").
		AssertRedirect("/login")
}

func TestPaymentIndexRenders(t *testing.T) {
	client := testkit.New(t)
	tenant := newTenant(t, client, "demo.example.com")

	client.ActingAs(&tenant.user).
		Get("https://demo.example.com/school/payments").
		AssertOK().
		AssertInertia("School/Admin/Finance/Payments/Index").
		AssertProp("pagination.total", 0)
}

func TestPaymentIndexListsPayments(t *testing.T) {
	client := testkit.New(t)
	tenant := newTenant(t, client, "demo.example.com")
	ctx := platform.WithSchool(client.Context(), &tenant.school)
	invoice := invoiceForFeature(t, ctx)

	if _, err := finance.IssueStudentInvoice(ctx, invoice.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := finance.RecordStudentPayment(ctx, finance.PaymentInput{InvoiceID: invoice.ID, Amount: featureDecimal(t, "100")}); err != nil {
		t.Fatal(err)
	}

	client.ActingAs(&tenant.user).
		Get("https://demo.example.com/school/payments").
		AssertOK().
		AssertProp("pagination.total", 1)
}

func TestPaymentIndexIsTenantIsolated(t *testing.T) {
	client := testkit.New(t)
	first := newTenant(t, client, "satu.example.com")
	second := newTenant(t, client, "dua.example.com")
	ctx := platform.WithSchool(client.Context(), &first.school)
	invoice := invoiceForFeature(t, ctx)

	if _, err := finance.IssueStudentInvoice(ctx, invoice.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := finance.RecordStudentPayment(ctx, finance.PaymentInput{InvoiceID: invoice.ID, Amount: featureDecimal(t, "100")}); err != nil {
		t.Fatal(err)
	}

	client.ActingAs(&second.user).
		Get("https://dua.example.com/school/payments").
		AssertProp("pagination.total", 0)
}
