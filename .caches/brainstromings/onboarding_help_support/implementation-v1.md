---
title: "Onboarding, Help & Support Implementation"
feature: "onboarding_help_support"
slug: "onboarding_help_support"
version: "v1"
status: "draft"
created_at: "2026-12-13T08:45:00Z"
updated_at: "2026-12-13T08:45:00Z"
document_type: "implementation_specification"
project: "aksara-schools"
product: "SaaS School Management System"
tenant_model: "school"
architecture: "shared_database_multi_tenant"
scope: "full_feature"
language: "id"
audience:
  - school_admin
  - teacher
  - student
  - parent
  - platform_admin
  - support
  - developer
priority: "high"
owner: "user"
requested_by: "user"
source: "user_brainstorming_request"
related_features:
  - tenant_provisioning
  - user_accounts_authentication
  - school_settings
  - branding_theming
  - data_migration
dependencies:
  - tenant_provisioning
  - roles_permissions
  - notifications
tags:
  - onboarding
  - help
  - support
  - documentation
supersedes: null
superseded_by: null
change_summary: "Spesifikasi implementasi pertama onboarding_help_support: checklist onboarding per sekolah dari katalog sementara di code, progres, complete/skip, isolasi sekolah, kriteria, dan rencana test backend untuk AKSAR-144 sampai AKSAR-147. Help center dan support ticket ditunda."
versioning_policy: "Do not overwrite; create v2/v3 for changes."
---

# Onboarding, Help & Support — Implementation Specification v1

`.caches/brainstromings/onboarding_help_support/v1.md` belum mencatat keputusan final. Spesifikasi ini membangun **checklist onboarding per sekolah** sebagai mekanik inti, dengan katalog langkah sementara yang diberi label DEFAULT TEKNIS. Help center, tur, dan support ticket tetap **`Belum ditetapkan`**.

## 1. Ringkasan

Tujuan fase ini (backend saja, tanpa halaman baru):

1. Tabel `school_onboarding_steps` per sekolah.
2. Katalog langkah onboarding di code (sementara).
3. API `Onboarding` (progres + item), `CompleteOnboardingStep`, `SkipOnboardingStep`.
4. Idempotensi complete dan isolasi sekolah.
5. Test progres, status, idempotensi, validasi, dan tenant.

Fase ini sengaja **tidak** membangun:

- Daftar langkah final per role dan urutan wajib.
- Setup wizard, guided tour, tooltip, video/PDF guide.
- Help center, FAQ, pencarian bantuan, changelog, release notes, status page.
- Support ticket, SLA, prioritas, assignment, attachment, diagnostics.
- Impersonation/akses tenant oleh support (tidak dibangun).
- Sample/demo data dan penghapusannya.
- Feedback, feature request, community, live chat.
- Reminder/nudge otomatis, notifikasi, dan assignment onboarding.
- Onboarding progress per user (fase ini per sekolah).
- Localization, aksesibilitas, dan UI onboarding.

Semua yang belum diputuskan ditandai **`Belum ditetapkan`**.

## 2. Sumber keputusan dan aturan kepatuhan

| Sumber | Dipakai untuk |
| --- | --- |
| `.caches/brainstromings/onboarding_help_support/v1.md` | Daftar pertanyaan onboarding, help, support |
| `.caches/brainstromings/tenant_provisioning/implementation-v1.md` | Sekolah baru dan admin awal |
| `.caches/brainstromings/roles_permissions/implementation-v1.md` | Membership dan permission |
| `.caches/brainstromings/multi_tenancy/implementation-v1.md` | Tenant context |
| `go.laravel.com v0.3.0` docs | `models.md`, `schema.md`, `testing.md` |

Aturan:

- Keputusan user pada `v1` tidak diubah; belum ada keputusan final yang bisa dilanggar.
- Setiap default teknis diberi label **DEFAULT TEKNIS**.
- Yang tidak diputuskan diberi label **`Belum ditetapkan`**.

## 3. Ruang lingkup dan fase

