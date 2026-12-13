---
title: "Accounting Implementation"
feature: "accounting"
slug: "accounting"
version: "v1"
status: "draft"
created_at: "2026-12-15T06:00:00Z"
updated_at: "2026-12-15T06:00:00Z"
document_type: "implementation_specification"
project: "aksara-schools"
product: "SaaS School Management System"
tenant_model: "school"
architecture: "shared_database_multi_tenant"
scope: "full_feature"
language: "id"
audience: [school_admin, finance, accountant, auditor, platform_admin, developer]
priority: "high"
owner: "user"
requested_by: "user"
source: "user_brainstorming_request"
related_features: [student_fees_invoices, payments, expenses_procurement, payroll, subscription_billing, reporting_analytics]
dependencies: [multi_tenancy, audit_logs, roles_permissions]
tags: [accounting, ledger, reconciliation, financial-statements]
supersedes: null
superseded_by: null
change_summary: "Spesifikasi implementasi pertama accounting: chart of accounts per sekolah dan jurnal berpasangan dengan baris debit/kredit tervalidasi serta posting bernomor, daftar/detail, permission view/manage, kriteria, dan rencana test backend untuk AKSAR-404 sampai AKSAR-407. Integrasi eksternal, buku besar, periode fiskal, rekonsiliasi, dan laporan keuangan ditunda."
versioning_policy: "Do not overwrite; create v2/v3 for changes."
---

# Accounting Implementation Specification v1

## 1. Ringkasan

Fase ini membangun backend akuntansi ringan per sekolah:

1. Tabel `accounting_accounts`, `journal_entries`, `journal_lines` di modul `finance`.
2. Chart of accounts dengan kode unik per sekolah dan tipe akun.
3. Jurnal berpasangan: minimal dua baris, tiap baris tepat satu sisi positif, total debit = total kredit.
4. Posting jurnal bernomor `JE-<tahun>-<id>`.
5. Daftar jurnal dan detail dengan baris.
6. Permission `finance.accounting.view`/`manage` + policy.
7. Test validasi, keseimbangan, isolasi, posting, detail, dan policy.

Tidak dibangun: integrasi Xero/QuickBooks/Jurnal/Mekari/Accurate/SAP/Oracle, sinkronisasi source invoice/payment/expense/payroll, buku besar, neraca saldo, periode fiskal, tutup buku, rekonsiliasi bank, budget, pajak, multi-currency, fund accounting, laporan keuangan, koreksi/reversal, audit, UI.

Semua yang belum diputuskan ditandai **`Belum ditetapkan`**.

## 2. Sumber keputusan

| Sumber | Dipakai untuk |
| --- | --- |
| `.caches/brainstromings/accounting/v1.md` | Scope, integrasi, ledger, reconciliation, statements, budgets, tax, controls, migration, retention |
| `.caches/brainstromings/student_fees_invoices/implementation-v1.md` | Source invoice |
| `.caches/brainstromings/payments/implementation-v1.md` | Source payment |
| `go.laravel.com v0.3.0` docs | `models.md`, `schema.md`, `queries.md`, `testing.md` |

Keputusan user tidak diubah; default teknis **DEFAULT TEKNIS**; yang belum diputuskan **`Belum ditetapkan`**.

## 3. Fase

| Fase | Cakupan | Status |
| --- | --- | --- |
| AKSAR-404 | Spesifikasi ini | Dikerjakan |
| AKSAR-405 | Tabel, model, API, permission, policy, test dasar | Menunggu AKSAR-404 |
| AKSAR-406 | Test matrix validasi/keseimbangan/isolasi, check proyek | Menunggu AKSAR-405 |
| AKSAR-407 | Review kesiapan, risiko, readback | Menunggu AKSAR-406 |
| Lanjutan | Integrasi eksternal, source posting, ledger, periode, rekonsiliasi, laporan, koreksi, audit, UI | `Belum ditetapkan` |

## 4. Fungsi

| ID | Fungsi | Komponen | Modul |
| --- | --- | --- | --- |
| F1 | Chart of accounts | `accounting_accounts` | `finance` |
| F2 | Jurnal | `journal_entries` | `finance` |
| F3 | Baris jurnal | `journal_lines` | `finance` |
| F4 | Buat akun/jurnal | `CreateAccount`, `CreateJournalEntry` | `finance` |
| F5 | Posting | `PostJournalEntry` | `finance` |
| F6 | Daftar/detail | `Accounts`, `JournalEntries`, `JournalEntry` | `finance` |
| F7 | Permission + policy | `ViewAccounting`/`ManageAccounting` | `finance` |

## 5. Pengguna dan permission

| Pengguna | Dampak |
| --- | --- |
| `school_admin` | Mengelola akuntansi bila role memiliki permission. |
| Accountant/finance | Sesuai permission; matrix **`Belum ditetapkan`**. |
| Auditor | Hanya baca `Belum ditetapkan`. |
| Platform admin | Tidak mendapat akses tenant tanpa membership. |

