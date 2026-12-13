---
title: "School Structure Implementation"
feature: "school_structure"
slug: "school_structure"
version: "v1"
status: "draft"
created_at: "2026-12-13T11:40:00Z"
updated_at: "2026-12-13T11:40:00Z"
document_type: "implementation_specification"
project: "aksara-schools"
product: "SaaS School Management System"
tenant_model: "school"
architecture: "shared_database_multi_tenant"
scope: "full_feature"
language: "id"
audience:
  - school_admin
  - registrar
  - teacher
  - staff
  - platform_admin
  - developer
priority: "high"
owner: "user"
requested_by: "user"
source: "user_brainstorming_request"
related_features:
  - organizations_schools
  - classes_sections
  - subjects_courses
  - scheduling_timetable
  - school_facilities
dependencies:
  - multi_tenancy
  - academic_year_terms
tags:
  - school-structure
  - campus
  - grade
  - class
  - department
supersedes: null
superseded_by: null
change_summary: "Spesifikasi implementasi pertama school_structure: grade levels (termasuk seed per jenis sekolah), tracks, dan departments per sekolah, dengan validasi, isolasi tenant, permission + policy, kriteria, dan rencana test backend untuk AKSAR-169 sampai AKSAR-172. Rooms dan classes ditunda."
versioning_policy: "Do not overwrite; create v2/v3 for changes."
---

# School Structure — Implementation Specification v1

Spesifikasi ini menerjemahkan keputusan user pada `.caches/brainstromings/school_structure/v1.md` menjadi rancangan implementasi backend untuk tugas AKSAR-169 sampai AKSAR-172. Slice pertama: **grade levels, tracks, dan departments**. Classes membutuhkan academic year, dan rooms menunggu keputusan fasilitas; keduanya **`Belum ditetapkan`**.

## 1. Ringkasan

Tujuan fase ini (backend saja, tanpa halaman baru):

1. Tabel `grade_levels`, `tracks`, dan `departments` per sekolah.
2. Seed grade level default sesuai jenis sekolah (SD 1–6, SMP 7–9, SMA/SMK 10–12).
3. API buat + daftar untuk ketiganya.
4. Validasi kode, nama, urutan, enum track, dan parent department.
5. Permission `academics.structure.manage` + policy.
6. Test seed, CRUD, duplikasi, enum, parent scope, isolasi, dan policy.

Fase ini sengaja **tidak** membangun:

- Classes/sections, homeroom teacher, capacity, room assignment, class status, rollover/promotion/archive.
- Rooms/buildings/facilities (menunggu `school_facilities`).
- Campus/branch (single campus).
- Multi-curriculum mapping per class/grade/track.
- Effective-dated structure changes dan snapshot historis.
- Department head/grade team lead.
- Student groups/houses.
- Custom fields.
- Permission per structure object.
- UI/form.

Semua yang belum diputuskan ditandai **`Belum ditetapkan`**.

## 2. Sumber keputusan dan aturan kepatuhan

| Sumber | Dipakai untuk |
| --- | --- |
| `.caches/brainstromings/school_structure/v1.md` | Grade levels, class patterns, naming, tracks/majors, departments, rooms, single campus |
| `.caches/brainstromings/organizations_schools/v1.md` | Jenis sekolah SD/SMP/SMA/SMK |
| `.caches/brainstromings/database_schema/v1.md` | Tabel `departments`, `tracks`, `classes` |
| `.caches/brainstromings/multi_tenancy/implementation-v1.md` | Tenant context dan uniqueness per sekolah |
| `.caches/brainstromings/roles_permissions/implementation-v1.md` | Permission, policy |
| `go.laravel.com v0.3.0` docs | `models.md`, `schema.md`, `testing.md` |

Aturan:

- Keputusan user pada `v1` tidak diubah.
- Setiap default teknis diberi label **DEFAULT TEKNIS**.
- Yang tidak diputuskan diberi label **`Belum ditetapkan`**.

## 3. Ruang lingkup dan fase

| Fase | Cakupan | Status |
| --- | --- | --- |
| AKSAR-169 | Spesifikasi ini | Dikerjakan |
| AKSAR-170 | Tabel, model, seed grade, API, permission, policy, test dasar | Menunggu AKSAR-169 |
| AKSAR-171 | Test matrix seed/CRUD/enum/parent/isolasi, check proyek | Menunggu AKSAR-170 |
| AKSAR-172 | Review kesiapan, risiko, readback | Menunggu AKSAR-171 |
| Fase lanjutan | Classes, rooms, campus, effective dating, snapshot, per-object permission, UI | `Belum ditetapkan` |

## 4. Pemetaan fungsi

