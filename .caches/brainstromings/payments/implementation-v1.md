---
title: "Payments Implementation"
feature: "payments"
slug: "payments"
version: "v1"
status: "draft"
created_at: "2026-12-15T02:00:00Z"
updated_at: "2026-12-15T02:00:00Z"
document_type: "implementation_specification"
project: "aksara-schools"
product: "SaaS School Management System"
tenant_model: "school"
architecture: "shared_database_multi_tenant"
scope: "full_feature"
language: "id"
audience: [school_admin, finance, parent, student, platform_admin, security, developer]
priority: "high"
owner: "user"
requested_by: "user"
source: "user_brainstorming_request"
related_features: [student_fees_invoices, subscription_billing, accounting, notifications, file_documents, audit_logs]
dependencies: [student_fees_invoices, multi_tenancy, roles_permissions]
tags: [payments, payment-gateway, reconciliation, receipts]
supersedes: null
superseded_by: null
change_summary: "Spesifikasi implementasi pertama payments: pembayaran manual terhadap invoice siswa, pembaruan paid_amount/status invoice, kuitansi bernomor, daftar pembayaran, permission view/manage, kriteria, dan rencana test backend untuk AKSAR-384 sampai AKSAR-387. Gateway, webhook, refund, reversal, dan rekonsiliasi ditunda."
versioning_policy: "Do not overwrite; create v2/v3 for changes."
---

# Payments Implementation Specification v1

## 1. Ringkasan

Fase ini membangun backend pembayaran manual per sekolah:

1. Tabel `student_payments` dan `student_receipts` di modul `finance`.
2. Pembayaran terhadap invoice siswa yang sudah diterbitkan.
3. Validasi jumlah terhadap sisa tagihan, metode pembayaran, dan tanggal.
4. Pembaruan `paid_amount` dan status invoice menjadi `paid` saat lunas.
5. Kuitansi bernomor `RCP-<tahun>-<id>` dibuat otomatis.
6. Daftar pembayaran per invoice.
7. Permission `finance.payments.view`/`manage` + policy.
8. Test pembayaran parsial/penuh, validasi, isolasi, kuitansi, daftar, dan policy.

Tidak dibangun: gateway/provider, webhook, payment link, refund, reversal, chargeback, koreksi, rekonsiliasi, settlement, akuntansi, notifikasi, PDF kuitansi, laporan, audit, UI.

Semua yang belum diputuskan ditandai **`Belum ditetapkan`**.

## 2. Sumber keputusan

| Sumber | Dipakai untuk |
| --- | --- |
| `.caches/brainstromings/payments/v1.md` | Scope, metode, provider, verifikasi/matching, reversal/koreksi, kuitansi, rekonsiliasi, laporan, permission, keamanan |
| `.caches/brainstromings/student_fees_invoices/implementation-v1.md` | Invoice siswa |
| `.caches/brainstromings/multi_tenancy/implementation-v1.md` | Tenant context |
| `go.laravel.com v0.3.0` docs | `models.md`, `schema.md`, `testing.md` |

Keputusan user tidak diubah; default teknis **DEFAULT TEKNIS**; yang belum diputuskan **`Belum ditetapkan`**.

## 3. Fase

| Fase | Cakupan | Status |
| --- | --- | --- |
| AKSAR-384 | Spesifikasi ini | Dikerjakan |
| AKSAR-385 | Tabel, model, API, permission, policy, test dasar | Menunggu AKSAR-384 |
| AKSAR-386 | Test matrix pembayaran/validasi/isolasi, check proyek | Menunggu AKSAR-385 |
| AKSAR-387 | Review kesiapan, risiko, readback | Menunggu AKSAR-386 |
| Lanjutan | Gateway/webhook/link, refund/reversal, rekonsiliasi, akuntansi, notifikasi, PDF, laporan, audit, UI | `Belum ditetapkan` |

## 4. Fungsi

| ID | Fungsi | Komponen | Modul |
| --- | --- | --- | --- |
| F1 | Pembayaran | `student_payments` | `finance` |
| F2 | Kuitansi | `student_receipts` | `finance` |
| F3 | Catat pembayaran | `RecordStudentPayment` | `finance` |
| F4 | Daftar pembayaran | `StudentPayments` | `finance` |
| F5 | Permission + policy | `ViewPayments`/`ManagePayments` | `finance` |

