---
title: "Inventory & Assets Implementation"
feature: "inventory_assets"
slug: "inventory_assets"
version: "v1"
status: "draft"
created_at: "2026-12-14T21:00:00Z"
updated_at: "2026-12-14T21:00:00Z"
document_type: "implementation_specification"
project: "aksara-schools"
product: "SaaS School Management System"
tenant_model: "school"
architecture: "shared_database_multi_tenant"
scope: "full_feature"
language: "id"
audience: [school_admin, staff, teacher, hr, finance, developer]
priority: "high"
owner: "user"
requested_by: "user"
source: "user_brainstorming_request"
related_features: [school_facilities, expenses_procurement, library, reporting_analytics]
dependencies: [school_structure, roles_permissions, file_documents]
tags: [inventory, assets, procurement, stock]
supersedes: null
superseded_by: null
change_summary: "Spesifikasi implementasi pertama inventory_assets: kategori, item dengan kuantitas dan kondisi, pergerakan stok masuk/keluar/adjustment dengan cek saldo, daftar item dan riwayat, permission view/manage, kriteria, dan rencana test backend untuk AKSAR-339 sampai AKSAR-342. Checkout, procurement, maintenance, dan disposal ditunda."
versioning_policy: "Do not overwrite; create v2/v3 for changes."
---

# Inventory & Assets Implementation Specification v1

## 1. Ringkasan

Fase ini membangun backend inventaris per sekolah:

1. Tabel `inventory_categories`, `inventory_items`, `inventory_movements` di modul `operations`.
2. Kategori dengan kode unik per sekolah.
3. Item dengan kode unik, satuan, kuantitas, minimum stok, kondisi, lokasi.
4. Pergerakan stok masuk/keluar/adjustment dengan pembaruan kuantitas atomik dan penolakan saldo negatif.
5. Riwayat pergerakan per item.
6. Permission `operations.inventory.view`/`manage` + policy.
7. Test validasi, duplikasi, stok, saldo negatif, isolasi, filter, riwayat, dan policy.

Tidak dibangun: checkout/return ke orang, aset tetap individual, reservasi, transfer lokasi, stock opname, procurement/PO/receiving, maintenance/repair/disposal, depreciation, label/barcode/QR, dokumen/foto, laporan, audit, UI.

Semua yang belum diputuskan ditandai **`Belum ditetapkan`**.

## 2. Sumber keputusan

| Sumber | Dipakai untuk |
| --- | --- |
| `.caches/brainstromings/inventory_assets/v1.md` | Scope, stock/lokasi/kuantitas/checkout, identifikasi, procurement, lifecycle, depreciation, reports, permissions, audit |
| `.caches/brainstromings/school_facilities/implementation-v1.md` | Lokasi ruang |
| `.caches/brainstromings/multi_tenancy/implementation-v1.md` | Tenant context |
| `go.laravel.com v0.3.0` docs | `models.md`, `schema.md`, `queries.md`, `testing.md` |

Keputusan user tidak diubah; default teknis **DEFAULT TEKNIS**; yang belum diputuskan **`Belum ditetapkan`**.

## 3. Fase

| Fase | Cakupan | Status |
| --- | --- | --- |
| AKSAR-339 | Spesifikasi ini | Dikerjakan |
| AKSAR-340 | Tabel, model, API, permission, policy, test dasar | Menunggu AKSAR-339 |
| AKSAR-341 | Test matrix validasi/stok/isolasi/riwayat, check proyek | Menunggu AKSAR-340 |
| AKSAR-342 | Review kesiapan, risiko, readback | Menunggu AKSAR-341 |
| Lanjutan | Checkout, aset individual, stock opname, procurement, maintenance, disposal, depreciation, laporan, audit, UI | `Belum ditetapkan` |

## 4. Fungsi

| ID | Fungsi | Komponen | Modul |
| --- | --- | --- | --- |
| F1 | Kategori | `inventory_categories` | `operations` |
| F2 | Item | `inventory_items` | `operations` |
| F3 | Pergerakan stok | `inventory_movements` | `operations` |
| F4 | Buat kategori/item | `CreateInventoryCategory`, `CreateInventoryItem` | `operations` |
| F5 | Catat pergerakan | `RecordStockMovement` | `operations` |
| F6 | Daftar item/riwayat | `InventoryItems`, `StockMovements` | `operations` |
| F7 | Permission + policy | `ViewInventory`/`ManageInventory` | `operations` |

## 5. Pengguna dan permission

| Pengguna | Dampak |
| --- | --- |
| `school_admin` | Mengelola inventaris bila role memiliki permission. |
| Staff/operations | Sesuai permission; matrix **`Belum ditetapkan`**. |
| Guru | Checkout `Belum ditetapkan`. |
| Finance | Nilai aset `Belum ditetapkan`. |
| Platform admin | Tidak mendapat akses tenant tanpa membership. |

