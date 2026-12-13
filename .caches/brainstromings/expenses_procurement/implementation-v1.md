---
title: "Expenses & Procurement Implementation"
feature: "expenses_procurement"
slug: "expenses_procurement"
version: "v1"
status: "draft"
created_at: "2026-12-15T05:00:00Z"
updated_at: "2026-12-15T05:00:00Z"
document_type: "implementation_specification"
project: "aksara-schools"
product: "SaaS School Management System"
tenant_model: "school"
architecture: "shared_database_multi_tenant"
scope: "full_feature"
language: "id"
audience: [school_admin, finance, staff, teacher, hr, platform_admin, developer]
priority: "high"
owner: "user"
requested_by: "user"
source: "user_brainstorming_request"
related_features: [inventory_assets, payments, accounting, school_facilities, reporting_analytics]
dependencies: [roles_permissions, file_documents, payments, workflows_automation]
tags: [expenses, procurement, reimbursement, vendors, purchasing]
supersedes: null
superseded_by: null
change_summary: "Spesifikasi implementasi pertama expenses_procurement: vendor per sekolah dan pengeluaran dengan status draft/approved/paid/cancelled, approval dan pembayaran eksplisit, daftar/filter, permission view/manage, kriteria, dan rencana test backend untuk AKSAR-399 sampai AKSAR-402. Reimbursement, purchase request/order, budget, dan receipt ditunda."
versioning_policy: "Do not overwrite; create v2/v3 for changes."
---

# Expenses & Procurement Implementation Specification v1

## 1. Ringkasan

Fase ini membangun backend pengeluaran sekolah:

1. Tabel `vendors` dan `expenses` di modul `finance`.
2. Vendor dengan kode unik per sekolah dan kontak opsional.
3. Pengeluaran dengan vendor opsional, kategori, deskripsi, nominal, tanggal, status.
4. Transisi `draft` → `approved` → `paid`, atau `cancelled` dari draft/approved.
5. Metadata approval dan pembayaran.
6. Daftar pengeluaran dengan filter status.
7. Permission `finance.expenses.view`/`manage` + policy.
8. Test validasi, isolasi, transisi, filter, dan policy.

Tidak dibangun: reimbursement karyawan, purchase request, quotation, purchase order, receiving, three-way match, budget/cost center, lampiran nota, akuntansi, pencatatan pembayaran ke `payments`, laporan, audit, UI.

Semua yang belum diputuskan ditandai **`Belum ditetapkan`**.

## 2. Sumber keputusan

| Sumber | Dipakai untuk |
| --- | --- |
| `.caches/brainstromings/expenses_procurement/v1.md` | Tipe pengeluaran, reimbursement, approval, receipt, spending limit, budget, procurement, vendor, payment matching, inventory, laporan, permission, retensi |
| `.caches/brainstromings/inventory_assets/implementation-v1.md` | Stok |
| `.caches/brainstromings/payments/implementation-v1.md` | Pembayaran |
| `go.laravel.com v0.3.0` docs | `models.md`, `schema.md`, `testing.md` |

Keputusan user tidak diubah; default teknis **DEFAULT TEKNIS**; yang belum diputuskan **`Belum ditetapkan`**.

## 3. Fase

| Fase | Cakupan | Status |
| --- | --- | --- |
| AKSAR-399 | Spesifikasi ini | Dikerjakan |
| AKSAR-400 | Tabel, model, API, permission, policy, test dasar | Menunggu AKSAR-399 |
| AKSAR-401 | Test matrix validasi/transisi/isolasi, check proyek | Menunggu AKSAR-400 |
| AKSAR-402 | Review kesiapan, risiko, readback | Menunggu AKSAR-401 |
| Lanjutan | Reimbursement, purchase request/order, receiving, budget, receipt, akuntansi, laporan, audit, UI | `Belum ditetapkan` |

## 4. Fungsi

| ID | Fungsi | Komponen | Modul |
| --- | --- | --- | --- |
| F1 | Vendor | `vendors` | `finance` |
| F2 | Pengeluaran | `expenses` | `finance` |
| F3 | Buat/daftar vendor | `CreateVendor`, `Vendors` | `finance` |
| F4 | Buat pengeluaran | `CreateExpense` | `finance` |
| F5 | Approve/pay/cancel | `ApproveExpense`, `PayExpense`, `CancelExpense` | `finance` |
| F6 | Daftar pengeluaran | `Expenses` | `finance` |
| F7 | Permission + policy | `ViewExpenses`/`ManageExpenses` | `finance` |

