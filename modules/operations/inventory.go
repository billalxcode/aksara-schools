package operations

import (
	"context"
	"net/http"
	"strings"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/modules/operations/models"
	"app/modules/platform"
)

const (
	// PermissionInventoryView guards reading inventory.
	PermissionInventoryView = "operations.inventory.view"
	// PermissionInventoryManage guards changing inventory.
	PermissionInventoryManage = "operations.inventory.manage"
)

// InventoryCategoryInput describes a stock category.
type InventoryCategoryInput struct {
	Code string
	Name string
}

// InventoryItemInput describes a stock item.
type InventoryItemInput struct {
	CategoryID      *int64
	Code            string
	Name            string
	Unit            string
	MinimumQuantity int
	Location        string
}

// ItemFilter narrows an item list.
type ItemFilter struct {
	CategoryID *int64
	LowStock   bool
}

// StockMovementInput describes a stock change.
type StockMovementInput struct {
	ItemID     int64
	Type       models.MovementType
	Quantity   int
	Note       string
	RecordedBy *int64
}

// CreateInventoryCategory stores a category for the school in ctx.
func CreateInventoryCategory(ctx context.Context, in InventoryCategoryInput) (*models.InventoryCategory, error) {
	schoolID, err := platform.SchoolID(ctx)
	if err != nil {
		return nil, err
	}

	code := strings.TrimSpace(in.Code)
	if len(code) > 30 || !activityCategoryPattern.MatchString(code) {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "Kode kategori tidak valid.")
	}
	name := strings.TrimSpace(in.Name)
	if name == "" || len(name) > 100 {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "Nama kategori wajib diisi maksimal 100 karakter.")
	}

	row := &models.InventoryCategory{SchoolID: schoolID, Code: code, Name: name}
	if err := model.Create(ctx, row); err != nil {
		if db.IsUniqueViolation(err) {
			return nil, web.Errorf(http.StatusUnprocessableEntity, "Kode kategori sudah dipakai.")
		}

		return nil, err
	}

	return row, nil
}

// InventoryCategories lists the school's categories.
func InventoryCategories(ctx context.Context) ([]models.InventoryCategory, error) {
	schoolID, err := platform.SchoolID(ctx)
	if err != nil {
		return nil, err
	}

	return model.Query[models.InventoryCategory]().WhereEq("school_id", schoolID).OrderBy("code").Get(ctx)
}

// CreateInventoryItem stores an item with zero stock.
func CreateInventoryItem(ctx context.Context, in InventoryItemInput) (*models.InventoryItem, error) {
	schoolID, err := platform.SchoolID(ctx)
	if err != nil {
		return nil, err
	}

	if in.CategoryID != nil {
		if _, err := model.Query[models.InventoryCategory]().WhereEq("id", *in.CategoryID).WhereEq("school_id", schoolID).First(ctx); err != nil {
			if db.IsNotFound(err) {
				return nil, web.Errorf(http.StatusNotFound, "Kategori tidak ditemukan.")
			}

			return nil, err
		}
	}

	code := strings.TrimSpace(in.Code)
	if len(code) > 30 || !libraryCodePattern.MatchString(code) {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "Kode item tidak valid.")
	}

	name := strings.TrimSpace(in.Name)
	if name == "" || len(name) > 150 {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "Nama item wajib diisi maksimal 150 karakter.")
	}

	unit := strings.TrimSpace(in.Unit)
	if unit == "" {
		unit = "pcs"
	}
	if len(unit) > 20 {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "Satuan maksimal 20 karakter.")
	}

	if in.MinimumQuantity < 0 || in.MinimumQuantity > 1_000_000 {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "Minimum stok harus 0 sampai 1.000.000.")
	}

	location := strings.TrimSpace(in.Location)
	if len(location) > 150 {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "Lokasi maksimal 150 karakter.")
	}
	var locationPtr *string
	if location != "" {
		locationPtr = &location
	}

	row := &models.InventoryItem{
		SchoolID:        schoolID,
		CategoryID:      in.CategoryID,
		Code:            code,
		Name:            name,
		Unit:            unit,
		MinimumQuantity: in.MinimumQuantity,
		Condition:       models.InventoryGood,
		Location:        locationPtr,
	}
	if err := model.Create(ctx, row); err != nil {
		if db.IsUniqueViolation(err) {
			return nil, web.Errorf(http.StatusUnprocessableEntity, "Kode item sudah dipakai.")
		}

		return nil, err
	}

	return row, nil
}