Permission `finance.accounting.view`/`manage` dideklarasikan; seeding **`Belum ditetapkan`**; matrix **`Belum ditetapkan`**.

## 6. Data dan model

### 6.1 `accounting_accounts`

| Kolom | Tipe | Constraint |
| --- | --- | --- |
| `id` | bigint identity | PK |
| `school_id` | bigint | FK cascade |
| `code` | varchar(20) | NOT NULL |
| `name` | varchar(100) | NOT NULL |
| `type` | varchar(20) | CHECK (`asset`, `liability`, `equity`, `revenue`, `expense`) |
| `is_active` | boolean | NOT NULL DEFAULT true |
| `created_at`, `updated_at` | timestamp UTC | |

Index: `UNIQUE(school_id, code)`.

### 6.2 `journal_entries`

| Kolom | Tipe | Constraint |
| --- | --- | --- |
| `id` | bigint identity | PK |
| `school_id` | bigint | FK cascade |
| `number` | varchar(50) | NULLABLE |
| `entry_date` | date | NOT NULL |
| `description` | varchar(255) | NOT NULL |
| `status` | varchar(20) | CHECK (`draft`, `posted`, `reversed`), DEFAULT `draft` |
| `posted_at` | timestamp UTC | NULLABLE |
| `created_by` | bigint | NULLABLE FK `users(id)` null on delete |
| `created_at`, `updated_at` | timestamp UTC | |

Index: `UNIQUE (school_id, number) WHERE number IS NOT NULL`, `school_id, entry_date`.

### 6.3 `journal_lines`

| Kolom | Tipe | Constraint |
| --- | --- | --- |
| `id` | bigint identity | PK |
| `school_id` | bigint | FK cascade |
| `journal_entry_id` | bigint | FK `journal_entries(id)` cascade |
| `account_id` | bigint | FK `accounting_accounts(id)` restrict |
| `debit` | decimal(15,2) | NOT NULL DEFAULT 0 |
| `credit` | decimal(15,2) | NOT NULL DEFAULT 0 |
| `description` | varchar(255) | NULLABLE |
| `created_at`, `updated_at` | timestamp UTC | |

CHECK: `debit >= 0 AND credit >= 0 AND ((debit > 0 AND credit = 0) OR (credit > 0 AND debit = 0))`.
Index: `journal_entry_id`, `account_id`.

### 6.4 Model

`finance/models.AccountingAccount` dengan enum `AccountType`, `JournalEntry` dengan enum `JournalStatus` + relasi `Lines`, `JournalLine` dengan relasi `Account`.

## 7. API

File: `modules/finance/accounting.go`.

```go
type AccountInput struct {
	Code string
	Name string
	Type models.AccountType
}

type JournalLineInput struct {
	AccountID   int64
	Debit       numeric.Decimal
	Credit      numeric.Decimal
	Description string
}

type JournalInput struct {
	EntryDate   date.Date
	Description string
	Lines       []JournalLineInput
	CreatedBy   *int64
}

func CreateAccount(ctx context.Context, in AccountInput) (*models.AccountingAccount, error)
func Accounts(ctx context.Context) ([]models.AccountingAccount, error)
func CreateJournalEntry(ctx context.Context, in JournalInput) (*models.JournalEntry, error)
func PostJournalEntry(ctx context.Context, id int64) (*models.JournalEntry, error)
func JournalEntries(ctx context.Context, status models.JournalStatus) ([]models.JournalEntry, error)
func JournalEntry(ctx context.Context, id int64) (*models.JournalEntry, error)
```

Aturan:

1. Sekolah dari context; semua baris school-scoped.
2. Akun: kode pola `^[0-9][0-9._-]*$` maks 20 unik → `422`; nama 1–100; tipe valid.
3. Jurnal: tanggal default hari ini, tidak masa depan → `422`; deskripsi 1–255; baris 2–100.
4. Setiap baris: akun school-scoped → `404`; debit/kredit ≥ 0; tepat satu > 0 → `422`; nominal ≤ 9999999999999.99; deskripsi maks 255.
5. Total debit harus sama dengan total kredit → `422`.
6. Jurnal dibuat `draft` dengan baris dalam transaksi.
7. `PostJournalEntry`: draft → posted + nomor `JE-<tahun entry_date>-<id>` + `posted_at`; kedua `422`.
8. `JournalEntries(status)` filter opsional; `JournalEntry(id)` dengan baris → `404`.
9. Tidak ada posting otomatis dari invoice/payment/expense/payroll pada fase ini.

## 8. Policy

File: `policies/school.go`.

```go
func ViewAccounting(school *platformmodels.School) auth.Ability[appmodels.User]
func ManageAccounting(school *platformmodels.School) auth.Ability[appmodels.User]
```

