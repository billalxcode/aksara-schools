package operations_test

import (
	"context"
	"strings"
	"testing"

	"go.laravel.com/auth"
	"go.laravel.com/model"

	"app/modules/operations"
	operationsmodels "app/modules/operations/models"
	"app/modules/platform"
	platformfactories "app/modules/platform/database/factories"
	"app/policies"
	testkit "app/tests"
)

func TestCreateInventoryCategory(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)

	category, err := operations.CreateInventoryCategory(ctx, operations.InventoryCategoryInput{Code: "atk", Name: "Alat Tulis"})
	if err != nil {
		t.Fatal(err)
	}
	if category.Code != "atk" {
		t.Fatalf("category = %+v, want the stored code", category)
	}

	if _, err := operations.CreateInventoryCategory(ctx, operations.InventoryCategoryInput{Code: "atk", Name: "Lain"}); !isStatus(err, 422) {
		t.Fatalf("duplicate error = %v, want 422", err)
	}
}

func TestInventoryCategoryValidates(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)

	for _, in := range []operations.InventoryCategoryInput{
		{Code: "Alat Tulis", Name: "ATK"},
		{Code: "atk", Name: " "},
	} {
		if _, err := operations.CreateInventoryCategory(ctx, in); !isStatus(err, 422) {
			t.Errorf("CreateInventoryCategory(%+v) error = %v, want 422", in, err)
		}
	}
}

func TestCreateInventoryItem(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)
	category := categoryIn(t, ctx)

	item, err := operations.CreateInventoryItem(ctx, operations.InventoryItemInput{
		CategoryID: &category.ID, Code: "PULPEN-01", Name: "  Pulpen  ", Unit: "pcs", MinimumQuantity: 5, Location: "Gudang",
	})
	if err != nil {
		t.Fatal(err)
	}
	if item.Name != "Pulpen" || item.Quantity != 0 || item.Condition != operationsmodels.InventoryGood {
		t.Fatalf("item = %+v, want zero stock and good condition", item)
	}

	items, err := operations.InventoryItems(ctx, operations.ItemFilter{})
	if err != nil {
		t.Fatal(err)
	}
	if len(items) != 1 {
		t.Fatalf("items = %d, want 1", len(items))
	}
}

func TestInventoryItemValidates(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)

	cases := []operations.InventoryItemInput{
		{Code: "PULPEN 01", Name: "Pulpen"},
		{Code: "PULPEN-01", Name: " "},
		{Code: "PULPEN-01", Name: "Pulpen", Unit: strings.Repeat("a", 21)},
		{Code: "PULPEN-01", Name: "Pulpen", MinimumQuantity: -1},
		{Code: "PULPEN-01", Name: "Pulpen", MinimumQuantity: 1000001},
	}
	for _, in := range cases {
		if _, err := operations.CreateInventoryItem(ctx, in); !isStatus(err, 422) {
			t.Errorf("CreateInventoryItem(%+v) error = %v, want 422", in, err)
		}
	}
}

func TestInventoryItemDuplicateCode(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)

	in := operations.InventoryItemInput{Code: "PULPEN-01", Name: "Pulpen"}
	if _, err := operations.CreateInventoryItem(ctx, in); err != nil {
		t.Fatal(err)
	}
	in.Name = "Pulpen Lain"
	if _, err := operations.CreateInventoryItem(ctx, in); !isStatus(err, 422) {
		t.Fatalf("duplicate error = %v, want 422", err)
	}
}

func TestCategoryIsSchoolScoped(t *testing.T) {
	client := testkit.New(t)
	schoolA := client.Create(platformfactories.School)
	schoolB := client.Create(platformfactories.School)
	ctxA := platform.WithSchool(client.Context(), &schoolA)
	ctxB := platform.WithSchool(client.Context(), &schoolB)
	categoryA := categoryIn(t, ctxA)

	_, err := operations.CreateInventoryItem(ctxB, operations.InventoryItemInput{CategoryID: &categoryA.ID, Code: "PULPEN-01", Name: "Pulpen"})
	if !isStatus(err, 404) {
		t.Fatalf("error = %v, want 404", err)
	}
}