| ID | Fungsi | Komponen | Modul |
| --- | --- | --- | --- |
| F1 | Grade level per sekolah | `grade_levels` | `academics` |
| F2 | Track/jurusan | `tracks` | `academics` |
| F3 | Department/team | `departments` | `academics` |
| F4 | Seed grade sesuai jenis sekolah | `academics.SeedGradeLevels` | `academics` |
| F5 | API struktur | `CreateGradeLevel`, `GradeLevels`, `CreateTrack`, `Tracks`, `CreateDepartment`, `Departments` | `academics` |
| F6 | Permission + policy | `academics.structure.manage`, `policies.ManageSchoolStructure` | `academics` |
| F7 | Isolasi sekolah | `school_id` context | `academics` |

## 5. Pengguna dan permission

| Pengguna | Dampak |
| --- | --- |
| `school_admin` | Mengelola struktur bila role memiliki `academics.structure.manage`. |
| Registrar | Sesuai permission; matrix **`Belum ditetapkan`**. |
| Guru/staff | Hanya bila diberi permission. |
| Platform admin | Tidak mendapat akses tenant tanpa membership. |
| `developer` | Memakai API dan test. |
| `qa` | Menjalankan matriks test. |

- Permission `academics.structure.manage` dideklarasikan; seeding **`Belum ditetapkan`** (test memakai factory).
- Matrix role **`Belum ditetapkan`**.

## 6. Data dan model

### 6.1 `grade_levels`

| Kolom | Tipe | Constraint |
| --- | --- | --- |
| `id` | bigint identity | PK |
| `school_id` | bigint | FK `schools(id)` cascade |
| `code` | varchar(20) | NOT NULL |
| `name` | varchar(50) | NOT NULL |
| `sequence` | integer | NOT NULL DEFAULT 0 |
| `status` | varchar(20) | CHECK (`active`, `inactive`), DEFAULT `active` |
| `created_at`, `updated_at` | timestamp UTC | |

Index: `UNIQUE(school_id, code)`, `school_id, sequence`.

### 6.2 `tracks`

| Kolom | Tipe | Constraint |
| --- | --- | --- |
| `id` | bigint identity | PK |
| `school_id` | bigint | FK cascade |
| `code` | varchar(20) | NOT NULL |
| `name` | varchar(100) | NOT NULL |
| `level` | varchar(20) | CHECK (`sma`, `smk`) |
| `type` | varchar(30) | CHECK (`science`, `social`, `language`, `religious`, `sports_arts`, `vocational`, `custom`) |
| `created_at`, `updated_at` | timestamp UTC | |

Index: `UNIQUE(school_id, code)`.

### 6.3 `departments`

| Kolom | Tipe | Constraint |
| --- | --- | --- |
| `id` | bigint identity | PK |
| `school_id` | bigint | FK cascade |
| `name` | varchar(100) | NOT NULL |
| `parent_id` | bigint | NULLABLE FK `departments(id)` null on delete |
| `created_at`, `updated_at` | timestamp UTC | |

Index: `UNIQUE(school_id, name)`, `parent_id`.

### 6.4 Model

- `academics/models.GradeLevel` dengan enum `StructureStatus`.
- `academics/models.Track` dengan enum `TrackLevel`, `TrackType`.
- `academics/models.Department`.

## 7. API struktur

File: `modules/academics/school_structure.go`.

```go
type GradeLevelInput struct {
	Code     string
	Name     string
	Sequence int
}

type TrackInput struct {
	Code  string
	Name  string
	Level models.TrackLevel
	Type  models.TrackType
}

type DepartmentInput struct {
	Name     string
	ParentID *int64
}

func SeedGradeLevels(ctx context.Context) ([]models.GradeLevel, error)
func CreateGradeLevel(ctx context.Context, in GradeLevelInput) (*models.GradeLevel, error)
func GradeLevels(ctx context.Context) ([]models.GradeLevel, error)

func CreateTrack(ctx context.Context, in TrackInput) (*models.Track, error)
func Tracks(ctx context.Context) ([]models.Track, error)

func CreateDepartment(ctx context.Context, in DepartmentInput) (*models.Department, error)
func Departments(ctx context.Context) ([]models.Department, error)
```

Aturan:

1. Sekolah dari context untuk semua fungsi.
2. Kode pola `^[A-Za-z0-9_-]+$`, maks 20; nama wajib 1–50 (grade) / 100 (track, department).
3. `sequence` tidak negatif.
4. Level track `sma`/`smk`; type harus valid.
5. Duplikasi `(school_id, code)`/`(school_id, name)` → `422`.
6. `Department.ParentID` harus department sekolah context; bukan context → `404`; parent tidak boleh dirinya sendiri (create belum punya ID, update tidak dibangun).
7. `SeedGradeLevels` membuat grade default untuk jenis sekolah: SD 1–6, SMP 7–9, SMA 10–12, SMK 10–12; nama `Kelas N`, code `N`, sequence `N`; idempotent (tidak menimpa yang sudah ada); jenis sekolah tidak dikenal → `422`.
8. Daftar urut `sequence ASC, id ASC` untuk grade, `code ASC` untuk track/department.

