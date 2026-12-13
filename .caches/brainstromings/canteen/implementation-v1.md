---
title: "Canteen Implementation"
feature: "canteen"
slug: "canteen"
version: "v1"
status: "draft"
created_at: "2026-12-14T22:00:00Z"
updated_at: "2026-12-14T22:00:00Z"
document_type: "implementation_specification"
project: "aksara-schools"
product: "SaaS School Management System"
tenant_model: "school"
architecture: "shared_database_multi_tenant"
scope: "full_feature"
language: "id"
audience: [school_admin, canteen_staff, student, teacher, parent, kitchen, finance, developer]
priority: "high"
owner: "user"
requested_by: "user"
source: "user_brainstorming_request"
related_features: [payments, inventory_assets, student_health, reporting_analytics]
dependencies: [payments, inventory_assets, roles_permissions]
tags: [canteen, cafeteria, meals, inventory]
supersedes: null
superseded_by: null
change_summary: "Spesifikasi implementasi pertama canteen: produk kantin dan penjualan dengan harga snapshot, metode pembayaran, siswa opsional, daftar per rentang, permission view/manage, kriteria, dan rencana test backend untuk AKSAR-344 sampai AKSAR-347. Meal account, pre-order, dapur, dan restriksi diet ditunda."
versioning_policy: "Do not overwrite; create v2/v3 for changes."
---

# Canteen Implementation Specification v1

## 1. Ringkasan

Fase ini membangun backend kantin per sekolah:

1. Tabel `canteen_products` dan `canteen_sales` di modul `operations`.
2. Produk dengan nama unik per sekolah dan harga.
3. Penjualan dengan harga snapshot, kuantitas, siswa opsional, metode pembayaran, pencatat.
4. Daftar penjualan per rentang waktu.
5. Permission `operations.canteen.view`/`manage` + policy.
6. Test validasi, duplikasi, penjualan, produk nonaktif, isolasi, filter, dan policy.

Tidak dibangun: menu harian/mingguan, meal period, pre-order, meal account/top-up, pembayaran provider, refund, kitchen/recipe/BOM, inventory deduction, purchasing, waste, restriksi diet/alergi, laporan, audit, UI.

Semua yang belum diputuskan ditandai **`Belum ditetapkan`**.

## 2. Sumber keputusan

| Sumber | Dipakai untuk |
| --- | --- |
| `.caches/brainstromings/canteen/v1.md` | Mode, menu, ordering, payment/meal account, dietary/safety, kitchen, reports, permissions, retention |
| `.caches/brainstromings/inventory_assets/implementation-v1.md` | Stok |
| `.caches/brainstromings/payments/v1.md` | Pembayaran |
| `go.laravel.com v0.3.0` docs | `models.md`, `schema.md`, `testing.md` |

Keputusan user tidak diubah; default teknis **DEFAULT TEKNIS**; yang belum diputuskan **`Belum ditetapkan`**.

## 3. Fase

| Fase | Cakupan | Status |
| --- | --- | --- |
| AKSAR-344 | Spesifikasi ini | Dikerjakan |
| AKSAR-345 | Tabel, model, API, permission, policy, test dasar | Menunggu AKSAR-344 |
| AKSAR-346 | Test matrix validasi/penjualan/isolasi, check proyek | Menunggu AKSAR-345 |
| AKSAR-347 | Review kesiapan, risiko, readback | Menunggu AKSAR-346 |
| Lanjutan | Menu, pre-order, meal account, kitchen, inventory, purchasing, waste, dietary, laporan, audit, UI | `Belum ditetapkan` |

## 4. Fungsi

| ID | Fungsi | Komponen | Modul |
| --- | --- | --- | --- |
| F1 | Produk | `canteen_products` | `operations` |
| F2 | Penjualan | `canteen_sales` | `operations` |
| F3 | Buat/daftar produk | `CreateCanteenProduct`, `CanteenProducts` | `operations` |
| F4 | Catat penjualan | `RecordCanteenSale` | `operations` |
| F5 | Daftar penjualan | `CanteenSales` | `operations` |
| F6 | Permission + policy | `ViewCanteen`/`ManageCanteen` | `operations` |

