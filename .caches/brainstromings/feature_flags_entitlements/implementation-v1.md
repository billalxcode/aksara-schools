---
title: "Feature Flags & Entitlements Implementation"
feature: "feature_flags_entitlements"
slug: "feature_flags_entitlements"
version: "v1"
status: "draft"
created_at: "2026-12-12T17:00:00Z"
updated_at: "2026-12-12T17:00:00Z"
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
  - product
  - developer
  - qa
priority: "high"
owner: "user"
requested_by: "user"
source: "user_brainstorming_request"
related_features:
  - multi_tenancy
  - subscription_billing
  - roles_permissions
  - release_management
dependencies:
  - multi_tenancy
  - roles_permissions
tags:
  - feature-flags
  - entitlements
  - rollout
  - plans
supersedes: null
superseded_by: null
change_summary: "Spesifikasi implementasi pertama feature_flags_entitlements: aktivasi modul per sekolah, feature flag platform default + override sekolah, rollout persentase deterministik, gate middleware backend, aksi enable/disable/set, kriteria, dan rencana test untuk AKSAR-54 sampai AKSAR-57."
versioning_policy: "Do not overwrite; create v2/v3 for changes."
---

# Feature Flags & Entitlements — Implementation Specification v1

Spesifikasi ini menerjemahkan keputusan user pada `.caches/brainstromings/feature_flags_entitlements/v1.md` dan `module_architecture/v1.md` menjadi rancangan implementasi backend untuk tugas AKSAR-54 sampai AKSAR-57.

## 1. Ringkasan

Tujuan fase ini (backend saja, tanpa halaman baru):

1. Tabel `school_modules` untuk aktivasi modul per sekolah.
2. Tabel `feature_flags` untuk platform default dan override sekolah, termasuk rollout persentase.
3. Resolusi `platform.ModuleEnabled(ctx, key)` dan `platform.FeatureEnabled(ctx, key)` dengan default deny.
4. Gate middleware `platform.RequireModule{Key}` dan `platform.RequireFeature{Key}` untuk route tenant.
5. Aksi platform admin: `EnableModule`, `DisableModule`, `SetFeatureFlag`.
6. Test presedensi, rollout deterministik, isolasi sekolah, unique, gate, dan validasi.

Fase ini sengaja **tidak** membangun:

- Entitlement plan (plan includes feature), add-on, trial, beta, quota, usage, overage.
- Per-role/per-user/per-period/per-event targeting dan allowlist/denylist.
- Emergency kill switch UI dan approval.
- Disabled Inertia page dengan CTA, upgrade prompt, atau read-only mode.
- Cache antar request dan invalidasi terdistribusi.
- Audit, version history, rollback, dan change diff.
- Modul dependency/conflict resolution di luar metadata registry.
- UI/portal.

Semua yang belum diputuskan ditandai **`Belum ditetapkan`**.

## 2. Sumber keputusan dan aturan kepatuhan

| Sumber | Dipakai untuk |
| --- | --- |
| `.caches/brainstromings/feature_flags_entitlements/v1.md` | Pemisahan feature/entitlement/permission/quota, override, presedensi, kill switch, disabled UX, retention, audit |
| `.caches/brainstromings/module_architecture/v1.md` | `school_modules`, gate runtime backend, required modules, shared props |
| `.caches/brainstromings/subscription_billing/implementation-v1.md` | Plan dan subscription yang menjadi dasar entitlement nanti |
| `.caches/brainstromings/multi_tenancy/v1.md` + `implementation-v1.md` | Tenant context dan isolasi |
| `.caches/brainstromings/database_schema/v1.md` | Kolom `feature_flags` dan `entitlement_quotas` |
| `go.laravel.com v0.3.0` docs | `models.md`, `schema.md`, `queries.md`, `testing.md` |

Aturan:

- Keputusan user pada `v1` tidak diubah.
- Setiap default teknis diberi label **DEFAULT TEKNIS**.
- Yang tidak diputuskan diberi label **`Belum ditetapkan`**.

