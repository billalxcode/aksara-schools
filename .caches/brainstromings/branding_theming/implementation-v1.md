---
title: "Branding & Theming Implementation"
feature: "branding_theming"
slug: "branding_theming"
version: "v1"
status: "draft"
created_at: "2026-12-12T17:25:00Z"
updated_at: "2026-12-12T17:25:00Z"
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
  - student
  - parent
  - teacher
  - developer
  - qa
priority: "high"
owner: "user"
requested_by: "user"
source: "user_brainstorming_request"
related_features:
  - multi_tenancy
  - school_settings
  - custom_domains
  - templates_documents
  - accessibility_ux
dependencies:
  - file_documents
  - multi_tenancy
tags:
  - branding
  - theme
  - white-label
  - tenant
supersedes: null
superseded_by: null
change_summary: "Spesifikasi implementasi pertama branding_theming: identitas branding per sekolah, preset theme sebagai kontrak frontend, fallback platform, shared prop Inertia, permission + policy, penundaan asset sampai file_documents, kriteria, dan rencana test backend untuk AKSAR-59 sampai AKSAR-62."
versioning_policy: "Do not overwrite; create v2/v3 for changes."
---

# Branding & Theming — Implementation Specification v1

Spesifikasi ini menerjemahkan keputusan user pada `.caches/brainstromings/branding_theming/v1.md` menjadi rancangan implementasi backend untuk tugas AKSAR-59 sampai AKSAR-62.

## 1. Ringkasan

Tujuan fase ini (backend saja, tanpa halaman baru):

1. Tabel `school_branding` per sekolah untuk identitas branding dan preset theme.
2. Fallback ke branding platform + nama sekolah bila sekolah belum mengatur branding.
3. Shared prop Inertia `branding` pada route tenant.
4. Permission `platform.branding.update` + policy.
5. Test fallback, update, validasi, isolasi sekolah, policy, dan shared prop.

Fase ini sengaja **tidak** membangun:

- Upload/validasi asset (logo, favicon, seal, letterhead, signature, photo, brochure). `file_documents` belum ada.
- Katalog preset theme dan token warna final (frontend contract).
- Custom palette, custom CSS, font upload, dark mode, per-role/per-portal branding.
- Template email/PDF/print, letterhead render, QR verification, digital signature, stamp.
- Preview, reset, export/import branding.
- Cache dan invalidasi branding.
- Audit perubahan branding.
- UI/form branding.

Semua yang belum diputuskan ditandai **`Belum ditetapkan`**.

## 2. Sumber keputusan dan aturan kepatuhan

| Sumber | Dipakai untuk |
| --- | --- |
| `.caches/brainstromings/branding_theming/v1.md` | Surface MVP, assets, preset theme, approved fonts, letterhead, document proof, fallback |
| `.caches/brainstromings/organizations_schools/v1.md` | Profil sekolah internal only, identitas sekolah |
| `.caches/brainstromings/database_schema/v1.md` | Rencana tabel branding platform |
| `.caches/brainstromings/multi_tenancy/v1.md` + `implementation-v1.md` | Tenant context, shared props, isolasi |
| `.caches/brainstromings/roles_permissions/v1.md` + `implementation-v1.md` | Permission, policy, default deny |
| `go.laravel.com v0.3.0` docs | `inertia.md`, `models.md`, `schema.md`, `validation.md`, `testing.md` |

Aturan:

- Keputusan user pada `v1` tidak diubah.
- Setiap default teknis diberi label **DEFAULT TEKNIS**.
- Yang tidak diputuskan diberi label **`Belum ditetapkan`**.

## 3. Ruang lingkup dan fase

| Fase | Cakupan | Status |
| --- | --- | --- |
| AKSAR-59 | Spesifikasi ini | Dikerjakan |
| AKSAR-60 | Tabel, model, read/update, shared prop, permission, policy, test dasar | Menunggu AKSAR-59 |
| AKSAR-61 | Test matrix branding, isolasi, policy, check proyek | Menunggu AKSAR-60 |
| AKSAR-62 | Review kesiapan, risiko, readback | Menunggu AKSAR-61 |
| Fase lanjutan | Asset, katalog theme, template dokumen/email, preview/reset/import, cache, audit, UI | `Belum ditetapkan` |