func TestStockIn(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)
	item := itemIn(t, ctx)

	if _, err := operations.RecordStockMovement(ctx, operations.StockMovementInput{ItemID: item.ID, Type: operationsmodels.MovementIn, Quantity: 10}); err != nil {
		t.Fatal(err)
	}

	stored := itemRow(t, ctx, item.ID)
	if stored.Quantity != 10 {
		t.Fatalf("quantity = %d, want 10", stored.Quantity)
	}
}

func TestStockOut(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)
	item := itemIn(t, ctx)

	if _, err := operations.RecordStockMovement(ctx, operations.StockMovementInput{ItemID: item.ID, Type: operationsmodels.MovementIn, Quantity: 10}); err != nil {
		t.Fatal(err)
	}
	if _, err := operations.RecordStockMovement(ctx, operations.StockMovementInput{ItemID: item.ID, Type: operationsmodels.MovementOut, Quantity: 4}); err != nil {
		t.Fatal(err)
	}

	if stored := itemRow(t, ctx, item.ID); stored.Quantity != 6 {
		t.Fatalf("quantity = %d, want 6", stored.Quantity)
	}
}

func TestStockOutAboveBalance(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)
	item := itemIn(t, ctx)

	if _, err := operations.RecordStockMovement(ctx, operations.StockMovementInput{ItemID: item.ID, Type: operationsmodels.MovementOut, Quantity: 5}); !isStatus(err, 422) {
		t.Fatalf("error = %v, want 422", err)
	}
}

func TestAdjustment(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)
	item := itemIn(t, ctx)

	if _, err := operations.RecordStockMovement(ctx, operations.StockMovementInput{ItemID: item.ID, Type: operationsmodels.MovementIn, Quantity: 10}); err != nil {
		t.Fatal(err)
	}
	if _, err := operations.RecordStockMovement(ctx, operations.StockMovementInput{ItemID: item.ID, Type: operationsmodels.MovementAdjustment, Quantity: 5}); err != nil {
		t.Fatal(err)
	}
	if stored := itemRow(t, ctx, item.ID); stored.Quantity != 15 {
		t.Fatalf("quantity = %d, want 15", stored.Quantity)
	}

	if _, err := operations.RecordStockMovement(ctx, operations.StockMovementInput{ItemID: item.ID, Type: operationsmodels.MovementAdjustment, Quantity: -20}); !isStatus(err, 422) {
		t.Fatalf("negative balance error = %v, want 422", err)
	}
	if _, err := operations.RecordStockMovement(ctx, operations.StockMovementInput{ItemID: item.ID, Type: operationsmodels.MovementAdjustment, Quantity: -5}); err != nil {
		t.Fatal(err)
	}
	if stored := itemRow(t, ctx, item.ID); stored.Quantity != 10 {
		t.Fatalf("quantity = %d, want 10", stored.Quantity)
	}

	if _, err := operations.RecordStockMovement(ctx, operations.StockMovementInput{ItemID: item.ID, Type: operationsmodels.MovementAdjustment}); !isStatus(err, 422) {
		t.Fatalf("zero adjustment error = %v, want 422", err)
	}
}

func TestMovementValidates(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)
	item := itemIn(t, ctx)

	cases := []operations.StockMovementInput{
		{ItemID: item.ID, Type: "transfer", Quantity: 1},
		{ItemID: item.ID, Type: operationsmodels.MovementIn, Quantity: 0},
		{ItemID: item.ID, Type: operationsmodels.MovementOut, Quantity: -1},
		{ItemID: item.ID, Type: operationsmodels.MovementIn, Quantity: 1, Note: strings.Repeat("a", 256)},
	}
	for _, in := range cases {
		if _, err := operations.RecordStockMovement(ctx, in); !isStatus(err, 422) {
			t.Errorf("RecordStockMovement(%+v) error = %v, want 422", in, err)
		}
	}
}