## 5. Pengguna dan permission

| Pengguna | Dampak |
| --- | --- |
| `school_admin` | Mencatat pembayaran bila role memiliki permission. |
| Finance | Sesuai permission; matrix **`Belum ditetapkan`**. |
| Orang tua/siswa | Membayar online `Belum ditetapkan`. |
| Platform admin | Tidak mendapat akses tenant tanpa membership. |

Permission `finance.payments.view`/`manage` dideklarasikan; seeding **`Belum ditetapkan`**; matrix **`Belum ditetapkan`**.

## 6. Data dan model

### 6.1 `student_payments`

| Kolom | Tipe | Constraint |
| --- | --- | --- |
| `id` | bigint identity | PK |
| `school_id` | bigint | FK cascade |
| `invoice_id` | bigint | FK `student_invoices(id)` restrict |
| `student_id` | bigint | FK `students(id)` cascade |
| `amount` | decimal(12,2) | NOT NULL |
| `method` | varchar(20) | CHECK (`cash`, `bank_transfer`, `qris`, `ewallet`, `card`) |
| `reference` | varchar(100) | NULLABLE |
| `paid_on` | date | NOT NULL |
| `notes` | varchar(255) | NULLABLE |
| `recorded_by` | bigint | NULLABLE FK `users(id)` null on delete |
| `created_at`, `updated_at` | timestamp UTC | |

Index: `invoice_id`, `school_id, student_id`.

### 6.2 `student_receipts`

| Kolom | Tipe | Constraint |
| --- | --- | --- |
| `id` | bigint identity | PK |
| `school_id` | bigint | FK cascade |
| `payment_id` | bigint | FK `student_payments(id)` cascade, UNIQUE |
| `number` | varchar(50) | NULLABLE |
| `issued_on` | date | NOT NULL |
| `created_at`, `updated_at` | timestamp UTC | |

Index: `UNIQUE (school_id, number) WHERE number IS NOT NULL`.

### 6.3 Model

`finance/models.PaymentMethod` enum, `StudentPayment`, `StudentReceipt` dengan relasi `Invoice`, `Student`, `Recorder`, `Receipt`.

## 7. API

File: `modules/finance/payments.go`.

```go
type PaymentInput struct {
	InvoiceID  int64
	Amount     numeric.Decimal
	Method     models.PaymentMethod
	Reference  string
	PaidOn     date.Date
	Notes      string
	RecordedBy *int64
}

func RecordStudentPayment(ctx context.Context, in PaymentInput) (*models.StudentPayment, error)
func StudentPayments(ctx context.Context, invoiceID int64) ([]models.StudentPayment, error)
```

Aturan:

1. Sekolah dari context; invoice school-scoped → `404`.
2. Invoice harus berstatus `issued` → `422` (draft/paid/cancelled ditolak).
3. Jumlah harus > 0 dan ≤ sisa (`total - paid_amount`) → `422`.
4. Metode default **DEFAULT TEKNIS** `cash` dan harus valid.
5. Referensi maks 100; catatan maks 255; `paid_on` default hari ini, tidak masa depan → `422`.
6. Transaksi: buat pembayaran, tambah `paid_amount`; bila sama dengan `total`, status invoice `paid`.
7. Kuitansi dibuat dengan nomor `RCP-<tahun paid_on>-<id 6 digit>` setelah insert.
8. `StudentPayments(invoiceID)` school-scoped, urut id.
9. Refund/reversal/koreksi tidak ada pada fase ini: pembayaran tidak dapat dihapus.

## 8. Policy

File: `policies/school.go`.

```go
func ViewPayments(school *platformmodels.School) auth.Ability[appmodels.User]
func ManagePayments(school *platformmodels.School) auth.Ability[appmodels.User]
```

- View wajib `finance.payments.view`; manage wajib `finance.payments.manage`.
- Sekolah context sama; default deny.

## 9. Tenant isolation dan keamanan

- Pembayaran dan kuitansi selalu sekolah context; invoice lintas sekolah ditolak.
- Tidak ada data kartu mentah; metode hanya enum.
- Tidak ada gateway/webhook pada fase ini.