## 5. Pengguna dan permission

| Pengguna | Dampak |
| --- | --- |
| `school_admin` | Mengelola vendor/pengeluaran bila role memiliki permission. |
| Finance | Sesuai permission; matrix **`Belum ditetapkan`**. |
| Staff/teacher | Reimbursement `Belum ditetapkan`. |
| Platform admin | Tidak mendapat akses tenant tanpa membership. |

Permission `finance.expenses.view`/`manage` dideklarasikan; seeding **`Belum ditetapkan`**; matrix **`Belum ditetapkan`**.

## 6. Data dan model

### 6.1 `vendors`

| Kolom | Tipe | Constraint |
| --- | --- | --- |
| `id` | bigint identity | PK |
| `school_id` | bigint | FK cascade |
| `code` | varchar(30) | NOT NULL |
| `name` | varchar(150) | NOT NULL |
| `contact_name` | varchar(100) | NULLABLE |
| `phone` | varchar(30) | NULLABLE |
| `email` | varchar(150) | NULLABLE |
| `is_active` | boolean | NOT NULL DEFAULT true |
| `created_at`, `updated_at` | timestamp UTC | |

Index: `UNIQUE(school_id, code)`.

### 6.2 `expenses`

| Kolom | Tipe | Constraint |
| --- | --- | --- |
| `id` | bigint identity | PK |
| `school_id` | bigint | FK cascade |
| `vendor_id` | bigint | NULLABLE FK `vendors(id)` null on delete |
| `category` | varchar(60) | NULLABLE |
| `description` | varchar(255) | NOT NULL |
| `amount` | decimal(12,2) | NOT NULL |
| `expense_date` | date | NOT NULL |
| `status` | varchar(20) | CHECK (`draft`, `approved`, `paid`, `cancelled`), DEFAULT `draft` |
| `approved_by` | bigint | NULLABLE FK `users(id)` null on delete |
| `approved_at` | timestamp UTC | NULLABLE |
| `paid_at` | timestamp UTC | NULLABLE |
| `created_by` | bigint | NULLABLE FK `users(id)` null on delete |
| `created_at`, `updated_at` | timestamp UTC | |

Index: `school_id, status`, `expense_date`, `vendor_id`.

### 6.3 Model

`finance/models/Vendor`, `Expense` dengan enum `ExpenseStatus`, relasi `Vendor`, `Approver`, `Creator`.

## 7. API

File: `modules/finance/expenses.go`.

```go
type VendorInput struct {
	Code        string
	Name        string
	ContactName string
	Phone       string
	Email       string
}

type ExpenseInput struct {
	VendorID    *int64
	Category    string
	Description string
	Amount      numeric.Decimal
	ExpenseDate date.Date
	CreatedBy   *int64
}

func CreateVendor(ctx context.Context, in VendorInput) (*models.Vendor, error)
func Vendors(ctx context.Context) ([]models.Vendor, error)
func CreateExpense(ctx context.Context, in ExpenseInput) (*models.Expense, error)
func ApproveExpense(ctx context.Context, id int64, approvedBy *int64) (*models.Expense, error)
func PayExpense(ctx context.Context, id int64) (*models.Expense, error)
func CancelExpense(ctx context.Context, id int64) (*models.Expense, error)
func Expenses(ctx context.Context, status models.ExpenseStatus) ([]models.Expense, error)
```

Aturan:

1. Sekolah dari context; semua baris school-scoped.
2. Vendor: kode pola `^[A-Za-z0-9_-]+$` maks 30 unik → `422`; nama 1–150; kontak maks 100; telepon pola `^[0-9 +()-]+$` maks 30; email valid lowercase maks 150.
3. Pengeluaran: vendor bila ada school-scoped → `404`; kategori maks 60; deskripsi 1–255; nominal > 0 dan ≤ 999999999.99 → `422`; tanggal default hari ini dan tidak masa depan → `422`; status awal `draft`.
4. `ApproveExpense`: hanya draft → approved + `approved_by`/`approved_at`; kedua `422`.
5. `PayExpense`: hanya approved → paid + `paid_at`; kedua `422`.
6. `CancelExpense`: draft/approved → cancelled; paid/cancelled → `422`.
7. `Expenses(status)`: filter opsional; urut tanggal terbaru.
8. Tidak ada pencatatan pembayaran nyata pada fase ini.

## 8. Policy

File: `policies/school.go`.

