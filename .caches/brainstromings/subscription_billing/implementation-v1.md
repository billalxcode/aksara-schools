---
title: "Subscription Billing Implementation"
feature: "subscription_billing"
slug: "subscription_billing"
version: "v1"
status: "draft"
created_at: "2026-12-12T16:35:00Z"
updated_at: "2026-12-12T16:35:00Z"
document_type: "implementation_specification"
project: "aksara-schools"
product: "SaaS School Management System"
tenant_model: "school"
architecture: "shared_database_multi_tenant"
scope: "full_feature"
language: "id"
audience:
  - platform_admin
  - school_admin
  - finance
  - support
  - developer
priority: "high"
owner: "user"
requested_by: "user"
source: "user_brainstorming_request"
related_features:
  - multi_tenancy
  - feature_flags_entitlements
  - payments
  - accounting
  - notifications
dependencies:
  - multi_tenancy
  - payments
  - templates_documents
tags:
  - subscription
  - billing
  - pricing
  - saas
supersedes: null
superseded_by: null
change_summary: "Spesifikasi implementasi pertama subscription_billing: plan SaaS, subscription per sekolah, pricing per student/teacher/staff, price snapshot, pembatalan, kriteria, dan rencana test backend untuk AKSAR-49 sampai AKSAR-52."
versioning_policy: "Do not overwrite; create v2/v3 for changes."
---

# Subscription Billing — Implementation Specification v1

Spesifikasi ini menerjemahkan keputusan user pada `.caches/brainstromings/subscription_billing/v1.md` menjadi rancangan implementasi backend untuk tugas AKSAR-49 sampai AKSAR-52.

## 1. Ringkasan

Tujuan fase ini (backend saja, tanpa halaman baru):

1. Tabel `plans` dan `school_subscriptions` milik modul `platform`.
2. Model, enum, dan factory plan/subscription.
3. Pricing per student + per teacher + per staff dengan `numeric.Decimal`.
4. Price snapshot saat subscription dibuat agar perubahan harga plan tidak mengubah kontrak berjalan.
5. Aksi create plan, subscribe, dan cancel subscription dengan validasi.
6. Test pricing, unique, snapshot, pembatalan, dan isolasi sekolah.

Fase ini sengaja **tidak** membangun:

- Invoice, invoice line, payment, receipt, refund, credit, discount, tax, dunning, dan rekonsiliasi.
- Contract, PO, billing contact, dan dokumen PDF.
- Renewal otomatis, proration, upgrade/downgrade, dan perubahan plan berjalan.
- Suspension/reactivation sekolah karena gagal bayar.
- Entitlement, quota, usage metering, dan overage.
- Payment provider, webhook, signature, dan idempotency.
- Notifikasi, laporan, metrik MRR/ARR, dan permission matrix billing.
- Approval/dual control dan audit (menunggu `audit_logs`).
- UI/portal billing.

Semua yang belum diputuskan ditandai **`Belum ditetapkan`**.

## 2. Sumber keputusan dan aturan kepatuhan

| Sumber | Dipakai untuk |
| --- | --- |
| `.caches/brainstromings/subscription_billing/v1.md` | Pricing per student/teacher/staff, custom enterprise, paid from start, lifecycle, entitlement, provider, reports, security |
| `.caches/brainstromings/tenant_provisioning/v1.md` | Custom enterprise + paid from start |
| `.caches/brainstromings/database_schema/v1.md` | Kolom `plans` dan `school_subscriptions` |
| `.caches/brainstromings/platform_administration/implementation-v1.md` | Platform admin gate |
| `go.laravel.com v0.3.0` docs | `database.md` (decimal), `schema.md`, `models.md`, `factories.md`, `testing.md` |

Aturan:

- Keputusan user pada `v1` tidak diubah.
- Setiap default teknis diberi label **DEFAULT TEKNIS**.
- Yang tidak diputuskan diberi label **`Belum ditetapkan`**.

## 3. Ruang lingkup dan fase

