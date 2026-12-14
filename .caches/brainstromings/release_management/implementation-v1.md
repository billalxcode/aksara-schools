---
title: "Release Management Implementation"
feature: "release_management"
slug: "release_management"
version: "v1"
status: "draft"
created_at: "2026-12-15T11:00:00Z"
updated_at: "2026-12-15T11:00:00Z"
document_type: "implementation_specification"
project: "aksara-schools"
product: "SaaS School Management System"
tenant_model: "school"
architecture: "shared_database_multi_tenant"
scope: "full_feature"
language: "id"
audience: [platform_admin, developer, qa, sre, school_admin, support]
priority: "high"
owner: "user"
requested_by: "user"
source: "user_brainstorming_request"
related_features: [feature_flags_entitlements, testing_quality_assurance, backup_restore, observability_monitoring, onboarding_help_support]
dependencies: [backup_restore, testing_quality_assurance]
tags: [release, deployment, migration, rollback, versioning]
supersedes: null
superseded_by: null
change_summary: "Spesifikasi implementasi pertama release_management: ledger rilis platform (versi unik, judul, catatan, status draft/published, waktu rilis) dengan API buat/terbitkan/daftar/detail dan test validasi serta publikasi. Rollout, canary, rollback, staging, compatibility, komunikasi, dan support readiness ditunda."
versioning_policy: "Do not overwrite; create v2/v3 for changes."
---

# Release Management Implementation Specification v1

## 1. Ringkasan

Fase ini membangun ledger rilis platform:

1. Tabel `releases` (global platform, bukan data tenant).
2. Versi unik, judul, catatan, status draft/published, waktu rilis.
3. `CreateRelease`, `PublishRelease`, `Releases` (published), `Release` (published atau draft untuk pengelola).
4. Validasi versi/judul/catatan dan transisi publish.
5. Test validasi, publikasi, daftar, detail, dan isolasi antar sekolah tidak berlaku karena katalog platform.

Tidak dibangun: cadence, versioning scheme final, rollout/canary, rollback, staging, compatibility policy, tenant-specific rollout, komunikasi, support readiness, feature flags, migration coordination, backup sebelum rilis, UI.

Semua yang belum diputuskan ditandai **`Belum ditetapkan`**.

## 2. Sumber keputusan

| Sumber | Dipakai untuk |
| --- | --- |
| `.caches/brainstromings/release_management/v1.md` | Cadence, versioning, changelog, audience, breaking changes, rollout, rollback, staging, compatibility, tenant rollout, komunikasi, support |
| `.caches/brainstromings/testing_quality_assurance/implementation-v1.md` | Quality gate sebelum rilis |
| `go.laravel.com v0.3.0` docs | `models.md`, `schema.md`, `testing.md` |

`v1.md` belum memuat keputusan final; slice hanya menyediakan ledger catatan rilis.

## 3. Fase

| Fase | Cakupan | Status |
| --- | --- | --- |
| AKSAR-429 | Spesifikasi ini | Dikerjakan |
| AKSAR-430 | Tabel, model, API, test dasar | Menunggu AKSAR-429 |
| AKSAR-431 | Test matrix validasi/publish/daftar, check proyek | Menunggu AKSAR-430 |
| AKSAR-432 | Review kesiapan, risiko, readback | Menunggu AKSAR-431 |
| Lanjutan | Rollout, canary, rollback, staging, compatibility, tenant rollout, komunikasi, support, UI | `Belum ditetapkan` |

## 4. Fungsi

| ID | Fungsi | Komponen | Modul |
| --- | --- | --- | --- |
| F1 | Ledger rilis | `releases` | `platform` |
| F2 | Buat | `platform.CreateRelease` | `platform` |
| F3 | Terbitkan | `platform.PublishRelease` | `platform` |
| F4 | Daftar/detail | `platform.Releases`, `platform.Release` | `platform` |

## 5. Pengguna dan permission

| Pengguna | Dampak |
| --- | --- |
| Platform admin | Membuat/menerbitkan rilis lewat CLI/route platform `Belum ditetapkan`. |
| Developer/QA/SRE | Membaca catatan rilis. |
| School admin/support | Membaca changelog yang dipublikasikan. |

Tidak ada permission baru pada fase ini: penulisan hanya dari kode platform/CLI, pembacaan memerlukan autentikasi. Gate platform admin untuk mutasi **`Belum ditetapkan`**.

## 6. Data dan model

### 6.1 `releases`

| Kolom | Tipe | Constraint |
| --- | --- | --- |
| `id` | bigint identity | PK |
| `version` | varchar(50) | NOT NULL |
| `title` | varchar(150) | NOT NULL |
| `notes` | text | NULLABLE |
| `status` | varchar(20) | CHECK (`draft`, `published`), DEFAULT `draft` |
| `released_at` | timestamp UTC | NULLABLE |
| `created_by` | bigint | NULLABLE FK `users(id)` null on delete |
| `created_at`, `updated_at` | timestamp UTC | |