```go
func ViewExpenses(school *platformmodels.School) auth.Ability[appmodels.User]
func ManageExpenses(school *platformmodels.School) auth.Ability[appmodels.User]
```

- View wajib `finance.expenses.view`; manage wajib `finance.expenses.manage`.
- Sekolah context sama; default deny.

## 9. Tenant isolation dan keamanan

- Vendor dan pengeluaran selalu sekolah context; vendor lintas sekolah ditolak.
- Data biaya sensitif: akses school-scoped + permission.
- Tidak ada lampiran nota pada fase ini.

## 10. Risiko dan mitigasi

| Risiko | Dampak | Mitigasi |
| --- | --- | --- |
| Lintas sekolah | Kebocoran biaya | Context + FK + test |
| Pembayaran sebelum approval | Kontrol lemah | Transisi eksplisit |
| Nominal invalid | Data salah | Validasi |
| Vendor nonaktif dipakai | Data salah | `Belum ditetapkan` |
| Tanpa receipt | Bukti lemah | Fase dokumen |
| Tanpa audit | Tidak terlacak | `Belum ditetapkan` |

## 11. Kriteria selesai AKSAR-400

- [ ] Migration dua tabel berjalan.
- [ ] Vendor dibuat; duplikat `422`; validasi kontak `422`.
- [ ] Pengeluaran dibuat draft dengan total/nominal benar.
- [ ] Vendor sekolah lain `404`.
- [ ] Approve hanya draft; kedua `422`.
- [ ] Pay hanya approved; kedua `422`.
- [ ] Cancel hanya draft/approved; kedua `422`.
- [ ] Daftar filter status ter-scope.
- [ ] Policy view/manage allow/deny benar.
- [ ] Semua check proyek lulus.

## 12. Rencana test

### 12.1 Package `finance`

File: `modules/finance/expenses_test.go`, package `finance_test`.

| Test | Isi |
| --- | --- |
| `TestCreateVendor` | Tersimpan + daftar |
| `TestVendorValidates` | Kode/nama/telepon/email |
| `TestVendorDuplicateCode` | `422` |
| `TestCreateExpense` | Tersimpan draft |
| `TestExpenseValidates` | Deskripsi/nominal/tanggal |
| `TestExpenseVendorIsSchoolScoped` | `404` |
| `TestApproveExpense` | Approved + metadata; kedua `422` |
| `TestPayExpense` | Paid + waktu; draft `422`; kedua `422` |
| `TestCancelExpense` | Draft/approved; paid `422`; kedua `422` |
| `TestExpensesFilter` | Status + isolasi |
| `TestViewExpensesPolicy` | Allow/deny |
| `TestManageExpensesPolicy` | Allow/deny |

### 12.2 Test yang tidak dijalankan

- Reimbursement, purchase request/order, receiving, three-way match, budget, receipt, akuntansi, laporan, audit, UI.

## 13. Rencana implementasi file

- `modules/finance/database/migrations/2026_12_15_006600_finance_create_vendors_table.go`
- `modules/finance/database/migrations/2026_12_15_006610_finance_create_expenses_table.go`
- `modules/finance/database/migrations/migrations.go`
- `modules/finance/models/vendor.go`
- `modules/finance/models/expense.go`
- `modules/finance/expenses.go`
- `modules/finance/expenses_test.go`
- `modules/finance/module.go` (tabel + permission)
- `policies/school.go`

## 14. Keputusan terbuka

| Item | Status | Pemilik berikutnya |
| --- | --- | --- |
| Kategori pengeluaran final | **`Belum ditetapkan`** | `expenses_procurement` v2 |
| Reimbursement karyawan | **`Belum ditetapkan`** | `expenses_procurement` v2 |
| Approval berjenjang dan limit | **`Belum ditetapkan`** | `workflows_automation` |
| Purchase request/order/receiving | **`Belum ditetapkan`** | `expenses_procurement` v2 |
| Budget dan cost center | **`Belum ditetapkan`** | `expenses_procurement` v2 |
| Lampiran nota | **`Belum ditetapkan`** | `file_documents` |
| Pencatatan pembayaran | **`Belum ditetapkan`** | `payments` |
| Akuntansi | **`Belum ditetapkan`** | `accounting` |
| Laporan | **`Belum ditetapkan`** | `reporting_analytics` |
| Audit dan retensi | **`Belum ditetapkan`** | `audit_logs` + `data_privacy` |
| UI/form | **`Belum ditetapkan`** | portal terkait |