Permission `operations.inventory.view`/`manage` dideklarasikan; seeding **`Belum ditetapkan`**; matrix **`Belum ditetapkan`**.

## 6. Data dan model

### 6.1 `inventory_categories`

| Kolom | Tipe | Constraint |
| --- | --- | --- |
| `id` | bigint identity | PK |
| `school_id` | bigint | FK cascade |
| `code` | varchar(30) | NOT NULL |
| `name` | varchar(100) | NOT NULL |
| `created_at`, `updated_at` | timestamp UTC | |

Index: `UNIQUE(school_id, code)`.

### 6.2 `inventory_items`

| Kolom | Tipe | Constraint |
| --- | --- | --- |
| `id` | bigint identity | PK |
| `school_id` | bigint | FK cascade |
| `category_id` | bigint | NULLABLE FK `inventory_categories(id)` null on delete |
| `code` | varchar(30) | NOT NULL |
| `name` | varchar(150) | NOT NULL |
| `unit` | varchar(20) | NOT NULL DEFAULT `pcs` |
| `quantity` | integer | NOT NULL DEFAULT 0 |
| `minimum_quantity` | integer | NOT NULL DEFAULT 0 |
| `condition` | varchar(20) | CHECK (`good`, `fair`, `damaged`, `retired`), DEFAULT `good` |
| `location` | varchar(150) | NULLABLE |
| `created_at`, `updated_at` | timestamp UTC | |

Index: `UNIQUE(school_id, code)`, `school_id, category_id`.

### 6.3 `inventory_movements`

| Kolom | Tipe | Constraint |
| --- | --- | --- |
| `id` | bigint identity | PK |
| `school_id` | bigint | FK cascade |
| `item_id` | bigint | FK `inventory_items(id)` cascade |
| `type` | varchar(20) | CHECK (`in`, `out`, `adjustment`) |
| `quantity` | integer | NOT NULL (bertanda untuk adjustment) |
| `note` | varchar(255) | NULLABLE |
| `recorded_by` | bigint | NULLABLE FK `users(id)` null on delete |
| `occurred_at` | timestamp UTC | NOT NULL |
| `created_at`, `updated_at` | timestamp UTC | |

Index: `item_id, occurred_at`, `school_id`.

### 6.4 Model

`operations/models.InventoryCategory`, `InventoryItem` dengan enum `InventoryCondition`, `InventoryMovement` dengan enum `MovementType`.

## 7. API

File: `modules/operations/inventory.go`.

```go
type InventoryCategoryInput struct {
	Code string
	Name string
}

type InventoryItemInput struct {
	CategoryID      *int64
	Code            string
	Name            string
	Unit            string
	MinimumQuantity int
	Location        string
}

type ItemFilter struct {
	CategoryID *int64
	LowStock   bool
}

type StockMovementInput struct {
	ItemID     int64
	Type       models.MovementType
	Quantity   int
	Note       string
	RecordedBy *int64
}

func CreateInventoryCategory(ctx context.Context, in InventoryCategoryInput) (*models.InventoryCategory, error)
func InventoryCategories(ctx context.Context) ([]models.InventoryCategory, error)
func CreateInventoryItem(ctx context.Context, in InventoryItemInput) (*models.InventoryItem, error)
func InventoryItems(ctx context.Context, filter ItemFilter) ([]models.InventoryItem, error)
func RecordStockMovement(ctx context.Context, in StockMovementInput) (*models.InventoryMovement, error)
func StockMovements(ctx context.Context, itemID int64) ([]models.InventoryMovement, error)
```

Aturan:

1. Sekolah dari context; semua baris school-scoped.
2. Kategori: kode pola `^[a-z][a-z0-9_]*$` maks 30 unik → `422`; nama 1–100.
3. Item: kategori bila ada school-scoped → `404`; kode pola `^[A-Za-z0-9_-]+$` maks 30 unik → `422`; nama 1–150; satuan 1–20; minimum 0–1.000.000; lokasi maks 150.
4. Pergerakan: item school-scoped → `404`; `type` valid; `quantity` > 0 untuk `in`/`out`, tidak nol untuk `adjustment` (boleh negatif); `note` maks 255; saldo baru tidak boleh negatif → `422`; `occurred_at` sekarang.
5. `in` menambah, `out` mengurangi, `adjustment` menambah/mengurangi sesuai tanda. Kuantitas item diperbarui dalam satu transaksi.
6. Riwayat urut terbaru; item tidak dapat dihapus pada fase ini.

## 8. Policy

File: `policies/school.go`.

```go
func ViewInventory(school *platformmodels.School) auth.Ability[appmodels.User]
func ManageInventory(school *platformmodels.School) auth.Ability[appmodels.User]
```