- View wajib `finance.accounting.view`; manage wajib `finance.accounting.manage`.
- Sekolah context sama; default deny.

## 9. Tenant isolation dan keamanan

- Akun, jurnal, dan baris selalu sekolah context.
- Akun lintas sekolah ditolak.
- Tidak ada integrasi eksternal atau data bank pada fase ini.

## 10. Risiko dan mitigasi

| Risiko | Dampak | Mitigasi |
| --- | --- | --- |
| Lintas sekolah | Kebocoran jurnal | Context + FK + test |
| Jurnal tidak seimbang | Laporan salah | Validasi total + test |
| Baris dua sisi | Ambiguitas | CHECK + validasi |
| Posting ganda | Nomor ganda | Status check + unique |
| Tanpa ledger | Laporan belum ada | Fase berikutnya |
| Tanpa audit | Tidak terlacak | `Belum ditetapkan` |

## 11. Kriteria selesai AKSAR-405

- [ ] Migration tiga tabel berjalan.
- [ ] Akun dibuat; duplikat `422`; validasi `422`.
- [ ] Jurnal seimbang tersimpan draft dengan baris.
- [ ] Jurnal tidak seimbang `422`.
- [ ] Baris nol/dua sisi `422`.
- [ ] Akun sekolah lain `404`.
- [ ] Posting mengisi nomor dan waktu; kedua `422`.
- [ ] Daftar filter status dan detail memuat baris.
- [ ] Policy view/manage allow/deny benar.
- [ ] Semua check proyek lulus.

## 12. Rencana test

### 12.1 Package `finance`

File: `modules/finance/accounting_test.go`, package `finance_test`.

| Test | Isi |
| --- | --- |
| `TestCreateAccount` | Tersimpan + daftar |
| `TestAccountValidates` | Kode/nama/tipe |
| `TestAccountDuplicateCode` | `422` |
| `TestCreateJournalEntry` | Draft + baris |
| `TestJournalRejectsUnbalanced` | `422` |
| `TestJournalLineRequiresOneSide` | `422` |
| `TestJournalRequiresTwoLines` | `422` |
| `TestJournalAccountIsSchoolScoped` | `404` |
| `TestJournalValidatesHeader` | Deskripsi/tanggal |
| `TestPostJournalEntry` | Nomor + waktu; kedua `422` |
| `TestJournalEntriesFilter` | Status |
| `TestJournalEntryDetailLoadsLines` | Baris |
| `TestAccountingIsSchoolScoped` | `404` |
| `TestViewAccountingPolicy` | Allow/deny |
| `TestManageAccountingPolicy` | Allow/deny |

### 12.2 Test yang tidak dijalankan

- Integrasi eksternal, source posting, ledger, trial balance, periode fiskal, tutup buku, rekonsiliasi bank, budget, pajak, multi-currency, fund accounting, laporan keuangan, koreksi/reversal, audit, UI.

## 13. Rencana implementasi file

- `modules/finance/database/migrations/2026_12_15_006700_finance_create_accounting_accounts_table.go`
- `modules/finance/database/migrations/2026_12_15_006710_finance_create_journal_entries_table.go`
- `modules/finance/database/migrations/2026_12_15_006720_finance_create_journal_lines_table.go`
- `modules/finance/database/migrations/migrations.go`
- `modules/finance/models/accounting_account.go`
- `modules/finance/models/journal_entry.go`
- `modules/finance/models/journal_line.go`
- `modules/finance/accounting.go`
- `modules/finance/accounting_test.go`
- `modules/finance/module.go` (tabel + permission)
- `policies/school.go`

## 14. Keputusan terbuka

| Item | Status | Pemilik berikutnya |
| --- | --- | --- |
| Chart of accounts standar | **`Belum ditetapkan`** | `accounting` v2 |
| Integrasi provider eksternal | **`Belum ditetapkan`** | `accounting` v2 |
| Posting otomatis dari sumber | **`Belum ditetapkan`** | `accounting` v2 |
| Periode fiskal dan tutup buku | **`Belum ditetapkan`** | `accounting` v2 |
| Buku besar dan neraca saldo | **`Belum ditetapkan`** | `accounting` v2 |
| Rekonsiliasi bank | **`Belum ditetapkan`** | `accounting` v2 |
| Budget dan cost center | **`Belum ditetapkan`** | `accounting` v2 |
| Pajak dan multi-currency | **`Belum ditetapkan`** | `accounting` v2 |
| Laporan keuangan | **`Belum ditetapkan`** | `reporting_analytics` |
| Koreksi dan reversal | **`Belum ditetapkan`** | `accounting` v2 |
| Audit dan retensi | **`Belum ditetapkan`** | `audit_logs` |
| UI/form | **`Belum ditetapkan`** | portal terkait |
