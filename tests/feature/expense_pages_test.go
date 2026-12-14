package feature_test

import (
	"net/url"
	"testing"

	"go.laravel.com/model"

	"app/modules/finance"
	financemodels "app/modules/finance/models"
	"app/modules/platform"
	testkit "app/tests"
)

func TestExpensePageRequiresAuth(t *testing.T) {
	client := testkit.New(t)
	newTenant(t, client, "demo.example.com")

	client.WithoutRedirects().
		Get("https://demo.example.com/school/expenses").
		AssertRedirect("/login")
}

func TestExpenseIndexRenders(t *testing.T) {
	client := testkit.New(t)
	tenant := newTenant(t, client, "demo.example.com")

	client.ActingAs(&tenant.user).
		Get("https://demo.example.com/school/expenses").
		AssertOK().
		AssertInertia("School/Admin/Finance/Expenses/Index").
		AssertProp("pagination.total", 0)
}

func TestExpenseFlowThroughPages(t *testing.T) {
	client := testkit.New(t)
	tenant := newTenant(t, client, "demo.example.com")
	ctx := platform.WithSchool(client.Context(), &tenant.school)

	client.ActingAs(&tenant.user).
		Post("https://demo.example.com/school/expenses/vendors", url.Values{
			"code": {"VND-01"}, "name": {"Toko ATK"},
		}).
		AssertOK()

	vendor, err := model.Query[financemodels.Vendor]().WhereEq("school_id", tenant.school.ID).First(ctx)
	if err != nil {
		t.Fatal(err)
	}

	client.ActingAs(&tenant.user).
		Post("https://demo.example.com/school/expenses", url.Values{
			"vendor_id": {itoa(vendor.ID)}, "description": {"Beli kertas"}, "amount": {"150000"}, "expense_date": {"2026-08-01"},
		}).
		AssertOK()

	expense, err := model.Query[financemodels.Expense]().WhereEq("school_id", tenant.school.ID).First(ctx)
	if err != nil {
		t.Fatal(err)
	}

	client.ActingAs(&tenant.user).Post("https://demo.example.com/school/expenses/"+itoa(expense.ID)+"/approve", nil).AssertOK()
	approved, err := model.Query[financemodels.Expense]().WhereEq("id", expense.ID).First(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if approved.Status != financemodels.ExpenseApproved {
		t.Fatalf("status = %q, want approved", approved.Status)
	}

	client.ActingAs(&tenant.user).Post("https://demo.example.com/school/expenses/"+itoa(expense.ID)+"/pay", nil).AssertOK()
	paid, err := model.Query[financemodels.Expense]().WhereEq("id", expense.ID).First(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if paid.Status != financemodels.ExpensePaid {
		t.Fatalf("status = %q, want paid", paid.Status)
	}
}

func TestExpenseIsTenantIsolated(t *testing.T) {
	client := testkit.New(t)
	first := newTenant(t, client, "satu.example.com")
	newTenant(t, client, "dua.example.com")
	ctx := platform.WithSchool(client.Context(), &first.school)

	expense, err := finance.CreateExpense(ctx, finance.ExpenseInput{Description: "Kertas", Amount: featureDecimal(t, "100")})
	if err != nil {
		t.Fatal(err)
	}

	client.ActingAs(&first.user).
		Post("https://dua.example.com/school/expenses/"+itoa(expense.ID)+"/approve", nil).
		AssertForbidden()
}