| Fase | Cakupan | Status |
| --- | --- | --- |
| AKSAR-49 | Spesifikasi ini | Dikerjakan |
| AKSAR-50 | Tabel plan/subscription, model, pricing, aksi, test dasar | Menunggu AKSAR-49 |
| AKSAR-51 | Test matrix pricing, snapshot, isolasi, lifecycle, check proyek | Menunggu AKSAR-50 |
| AKSAR-52 | Review kesiapan, risiko, readback | Menunggu AKSAR-51 |
| Fase lanjutan | Invoice, payment, provider, entitlement/quota, proration, refund, reports, UI | `Belum ditetapkan` |

## 4. Pemetaan fungsi

| ID | Fungsi | Komponen | Modul |
| --- | --- | --- | --- |
| F1 | Katalog plan | `plans` | `platform` |
| F2 | Subscription sekolah | `school_subscriptions` | `platform` |
| F3 | Harga per student/teacher/staff | `platform.PriceSubscription` | `platform` |
| F4 | Snapshot harga | `price_snapshot` jsonb | `platform` |
| F5 | Buat plan | `platform.CreatePlan` | `platform` |
| F6 | Berlangganan | `platform.SubscribeSchool` | `platform` |
| F7 | Batalkan | `platform.CancelSubscription` | `platform` |
| F8 | Isolasi sekolah | `school_id` + scoped query | `platform` |

## 5. Pengguna dan permission

| Pengguna | Dampak |
| --- | --- |
| `platform_admin` | Mengelola plan dan subscription lewat aksi; gate route memakai `RequirePlatformAdmin{Roles: admin}`. |
| `platform_support` | Tidak mengelola billing; hanya tiket. |
| `school_admin` | Melihat/mengelola billing sekolah `Belum ditetapkan` (permission matrix belum dibuat). |
| `finance` | Role internal platform `Belum ditetapkan`. |
| `developer` | Memakai aksi dan pricing di test. |

- Permission per aksi billing **`Belum ditetapkan`**; fase ini mengandalkan gate platform admin saat route dibuat.
- Context tenant tidak dipakai untuk aksi billing platform: `school_id` diberikan eksplisit dan diverifikasi.

## 6. Data dan model

### 6.1 `plans`

| Kolom | Tipe | Constraint |
| --- | --- | --- |
| `id` | bigint identity | PK |
| `code` | varchar(40) | UNIQUE, NOT NULL |
| `name` | varchar(100) | NOT NULL |
| `price_per_student` | decimal(15,2) | NOT NULL DEFAULT 0 |
| `price_per_teacher` | decimal(15,2) | NOT NULL DEFAULT 0 |
| `price_per_staff` | decimal(15,2) | NOT NULL DEFAULT 0 |
| `currency` | varchar(3) | NOT NULL DEFAULT `IDR` |
| `billing_period` | varchar(20) | CHECK (`monthly`, `yearly`, `custom`), DEFAULT `monthly` |
| `is_custom` | boolean | NOT NULL DEFAULT false |
| `status` | varchar(20) | CHECK (`active`, `inactive`), DEFAULT `active` |
| `created_at`, `updated_at` | timestamp UTC | |

**DEFAULT TEKNIS:** `billing_period` enum minimal dan default `monthly`; detail periode, multi-currency, dan pajak **`Belum ditetapkan`**.

### 6.2 `school_subscriptions`

| Kolom | Tipe | Constraint |
| --- | --- | --- |
| `id` | bigint identity | PK |
| `school_id` | bigint | FK `schools(id)` cascade |
| `plan_id` | bigint | FK `plans(id)` restrict |
| `contract_no` | varchar(60) | NULLABLE, UNIQUE bila terisi (partial index) |
| `status` | varchar(20) | CHECK (`active`, `cancelled`), DEFAULT `active` |
| `starts_at` | timestamp UTC | NOT NULL |
| `ends_at` | timestamp UTC | NULLABLE |
| `price_snapshot` | jsonb | NOT NULL |
| `created_at`, `updated_at` | timestamp UTC | |

Index: `UNIQUE(school_id, id)` (untuk composite tenant FK), index `school_id`, index `plan_id`.

