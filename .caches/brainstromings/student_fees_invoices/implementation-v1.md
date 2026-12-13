---
title: "Student Fees & Invoices Implementation"
feature: "student_fees_invoices"
slug: "student_fees_invoices"
version: "v1"
status: "draft"
created_at: "2026-12-15T01:00:00Z"
updated_at: "2026-12-15T01:00:00Z"
document_type: "implementation_specification"
project: "aksara-schools"
product: "SaaS School Management System"
tenant_model: "school"
architecture: "shared_database_multi_tenant"
scope: "full_feature"
language: "id"
audience: [school_admin, finance, registrar, teacher, student, parent, platform_admin, developer]
priority: "high"
owner: "user"
requested_by: "user"
source: "user_brainstorming_request"
related_features: [payments, scholarships_discounts, accounting, notifications, templates_documents, student_management, academic_year_terms]
dependencies: [student_management, academic_year_terms, templates_documents, roles_permissions]
tags: [fees, invoices, billing, student-payments]
supersedes: null
superseded_by: null
change_summary: "Spesifikasi implementasi pertama student_fees_invoices: tipe biaya sekolah, invoice siswa dengan baris biaya, total dihitung server, nomor invoice saat diterbitkan, pembatalan, daftar/detail, permission view/manage, kriteria, dan rencana test backend untuk AKSAR-379 sampai AKSAR-382. Pembayaran, diskon, beasiswa, installment, PDF, dan reminder ditunda ke payments/scholarships."
versioning_policy: "Do not overwrite; create v2/v3 for changes."
---

# Student Fees & Invoices Implementation Specification v1

## 1. Ringkasan

Fase ini membangun backend tagihan siswa per sekolah:

1. Tabel `student_fee_types`, `student_invoices`, `student_invoice_lines` di modul `finance`.
2. Tipe biaya dengan kode unik dan nominal default.
3. Invoice per siswa dengan tahun/semester opsional, tanggal terbit/jatuh tempo, baris biaya, total dihitung server.
4. Nomor invoice dibuat saat diterbitkan (`INV-<tahun>-<id>`).
5. Status draft/issued/paid/cancelled dan pembatalan.
6. Daftar dan detail dengan baris.
7. Permission `finance.invoices.view`/`manage` + policy.
8. Test validasi, isolasi, baris, total, penerbitan, pembatalan, filter, dan policy.

Tidak dibangun: pembayaran/allocations/receipts/refunds/credit notes (fitur `payments`), diskon/beasiswa (fitur `scholarships_discounts`), installment, late fee, dunning, reminder, PDF/print/template/QR, payment link, rekonsiliasi, akuntansi, laporan, audit, UI.

Semua yang belum diputuskan ditandai **`Belum ditetapkan`**.

## 2. Sumber keputusan

| Sumber | Dipakai untuk |
| --- | --- |
| `.caches/brainstromings/student_fees_invoices/v1.md` | Tipe biaya, jadwal, nominal, adjustment, installment, lifecycle, penerima, output, laporan, permission, privasi, retensi, audit |
| `.caches/brainstromings/student_management/implementation-v1.md` | Siswa |
| `.caches/brainstromings/academic_year_terms/implementation-v1.md` | Tahun dan semester |
| `.caches/brainstromings/payments/v1.md` | Pembayaran (fitur terpisah) |
| `go.laravel.com v0.3.0` docs | `models.md`, `schema.md`, `testing.md` |

Keputusan user tidak diubah; default teknis **DEFAULT TEKNIS**; yang belum diputuskan **`Belum ditetapkan`**.

## 3. Fase

| Fase | Cakupan | Status |
| --- | --- | --- |
| AKSAR-379 | Spesifikasi ini | Dikerjakan |
| AKSAR-380 | Tabel, model, API, permission, policy, test dasar | Menunggu AKSAR-379 |
| AKSAR-381 | Test matrix validasi/isolasi/penerbitan, check proyek | Menunggu AKSAR-380 |
| AKSAR-382 | Review kesiapan, risiko, readback | Menunggu AKSAR-381 |
| Lanjutan | Pembayaran, diskon, beasiswa, installment, PDF, reminder, laporan, audit, UI | `Belum ditetapkan` |