Index: `UNIQUE(version)`, `status, released_at`.

**DEFAULT TEKNIS:** tabel global tanpa `school_id` karena catatan rilis adalah katalog platform, bukan data tenant (seperti role bawaan).

### 6.2 Model

`platform/models.Release` dengan enum `ReleaseStatus`.

## 7. API

File: `modules/platform/release.go`.

```go
type ReleaseInput struct {
	Version string
	Title   string
	Notes   string
	CreatedBy *int64
}

func CreateRelease(ctx context.Context, in ReleaseInput) (*models.Release, error)
func PublishRelease(ctx context.Context, id int64) (*models.Release, error)
func Releases(ctx context.Context) ([]models.Release, error)
func Release(ctx context.Context, id int64) (*models.Release, error)
```

Aturan:

1. Versi wajib 1–50, unik → `422`; hanya huruf, angka, titik, plus, minus, garis bawah.
2. Judul wajib 1–150; catatan maks 20000.
3. Status awal `draft`; `PublishRelease` hanya draft → published + `released_at`; kedua `422`.
4. `Releases` hanya yang published, urut terbaru.
5. `Release(id)` mengembalikan published; draft → `404` **DEFAULT TEKNIS** (belum ada gate admin platform).
6. Tidak ada `school_id`; data tidak memuat PII tenant.

## 8. Policy

Tidak ada policy baru. Penulisan adalah operasi platform/CLI; kebijakan gate platform admin **`Belum ditetapkan`**.

## 9. Tenant isolation dan keamanan

- Rilis bersifat platform-wide dan sengaja dibaca semua tenant.
- Tidak ada data sekolah/user di catatan rilis.
- Jangan menulis PII tenant ke catatan rilis.

## 10. Risiko dan mitigasi

| Risiko | Dampak | Mitigasi |
| --- | --- | --- |
| Versi duplikat | Ambiguitas | Unique + test |
| Draft bocor | Informasi belum siap | `Releases`/`Release` hanya published |
| PII di catatan | Kebocoran | Policy penulisan (manusia) |
| Tanpa quality gate | Rilis rusak | CI wajib; proses `Belum ditetapkan` |
| Tanpa rollback | Downtime | `Belum ditetapkan` |

## 11. Kriteria selesai AKSAR-430

- [ ] Migration `releases` berjalan.
- [ ] Rilis dibuat dengan validasi dan status draft.
- [ ] Versi duplikat `422`.
- [ ] Publish mengisi waktu; kedua `422`.
- [ ] Daftar hanya published dan urut.
- [ ] Detail draft `404`; published OK.
- [ ] Semua check proyek lulus.

## 12. Rencana test

### 12.1 Package `platform`

File: `modules/platform/release_test.go`, package `platform_test`.

| Test | Isi |
| --- | --- |
| `TestCreateRelease` | Tersimpan draft |
| `TestReleaseValidates` | Versi/judul/catatan |
| `TestReleaseDuplicateVersion` | `422` |
| `TestPublishRelease` | Published + waktu; kedua `422` |
| `TestReleasesListsPublished` | Draft tidak tampil, urutan |
| `TestReleaseDetailHidesDraft` | `404` untuk draft |
| `TestReleaseDetail` | Published dapat dibaca |

### 12.2 Test yang tidak dijalankan

- Rollout, canary, rollback, staging, compatibility, tenant rollout, komunikasi, support readiness, feature flags, migration coordination, backup, UI.

## 13. Rencana implementasi file

- `modules/platform/database/migrations/2026_12_15_007000_platform_create_releases_table.go`
- `modules/platform/database/migrations/migrations.go`
- `modules/platform/models/release.go`
- `modules/platform/release.go`
- `modules/platform/release_test.go`
- `modules/platform/module.go` (tabel)

## 14. Keputusan terbuka

| Item | Status | Pemilik berikutnya |
| --- | --- | --- |
| Cadence dan versioning scheme | **`Belum ditetapkan`** | `release_management` v2 |
| Changelog audience dan format | **`Belum ditetapkan`** | `release_management` v2 |
| Breaking changes policy | **`Belum ditetapkan`** | `release_management` v2 |
| Rollout/canary/tenant rollout | **`Belum ditetapkan`** | `release_management` v2 |
| Rollback dan staging | **`Belum ditetapkan`** | `release_management` v2 |
| Komunikasi dan support readiness | **`Belum ditetapkan`** | `release_management` v2 |
| Gate platform admin untuk mutasi | **`Belum ditetapkan`** | `platform_administration` v2 |
| UI | **`Belum ditetapkan`** | portal terkait |
