package operations

import (
	"context"
	"net/http"
	"strings"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/numeric"
	"go.laravel.com/web"

	"app/modules/operations/models"
	peoplemodels "app/modules/people/models"
	"app/modules/platform"
)

const (
	// PermissionCanteenView guards reading canteen data.
	PermissionCanteenView = "operations.canteen.view"
	// PermissionCanteenManage guards canteen products and sales.
	PermissionCanteenManage = "operations.canteen.manage"
)

// CanteenProductInput describes a canteen product.
type CanteenProductInput struct {
	Name  string
	Price numeric.Decimal
}

// SaleInput describes one canteen sale.
type SaleInput struct {
	ProductID     int64
	StudentID     *int64
	Quantity      int
	PaymentMethod models.PaymentMethod
	RecordedBy    *int64
}

// CreateCanteenProduct stores a product for the school in ctx.
func CreateCanteenProduct(ctx context.Context, in CanteenProductInput) (*models.CanteenProduct, error) {
	schoolID, err := platform.SchoolID(ctx)
	if err != nil {
		return nil, err
	}

	name := strings.TrimSpace(in.Name)
	if name == "" || len(name) > 100 {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "Nama produk wajib diisi maksimal 100 karakter.")
	}
	if in.Price.Sign() <= 0 || in.Price.Cmp(numeric.MustParse("999999999.99")) > 0 {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "Harga harus lebih dari 0 dan maksimal 999999999.99.")
	}

	row := &models.CanteenProduct{SchoolID: schoolID, Name: name, Price: in.Price, IsActive: true}
	if err := model.Create(ctx, row); err != nil {
		if db.IsUniqueViolation(err) {
			return nil, web.Errorf(http.StatusUnprocessableEntity, "Nama produk sudah dipakai.")
		}

		return nil, err
	}

	return row, nil
}

// CanteenProducts lists the school's products.
func CanteenProducts(ctx context.Context) ([]models.CanteenProduct, error) {
	schoolID, err := platform.SchoolID(ctx)
	if err != nil {
		return nil, err
	}

	return model.Query[models.CanteenProduct]().WhereEq("school_id", schoolID).OrderBy("name").Get(ctx)
}

// RecordCanteenSale records a sale with the product's current price.
func RecordCanteenSale(ctx context.Context, in SaleInput) (*models.CanteenSale, error) {
	schoolID, err := platform.SchoolID(ctx)
	if err != nil {
		return nil, err
	}

	product, err := model.Query[models.CanteenProduct]().WhereEq("id", in.ProductID).WhereEq("school_id", schoolID).First(ctx)
	if err != nil {
		if db.IsNotFound(err) {
			return nil, web.Errorf(http.StatusNotFound, "Produk tidak ditemukan.")
		}

		return nil, err
	}
	if !product.IsActive {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "Produk tidak aktif.")
	}

	if in.Quantity < 1 || in.Quantity > 100 {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "Kuantitas harus 1 sampai 100.")
	}

	if in.StudentID != nil {
		if _, err := model.Query[peoplemodels.Student]().WhereEq("id", *in.StudentID).WhereEq("school_id", schoolID).First(ctx); err != nil {
			if db.IsNotFound(err) {
				return nil, web.Errorf(http.StatusNotFound, "Siswa tidak ditemukan.")
			}

			return nil, err
		}
	}

	method := in.PaymentMethod
	if method == "" {
		method = models.PaymentCash
	}
	if !method.Valid() {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "Metode pembayaran tidak valid.")
	}

	row := &models.CanteenSale{
		SchoolID:      schoolID,
		ProductID:     product.ID,
		StudentID:     in.StudentID,
		Quantity:      in.Quantity,
		UnitPrice:     product.Price,
		Total:         product.Price.Mul(numeric.FromInt(int64(in.Quantity))),
		PaymentMethod: method,
		SoldAt:        date.Now(ctx).UTC(),
		RecordedBy:    in.RecordedBy,
	}
	if err := model.Create(ctx, row); err != nil {
		return nil, err
	}

	return row, nil
}

// CanteenSales lists the school's sales, optionally in a range, newest first.
func CanteenSales(ctx context.Context, from, to time.Time) ([]models.CanteenSale, error) {
	schoolID, err := platform.SchoolID(ctx)
	if err != nil {
		return nil, err
	}

	query := model.Query[models.CanteenSale]().WhereEq("school_id", schoolID)
	if !from.IsZero() || !to.IsZero() {
		if from.IsZero() || to.IsZero() || !to.After(from) {
			return nil, web.Errorf(http.StatusUnprocessableEntity, "Rentang waktu tidak valid.")
		}
		query = query.WhereBetween("sold_at", from.UTC(), to.UTC())
	}

	return query.OrderByDesc("sold_at").OrderByDesc("id").Get(ctx)
}