**DEFAULT TEKNIS:** status awal hanya `active` dan `cancelled`; `past_due`, `suspended`, `expired`, `renewed` menunggu lifecycle billing.

### 6.3 Price snapshot

```json
{
  "plan_code": "growth",
  "currency": "IDR",
  "billing_period": "monthly",
  "students": 120,
  "teachers": 10,
  "staff": 4,
  "price_per_student": "15000",
  "price_per_teacher": "25000",
  "price_per_staff": "20000",
  "total": "2130000"
}
```

Snapshot disimpan saat subscribe dan tidak berubah saat harga plan berubah.

### 6.4 Model

- `platform/models.Plan` dengan enum `BillingPeriod` dan `PlanStatus`.
- `platform/models.SchoolSubscription` dengan enum `SubscriptionStatus` dan `db.JSON[BillingSnapshot]`.
- `BillingSnapshot` tinggal di package `models` agar tidak ada import cycle.

## 7. Aksi backend

File: `modules/platform/billing.go`.

```go
type PlanInput struct {
	Code             string
	Name             string
	PricePerStudent  numeric.Decimal
	PricePerTeacher  numeric.Decimal
	PricePerStaff    numeric.Decimal
	Currency         string
	BillingPeriod    models.BillingPeriod
	IsCustom         bool
}

func CreatePlan(ctx context.Context, in PlanInput) (*models.Plan, error)

type SubscribeInput struct {
	SchoolID   int64
	PlanID     int64
	ContractNo string
	Students   int
	Teachers   int
	Staff      int
	StartsAt   time.Time
}

func SubscribeSchool(ctx context.Context, in SubscribeInput) (*models.SchoolSubscription, error)

func CancelSubscription(ctx context.Context, subscription *models.SchoolSubscription, endsAt time.Time) error

func PriceSubscription(plan *models.Plan, students, teachers, staff int) (numeric.Decimal, error)
```

Aturan:

1. `CreatePlan`: code lowercase slug unik (unique violation → `422`), name wajib, harga tidak negatif, currency 3 huruf uppercase, billing period valid.
2. `SubscribeSchool`: sekolah dan plan harus ada; plan harus `active`; jumlah student/teacher/staff tidak negatif; satu sekolah hanya boleh punya satu subscription `active` (check → `422`); `starts_at` wajib; snapshot dihitung dan disimpan.
3. `CancelSubscription`: hanya subscription `active`; status menjadi `cancelled`, `ends_at = endsAt`; `endsAt` tidak boleh sebelum `starts_at`.
4. `PriceSubscription`: `students*price_per_student + teachers*price_per_teacher + staff*price_per_staff`; negatif ditolak; hasil `numeric.Decimal`.
5. Semua query subscription memakai `school_id` eksplisit dan bukan dari body bebas tanpa verifikasi sekolah.
6. Tidak ada invoice atau mutasi saldo pada fase ini.

## 8. Policy dan gate

- Route billing harus memakai `platform.RequirePlatformAdmin{Roles: []models.PlatformRole{models.PlatformRoleAdmin}}`.
- Aksi tidak memanggil middleware; dokumentasi mewajibkan gate di route.
- Akses sekolah ke billing sendiri **`Belum ditetapkan`**.

## 9. Tenant isolation

- Subscription sekolah A tidak terlihat dari query sekolah B.
- `school_id` divalidasi ke tabel `schools`.
- Harga dan kontrak per sekolah tidak berbagi baris.
- Platform admin tetap tidak mendapat akses data tenant lain tanpa alasan billing yang eksplisit (billing adalah data platform).

## 10. Keamanan

- Harga dan snapshot hanya dari server, bukan input bebas.
- Harga negatif ditolak.
- Plan inactive tidak dapat dipakai.
- Unique mencegah dua subscription aktif.
- Numeric decimal, bukan float.
- Tidak ada secret/payment data pada fase ini.

## 11. Risiko dan mitigasi

