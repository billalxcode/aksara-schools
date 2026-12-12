---
title: "School Settings Implementation"
feature: "school_settings"
slug: "school_settings"
version: "v1"
status: "draft"
created_at: "2026-12-12T15:40:00Z"
updated_at: "2026-12-12T15:40:00Z"
document_type: "implementation_specification"
project: "aksara-schools"
product: "SaaS School Management System"
tenant_model: "school"
architecture: "shared_database_multi_tenant"
scope: "full_feature"
language: "id"
audience:
  - school_admin
  - platform_admin
  - developer
  - security
priority: "high"
owner: "user"
requested_by: "user"
source: "user_brainstorming_request"
related_features:
  - multi_tenancy
  - roles_permissions
  - branding_theming
  - localization_internationalization
  - workflows_automation
  - custom_fields
dependencies:
  - multi_tenancy
  - roles_permissions
tags:
  - settings
  - tenant-config
  - preferences
supersedes: null
superseded_by: null
change_summary: "Spesifikasi implementasi pertama school_settings: tabel school_settings per sekolah, API baca/tulis bertipe, fallback default, lock platform, validasi key, permission terpisah, tenant isolation, kriteria, dan rencana test backend untuk AKSAR-24 sampai AKSAR-27."
versioning_policy: "Do not overwrite; create v2/v3 for changes."
---

# School Settings — Implementation Specification v1

Spesifikasi ini menerjemahkan keputusan user pada `.caches/brainstromings/school_settings/v1.md` menjadi rancangan implementasi backend untuk tugas AKSAR-24 sampai AKSAR-27.

## 1. Ringkasan

Tujuan fase ini (backend saja, tanpa halaman baru):

1. Tabel `school_settings` per sekolah dengan `group`, `key`, `value` JSONB, dan `is_locked`.
2. API baca/tulis bertipe: `platform.Setting[T]`, `platform.SetSetting[T]`, `platform.DeleteSetting`.
3. Fallback default di code; override per sekolah.
4. Setting yang dikunci platform tidak dapat diubah atau dihapus sekolah.
5. Permission terpisah `platform.settings.update` melalui policy.
6. Test isolasi sekolah, validasi, lock, dan policy.

Fase ini sengaja **tidak** membangun:

- Tabel `platform_settings` dan default tersimpan di database.
- Daftar setting final per kategori dan field name final.
- Skema validasi per setting, preview, reset massal, import/export, rollback, versioning.
- Approval perubahan setting sensitif.
- Snapshot setting untuk dokumen historis.
- Cache antar request dan invalidasi.
- Per-role/per-user/per-campus/class/subject setting.
- Enkripsi nilai rahasia.
- Audit perubahan (menunggu `audit_logs`).
- Route, UI, form settings.

Semua yang belum diputuskan ditandai **`Belum ditetapkan`**.

## 2. Sumber keputusan dan aturan kepatuhan

| Sumber | Dipakai untuk |
| --- | --- |
| `.caches/brainstromings/school_settings/v1.md` | Grup MVP, inheritance platform default + override, semester, grading, attendance, komunikasi, security |
| `.caches/brainstromings/database_schema/v1.md` | Kolom `school_settings` |
| `.caches/brainstromings/multi_tenancy/v1.md` + `implementation-v1.md` | Tenant context dan isolasi |
| `.caches/brainstromings/roles_permissions/v1.md` + `implementation-v1.md` | Permission, policy, default deny |
| `go.laravel.com v0.3.0` docs | `models.md`, `queries.md`, `schema.md`, `authorization.md`, `testing.md` |

Aturan:

- Keputusan user pada `v1` tidak diubah.
- Setiap default teknis diberi label **DEFAULT TEKNIS**.
- Hal yang tidak diputuskan diberi label **`Belum ditetapkan`**.

## 3. Ruang lingkup dan fase

| Fase | Cakupan | Status |
| --- | --- | --- |
| AKSAR-24 | Spesifikasi ini | Dikerjakan |
| AKSAR-25 | Tabel, model, API setting, permission key, policy, test dasar | Menunggu AKSAR-24 |
| AKSAR-26 | Test matrix setting, isolasi, lock, policy, check proyek | Menunggu AKSAR-25 |
| AKSAR-27 | Review kesiapan, risiko, readback | Menunggu AKSAR-26 |
| Fase lanjutan | Daftar setting final, validasi, preview/reset/import, approval, snapshot, cache, per-role, UI | `Belum ditetapkan` |