## 4. Fungsi

| ID | Fungsi | Komponen | Modul |
| --- | --- | --- | --- |
| F1 | Tipe biaya | `student_fee_types` | `finance` |
| F2 | Invoice | `student_invoices` | `finance` |
| F3 | Baris invoice | `student_invoice_lines` | `finance` |
| F4 | Buat/daftar tipe | `CreateStudentFeeType`, `StudentFeeTypes` | `finance` |
| F5 | Buat/terbitkan/batalkan | `CreateStudentInvoice`, `IssueStudentInvoice`, `CancelStudentInvoice` | `finance` |
| F6 | Daftar/detail | `StudentInvoices`, `StudentInvoice` | `finance` |
| F7 | Permission + policy | `ViewInvoices`/`ManageInvoices` | `finance` |

## 5. Pengguna dan permission

| Pengguna | Dampak |
| --- | --- |
| `school_admin` | Mengelola tagihan bila role memiliki permission. |
| Finance | Sesuai permission; matrix **`Belum ditetapkan`**. |
| Orang tua/siswa | Melihat tagihan sendiri `Belum ditetapkan`. |
| Registrar/teacher | Sesuai permission. |
| Platform admin | Tidak mendapat akses tenant tanpa membership. |

Permission `finance.invoices.view`/`manage` dideklarasikan; seeding **`Belum ditetapkan`**; matrix **`Belum ditetapkan`**.

## 6. Data dan model

### 6.1 `student_fee_types`

| Kolom | Tipe | Constraint |
| --- | --- | --- |
| `id` | bigint identity | PK |
| `school_id` | bigint | FK cascade |
| `code` | varchar(30) | NOT NULL |
| `name` | varchar(100) | NOT NULL |
| `default_amount` | decimal(12,2) | NOT NULL |
| `created_at`, `updated_at` | timestamp UTC | |

Index: `UNIQUE(school_id, code)`.

### 6.2 `student_invoices`

| Kolom | Tipe | Constraint |
| --- | --- | --- |
| `id` | bigint identity | PK |
| `school_id` | bigint | FK cascade |
| `student_id` | bigint | FK `students(id)` cascade |
| `academic_year_id` | bigint | NULLABLE FK `academic_years(id)` null on delete |
| `term_id` | bigint | NULLABLE FK `terms(id)` null on delete |
| `number` | varchar(50) | NULLABLE |
| `issued_on` | date | NOT NULL |
| `due_on` | date | NOT NULL |
| `status` | varchar(20) | CHECK (`draft`, `issued`, `paid`, `cancelled`), DEFAULT `draft` |
| `total` | decimal(12,2) | NOT NULL |
| `paid_amount` | decimal(12,2) | NOT NULL DEFAULT 0 |
| `notes` | text | NULLABLE |
| `created_at`, `updated_at` | timestamp UTC | |

Index: `UNIQUE (school_id, number) WHERE number IS NOT NULL`, `school_id, student_id`, `school_id, status`.

### 6.3 `student_invoice_lines`

| Kolom | Tipe | Constraint |
| --- | --- | --- |
| `id` | bigint identity | PK |
| `school_id` | bigint | FK cascade |
| `invoice_id` | bigint | FK `student_invoices(id)` cascade |
| `fee_type_id` | bigint | NULLABLE FK `student_fee_types(id)` null on delete |
| `description` | varchar(150) | NOT NULL |
| `amount` | decimal(12,2) | NOT NULL |
| `created_at`, `updated_at` | timestamp UTC | |

Index: `invoice_id`.

### 6.4 Model

`finance/models.StudentFeeType`, `StudentInvoice` dengan enum `InvoiceStatus`, `StudentInvoiceLine`.