## 8. Policy

File: `policies/school.go`.

```go
func ManageSchoolStructure(school *platformmodels.School) auth.Ability[appmodels.User]
```

- Wajib `academics.structure.manage`.
- Sekolah context harus sama.
- Default deny; tanpa bypass platform admin.

## 9. Tenant isolation dan keamanan

- Semua baris struktur membawa `school_id` context.
- Kode/nama unik per sekolah, bukan global.
- Department parent tidak boleh lintas sekolah.
- Tidak ada input `school_id`.

## 10. Risiko dan mitigasi

| Risiko | Dampak | Mitigasi |
| --- | --- | --- |
| Lintas sekolah | Kebocoran struktur | Context + unique per sekolah + test |
| Duplikasi kode | Ambigu | Unique + 422 |
| Parent lintas sekolah | Relasi salah | Scoped lookup + test |
| Seed ganda | Duplikasi grade | Idempotent + test |
| Effective dating belum ada | Riwayat hilang | Dicatat, fase berikutnya |
| Per-object permission belum ada | Akses terlalu luas | Policy modul + catatan |

## 11. Kriteria selesai AKSAR-170

- [ ] Migration tiga tabel berjalan.
- [ ] Seed grade membuat 6/3/3 grade sesuai jenis sekolah dan idempotent.
- [ ] Grade/track/department dibuat dan didaftar.
- [ ] Duplikasi `422`.
- [ ] Enum track invalid `422`.
- [ ] Department parent sekolah lain `404`.
- [ ] Isolasi sekolah terbukti.
- [ ] Policy allow hanya dengan permission dan sekolah sama.
- [ ] Semua check proyek lulus.

## 12. Rencana test

### 12.1 Package `academics`

File: `modules/academics/school_structure_test.go`, package `academics_test`.

| Test | Isi |
| --- | --- |
| `TestSeedGradeLevels` | SD/SMP/SMA/SMK jumlah + nama |
| `TestSeedGradeLevelsIsIdempotent` | Seed dua kali, jumlah tetap |
| `TestSeedGradeLevelsRejectsUnknownType` | `422` |
| `TestCreateGradeLevel` | Tersimpan + urutan daftar |
| `TestGradeLevelDuplicateCode` | `422` |
| `TestCreateTrack` | Tersimpan |
| `TestTrackInvalidEnums` | `422` |
| `TestTrackDuplicateCode` | `422` |
| `TestCreateDepartment` | Tersimpan |
| `TestDepartmentParentIsSchoolScoped` | `404` |
| `TestDepartmentDuplicateName` | `422` |
| `TestStructureIsSchoolScoped` | A vs B |
| `TestManageSchoolStructurePolicy` | Allow/deny/other school |

### 12.2 Test yang tidak dijalankan

- Classes, rooms, campus, effective dating, snapshot, rollover, promotion, per-object permission, custom fields, UI.

## 13. Rencana implementasi file

- `modules/academics/database/migrations/2026_12_13_002400_academics_create_grade_levels_table.go`
- `modules/academics/database/migrations/2026_12_13_002410_academics_create_tracks_table.go`
- `modules/academics/database/migrations/2026_12_13_002420_academics_create_departments_table.go`
- `modules/academics/database/migrations/migrations.go`
- `modules/academics/models/grade_level.go`
- `modules/academics/models/track.go`
- `modules/academics/models/department.go`
- `modules/academics/school_structure.go`
- `modules/academics/school_structure_test.go`
- `modules/academics/module.go` (tabel + permission)
- `policies/school.go`

## 14. Keputusan terbuka

| Item | Status | Pemilik berikutnya |
| --- | --- | --- |
| Class code/section/capacity/homeroom/room/status | **`Belum ditetapkan`** | `classes_sections` |
| Rooms/buildings/facilities | **`Belum ditetapkan`** | `school_facilities` |
| Campus/branch | **`Belum ditetapkan`** | `school_structure` v2 |
| Multi-curriculum mapping | **`Belum ditetapkan`** | `curriculum` |
| Effective-dated changes dan archive/restore | **`Belum ditetapkan`** | `school_structure` v2 |
| Rollover/promotion per tahun ajaran | **`Belum ditetapkan`** | `promotions_graduation` |
| Department head/grade team lead | **`Belum ditetapkan`** | `school_structure` v2 |
| Per-object permission | **`Belum ditetapkan`** | `roles_permissions` v2 |
| Custom fields struktur | **`Belum ditetapkan`** | `custom_fields` |
| UI/form | **`Belum ditetapkan`** | portal terkait |
