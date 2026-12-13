package operations

import (
	"context"

	laravel "go.laravel.com"

	"app/modules/moduleapi"
	"app/modules/operations/database/migrations"
	"app/modules/operations/database/seeders"
)

type Module struct{}

func New() *Module {
	return &Module{}
}

func (*Module) Metadata() moduleapi.Metadata {
	return moduleapi.Metadata{
		Key:               "operations",
		Name:              "Operasional Sekolah",
		Description:       "Fasilitas, pemesanan, pemeliharaan, inventaris, aset, perpustakaan, kantin, transportasi, asrama, dan ekstrakurikuler.",
		Version:           "1",
		Tier:              moduleapi.TierDomain,
		Required:          false,
		Dependencies:      []string{"platform", "identity", "academics", "people"},
		RouteNamePrefix:   "operations.",
		FrontendNamespace: "operations",
		DataPolicy:        moduleapi.DataBlocked,
		PermissionKeys:    []string{PermissionLibraryView, PermissionLibraryManage, PermissionExtracurricularView, PermissionExtracurricularManage, PermissionFacilitiesView, PermissionFacilitiesManage, PermissionInventoryView, PermissionInventoryManage, PermissionCanteenView, PermissionCanteenManage, PermissionTransportationView, PermissionTransportationManage, PermissionHostelView, PermissionHostelManage},
		Tables:            []string{"library_books", "library_copies", "library_loans", "extracurriculars", "extracurricular_members", "facilities", "facility_reservations", "inventory_categories", "inventory_items", "inventory_movements", "canteen_products", "canteen_sales", "transport_routes", "transport_stops", "transport_members", "hostel_rooms", "hostel_residents"},
	}
}

func (m *Module) Register(app *laravel.Registrar) error {
	app.Services(m)
	app.Migrations(migrations.All...)
	app.Seeders(seeders.All...)

	return nil
}

func From(ctx context.Context) *Module {
	return laravel.ServicesOf[*Module](ctx)
}