## 4. Pemetaan fungsi

| ID | Fungsi | Komponen | Modul |
| --- | --- | --- | --- |
| F1 | Penyimpanan setting per sekolah | `school_settings` | `platform` |
| F2 | Baca setting bertipe + fallback | `platform.Setting[T]` | `platform` |
| F3 | Tulis setting per sekolah | `platform.SetSetting[T]` | `platform` |
| F4 | Hapus override (kembali ke default) | `platform.DeleteSetting` | `platform` |
| F5 | Lock platform | `is_locked` + penolakan di tulis/hapus | `platform` |
| F6 | Permission terpisah | `platform.PermissionSettingsUpdate` | `platform` |
| F7 | Policy update | `policies.UpdateSettings` | app `policies` |
| F8 | Tenant isolation | `SchoolID(ctx)` + unique per sekolah | `platform` |

## 5. Pengguna dan permission

| Pengguna | Dampak |
| --- | --- |
| `school_admin` | Mengubah setting sekolah bila role memiliki `platform.settings.update`. |
| Guru/staff/siswa/orang tua | Hanya bila diberi permission; default tidak. |
| `platform_admin` | Tidak mendapat akses data tenant tanpa membership. |
| `developer` | Memakai API setting di modul lain. |
| `security` | Memeriksa isolasi, lock, dan default deny. |

- Matrix role untuk `platform.settings.update` **`Belum ditetapkan`**.
- Seeding permission platform ke tabel permission **`Belum ditetapkan`**; test membuat baris lewat factory.

## 6. Data dan model

### 6.1 `school_settings`

| Kolom | Tipe | Constraint |
| --- | --- | --- |
| `id` | bigint identity | PK |
| `school_id` | bigint | FK `schools(id)` cascade |
| `group` | varchar(60) | NOT NULL |
| `key` | varchar(80) | NOT NULL |
| `value` | jsonb | NOT NULL |
| `is_locked` | boolean | NOT NULL DEFAULT false |
| `created_at`, `updated_at` | timestamp UTC | |

Index: `UNIQUE(school_id, group, key)`.

### 6.2 Model

`platform/models.SchoolSetting`:

```go
type SchoolSetting struct {
	ID        int64
	SchoolID  int64
	Group     string
	Key       string
	Value     db.JSON[any]
	IsLocked  bool
	CreatedAt time.Time
	UpdatedAt time.Time
}
```

Nilai tipenya disimpan JSONB dan dibaca ulang oleh `Setting[T]`.

### 6.3 Tidak dibuat

- `platform_settings` (default platform tersimpan), `school_branding`, tabel per-role/per-user setting.
- Kolom enkripsi nilai rahasia.

## 7. API setting

File: `modules/platform/settings.go`.

```go
// Setting reads the school override for group/key, or fallback.
func Setting[T any](ctx context.Context, group, key string, fallback T) (T, error)

// SetSetting stores the school override for group/key.
func SetSetting[T any](ctx context.Context, group, key string, value T) error

// DeleteSetting removes the override, so reads use the fallback again.
func DeleteSetting(ctx context.Context, group, key string) error
```

Aturan:

1. Semua fungsi memakai sekolah dari context (`SchoolID(ctx)`), bukan input.
2. `Setting` mengembalikan `fallback` bila baris tidak ada; error decode dikembalikan.
3. `SetSetting` melakukan upsert berdasarkan `(school_id, group, key)`.
4. `SetSetting` dan `DeleteSetting` menolak baris `is_locked = true` dengan `403`.
5. `DeleteSetting` pada baris yang tidak ada adalah no-op.
6. `group` dan `key` divalidasi `^[a-z][a-z0-9_]*$`, maks 60/80 karakter; invalid `422`.
7. Nilai harus dapat di-marshal JSON.
8. Tidak ada cache pada fase ini; setiap baca memakai query tenant-scoped.
9. Nilai rahasia tidak dienkripsi pada fase ini: jangan simpan secret di setting sampai enkripsi dibangun.

## 8. Policy

File: `policies/school.go`.

```go
func UpdateSettings(school *platformmodels.School) auth.Ability[appmodels.User]
```

Aturan:

1. Wajib permission `platform.settings.update`.
2. Sekolah context harus sama dengan `school`.
3. Default deny; tanpa bypass platform admin.

## 9. Tenant isolation

