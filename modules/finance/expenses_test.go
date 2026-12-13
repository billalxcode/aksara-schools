package finance_test

import (
	"context"
	"fmt"
	"testing"

	"go.laravel.com/auth"
	"go.laravel.com/numeric"

	corefactories "app/database/factories"
	"app/modules/finance"
	financemodels "app/modules/finance/models"
	"app/modules/platform"
	platformfactories "app/modules/platform/database/factories"
	"app/policies"
	testkit "app/tests"
)

func TestCreateVendor(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)

	vendor, err := finance.CreateVendor(ctx, finance.VendorInput{Code: "VND-01", Name: "  Toko ATK  ", Phone: "0812-3456", Email: "Toko@Example.COM"})
	if err != nil {
		t.Fatal(err)
	}
	if vendor.Name != "Toko ATK" || vendor.Email == nil || *vendor.Email != "toko@example.com" {
		t.Fatalf("vendor = %+v, want the trimmed name and lowercased email", vendor)
	}

	rows, err := finance.Vendors(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 1 {
		t.Fatalf("vendors = %d, want 1", len(rows))
	}
}

func TestVendorValidates(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)

	cases := []finance.VendorInput{
		{Code: "VND 01", Name: "Toko"},
		{Code: "VND-01", Name: " "},
		{Code: "VND-01", Name: "Toko", Phone: "0812 abc"},
		{Code: "VND-01", Name: "Toko", Email: "bukan-email"},
	}
	for _, in := range cases {
		if _, err := finance.CreateVendor(ctx, in); !isStatus(err, 422) {
			t.Errorf("CreateVendor(%+v) error = %v, want 422", in, err)
		}
	}
}

func TestVendorDuplicateCode(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)

	in := finance.VendorInput{Code: "VND-01", Name: "Toko"}
	if _, err := finance.CreateVendor(ctx, in); err != nil {
		t.Fatal(err)
	}
	in.Name = "Toko Lain"
	if _, err := finance.CreateVendor(ctx, in); !isStatus(err, 422) {
		t.Fatalf("duplicate error = %v, want 422", err)
	}
}

func TestCreateExpense(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)
	vendor := vendorIn(t, ctx)

	expense, err := finance.CreateExpense(ctx, finance.ExpenseInput{
		VendorID: &vendor.ID, Category: "atk", Description: "  Beli kertas  ", Amount: numeric.MustParse("150000"), ExpenseDate: parseDate(t, "2026-08-01"),
	})
	if err != nil {
		t.Fatal(err)
	}
	if expense.Description != "Beli kertas" || expense.Status != financemodels.ExpenseDraft {
		t.Fatalf("expense = %+v, want a trimmed draft", expense)
	}
	if !expense.Amount.Equal(numeric.MustParse("150000")) {
		t.Fatalf("amount = %s, want 150000", expense.Amount)
	}
}

func TestExpenseValidates(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)

	cases := []finance.ExpenseInput{
		{Description: " ", Amount: numeric.MustParse("1000")},
		{Description: "Kertas", Amount: numeric.MustParse("0")},
		{Description: "Kertas", Amount: numeric.MustParse("1000"), ExpenseDate: parseDate(t, "2999-01-01")},
	}
	for _, in := range cases {
		if _, err := finance.CreateExpense(ctx, in); !isStatus(err, 422) {
			t.Errorf("CreateExpense(%+v) error = %v, want 422", in, err)
		}
	}
}

func TestExpenseVendorIsSchoolScoped(t *testing.T) {
	client := testkit.New(t)
	schoolA := client.Create(platformfactories.School)
	schoolB := client.Create(platformfactories.School)
	ctxA := platform.WithSchool(client.Context(), &schoolA)
	ctxB := platform.WithSchool(client.Context(), &schoolB)
	vendorA := vendorIn(t, ctxA)

	_, err := finance.CreateExpense(ctxB, finance.ExpenseInput{VendorID: &vendorA.ID, Description: "Kertas", Amount: numeric.MustParse("1000")})
	if !isStatus(err, 404) {
		t.Fatalf("error = %v, want 404", err)
	}
}

func TestApproveExpense(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)
	expense := expenseIn(t, ctx)
	approver := client.Create(corefactories.User)

	approved, err := finance.ApproveExpense(ctx, expense.ID, &approver.ID)
	if err != nil {
		t.Fatal(err)
	}
	if approved.Status != financemodels.ExpenseApproved || approved.ApprovedAt == nil {
		t.Fatalf("expense = %+v, want approved with a time", approved)
	}

	if _, err := finance.ApproveExpense(ctx, expense.ID, &approver.ID); !isStatus(err, 422) {
		t.Fatalf("second approve error = %v, want 422", err)
	}
}

