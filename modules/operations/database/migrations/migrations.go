package migrations

import "go.laravel.com/db"

var All = []db.Migration{
	{Name: "2026_12_15_006100_operations_create_hostel_rooms_table", Run: createHostelRoomsTable},
	{Name: "2026_12_15_006110_operations_create_hostel_residents_table", Run: createHostelResidentsTable},
	{Name: "2026_12_14_006000_operations_create_transport_routes_table", Run: createTransportRoutesTable},
	{Name: "2026_12_14_006010_operations_create_transport_stops_table", Run: createTransportStopsTable},
	{Name: "2026_12_14_006020_operations_create_transport_members_table", Run: createTransportMembersTable},
	{Name: "2026_12_14_005900_operations_create_canteen_products_table", Run: createCanteenProductsTable},
	{Name: "2026_12_14_005910_operations_create_canteen_sales_table", Run: createCanteenSalesTable},
	{Name: "2026_12_14_005800_operations_create_inventory_categories_table", Run: createInventoryCategoriesTable},
	{Name: "2026_12_14_005810_operations_create_inventory_items_table", Run: createInventoryItemsTable},
	{Name: "2026_12_14_005820_operations_create_inventory_movements_table", Run: createInventoryMovementsTable},
	{Name: "2026_12_14_005700_operations_create_facilities_table", Run: createFacilitiesTable},
	{Name: "2026_12_14_005710_operations_create_facility_reservations_table", Run: createFacilityReservationsTable},
	{Name: "2026_12_14_005100_operations_create_library_books_table", Run: createLibraryBooksTable},
	{Name: "2026_12_14_005110_operations_create_library_copies_table", Run: createLibraryCopiesTable},
	{Name: "2026_12_14_005120_operations_create_library_loans_table", Run: createLibraryLoansTable},
	{Name: "2026_12_14_005200_operations_create_extracurriculars_table", Run: createExtracurricularsTable},
	{Name: "2026_12_14_005210_operations_create_extracurricular_members_table", Run: createExtracurricularMembersTable},
}