- Setting sekolah A tidak terlihat oleh context sekolah B.
- Query selalu memuat `school_id` dari context.
- Dua request ke host berbeda tidak berbagi nilai.
- `school_id` pada input tidak pernah dipercaya.

## 10. Keamanan

- Allowlist key dengan pola terbatas.
- Lock platform menang atas keinginan sekolah.
- Nilai JSONB tidak dieksekusi; hanya data.
- Tidak ada secret pada fase ini.
- Permission terpisah dari membership.

## 11. Risiko dan mitigasi

| Risiko | Dampak | Mitigasi |
| --- | --- | --- |
| Cross-school setting | Konfigurasi bocor | school_id dari context + test dua sekolah |
| Setting locked diubah | Platform config rusak | Penolakan `403` + test |
| Key tak terbatas | Data kacau | Pola + panjang maks |
| Nilai salah tipe | Panic/error runtime | Decode error dikembalikan, fallback tidak dipakai diam-diam saat error |
| Secret di setting | Kebocoran | Larangan sampai enkripsi ada |
| Tanpa cache | Performa | Fase performa berikutnya |
| Tanpa audit | Perubahan tidak terlacak | Menunggu `audit_logs` |

## 12. Kriteria selesai AKSAR-25

- [ ] Migration `school_settings` berjalan dan unique per sekolah/group/key.
- [ ] `Setting[T]` mengembalikan override atau fallback.
- [ ] `SetSetting[T]` menyimpan dan menimpa nilai.
- [ ] `DeleteSetting` mengembalikan fallback.
- [ ] Locked setting tidak dapat diubah/dihapus.
- [ ] Key invalid `422`.
- [ ] Tanpa tenant context ditolak.
- [ ] Setting sekolah lain tidak terlihat.
- [ ] Policy allow hanya dengan permission dan sekolah sama.
- [ ] Semua check proyek lulus.

## 13. Rencana test

### 13.1 Package `platform`

File: `modules/platform/settings_test.go`, package `platform_test`.

| Test | Isi |
| --- | --- |
| `TestSetAndGetSetting` | Nilai string dan struct tersimpan/terbaca |
| `TestSettingFallsBack` | Baris tidak ada |
| `TestSettingIsSchoolScoped` | A tidak terlihat B |
| `TestSettingRequiresTenant` | `ErrNoTenant` |
| `TestLockedSettingCannotChangeOrDelete` | `403` |
| `TestDeleteSettingRestoresFallback` | Override hilang |
| `TestSettingRejectsInvalidKey` | `422` |
| `TestSchoolSettingIsUniquePerSchool` | Unique violation |
| `TestUpdateSettingsPolicy` | Allow/deny/other school |

### 13.2 Test yang tidak dijalankan

- Daftar setting final, validasi per setting, preview/reset/import/export, approval, snapshot, cache, per-role/user, enkripsi, audit, UI.

## 14. Rencana implementasi file

- `modules/platform/database/migrations/2026_12_12_000300_platform_create_school_settings_table.go`
- `modules/platform/database/migrations/migrations.go`
- `modules/platform/models/school_setting.go`
- `modules/platform/settings.go`
- `modules/platform/settings_test.go`
- `modules/platform/module.go` (permission key + tabel)
- `policies/school.go`

## 15. Keputusan terbuka

| Item | Status | Pemilik berikutnya |
| --- | --- | --- |
| Daftar setting final per kategori | **`Belum ditetapkan`** | `school_settings` v2 |
| Schema validasi per setting | **`Belum ditetapkan`** | `school_settings` v2 |
| `platform_settings` default di DB | **`Belum ditetapkan`** | `school_settings` v2 |
| Preview, reset, import/export, rollback | **`Belum ditetapkan`** | `school_settings` v2 |
| Approval perubahan sensitif | **`Belum ditetapkan`** | `school_settings` v2 |
| Snapshot untuk dokumen historis | **`Belum ditetapkan`** | `school_settings` v2 |
| Cache dan invalidasi | **`Belum ditetapkan`** | `performance_scalability` |
| Setting per role/user/campus/class/subject | **`Belum ditetapkan`** | `school_settings` v2 |
| Enkripsi nilai rahasia | **`Belum ditetapkan`** | `security_compliance` |
| Audit setting | **`Belum ditetapkan`** | `audit_logs` |
| Route/UI/form | **`Belum ditetapkan`** | `school_admin_portal` |