func TestPayExpense(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)
	expense := expenseIn(t, ctx)

	if _, err := finance.PayExpense(ctx, expense.ID); !isStatus(err, 422) {
		t.Fatalf("draft pay error = %v, want 422", err)
	}
	if _, err := finance.ApproveExpense(ctx, expense.ID, nil); err != nil {
		t.Fatal(err)
	}

	paid, err := finance.PayExpense(ctx, expense.ID)
	if err != nil {
		t.Fatal(err)
	}
	if paid.Status != financemodels.ExpensePaid || paid.PaidAt == nil {
		t.Fatalf("expense = %+v, want paid with a time", paid)
	}

	if _, err := finance.PayExpense(ctx, expense.ID); !isStatus(err, 422) {
		t.Fatalf("second pay error = %v, want 422", err)
	}
}

func TestCancelExpense(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)

	draft := expenseIn(t, ctx)
	if _, err := finance.CancelExpense(ctx, draft.ID); err != nil {
		t.Fatalf("cancel draft = %v, want it allowed", err)
	}
	if _, err := finance.CancelExpense(ctx, draft.ID); !isStatus(err, 422) {
		t.Fatalf("second cancel error = %v, want 422", err)
	}

	approved := expenseIn(t, ctx)
	if _, err := finance.ApproveExpense(ctx, approved.ID, nil); err != nil {
		t.Fatal(err)
	}
	if _, err := finance.CancelExpense(ctx, approved.ID); err != nil {
		t.Fatalf("cancel approved = %v, want it allowed", err)
	}

	paid := expenseIn(t, ctx)
	if _, err := finance.ApproveExpense(ctx, paid.ID, nil); err != nil {
		t.Fatal(err)
	}
	if _, err := finance.PayExpense(ctx, paid.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := finance.CancelExpense(ctx, paid.ID); !isStatus(err, 422) {
		t.Fatalf("cancel paid error = %v, want 422", err)
	}
}

func TestExpensesFilter(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)
	first := expenseIn(t, ctx)
	second := expenseIn(t, ctx)

	if _, err := finance.ApproveExpense(ctx, first.ID, nil); err != nil {
		t.Fatal(err)
	}

	approved, err := finance.Expenses(ctx, financemodels.ExpenseApproved)
	if err != nil {
		t.Fatal(err)
	}
	if len(approved) != 1 || approved[0].ID != first.ID {
		t.Fatalf("approved = %+v, want only the first", approved)
	}

	all, err := finance.Expenses(ctx, "")
	if err != nil {
		t.Fatal(err)
	}
	if len(all) != 2 || second.ID == 0 {
		t.Fatalf("all = %d, want 2", len(all))
	}

	if _, err := finance.Expenses(ctx, "unknown"); !isStatus(err, 422) {
		t.Fatalf("invalid status error = %v, want 422", err)
	}
}

func TestViewExpensesPolicy(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	other := client.Create(platformfactories.School)
	ctx := permissionContext(t, client, school, finance.PermissionExpensesView)

	if allowed, err := auth.Can(ctx, policies.ViewExpenses(&school)); err != nil || !allowed {
		t.Fatalf("Can() = (%v, %v), want (true, nil)", allowed, err)
	}
	if allowed, err := auth.Can(ctx, policies.ViewExpenses(&other)); err != nil || allowed {
		t.Fatalf("Can() for another school = (%v, %v), want (false, nil)", allowed, err)
	}
}

func TestManageExpensesPolicy(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := permissionContext(t, client, school, finance.PermissionExpensesManage)

	if allowed, err := auth.Can(ctx, policies.ManageExpenses(&school)); err != nil || !allowed {
		t.Fatalf("Can() = (%v, %v), want (true, nil)", allowed, err)
	}
}

var vendorSeq int

func vendorIn(t *testing.T, ctx context.Context) financemodels.Vendor {
	t.Helper()

	vendorSeq++
	vendor, err := finance.CreateVendor(ctx, finance.VendorInput{Code: fmt.Sprintf("VND-%04d", vendorSeq), Name: "Toko"})
	if err != nil {
		t.Fatal(err)
	}

	return *vendor
}

func expenseIn(t *testing.T, ctx context.Context) financemodels.Expense {
	t.Helper()

	vendor := vendorIn(t, ctx)
	expense, err := finance.CreateExpense(ctx, finance.ExpenseInput{
		VendorID: &vendor.ID, Description: "Kertas", Amount: numeric.MustParse("1000"), ExpenseDate: parseDate(t, "2026-08-01"),
	})
	if err != nil {
		t.Fatal(err)
	}

	return *expense
}