## 5. Pengguna dan permission

| Pengguna | Dampak |
| --- | --- |
| `school_admin` | Mengelola kantin bila role memiliki permission. |
| Canteen staff | Mencatat penjualan sesuai permission. |
| Siswa/orang tua | Pre-order/meal account `Belum ditetapkan`. |
| Finance | Rekonsiliasi `Belum ditetapkan`. |
| Platform admin | Tidak mendapat akses tenant tanpa membership. |

Permission `operations.canteen.view`/`manage` dideklarasikan; seeding **`Belum ditetapkan`**; matrix **`Belum ditetapkan`**.

## 6. Data dan model

### 6.1 `canteen_products`

| Kolom | Tipe | Constraint |
| --- | --- | --- |
| `id` | bigint identity | PK |
| `school_id` | bigint | FK cascade |
| `name` | varchar(100) | NOT NULL |
| `price` | decimal(12,2) | NOT NULL |
| `is_active` | boolean | NOT NULL DEFAULT true |
| `created_at`, `updated_at` | timestamp UTC | |

Index: `UNIQUE(school_id, name)`.

### 6.2 `canteen_sales`

| Kolom | Tipe | Constraint |
| --- | --- | --- |
| `id` | bigint identity | PK |
| `school_id` | bigint | FK cascade |
| `product_id` | bigint | FK `canteen_products(id)` restrict |
| `student_id` | bigint | NULLABLE FK `students(id)` null on delete |
| `quantity` | integer | NOT NULL |
| `unit_price` | decimal(12,2) | NOT NULL (snapshot) |
| `total` | decimal(12,2) | NOT NULL |
| `payment_method` | varchar(20) | CHECK (`cash`, `qris`, `ewallet`, `card`, `bank_transfer`, `balance`) |
| `sold_at` | timestamp UTC | NOT NULL |
| `recorded_by` | bigint | NULLABLE FK `users(id)` null on delete |
| `created_at`, `updated_at` | timestamp UTC | |

Index: `school_id, sold_at`, `product_id`, `student_id`.

### 6.3 Model

`operations/models.CanteenProduct`, `CanteenSale` dengan enum `PaymentMethod`.

## 7. API

File: `modules/operations/canteen.go`.

```go
type CanteenProductInput struct {
	Name  string
	Price numeric.Decimal
}

type SaleInput struct {
	ProductID     int64
	StudentID     *int64
	Quantity      int
	PaymentMethod models.PaymentMethod
	RecordedBy    *int64
}

func CreateCanteenProduct(ctx context.Context, in CanteenProductInput) (*models.CanteenProduct, error)
func CanteenProducts(ctx context.Context) ([]models.CanteenProduct, error)
func RecordCanteenSale(ctx context.Context, in SaleInput) (*models.CanteenSale, error)
func CanteenSales(ctx context.Context, from, to time.Time) ([]models.CanteenSale, error)
```

Aturan:

1. Sekolah dari context; semua baris school-scoped.
2. Produk: nama 1–100 unik per sekolah → `422`; harga > 0 dan ≤ 999999999.99 → `422`.
3. Penjualan: produk school-scoped → `404`; produk harus aktif → `422`; kuantitas 1–100 → `422`; siswa bila ada school-scoped → `404`; metode default **DEFAULT TEKNIS** `cash` dan harus valid; `unit_price` snapshot harga produk; `total = unit_price × quantity`; `sold_at` sekarang.
4. `CanteenSales(from, to)`: rentang opsional (keduanya atau tidak sama sekali), urut terbaru.
5. Tidak ada pengurangan stok atau saldo pada fase ini.

## 8. Policy

File: `policies/school.go`.

```go
func ViewCanteen(school *platformmodels.School) auth.Ability[appmodels.User]
func ManageCanteen(school *platformmodels.School) auth.Ability[appmodels.User]
```