| Fase | Cakupan | Status |
| --- | --- | --- |
| AKSAR-144 | Spesifikasi ini | Dikerjakan |
| AKSAR-145 | Tabel, model, katalog, API, test dasar | Menunggu AKSAR-144 |
| AKSAR-146 | Test matrix progres/status/isolasi/validasi, check proyek | Menunggu AKSAR-145 |
| AKSAR-147 | Review kesiapan, risiko, readback | Menunggu AKSAR-146 |
| Fase lanjutan | Wizard, help center, support, sample data, reminder, UI | `Belum ditetapkan` |

## 4. Pemetaan fungsi

| ID | Fungsi | Komponen | Modul |
| --- | --- | --- | --- |
| F1 | Penyimpanan langkah | `school_onboarding_steps` | `platform` |
| F2 | Katalog langkah | `onboardingCatalog` | `platform` |
| F3 | Progres + daftar | `platform.Onboarding` | `platform` |
| F4 | Selesaikan langkah | `platform.CompleteOnboardingStep` | `platform` |
| F5 | Lewati langkah | `platform.SkipOnboardingStep` | `platform` |
| F6 | Isolasi sekolah | `school_id` context | `platform` |

## 5. Pengguna dan permission

| Pengguna | Dampak |
| --- | --- |
| `school_admin` | Menyelesaikan/melewati langkah onboarding sekolahnya. |
| Guru/staff | Hanya bila route mengizinkan; matrix **`Belum ditetapkan`**. |
| Platform admin | Tidak mendapat akses tenant tanpa membership. |
| `support` | Tidak mengakses onboarding tenant. |
| `developer` | Memakai API dan test. |

- Permission khusus onboarding **`Belum ditetapkan`**; route wajib memasang `RequireMembership`.
- Aksi memakai user saat ini sebagai `completed_by`.

## 6. Data dan model

### 6.1 `school_onboarding_steps`

| Kolom | Tipe | Constraint |
| --- | --- | --- |
| `id` | bigint identity | PK |
| `school_id` | bigint | FK `schools(id)` cascade |
| `step_key` | varchar(60) | NOT NULL |
| `status` | varchar(20) | CHECK (`pending`, `completed`, `skipped`), DEFAULT `pending` |
| `completed_at` | timestamp UTC | NULLABLE |
| `completed_by` | bigint | NULLABLE FK `users(id)` null on delete |
| `created_at`, `updated_at` | timestamp UTC | |

Index: `UNIQUE(school_id, step_key)`.

- Baris hanya dibuat saat langkah diselesaikan/dilewati; langkah lain dianggap `pending`.
- Tidak ada `title`/`description` di database: katalog adalah definisi Go.

### 6.2 Model

`platform/models.SchoolOnboardingStep` dengan enum `OnboardingStatus`.

## 7. Katalog langkah

**DEFAULT TEKNIS:** katalog sementara di `modules/platform/onboarding.go`:

| Key | Judul |
| --- | --- |
| `school_profile` | Lengkapi profil sekolah |
| `branding` | Atur branding |
| `domains` | Siapkan domain |
| `admin_users` | Tambahkan admin |
| `roles_review` | Tinjau role |
| `calendar_setup` | Isi kalender |
| `feature_selection` | Pilih fitur |
| `data_import` | Impor data awal |

Urutan, langkah wajib, dan langkah per role final **`Belum ditetapkan`**.

## 8. API onboarding

File: `modules/platform/onboarding.go`.

```go
type OnboardingItem struct {
	Key         string
	Title       string
	Description string
	Status      models.OnboardingStatus
	CompletedAt *time.Time
}

type OnboardingSummary struct {
	Completed int
	Total     int
	Items     []OnboardingItem
}

func Onboarding(ctx context.Context) (OnboardingSummary, error)
func CompleteOnboardingStep(ctx context.Context, key string) (*models.SchoolOnboardingStep, error)
func SkipOnboardingStep(ctx context.Context, key string) (*models.SchoolOnboardingStep, error)
```

Aturan:

1. Sekolah dari context; user saat ini wajib (`401` bila tidak ada).
2. Key harus ada di katalog; selain itu `404`.
3. Complete/Skip upsert baris `(school_id, step_key)`.
4. Complete idempotent: bila sudah completed, kembalikan baris tanpa mengubah timestamp.
5. Skip pada langkah completed tidak menurunkan status: **DEFAULT TEKNIS** completed tetap completed.
6. Complete pada langkah skipped mengubah ke completed.
7. `Completed` menghitung status `completed`; `Total` = jumlah katalog.
8. `Items` selalu berisi seluruh katalog dengan status efektif (`pending` bila belum ada baris).
9. Tidak ada input `school_id`.