## 3. Ruang lingkup dan fase

| Fase | Cakupan | Status |
| --- | --- | --- |
| AKSAR-54 | Spesifikasi ini | Dikerjakan |
| AKSAR-55 | Tabel, model, resolusi, gate, aksi, test dasar | Menunggu AKSAR-54 |
| AKSAR-56 | Test matrix presedensi, rollout, isolasi, gate, check proyek | Menunggu AKSAR-55 |
| AKSAR-57 | Review kesiapan, risiko, readback | Menunggu AKSAR-56 |
| Fase lanjutan | Entitlement plan, quota/usage, targeting lanjutan, disabled UX, cache, audit, UI | `Belum ditetapkan` |

## 4. Pemetaan fungsi

| ID | Fungsi | Komponen | Modul |
| --- | --- | --- | --- |
| F1 | Aktivasi modul per sekolah | `school_modules` | `platform` |
| F2 | Feature flag default + override | `feature_flags` | `platform` |
| F3 | Resolusi modul | `platform.ModuleEnabled` | `platform` |
| F4 | Resolusi feature + rollout | `platform.FeatureEnabled` | `platform` |
| F5 | Gate route modul | `platform.RequireModule` | `platform` |
| F6 | Gate route feature | `platform.RequireFeature` | `platform` |
| F7 | Aksi platform admin | `EnableModule`, `DisableModule`, `SetFeatureFlag` | `platform` |
| F8 | Default deny + isolasi sekolah | Resolver + test | `platform` |

## 5. Pengguna dan permission

| Pengguna | Dampak |
| --- | --- |
| `platform_admin` | Mengaktifkan/menonaktifkan modul sekolah dan mengatur feature flag lewat aksi, dengan gate `RequirePlatformAdmin{Roles: admin}` saat route dibuat. |
| `platform_support` | Tidak mengubah flag/modul. |
| `school_admin` | Melihat fitur aktif; perubahan override sekolah **`Belum ditetapkan`**. |
| Guru/staff/siswa/orang tua | Hanya memakai fitur yang lolos gate + permission. |
| `developer` | Memakai resolver dan middleware. |
| `qa` | Menjalankan matriks test. |

- Permission tenant untuk mengelola modul/flag **`Belum ditetapkan`** (matrix role belum ada).
- Platform admin tetap tidak mendapat akses data tenant tanpa membership; flag bukan akses data.

## 6. Data dan model

### 6.1 `school_modules`

| Kolom | Tipe | Constraint |
| --- | --- | --- |
| `id` | bigint identity | PK |
| `school_id` | bigint | FK `schools(id)` cascade |
| `module_key` | varchar(40) | NOT NULL |
| `status` | varchar(20) | CHECK (`enabled`, `disabled`) |
| `reason` | varchar(255) | NULLABLE |
| `created_at`, `updated_at` | timestamp UTC | |

Index: `UNIQUE(school_id, module_key)`.

### 6.2 `feature_flags`

| Kolom | Tipe | Constraint |
| --- | --- | --- |
| `id` | bigint identity | PK |
| `school_id` | bigint | NULLABLE FK `schools(id)` cascade |
| `key` | varchar(80) | NOT NULL |
| `enabled` | boolean | NOT NULL DEFAULT false |
| `rollout_percent` | smallint | NOT NULL DEFAULT 100, CHECK 0–100 |
| `created_at`, `updated_at` | timestamp UTC | |

Index:

- `UNIQUE (key) WHERE school_id IS NULL` (platform default).
- `UNIQUE (school_id, key) WHERE school_id IS NOT NULL` (partial, raw SQL).

`school_id NULL` berarti default platform; terisi berarti override sekolah.

### 6.3 Model

- `platform/models.SchoolModule` dengan enum `ModuleStatus`.
- `platform/models/FeatureFlag` dengan `SchoolID *int64` dan relasi `School`.
- Factory `SchoolModule`, `FeatureFlag`, state `PlatformDefault`.