| Risiko | Dampak | Mitigasi |
| --- | --- | --- |
| Dua subscription aktif | Tagihan ganda | Check + test |
| Harga berubah mengubah kontrak lama | Billing salah | Snapshot + test |
| Harga negatif | Kerugian | Validasi |
| Float rounding | Selisih uang | `numeric.Decimal` |
| Cross-school query | Data bocor | `school_id` scoped + test |
| Tanpa invoice/payment | Billing belum lengkap | Fase berikutnya |

## 12. Kriteria selesai AKSAR-50

- [ ] Migration `plans` dan `school_subscriptions` berjalan.
- [ ] `CreatePlan` menyimpan plan valid dan menolak code duplikat/harga negatif.
- [ ] `PriceSubscription` benar untuk kombinasi komponen.
- [ ] `SubscribeSchool` menyimpan snapshot dan menolak sekolah/plan tidak valid atau subscription aktif kedua.
- [ ] `CancelSubscription` mengubah status dan `ends_at`.
- [ ] Snapshot tidak berubah saat harga plan berubah.
- [ ] Subscription sekolah lain tidak terlihat.
- [ ] Semua check proyek lulus.

## 13. Rencana test

### 13.1 Package `platform`

File: `modules/platform/billing_test.go`, package `platform_test`.

| Test | Isi |
| --- | --- |
| `TestPriceSubscription` | Student/teacher/staff, nol, custom |
| `TestCreatePlan` | Tersimpan |
| `TestCreatePlanRejectsDuplicateCode` | `422` |
| `TestCreatePlanRejectsNegativePrice` | `422` |
| `TestCreatePlanNormalizesCurrency` | Lowercase → uppercase |
| `TestSubscribeSchoolSnapshotsPrice` | Snapshot total |
| `TestSnapshotDoesNotFollowPlanPriceChange` | Update plan, snapshot tetap |
| `TestSubscribeRejectsSecondActive` | `422` |
| `TestSubscribeRejectsInactivePlan` | `422` |
| `TestSubscribeRejectsUnknownSchool` | `404` |
| `TestCancelSubscription` | Status + `ends_at` |
| `TestCancelRejectsInvalidDate` | `422` |
| `TestSubscriptionsAreSchoolScoped` | A vs B |

### 13.2 Test yang tidak dijalankan

- Invoice, payment, provider webhook, proration, refund, entitlement/quota, usage, dunning, reports, PDF, UI.

## 14. Rencana implementasi file

- `modules/platform/database/migrations/2026_12_12_000400_platform_create_plans_table.go`
- `modules/platform/database/migrations/2026_12_12_000410_platform_create_school_subscriptions_table.go`
- `modules/platform/database/migrations/migrations.go`
- `modules/platform/models/plan.go`
- `modules/platform/models/school_subscription.go`
- `modules/platform/database/factories/plan.go`
- `modules/platform/database/factories/school_subscription.go`
- `modules/platform/billing.go`
- `modules/platform/billing_test.go`
- `modules/platform/module.go` (daftar tabel)

## 15. Keputusan terbuka

| Item | Status | Pemilik berikutnya |
| --- | --- | --- |
| Billing period final, multi-currency, pajak | **`Belum ditetapkan`** | `subscription_billing` v2 |
| Invoice/payment/receipt/refund/credit | **`Belum ditetapkan`** | `subscription_billing` v2 |
| Payment provider dan webhook | **`Belum ditetapkan`** | `subscription_billing` v2 |
| Proration, upgrade/downgrade, renewal | **`Belum ditetapkan`** | `subscription_billing` v2 |
| Dunning, grace, suspension/reactivation | **`Belum ditetapkan`** | `subscription_billing` v2 |
| Entitlement, quota, usage | **`Belum ditetapkan`** | `feature_flags_entitlements` |
| Permission matrix billing | **`Belum ditetapkan`** | `roles_permissions` v2 |
| Reports/metrics | **`Belum ditetapkan`** | `reporting_analytics` |
| Audit billing | **`Belum ditetapkan`** | `audit_logs` |
| UI portal billing | **`Belum ditetapkan`** | `platform_admin_portal` / `school_admin_portal` |
