package operations_test

import (
	"context"
	"testing"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/numeric"

	"app/modules/operations"
	operationsmodels "app/modules/operations/models"
	"app/modules/platform"
	platformfactories "app/modules/platform/database/factories"
	"app/policies"
	testkit "app/tests"
)

func TestCreateCanteenProduct(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)

	product, err := operations.CreateCanteenProduct(ctx, operations.CanteenProductInput{Name: "  Nasi Goreng  ", Price: numeric.MustParse("15000")})
	if err != nil {
		t.Fatal(err)
	}
	if product.Name != "Nasi Goreng" || !product.IsActive {
		t.Fatalf("product = %+v, want the trimmed name and active state", product)
	}

	rows, err := operations.CanteenProducts(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 1 {
		t.Fatalf("products = %d, want 1", len(rows))
	}
}

func TestCanteenProductValidates(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)

	cases := []operations.CanteenProductInput{
		{Name: " ", Price: numeric.MustParse("1000")},
		{Name: "Nasi", Price: numeric.MustParse("0")},
		{Name: "Nasi", Price: numeric.MustParse("-1")},
	}
	for _, in := range cases {
		if _, err := operations.CreateCanteenProduct(ctx, in); !isStatus(err, 422) {
			t.Errorf("CreateCanteenProduct(%+v) error = %v, want 422", in, err)
		}
	}
}

func TestCanteenProductDuplicate(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)

	in := operations.CanteenProductInput{Name: "Nasi", Price: numeric.MustParse("1000")}
	if _, err := operations.CreateCanteenProduct(ctx, in); err != nil {
		t.Fatal(err)
	}
	if _, err := operations.CreateCanteenProduct(ctx, in); !isStatus(err, 422) {
		t.Fatalf("duplicate error = %v, want 422", err)
	}
}

func TestRecordCanteenSale(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)
	product := canteenProductIn(t, ctx)
	student := studentIn(t, ctx)

	sale, err := operations.RecordCanteenSale(ctx, operations.SaleInput{ProductID: product.ID, StudentID: &student.ID, Quantity: 2})
	if err != nil {
		t.Fatal(err)
	}

	if !sale.UnitPrice.Equal(numeric.MustParse("5000")) {
		t.Fatalf("unit price = %s, want the product price", sale.UnitPrice)
	}
	if !sale.Total.Equal(numeric.MustParse("10000")) {
		t.Fatalf("total = %s, want 10000", sale.Total)
	}
	if sale.PaymentMethod != operationsmodels.PaymentCash {
		t.Fatalf("method = %q, want cash", sale.PaymentMethod)
	}
	if sale.StudentID == nil || *sale.StudentID != student.ID {
		t.Fatalf("student = %v, want %d", sale.StudentID, student.ID)
	}
}

func TestSaleRejectsInactiveProduct(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)
	product := canteenProductIn(t, ctx)

	if _, err := model.Query[operationsmodels.CanteenProduct]().WhereEq("id", product.ID).Update(ctx, db.Values{"is_active": false}); err != nil {
		t.Fatal(err)
	}

	if _, err := operations.RecordCanteenSale(ctx, operations.SaleInput{ProductID: product.ID, Quantity: 1}); !isStatus(err, 422) {
		t.Fatalf("error = %v, want 422", err)
	}
}

func TestSaleValidatesQuantity(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)
	product := canteenProductIn(t, ctx)

	for _, quantity := range []int{0, 101} {
		if _, err := operations.RecordCanteenSale(ctx, operations.SaleInput{ProductID: product.ID, Quantity: quantity}); !isStatus(err, 422) {
			t.Errorf("quantity %d error = %v, want 422", quantity, err)
		}
	}
}

func TestSaleStudentIsSchoolScoped(t *testing.T) {
	client := testkit.New(t)
	schoolA := client.Create(platformfactories.School)
	schoolB := client.Create(platformfactories.School)
	ctxA := platform.WithSchool(client.Context(), &schoolA)
	ctxB := platform.WithSchool(client.Context(), &schoolB)
	productA := canteenProductIn(t, ctxA)
	studentA := studentIn(t, ctxA)

	if _, err := operations.RecordCanteenSale(ctxB, operations.SaleInput{ProductID: productA.ID, StudentID: &studentA.ID, Quantity: 1}); !isStatus(err, 404) {
		t.Fatalf("error = %v, want 404", err)
	}
}

func TestSaleValidatesPaymentMethod(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)
	product := canteenProductIn(t, ctx)

	if _, err := operations.RecordCanteenSale(ctx, operations.SaleInput{ProductID: product.ID, Quantity: 1, PaymentMethod: "crypto"}); !isStatus(err, 422) {
		t.Fatalf("error = %v, want 422", err)
	}
}

func TestCanteenSalesFilterRange(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)
	product := canteenProductIn(t, ctx)

	for range 2 {
		if _, err := operations.RecordCanteenSale(ctx, operations.SaleInput{ProductID: product.ID, Quantity: 1}); err != nil {
			t.Fatal(err)
		}
	}

	now := time.Now().UTC()
	rows, err := operations.CanteenSales(ctx, now.Add(-time.Hour), now.Add(time.Hour))
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 2 {
		t.Fatalf("rows = %d, want 2", len(rows))
	}

	if _, err := operations.CanteenSales(ctx, now, now.Add(-time.Hour)); !isStatus(err, 422) {
		t.Fatalf("inverted range error = %v, want 422", err)
	}
}

func TestViewCanteenPolicy(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	other := client.Create(platformfactories.School)
	ctx := permissionContext(t, client, school, operations.PermissionCanteenView)

	if allowed, err := auth.Can(ctx, policies.ViewCanteen(&school)); err != nil || !allowed {
		t.Fatalf("Can() = (%v, %v), want (true, nil)", allowed, err)
	}
	if allowed, err := auth.Can(ctx, policies.ViewCanteen(&other)); err != nil || allowed {
		t.Fatalf("Can() for another school = (%v, %v), want (false, nil)", allowed, err)
	}
}

func TestManageCanteenPolicy(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := permissionContext(t, client, school, operations.PermissionCanteenManage)

	if allowed, err := auth.Can(ctx, policies.ManageCanteen(&school)); err != nil || !allowed {
		t.Fatalf("Can() = (%v, %v), want (true, nil)", allowed, err)
	}
}

func canteenProductIn(t *testing.T, ctx context.Context) operationsmodels.CanteenProduct {
	t.Helper()

	product, err := operations.CreateCanteenProduct(ctx, operations.CanteenProductInput{Name: "Nasi Goreng", Price: numeric.MustParse("5000")})
	if err != nil {
		t.Fatal(err)
	}

	return *product
}