## 9. Tenant isolation dan keamanan

- Semua baris dan query memakai sekolah context.
- Onboarding sekolah A tidak terlihat B.
- Tidak ada data sensitif.
- Tidak ada akses platform admin tanpa membership.

## 10. Risiko dan mitigasi

| Risiko | Dampak | Mitigasi |
| --- | --- | --- |
| Lintas sekolah | Kebocoran progres | Context + unique + test |
| Katalog terlalu banyak | Onboarding membebani | Katalog sementara; final `Belum ditetapkan` |
| Status tidak konsisten | Progres salah | Aturan transisi + test |
| Tanpa reminder | Admin tidak menyelesaikan | `Belum ditetapkan` |
| Tanpa audit | Tidak terlacak | `Belum ditetapkan` |

## 11. Kriteria selesai AKSAR-145

- [ ] Migration berjalan dengan unique sekolah+langkah.
- [ ] `Onboarding` menampilkan seluruh katalog `pending` sebelum ada aksi.
- [ ] Complete mengisi status, waktu, dan user.
- [ ] Complete idempotent.
- [ ] Skip mengisi status dan tidak dihitung completed.
- [ ] Complete setelah skip mengubah ke completed.
- [ ] Key tidak dikenal `404`.
- [ ] Tanpa user/tenant ditolak.
- [ ] Isolasi sekolah terbukti.
- [ ] Semua check proyek lulus.

## 12. Rencana test

### 12.1 Package `platform`

File: `modules/platform/onboarding_test.go`, package `platform_test`.

| Test | Isi |
| --- | --- |
| `TestOnboardingStartsPending` | Total katalog, semua pending |
| `TestCompleteOnboardingStep` | Status, waktu, user |
| `TestCompleteIsIdempotent` | Timestamp tidak berubah |
| `TestSkipOnboardingStep` | Skipped, tidak dihitung completed |
| `TestCompleteAfterSkip` | Menjadi completed |
| `TestSkipKeepsCompleted` | Tidak menurunkan status |
| `TestUnknownStep` | `404` |
| `TestOnboardingIsSchoolScoped` | A vs B |
| `TestOnboardingRequiresUser` | `401` |
| `TestOnboardingRequiresTenant` | Error tanpa tenant |

### 12.2 Test yang tidak dijalankan

- Wizard, help center, support ticket, sample data, reminder, localization, accessibility, UI.

## 13. Rencana implementasi file

- `modules/platform/database/migrations/2026_12_13_002000_platform_create_school_onboarding_steps_table.go`
- `modules/platform/database/migrations/migrations.go`
- `modules/platform/models/school_onboarding_step.go`
- `modules/platform/onboarding.go`
- `modules/platform/onboarding_test.go`
- `modules/platform/module.go` (daftar tabel)

## 14. Keputusan terbuka

| Item | Status | Pemilik berikutnya |
| --- | --- | --- |
| Checklist final per role dan langkah wajib | **`Belum ditetapkan`** | `onboarding_help_support` v2 |
| Setup wizard dan guided tour | **`Belum ditetapkan`** | portal terkait |
| Sample/demo data dan penghapusan | **`Belum ditetapkan`** | `onboarding_help_support` v2 |
| Help center, FAQ, search, changelog, status page | **`Belum ditetapkan`** | `onboarding_help_support` v2 |
| Support ticket, SLA, priority, assignment, diagnostics | **`Belum ditetapkan`** | `platform_administration` v2 |
| Feedback, feature request, community, live chat | **`Belum ditetapkan`** | `onboarding_help_support` v2 |
| Reminder dan notifikasi onboarding | **`Belum ditetapkan`** | `notifications` v2 |
| Progres per user | **`Belum ditetapkan`** | `onboarding_help_support` v2 |
| Localization dan accessibility | **`Belum ditetapkan`** | `localization_internationalization` + `accessibility_ux` |
| UI onboarding | **`Belum ditetapkan`** | portal terkait |