- View wajib `operations.canteen.view`; manage wajib `operations.canteen.manage`.
- Sekolah context sama; default deny.

## 9. Tenant isolation dan keamanan

- Produk dan penjualan selalu sekolah context.
- Siswa lintas sekolah ditolak.
- Data diet/medis belum ada.
- Tidak ada data pembayaran provider.

## 10. Risiko dan mitigasi

| Risiko | Dampak | Mitigasi |
| --- | --- | --- |
| Lintas sekolah | Kebocoran penjualan | Context + FK + test |
| Harga berubah | Total salah | Snapshot harga |
| Produk nonaktif | Penjualan salah | Status check |
| Kuantitas liar | Total salah | Validasi |
| Tanpa stok | Barang habis | Fase inventory |
| Tanpa audit | Tidak terlacak | `Belum ditetapkan` |

## 11. Kriteria selesai AKSAR-345

- [ ] Migration dua tabel berjalan.
- [ ] Produk dibuat; duplikat `422`; harga invalid `422`.
- [ ] Penjualan menyimpan harga snapshot dan total.
- [ ] Produk nonaktif `422`; kuantitas invalid `422`.
- [ ] Siswa sekolah lain `404`.
- [ ] Metode pembayaran invalid `422`.
- [ ] Daftar penjualan filter rentang.
- [ ] Policy view/manage allow/deny benar.
- [ ] Semua check proyek lulus.

## 12. Rencana test

### 12.1 Package `operations`

File: `modules/operations/canteen_test.go`, package `operations_test`.

| Test | Isi |
| --- | --- |
| `TestCreateCanteenProduct` | Tersimpan + daftar |
| `TestCanteenProductValidates` | Nama/harga |
| `TestCanteenProductDuplicate` | `422` |
| `TestRecordCanteenSale` | Total + harga snapshot |
| `TestSaleRejectsInactiveProduct` | `422` |
| `TestSaleValidatesQuantity` | `422` |
| `TestSaleStudentIsSchoolScoped` | `404` |
| `TestSaleValidatesPaymentMethod` | `422` |
| `TestCanteenSalesFilterRange` | Filter + isolasi |
| `TestViewCanteenPolicy` | Allow/deny |
| `TestManageCanteenPolicy` | Allow/deny |

### 12.2 Test yang tidak dijalankan

- Menu, meal period, pre-order, meal account, top-up, pembayaran provider, refund, kitchen, recipe/BOM, inventory deduction, purchasing, waste, dietary restriction, laporan, audit, UI.

## 13. Rencana implementasi file

- `modules/operations/database/migrations/2026_12_14_005900_operations_create_canteen_products_table.go`
- `modules/operations/database/migrations/2026_12_14_005910_operations_create_canteen_sales_table.go`
- `modules/operations/database/migrations/migrations.go`
- `modules/operations/models/canteen_product.go`
- `modules/operations/models/canteen_sale.go`
- `modules/operations/canteen.go`
- `modules/operations/canteen_test.go`
- `modules/operations/module.go` (tabel + permission)
- `policies/school.go`

## 14. Keputusan terbuka

| Item | Status | Pemilik berikutnya |
| --- | --- | --- |
| Menu dan meal period | **`Belum ditetapkan`** | `canteen` v2 |
| Pre-order dan pembatalan | **`Belum ditetapkan`** | `canteen` v2 |
| Meal account dan top-up | **`Belum ditetapkan`** | `canteen` v2 + `payments` |
| Payment provider dan rekonsiliasi | **`Belum ditetapkan`** | `payments` |
| Kitchen, recipe, BOM, waste | **`Belum ditetapkan`** | `canteen` v2 |
| Stok dan purchasing | **`Belum ditetapkan`** | `inventory_assets` |
| Restriksi diet dan alergi | **`Belum ditetapkan`** | `student_health` |
| Laporan | **`Belum ditetapkan`** | `reporting_analytics` |
| Audit dan retensi | **`Belum ditetapkan`** | `audit_logs` + `data_privacy` |
| UI/form | **`Belum ditetapkan`** | portal terkait |