## 7. API

File: `modules/finance/invoices.go`.

```go
type FeeTypeInput struct {
	Code          string
	Name          string
	DefaultAmount numeric.Decimal
}

type InvoiceLineInput struct {
	FeeTypeID   *int64
	Description string
	Amount      numeric.Decimal
}

type InvoiceInput struct {
	StudentID      int64
	AcademicYearID *int64
	TermID         *int64
	IssuedOn       date.Date
	DueOn          date.Date
	Notes          string
	Lines          []InvoiceLineInput
}

func CreateStudentFeeType(ctx context.Context, in FeeTypeInput) (*models.StudentFeeType, error)
func StudentFeeTypes(ctx context.Context) ([]models.StudentFeeType, error)
func CreateStudentInvoice(ctx context.Context, in InvoiceInput) (*models.StudentInvoice, error)
func IssueStudentInvoice(ctx context.Context, id int64) (*models.StudentInvoice, error)
func CancelStudentInvoice(ctx context.Context, id int64) (*models.StudentInvoice, error)
func StudentInvoices(ctx context.Context, studentID int64, status models.InvoiceStatus) ([]models.StudentInvoice, error)
func StudentInvoice(ctx context.Context, id int64) (*models.StudentInvoice, error)
```

Aturan:

1. Sekolah dari context; semua baris school-scoped.
2. Tipe biaya: kode pola `^[a-z][a-z0-9_]*$` maks 30 unik → `422`; nama 1–100; nominal 0–999999999.99 → `422`.
3. Invoice: siswa school-scoped → `404`; tahun/semester bila ada school-scoped → `404`; bila keduanya ada, semester harus milik tahun → `422`; `issued_on` default hari ini; `due_on` wajib dan tidak sebelum `issued_on` → `422`; catatan maks 2000.
4. Baris 1–50; tipe biaya bila ada school-scoped → `404`; deskripsi 1–150; nominal > 0 dan ≤ 999999999.99 → `422`; total = jumlah baris.
5. Invoice dibuat `draft` (tanpa nomor), baris dibuat dalam transaksi.
6. `IssueStudentInvoice`: hanya draft → issued; nomor `INV-<tahun issued>-<id 6 digit>` dibuat dalam transaksi; kedua `422`.
7. `CancelStudentInvoice`: draft/issued → cancelled; kedua `422`.
8. `StudentInvoices`: filter siswa/status opsional; `StudentInvoice` memuat baris (`With("lines")`) → `404`.
9. Pembayaran, `paid_amount`, dan status `paid` menunggu fitur `payments`: **`Belum ditetapkan`**.

## 8. Policy

File: `policies/school.go`.

```go
func ViewInvoices(school *platformmodels.School) auth.Ability[appmodels.User]
func ManageInvoices(school *platformmodels.School) auth.Ability[appmodels.User]
```

- View wajib `finance.invoices.view`; manage wajib `finance.invoices.manage`.
- Sekolah context sama; default deny.

## 9. Tenant isolation dan keamanan

- Tipe biaya, invoice, dan baris selalu sekolah context.
- Siswa/tahun/semester/tipe lintas sekolah ditolak.
- Data finansial sensitif: akses school-scoped + permission; field-level `Belum ditetapkan`.
- Tidak ada PDF atau payment link pada fase ini.

## 10. Risiko dan mitigasi

| Risiko | Dampak | Mitigasi |
| --- | --- | --- |
| Lintas sekolah | Kebocoran tagihan | Context + FK + test |
| Nomor ganda | Ambiguitas | Partial unique + transaksi |
| Total salah | Tagihan salah | Dihitung server + test |
| Baris ganda | Data ganda | Transaksi + unique invoice |
| Tahun/semester salah | Tagihan salah periode | Validasi tahun |
| Tanpa pembayaran | Status tidak lengkap | Fase `payments` |

## 11. Kriteria selesai AKSAR-380