## 4. Pemetaan fungsi

| ID | Fungsi | Komponen | Modul |
| --- | --- | --- | --- |
| F1 | Penyimpanan branding per sekolah | `school_branding` | `platform` |
| F2 | Baca branding efektif + fallback | `platform.Branding` | `platform` |
| F3 | Update branding | `platform.UpdateBranding` | `platform` |
| F4 | Shared prop Inertia | `platform.ShareTenant` | `platform` |
| F5 | Permission terpisah | `platform.PermissionBrandingUpdate` | `platform` |
| F6 | Policy update | `policies.UpdateBranding` | app `policies` |
| F7 | Isolasi sekolah | Context + unique school | `platform` |

## 5. Pengguna dan permission

| Pengguna | Dampak |
| --- | --- |
| `school_admin` | Mengubah branding sekolah bila role memiliki `platform.branding.update`. |
| Platform admin | Tidak mendapat akses data tenant tanpa membership; branding sekolah adalah data tenant. |
| Guru/staff/siswa/orang tua | Melihat branding efektif pada shared prop. |
| `developer` | Memakai API branding dan shared prop. |
| `qa` | Menjalankan matriks test. |

- Matrix role untuk `platform.branding.update` **`Belum ditetapkan`**.
- Seeding permission platform **`Belum ditetapkan`**; test membuat baris permission lewat factory.

## 6. Data dan model

### 6.1 `school_branding`

| Kolom | Tipe | Constraint |
| --- | --- | --- |
| `id` | bigint identity | PK |
| `school_id` | bigint | FK `schools(id)` cascade, UNIQUE |
| `display_name` | varchar(100) | NULLABLE |
| `tagline` | varchar(150) | NULLABLE |
| `motto` | varchar(150) | NULLABLE |
| `theme` | varchar(40) | NOT NULL DEFAULT `default` |
| `created_at`, `updated_at` | timestamp UTC | |

- Satu baris per sekolah.
- Kolom asset (logo, favicon, seal, letterhead, signature, photo) **tidak dibuat** sampai `file_documents` ada. Status: **`Belum ditetapkan`**.

### 6.2 Model

`platform/models.SchoolBranding` dengan relasi `School`.

### 6.3 Bentuk efektif

```go
type BrandingView struct {
	SchoolName  string  `json:"school_name"`
	DisplayName string  `json:"display_name"`
	Tagline     *string `json:"tagline"`
	Motto       *string `json:"motto"`
	Theme       string  `json:"theme"`
}
```

Fallback:

- `display_name` kosong → `schools.name`.
- `theme` kosong → `default`.
- `tagline`/`motto` → `null`.

## 7. API branding

File: `modules/platform/branding.go`.

```go
func Branding(ctx context.Context) (BrandingView, error)

type BrandingInput struct {
	DisplayName string
	Tagline     string
	Motto       string
	Theme       string
}

func UpdateBranding(ctx context.Context, in BrandingInput) (*models.SchoolBranding, error)
```

Aturan:

1. Sekolah dari `RequireSchool(ctx)`; tidak ada input `school_id`.
2. `display_name` maks 100, `tagline`/`motto` maks 150, di-trim; kosong → `NULL`.
3. `theme` divalidasi `^[a-z][a-z0-9-]*$`, maks 40; kosong → `default`.
4. Katalog preset theme adalah kontrak frontend dan **`Belum ditetapkan`**; backend hanya menyimpan key tervalidasi.
5. Upsert berdasarkan `school_id`.
6. `Branding` membaca sekolah context + baris branding bila ada.
7. Tidak ada asset atau render PDF/email pada fase ini.

## 8. Shared prop Inertia

`platform.ShareTenant` menambahkan:

```json
{
  "branding": {
    "school_name": "SMA Negeri 1",
    "display_name": "SMAN 1",
    "tagline": null,
    "motto": null,
    "theme": "default"
  }
}
```

- Hanya pada route tenant yang memakai `ShareTenant`.
- Tidak membocorkan branding sekolah lain.
- Halaman existing tidak berubah; prop tambahan diabaikan sampai UI branding dibangun.

## 9. Policy

File: `policies/school.go`.

```go
func UpdateBranding(school *platformmodels.School) auth.Ability[appmodels.User]
```