## 7. Resolusi

File: `modules/platform/features.go`.

```go
func ModuleEnabled(ctx context.Context, key string) (bool, error)
func FeatureEnabled(ctx context.Context, key string) (bool, error)
```

Aturan modul:

1. Sekolah dari `SchoolID(ctx)`.
2. Baris `school_modules` dicari `(school_id, module_key)`.
3. Tidak ada baris → `false` (default deny; aktivasi eksplisit).
4. `status = enabled` → `true`; selain itu `false`.
5. Modul `required` di registry tidak memanggil gate ini; mereka selalu aktif.

Aturan feature:

1. Sekolah dari context.
2. Baca default platform (`school_id IS NULL`) dan override sekolah.
3. Default platform `enabled = false` → `false` (kill switch menang).
4. Override sekolah `enabled = false` → `false` (sekolah dapat mempersempit).
5. Tidak ada default platform → `false` (tidak dapat melebar melewati platform).
6. Rollout efektif = minimum rollout default dan override yang ada.
7. Rollout 0 → `false`; rollout 100 → `true`.
8. Selain itu bucket deterministik `fnv32a(key + ":" + schoolID) % 100 < rollout`; hasil stabil untuk sekolah dan key yang sama.
9. Default deny, tidak membaca body/query.

## 8. Gate middleware

```go
type RequireModule struct{ Key string }
type RequireFeature struct{ Key string }
```

- Dijalankan setelah tenant resolve (dan auth/membership bila route tenant).
- Gagal → `403` dengan kode `module_disabled` atau `feature_disabled`, pesan Bahasa Indonesia.
- JSON untuk `ExpectsJSON`, halaman error untuk web.
- Error database → `web.Fail`.
- Gate tidak menggantikan permission check.

## 9. Aksi platform admin

File: `modules/platform/features.go`.

```go
func EnableModule(ctx context.Context, schoolID int64, key, reason string) (*models.SchoolModule, error)
func DisableModule(ctx context.Context, schoolID int64, key, reason string) (*models.SchoolModule, error)
func SetFeatureFlag(ctx context.Context, schoolID *int64, key string, enabled bool, rollout int) (*models.FeatureFlag, error)
```

Aturan:

1. Key divalidasi `^[a-z][a-z0-9_]*(\.[a-z][a-z0-9_]*)*$`, maks 40 untuk modul dan 80 untuk feature.
2. `schoolID` harus ada di tabel `schools`; tidak ada → `404`.
3. `rollout` harus 0–100; selain itu `422`.
4. Upsert berdasarkan scope; unique violation → `422`.
5. `reason` di-trim, maks 255, boleh kosong.
6. Tidak ada audit pada fase ini.

## 10. Tenant isolation

- Baris modul/flag sekolah A tidak terlihat dari context sekolah B.
- Default platform bersifat global dan sengaja dibaca semua sekolah.
- Override sekolah tidak pernah dibaca sebagai default platform.
- `school_id` dari input hanya dipakai aksi platform admin yang eksplisit, bukan resolver.

## 11. Keamanan

- Default deny untuk modul dan feature.
- Kill switch platform menang.
- Sekolah tidak dapat melebar melewati default platform.
- Gate ditegakkan backend, bukan UI.
- Job/event di luar request wajib memuat `school_id` dan memanggil resolver dengan context sekolah (pola `WithSchoolID`).
- Tidak ada secret pada tabel flag.

## 12. Risiko dan mitigasi

| Risiko | Dampak | Mitigasi |
| --- | --- | --- |
| Feature bocor ke sekolah lain | Akses ilegal | Context + test dua sekolah |
| Default allow | Akses ilegal | Default deny + test |
| Sekolah melebar melewati plan | Bypass | Minimum rollout + kill switch |
| Rollout tidak stabil | User kehilangan akses acak | FNV deterministik + test |
| UI-only gate | Bypass | Middleware backend |
| Unique partial salah | Dua default | Raw partial index + test |
| Tanpa cache | Performa | Fase performa |