func TestItemIsSchoolScoped(t *testing.T) {
	client := testkit.New(t)
	schoolA := client.Create(platformfactories.School)
	schoolB := client.Create(platformfactories.School)
	ctxA := platform.WithSchool(client.Context(), &schoolA)
	ctxB := platform.WithSchool(client.Context(), &schoolB)
	item := itemIn(t, ctxA)

	_, err := operations.RecordStockMovement(ctxB, operations.StockMovementInput{ItemID: item.ID, Type: operationsmodels.MovementIn, Quantity: 1})
	if !isStatus(err, 404) {
		t.Fatalf("error = %v, want 404", err)
	}
}

func TestItemsFilter(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)
	firstCategory := categoryIn(t, ctx)

	first, err := operations.CreateInventoryItem(ctx, operations.InventoryItemInput{CategoryID: &firstCategory.ID, Code: "A-1", Name: "Item A", MinimumQuantity: 5})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := operations.CreateInventoryItem(ctx, operations.InventoryItemInput{Code: "B-1", Name: "Item B"}); err != nil {
		t.Fatal(err)
	}
	if _, err := operations.RecordStockMovement(ctx, operations.StockMovementInput{ItemID: first.ID, Type: operationsmodels.MovementIn, Quantity: 1}); err != nil {
		t.Fatal(err)
	}

	byCategory, err := operations.InventoryItems(ctx, operations.ItemFilter{CategoryID: &firstCategory.ID})
	if err != nil {
		t.Fatal(err)
	}
	if len(byCategory) != 1 || byCategory[0].ID != first.ID {
		t.Fatalf("by category = %+v, want only the first item", byCategory)
	}

	lowStock, err := operations.InventoryItems(ctx, operations.ItemFilter{LowStock: true})
	if err != nil {
		t.Fatal(err)
	}
	if len(lowStock) != 2 {
		t.Fatalf("low stock = %d, want both items (1 <= 5 and 0 <= 0)", len(lowStock))
	}
}

func TestStockMovements(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)
	item := itemIn(t, ctx)

	for _, quantity := range []int{5, 3} {
		if _, err := operations.RecordStockMovement(ctx, operations.StockMovementInput{ItemID: item.ID, Type: operationsmodels.MovementIn, Quantity: quantity}); err != nil {
			t.Fatal(err)
		}
	}

	rows, err := operations.StockMovements(ctx, item.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 2 {
		t.Fatalf("rows = %d, want 2", len(rows))
	}
	if rows[0].Quantity != 3 {
		t.Fatalf("first row = %+v, want the newest movement first", rows[0])
	}
}

func TestViewInventoryPolicy(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	other := client.Create(platformfactories.School)
	ctx := permissionContext(t, client, school, operations.PermissionInventoryView)

	if allowed, err := auth.Can(ctx, policies.ViewInventory(&school)); err != nil || !allowed {
		t.Fatalf("Can() = (%v, %v), want (true, nil)", allowed, err)
	}
	if allowed, err := auth.Can(ctx, policies.ViewInventory(&other)); err != nil || allowed {
		t.Fatalf("Can() for another school = (%v, %v), want (false, nil)", allowed, err)
	}
}

func TestManageInventoryPolicy(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := permissionContext(t, client, school, operations.PermissionInventoryManage)

	if allowed, err := auth.Can(ctx, policies.ManageInventory(&school)); err != nil || !allowed {
		t.Fatalf("Can() = (%v, %v), want (true, nil)", allowed, err)
	}
}

func categoryIn(t *testing.T, ctx context.Context) operationsmodels.InventoryCategory {
	t.Helper()

	row, err := operations.CreateInventoryCategory(ctx, operations.InventoryCategoryInput{Code: "atk", Name: "ATK"})
	if err != nil {
		t.Fatal(err)
	}

	return *row
}

func itemIn(t *testing.T, ctx context.Context) operationsmodels.InventoryItem {
	t.Helper()

	row, err := operations.CreateInventoryItem(ctx, operations.InventoryItemInput{Code: "PULPEN-01", Name: "Pulpen"})
	if err != nil {
		t.Fatal(err)
	}

	return *row
}

func itemRow(t *testing.T, ctx context.Context, id int64) operationsmodels.InventoryItem {
	t.Helper()

	row, err := model.Query[operationsmodels.InventoryItem]().WhereEq("id", id).First(ctx)
	if err != nil {
		t.Fatal(err)
	}

	return row
}