- Wajib `platform.branding.update`.
- Sekolah context harus sama.
- Default deny; tanpa bypass platform admin.

## 10. Tenant isolation dan keamanan

- Branding selalu dibaca per `school_id` dari context.
- Unique `school_id` mencegah dua baris.
- Theme tidak dieksekusi sebagai CSS/HTML; hanya key tervalidasi.
- Tidak ada SVG/HTML upload pada fase ini.
- Asset URL publik dan email menyusul bersama `file_documents`.

## 11. Risiko dan mitigasi

| Risiko | Dampak | Mitigasi |
| --- | --- | --- |
| Branding lintas sekolah | Kebocoran identitas | Context + unique + test |
| Theme/CSS injection | XSS | Pattern ketat, tanpa custom CSS |
| Asset berbahaya | XSS/malware | Ditunda sampai validasi file ada |
| Fallback salah | UI kosong | Test fallback |
| Tanpa cache | Performa | Fase performa |
| Tanpa audit | Tidak terlacak | Menunggu `audit_logs` |

## 12. Kriteria selesai AKSAR-60

- [ ] Migration `school_branding` berjalan dengan unique `school_id`.
- [ ] `Branding` mengembalikan fallback saat belum ada baris.
- [ ] `UpdateBranding` menyimpan, menimpa, dan mengosongkan field.
- [ ] Validasi panjang dan theme.
- [ ] Tanpa tenant context ditolak.
- [ ] Branding sekolah lain tidak terlihat.
- [ ] Shared prop `branding` muncul pada probe.
- [ ] Policy allow hanya dengan permission dan sekolah sama.
- [ ] Semua check proyek lulus.

## 13. Rencana test

### 13.1 Package `platform`

File: `modules/platform/branding_test.go`, package `platform_test`.

| Test | Isi |
| --- | --- |
| `TestBrandingFallsBack` | Nama sekolah + theme default |
| `TestUpdateBranding` | Field tersimpan, trim |
| `TestUpdateBrandingClearsOptional` | Kosong → `NULL` |
| `TestUpdateBrandingValidation` | Panjang dan theme invalid |
| `TestUpdateBrandingRequiresTenant` | `ErrNoTenant` |
| `TestBrandingIsSchoolScoped` | A tidak terlihat B |
| `TestUpdateBrandingPolicy` | Allow/deny/other school |

### 13.2 Feature test

File: `tests/feature/tenant_access_test.go` (tambahan).

| Test | Isi |
| --- | --- |
| `TestProbeSharesBranding` | Prop `branding.display_name` dan `theme` |

### 13.3 Test yang tidak dijalankan

- Asset upload, preset token, template dokumen/email, QR/signature/stamp, preview/reset/import, cache, audit, UI.

## 14. Rencana implementasi file

- `modules/platform/database/migrations/2026_12_12_000600_platform_create_school_branding_table.go`
- `modules/platform/database/migrations/migrations.go`
- `modules/platform/models/school_branding.go`
- `modules/platform/database/factories/school_branding.go`
- `modules/platform/branding.go`
- `modules/platform/branding_test.go`
- `modules/platform/middleware.go` (shared prop)
- `modules/platform/module.go` (tabel + permission)
- `policies/school.go`
- `tests/feature/tenant_access_test.go`

## 15. Keputusan terbuka

| Item | Status | Pemilik berikutnya |
| --- | --- | --- |
| Asset branding dan validasi file | **`Belum ditetapkan`** | `file_documents` + `branding_theming` v2 |
| Katalog preset theme dan token warna | **`Belum ditetapkan`** | `branding_theming` v2 |
| Font approved | **`Belum ditetapkan`** | `branding_theming` v2 |
| Letterhead, template email/PDF/print | **`Belum ditetapkan`** | `templates_documents` |
| QR verification, signature, stamp, seal | **`Belum ditetapkan`** | `templates_documents` |
| Preview, reset, export/import | **`Belum ditetapkan`** | `branding_theming` v2 |
| Cache dan invalidasi | **`Belum ditetapkan`** | `performance_scalability` |
| Audit branding | **`Belum ditetapkan`** | `audit_logs` |
| UI/form branding | **`Belum ditetapkan`** | `school_admin_portal` |