## 13. Kriteria selesai AKSAR-55

- [ ] Migration `school_modules` dan `feature_flags` berjalan dengan unique yang benar.
- [ ] `ModuleEnabled` default false, true setelah enable, false setelah disable.
- [ ] `FeatureEnabled` default deny; platform off menang; sekolah off menang; rollout 0/100 benar.
- [ ] Rollout deterministik stabil.
- [ ] `RequireModule` dan `RequireFeature` allow/deny.
- [ ] Aksi enable/disable/set berjalan dan menolak key/school/rollout invalid.
- [ ] Isolasi dua sekolah terbukti.
- [ ] Semua check proyek lulus.

## 14. Rencana test

### 14.1 Package `platform`

File: `modules/platform/features_test.go`, package `platform_test`.

| Test | Isi |
| --- | --- |
| `TestModuleEnabledDefaultsOff` | Tanpa baris |
| `TestEnableAndDisableModule` | Status berubah, reason tersimpan |
| `TestModuleIsSchoolScoped` | A tidak terlihat B |
| `TestModuleUniquePerSchool` | Unique violation |
| `TestFeatureEnabledDefaultsOff` | Tanpa baris |
| `TestPlatformKillSwitchWins` | Platform off + school on → false |
| `TestSchoolCanRestrict` | Platform on + school off → false |
| `TestSchoolCannotWiden` | Tanpa default platform → false walau school on |
| `TestRolloutPercent` | 0 → false, 100 → true, bucket stabil |
| `TestFeatureRolloutUsesMinimum` | Platform 50 + school 100 tetap ≤ 50 |
| `TestSetFeatureFlagValidates` | Key invalid, rollout 101, sekolah tidak dikenal |
| `TestRequireModuleMiddleware` | Allow/deny |
| `TestRequireFeatureMiddleware` | Allow/deny |
| `TestFeatureIsSchoolScoped` | Override A tidak terlihat B |

### 14.2 Test yang tidak dijalankan

- Entitlement plan, quota/usage, targeting role/user/period, disabled UX, cache, audit, versioning, UI.

## 15. Rencana implementasi file

- `modules/platform/database/migrations/2026_12_12_000500_platform_create_school_modules_table.go`
- `modules/platform/database/migrations/2026_12_12_000510_platform_create_feature_flags_table.go`
- `modules/platform/database/migrations/migrations.go`
- `modules/platform/models/school_module.go`
- `modules/platform/models/feature_flag.go`
- `modules/platform/database/factories/school_module.go`
- `modules/platform/database/factories/feature_flag.go`
- `modules/platform/features.go`
- `modules/platform/features_test.go`
- `modules/platform/module.go` (daftar tabel)

## 16. Keputusan terbuka

| Item | Status | Pemilik berikutnya |
| --- | --- | --- |
| Feature list final dan module keys | **`Belum ditetapkan`** | `module_architecture` v2 |
| Entitlement per plan/add-on/trial/beta | **`Belum ditetapkan`** | `feature_flags_entitlements` v2 |
| Quota, usage, overage | **`Belum ditetapkan`** | `feature_flags_entitlements` v2 |
| Targeting role/user/period/event, allowlist/denylist | **`Belum ditetapkan`** | `feature_flags_entitlements` v2 |
| Disabled UX, CTA, upgrade prompt, read-only mode | **`Belum ditetapkan`** | `platform_admin_portal` / `school_admin_portal` |
| Cache dan invalidasi | **`Belum ditetapkan`** | `performance_scalability` |
| Audit, version, rollback | **`Belum ditetapkan`** | `audit_logs` + `feature_flags_entitlements` v2 |
| Permission matrix pengelolaan flag | **`Belum ditetapkan`** | `roles_permissions` v2 |
| Kill switch approval dan UI | **`Belum ditetapkan`** | `platform_admin_portal` |