- [ ] Migration tiga tabel berjalan.
- [ ] Tipe biaya dibuat; duplikat `422`; nominal invalid `422`.
- [ ] Invoice dibuat draft dengan baris dan total.
- [ ] Baris kosong/terlalu banyak/amount invalid `422`.
- [ ] Siswa/tahun/semester/tipe sekolah lain `404`.
- [ ] Semester beda tahun `422`.
- [ ] Due sebelum issued `422`.
- [ ] Issue mengisi nomor; kedua `422`.
- [ ] Cancel bekerja; kedua `422`.
- [ ] Daftar/detail ter-scope; detail memuat baris.
- [ ] Policy view/manage allow/deny benar.
- [ ] Semua check proyek lulus.

## 12. Rencana test

### 12.1 Package `finance`

File: `modules/finance/invoices_test.go`, package `finance_test`.

| Test | Isi |
| --- | --- |
| `TestCreateFeeType` | Tersimpan + daftar |
| `TestFeeTypeValidates` | Kode/nama/nominal |
| `TestFeeTypeDuplicate` | `422` |
| `TestCreateInvoice` | Draft + baris + total |
| `TestInvoiceValidates` | Tanggal/baris/deskripsi/amount/catatan |
| `TestInvoiceTermMustMatchYear` | `422` |
| `TestInvoiceRelationsAreSchoolScoped` | Siswa/tahun/tipe `404` |
| `TestIssueInvoice` | Nomor + issued; kedua `422` |
| `TestCancelInvoice` | Cancelled; kedua `422` |
| `TestInvoicesFilter` | Siswa/status |
| `TestInvoiceDetailLoadsLines` | Baris dimuat |
| `TestInvoicesAreSchoolScoped` | `404` |
| `TestViewInvoicesPolicy` | Allow/deny |
| `TestManageInvoicesPolicy` | Allow/deny |

### 12.2 Test yang tidak dijalankan

- Pembayaran, alokasi, kuitansi, refund, credit note, diskon, beasiswa, installment, late fee, dunning, reminder, PDF/template/QR, payment link, rekonsiliasi, akuntansi, laporan, audit, UI.

## 13. Rencana implementasi file

- `modules/finance/database/migrations/2026_12_15_006200_finance_create_student_fee_types_table.go`
- `modules/finance/database/migrations/2026_12_15_006210_finance_create_student_invoices_table.go`
- `modules/finance/database/migrations/2026_12_15_006220_finance_create_student_invoice_lines_table.go`
- `modules/finance/database/migrations/migrations.go`
- `modules/finance/models/student_fee_type.go`
- `modules/finance/models/student_invoice.go`
- `modules/finance/models/student_invoice_line.go`
- `modules/finance/invoices.go`
- `modules/finance/invoices_test.go`
- `modules/finance/module.go` (tabel + permission)
- `policies/school.go`

## 14. Keputusan terbuka

| Item | Status | Pemilik berikutnya |
| --- | --- | --- |
| Fee types final dan jadwal | **`Belum ditetapkan`** | `student_fees_invoices` v2 |
| Penentuan nominal per grade/class/track/student type | **`Belum ditetapkan`** | `student_fees_invoices` v2 |
| Diskon dan beasiswa | **`Belum ditetapkan`** | `scholarships_discounts` |
| Installment, late fee, dunning | **`Belum ditetapkan`** | `student_fees_invoices` v2 |
| Pembayaran, alokasi, kuitansi, refund | **`Belum ditetapkan`** | `payments` |
| Recipient dan komunikasi | **`Belum ditetapkan`** | `notifications` v2 |
| PDF, template, branding, QR | **`Belum ditetapkan`** | `templates_documents` |
| Laporan | **`Belum ditetapkan`** | `reporting_analytics` |
| Audit dan retensi | **`Belum ditetapkan`** | `audit_logs` + `data_privacy` |
| UI/form | **`Belum ditetapkan`** | portal terkait |