// InventoryItems lists the school's items, optionally filtered.
func InventoryItems(ctx context.Context, filter ItemFilter) ([]models.InventoryItem, error) {
	schoolID, err := platform.SchoolID(ctx)
	if err != nil {
		return nil, err
	}

	query := model.Query[models.InventoryItem]().WhereEq("school_id", schoolID)
	if filter.CategoryID != nil {
		query = query.WhereEq("category_id", *filter.CategoryID)
	}

	items, err := query.OrderBy("name").OrderBy("id").Get(ctx)
	if err != nil {
		return nil, err
	}

	if !filter.LowStock {
		return items, nil
	}

	low := make([]models.InventoryItem, 0, len(items))
	for _, item := range items {
		if item.Quantity <= item.MinimumQuantity {
			low = append(low, item)
		}
	}

	return low, nil
}

// RecordStockMovement applies a stock change atomically and stores its history.
func RecordStockMovement(ctx context.Context, in StockMovementInput) (*models.InventoryMovement, error) {
	schoolID, err := platform.SchoolID(ctx)
	if err != nil {
		return nil, err
	}

	item, err := model.Query[models.InventoryItem]().WhereEq("id", in.ItemID).WhereEq("school_id", schoolID).First(ctx)
	if err != nil {
		if db.IsNotFound(err) {
			return nil, web.Errorf(http.StatusNotFound, "Item tidak ditemukan.")
		}

		return nil, err
	}

	if !in.Type.Valid() {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "Tipe pergerakan tidak valid.")
	}
	switch in.Type {
	case models.MovementIn, models.MovementOut:
		if in.Quantity <= 0 {
			return nil, web.Errorf(http.StatusUnprocessableEntity, "Jumlah harus lebih dari 0.")
		}
	case models.MovementAdjustment:
		if in.Quantity == 0 {
			return nil, web.Errorf(http.StatusUnprocessableEntity, "Jumlah adjustment tidak boleh 0.")
		}
	}

	note := strings.TrimSpace(in.Note)
	if len(note) > 255 {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "Catatan maksimal 255 karakter.")
	}
	var notePtr *string
	if note != "" {
		notePtr = &note
	}

	delta := in.Quantity
	if in.Type == models.MovementOut {
		delta = -in.Quantity
	}
	newQuantity := item.Quantity + delta
	if newQuantity < 0 {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "Stok tidak mencukupi.")
	}

	var movement *models.InventoryMovement
	err = db.Transaction(ctx, func(ctx context.Context) error {
		movement = &models.InventoryMovement{
			SchoolID:   schoolID,
			ItemID:     item.ID,
			Type:       in.Type,
			Quantity:   in.Quantity,
			Note:       notePtr,
			RecordedBy: in.RecordedBy,
			OccurredAt: date.Now(ctx).UTC(),
		}
		if err := model.Create(ctx, movement); err != nil {
			return err
		}

		return model.Update(ctx, &item, db.Values{"quantity": newQuantity})
	})
	if err != nil {
		return nil, err
	}

	return movement, nil
}

// StockMovements lists an item's stock history, newest first.
func StockMovements(ctx context.Context, itemID int64) ([]models.InventoryMovement, error) {
	schoolID, err := platform.SchoolID(ctx)
	if err != nil {
		return nil, err
	}

	item, err := model.Query[models.InventoryItem]().WhereEq("id", itemID).WhereEq("school_id", schoolID).First(ctx)
	if err != nil {
		if db.IsNotFound(err) {
			return nil, web.Errorf(http.StatusNotFound, "Item tidak ditemukan.")
		}

		return nil, err
	}

	return model.Query[models.InventoryMovement]().WhereEq("item_id", item.ID).OrderByDesc("occurred_at").OrderByDesc("id").Get(ctx)
}