## 10. Risiko dan mitigasi

| Risiko | Dampak | Mitigasi |
| --- | --- | --- |
| Lintas sekolah | Kebocoran pembayaran | Context + FK + test |
| Overpayment | Saldo salah | Validasi sisa + test |
| Invoice belum terbit | Pembayaran liar | Status check |
| Duplikasi | Data ganda | Tidak ada idempotency key: `Belum ditetapkan` |
| Tanpa reversal | Koreksi tidak mungkin | Fase berikutnya |
| Tanpa gateway | Pembayaran manual | Fase berikutnya |

## 11. Kriteria selesai AKSAR-385

- [ ] Migration dua tabel berjalan.
- [ ] Pembayaran parsial menambah `paid_amount` dan tetap `issued`.
- [ ] Pembayaran penuh mengubah status invoice menjadi `paid`.
- [ ] Overpayment dan jumlah tidak positif `422`.
- [ ] Invoice draft/cancelled `422`.
- [ ] Metode invalid dan tanggal masa depan `422`.
- [ ] Invoice sekolah lain `404`.
- [ ] Kuitansi bernomor dibuat per pembayaran.
- [ ] Daftar pembayaran per invoice ter-scope.
- [ ] Policy view/manage allow/deny benar.
- [ ] Semua check proyek lulus.

## 12. Rencana test

### 12.1 Package `finance`

File: `modules/finance/payments_test.go`, package `finance_test`.

| Test | Isi |
| --- | --- |
| `TestRecordPartialPayment` | `paid_amount` bertambah, status tetap issued |
| `TestRecordFullPayment` | Status invoice paid |
| `TestPaymentRejectsOverpayment` | `422` |
| `TestPaymentRejectsNonPositive` | `422` |
| `TestPaymentRejectsUnissuedInvoice` | `422` |
| `TestPaymentRejectsCancelledInvoice` | `422` |
| `TestPaymentValidatesMethod` | `422` |
| `TestPaymentValidatesDate` | `422` |
| `TestPaymentInvoiceIsSchoolScoped` | `404` |
| `TestPaymentCreatesReceipt` | Nomor kuitansi |
| `TestPaymentsFilterInvoice` | Isolasi |
| `TestViewPaymentsPolicy` | Allow/deny |
| `TestManagePaymentsPolicy` | Allow/deny |

### 12.2 Test yang tidak dijalankan

- Gateway/provider, webhook, payment link, refund, reversal, chargeback, koreksi, rekonsiliasi, settlement, akuntansi, notifikasi, PDF, laporan, audit, UI.

## 13. Rencana implementasi file

- `modules/finance/database/migrations/2026_12_15_006300_finance_create_student_payments_table.go`
- `modules/finance/database/migrations/2026_12_15_006310_finance_create_student_receipts_table.go`
- `modules/finance/database/migrations/migrations.go`
- `modules/finance/models/student_payment.go`
- `modules/finance/models/student_receipt.go`
- `modules/finance/payments.go`
- `modules/finance/payments_test.go`
- `modules/finance/module.go` (tabel + permission)
- `policies/school.go`

## 14. Keputusan terbuka

| Item | Status | Pemilik berikutnya |
| --- | --- | --- |
| Metode pembayaran final | **`Belum ditetapkan`** | `payments` v2 |
| Gateway/provider dan per-school account | **`Belum ditetapkan`** | `payments` v2 |
| Webhook, signature, idempotency | **`Belum ditetapkan`** | `payments` v2 |
| Matching dan rekonsiliasi | **`Belum ditetapkan`** | `payments` v2 |
| Refund, reversal, chargeback | **`Belum ditetapkan`** | `payments` v2 |
| Payment link | **`Belum ditetapkan`** | `payments` v2 |
| Kuitansi PDF dan QR | **`Belum ditetapkan`** | `templates_documents` |
| Notifikasi | **`Belum ditetapkan`** | `notifications` v2 |
| Akuntansi | **`Belum ditetapkan`** | `accounting` |
| Laporan | **`Belum ditetapkan`** | `reporting_analytics` |
| Audit dan retensi | **`Belum ditetapkan`** | `audit_logs` + `data_privacy` |
| UI/form | **`Belum ditetapkan`** | portal terkait |