- View wajib `operations.inventory.view`; manage wajib `operations.inventory.manage`.
- Sekolah context sama; default deny.

## 9. Tenant isolation dan keamanan

- Kategori, item, dan pergerakan selalu sekolah context.
- Tidak ada data biaya/nilai pada fase ini.
- Concurrency: pembaruan kuantitas memakai transaksi; race tetap mungkin tanpa row lock → dicatat.

## 10. Risiko dan mitigasi

| Risiko | Dampak | Mitigasi |
| --- | --- | --- |
| Lintas sekolah | Kebocoran stok | Context + FK + test |
| Stok negatif | Data salah | Validasi saldo + test |
| Kode duplikat | Ambiguitas | Unique |
| Race pergerakan | Stok salah | Transaksi; row lock `Belum ditetapkan` |
| Tanpa checkout | Pelacakan pemakai | `Belum ditetapkan` |
| Tanpa audit | Tidak terlacak | `Belum ditetapkan` |

## 11. Kriteria selesai AKSAR-340

- [ ] Migration tiga tabel berjalan.
- [ ] Kategori dan item dibuat; duplikat `422`; validasi `422`.
- [ ] Stok masuk menambah dan tercatat.
- [ ] Stok keluar mengurangi; melebihi saldo `422`.
- [ ] Adjustment positif/negatif bekerja; nol `422`.
- [ ] Kategori sekolah lain `404`.
- [ ] Daftar item filter kategori/low stock dan riwayat ter-scope.
- [ ] Policy view/manage allow/deny benar.
- [ ] Semua check proyek lulus.

## 12. Rencana test

### 12.1 Package `operations`

File: `modules/operations/inventory_test.go`, package `operations_test`.

| Test | Isi |
| --- | --- |
| `TestCreateInventoryCategory` | Tersimpan + duplikat |
| `TestInventoryCategoryValidates` | Kode/nama |
| `TestCreateInventoryItem` | Tersimpan + daftar |
| `TestInventoryItemValidates` | Kode/nama/satuan/minimum |
| `TestInventoryItemDuplicateCode` | `422` |
| `TestCategoryIsSchoolScoped` | `404` |
| `TestStockIn` | Kuantitas bertambah + movement |
| `TestStockOut` | Kuantitas berkurang |
| `TestStockOutAboveBalance` | `422` |
| `TestAdjustment` | Positif dan negatif; nol `422` |
| `TestMovementValidates` | Tipe/kuantitas/catatan |
| `TestItemIsSchoolScoped` | `404` |
| `TestItemsFilter` | Kategori/low stock |
| `TestStockMovements` | Riwayat + isolasi |
| `TestViewInventoryPolicy` | Allow/deny |
| `TestManageInventoryPolicy` | Allow/deny |

### 12.2 Test yang tidak dijalankan

- Checkout, aset individual, reservasi, transfer, stock opname, procurement, maintenance, disposal, depreciation, label, dokumen, laporan, audit, UI.

## 13. Rencana implementasi file

- `modules/operations/database/migrations/2026_12_14_005800_operations_create_inventory_categories_table.go`
- `modules/operations/database/migrations/2026_12_14_005810_operations_create_inventory_items_table.go`
- `modules/operations/database/migrations/2026_12_14_005820_operations_create_inventory_movements_table.go`
- `modules/operations/database/migrations/migrations.go`
- `modules/operations/models/inventory_category.go`
- `modules/operations/models/inventory_item.go`
- `modules/operations/models/inventory_movement.go`
- `modules/operations/inventory.go`
- `modules/operations/inventory_test.go`
- `modules/operations/module.go` (tabel + permission)
- `policies/school.go`

## 14. Keputusan terbuka

| Item | Status | Pemilik berikutnya |
| --- | --- | --- |
| Tipe item dan kategori final | **`Belum ditetapkan`** | `inventory_assets` v2 |
| Checkout/return dan pemakai | **`Belum ditetapkan`** | `inventory_assets` v2 |
| Aset tetap individual dan depreciation | **`Belum ditetapkan`** | `inventory_assets` v2 |
| Stock opname dan transfer lokasi | **`Belum ditetapkan`** | `inventory_assets` v2 |
| Procurement/PO/receiving | **`Belum ditetapkan`** | `expenses_procurement` |
| Maintenance/repair/disposal | **`Belum ditetapkan`** | `inventory_assets` v2 |
| Label/barcode/QR | **`Belum ditetapkan`** | `inventory_assets` v2 |
| Dokumen/foto | **`Belum ditetapkan`** | `file_documents` |
| Laporan | **`Belum ditetapkan`** | `reporting_analytics` |
| Audit | **`Belum ditetapkan`** | `audit_logs` |
| UI/form | **`Belum ditetapkan`** | portal terkait |
