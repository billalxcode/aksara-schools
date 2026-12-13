---
title: "Classes & Sections Implementation"
feature: "classes_sections"
slug: "classes_sections"
version: "v1"
status: "draft"
created_at: "2026-12-13T15:00:00Z"
updated_at: "2026-12-13T15:00:00Z"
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
  - student
  - parent
  - developer
priority: "high"
owner: "user"
requested_by: "user"
source: "user_brainstorming_request"
related_features:
  - school_structure
  - student_management
  - enrollment
  - teacher_assignments
  - scheduling_timetable
  - attendance_student
dependencies:
  - academic_year_terms
  - school_structure
  - subjects_courses
tags:
  - classes
  - sections
  - homeroom
  - enrollment
supersedes: null
superseded_by: null
change_summary: "Spesifikasi implementasi pertama classes_sections: kelas per tahun ajaran+grade+track+section dengan kode unik, kapasitas, display name otomatis, status, permission + policy, kriteria, dan rencana test backend untuk AKSAR-189 sampai AKSAR-192. Homeroom teacher, room, enrollment, dan transfer ditunda."
versioning_policy: "Do not overwrite; create v2/v3 for changes."
---

# Classes & Sections — Implementation Specification v1

Spesifikasi ini menerjemahkan keputusan user pada `.caches/brainstromings/classes_sections/v1.md` menjadi rancangan implementasi backend untuk tugas AKSAR-189 sampai AKSAR-192. Slice pertama: **kelas per tahun ajaran, grade, track, dan section dengan kapasitas dan kode unik**. Enrollment, homeroom teacher, room, dan transfer ditunda ke fase berikutnya karena tabel orang belum ada.

## 1. Ringkasan

Tujuan fase ini (backend saja, tanpa halaman baru):

1. Tabel `classes` per sekolah.
2. Kombinasi unik tahun+grade+section+track.
3. Kode kelas unik per sekolah+tahun.
4. Display name otomatis yang dapat dioverride.
5. Kapasitas wajib dan status aktif.
6. API `CreateClass` dan `Classes`.
7. Permission `academics.classes.manage` + policy.
8. Test pembuatan, validasi, duplikasi, isolasi, dan policy.

Fase ini sengaja **tidak** membangun:

- Enrollment siswa, roster, kapasitas terpakai, waitlist, randomized/manual placement, recommendation.
- Homeroom teacher, co-advisor, counselor, room assignment.
- Class transfer, approval, history, impact ke attendance/grades/schedule/documents.
- Class subjects dan teacher assignments.
- Schedule generation/copy template.
- Announcement, messaging, documents, calendar, attendance recap, gradebook per kelas, custom fields.
- Archive/restore, effective dating, rollover, snapshot historis.
- Print roster.
- Audit dan UI.
- Shift/session, class type inclusive/remedial/accelerated.

Semua yang belum diputuskan ditandai **`Belum ditetapkan`**.

## 2. Sumber keputusan dan aturan kepatuhan

| Sumber | Dipakai untuk |
| --- | --- |
| `.caches/brainstromings/classes_sections/v1.md` | Kapasitas, placement, transfer, homeroom, schedule, extras, struktur kelas |
| `.caches/brainstromings/academic_year_terms/implementation-v1.md` | Tahun ajaran dan semester |
| `.caches/brainstromings/school_structure/implementation-v1.md` | Grade level dan track |
| `.caches/brainstromings/database_schema/v1.md` | Tabel `classes` |
| `.caches/brainstromings/multi_tenancy/implementation-v1.md` | Tenant context dan uniqueness |
| `go.laravel.com v0.3.0` docs | `models.md`, `schema.md`, `testing.md` |

Aturan:

- Keputusan user pada `v1` tidak diubah.
- Setiap default teknis diberi label **DEFAULT TEKNIS**.
- Yang tidak diputuskan diberi label **`Belum ditetapkan`**.

## 3. Ruang lingkup dan fase

| Fase | Cakupan | Status |
| --- | --- | --- |
| AKSAR-189 | Spesifikasi ini | Dikerjakan |
| AKSAR-190 | Tabel, model, API, permission, policy, test dasar | Menunggu AKSAR-189 |
| AKSAR-191 | Test matrix validasi/duplikasi/isolasi, check proyek | Menunggu AKSAR-190 |
| AKSAR-192 | Review kesiapan, risiko, readback | Menunggu AKSAR-191 |
| Fase lanjutan | Enrollment, homeroom, room, transfer, subjects, schedule, archive, rollover, snapshot, audit, UI | `Belum ditetapkan` |

## 4. Pemetaan fungsi

| ID | Fungsi | Komponen | Modul |
| --- | --- | --- | --- |
| F1 | Kelas | `classes` | `academics` |
| F2 | Buat kelas | `academics.CreateClass` | `academics` |
| F3 | Daftar kelas | `academics.Classes` | `academics` |
| F4 | Display name otomatis | `academics.CreateClass` | `academics` |
| F5 | Permission + policy | `academics.classes.manage`, `policies.ManageClasses` | `academics` |
| F6 | Isolasi sekolah | `school_id` context | `academics` |

## 5. Pengguna dan permission

| Pengguna | Dampak |
| --- | --- |
| `school_admin` | Mengelola kelas bila role memiliki permission. |
| Registrar | Sesuai permission; matrix **`Belum ditetapkan`**. |
| Guru | Melihat kelas `Belum ditetapkan`. |
| Siswa/orang tua | `Belum ditetapkan`. |
| Platform admin | Tidak mendapat akses tenant tanpa membership. |

- Permission `academics.classes.manage` dideklarasikan; seeding **`Belum ditetapkan`**.
- Matrix role **`Belum ditetapkan`**.

## 6. Data dan model

### 6.1 `classes`

| Kolom | Tipe | Constraint |
| --- | --- | --- |
| `id` | bigint identity | PK |
| `school_id` | bigint | FK `schools(id)` cascade |
| `academic_year_id` | bigint | FK `academic_years(id)` cascade |
| `grade_level_id` | bigint | FK `grade_levels(id)` restrict |
| `track_id` | bigint | NULLABLE FK `tracks(id)` null on delete |
| `section` | varchar(10) | NOT NULL |
| `code` | varchar(30) | NOT NULL |
| `display_name` | varchar(100) | NOT NULL |
| `capacity` | integer | NOT NULL |
| `status` | varchar(20) | CHECK (`active`, `inactive`), DEFAULT `active` |
| `created_at`, `updated_at` | timestamp UTC | |

Index:

- `UNIQUE(school_id, academic_year_id, code)`.
- `UNIQUE (school_id, academic_year_id, grade_level_id, section) WHERE track_id IS NULL` (partial, raw SQL).
- `UNIQUE (school_id, academic_year_id, grade_level_id, section, track_id) WHERE track_id IS NOT NULL`.
- `school_id, academic_year_id`, `grade_level_id`, `track_id`.

### 6.2 Model

`academics/models.Class` dengan `StructureStatus` dan relasi `AcademicYear`, `GradeLevel`, `Track`.

## 7. API kelas

File: `modules/academics/classes.go`.

```go
type ClassInput struct {
	AcademicYearID int64
	GradeLevelID   int64
	TrackID        *int64
	Section        string
	Code           string
	DisplayName    string
	Capacity       int
}

func CreateClass(ctx context.Context, in ClassInput) (*models.Class, error)
func Classes(ctx context.Context, academicYearID int64) ([]models.Class, error)
```

Aturan:

1. Sekolah dari context.
2. Tahun ajaran, grade, dan track harus sekolah context → `404`.
3. `section` pola `^[A-Za-z0-9-]+$`, maks 10.
4. `code` pola `^[A-Za-z0-9_-]+$`, maks 30, unik per sekolah+tahun → `422`.
5. `capacity` 1–200 (**DEFAULT TEKNIS**; angka final per grade `Belum ditetapkan`).
6. `display_name` kosong → **DEFAULT TEKNIS** `<grade.Code><section>` atau `<grade.Code>-<track.Code>-<section>`; maks 100.
7. Kombinasi tahun+grade+section+track duplikat → `422`.
8. Status `active`.
9. `Classes(yearID)`: `0` = semua tahun, urut tahun terbaru lalu `display_name`; selain itu tahun divalidasi dan diffilter.
10. Tidak ada enrollment count pada fase ini.

## 8. Policy

File: `policies/school.go`.

```go
func ManageClasses(school *platformmodels.School) auth.Ability[appmodels.User]
```

- Wajib `academics.classes.manage`.
- Sekolah context harus sama.
- Default deny; tanpa bypass platform admin.

## 9. Tenant isolation dan keamanan

- Kelas selalu sekolah context; tahun/grade/track lintas sekolah ditolak.
- Kode unik per sekolah+tahun.
- Tidak ada data siswa pada fase ini.

## 10. Risiko dan mitigasi

| Risiko | Dampak | Mitigasi |
| --- | --- | --- |
| Lintas sekolah | Kebocoran | Context + FK + test |
| Kelas ganda | Ambiguitas | Partial unique + test |
| Kapasitas tidak dicek | Overfill | Divalidasi saat enrollment nanti |
| Display name bentrok | UI membingungkan | Unique structure; display boleh sama `Belum ditetapkan` |
| Tanpa enrollment | Kelas kosong | Fase berikutnya |
| Tanpa transfer | Riwayat siswa | Fase berikutnya |

## 11. Kriteria selesai AKSAR-190

- [ ] Migration `classes` berjalan dengan unique yang benar.
- [ ] Kelas dibuat dengan tahun/grade/track valid.
- [ ] Display name otomatis benar dan dapat dioverride.
- [ ] Kode duplikat `422`.
- [ ] Kombinasi section duplikat `422`.
- [ ] Relasi sekolah lain `404`.
- [ ] Capacity invalid `422`.
- [ ] Daftar terfilter dan school-scoped.
- [ ] Policy allow hanya dengan permission dan sekolah sama.
- [ ] Semua check proyek lulus.

## 12. Rencana test

### 12.1 Package `academics`

File: `modules/academics/classes_test.go`, package `academics_test`.

| Test | Isi |
| --- | --- |
| `TestCreateClass` | Tersimpan + display name otomatis |
| `TestCreateClassWithTrack` | Display name memuat track |
| `TestCreateClassOverrideDisplayName` | Nilai manual |
| `TestClassValidates` | Section/code/capacity |
| `TestClassDuplicateCode` | `422` |
| `TestClassDuplicateSection` | `422` |
| `TestClassSameSectionDifferentTrack` | Diizinkan |
| `TestClassYearIsSchoolScoped` | `404` |
| `TestClassGradeIsSchoolScoped` | `404` |
| `TestClassTrackIsSchoolScoped` | `404` |
| `TestClassesFiltersByYear` | Filter |
| `TestClassesAreSchoolScoped` | A vs B |
| `TestManageClassesPolicy` | Allow/deny/other school |

### 12.2 Test yang tidak dijalankan

- Enrollment, roster, capacity usage, placement, transfer, homeroom, room, subjects, schedule, archive, rollover, snapshot, audit, UI.

## 13. Rencana implementasi file

- `modules/academics/database/migrations/2026_12_13_002800_academics_create_classes_table.go`
- `modules/academics/database/migrations/migrations.go`
- `modules/academics/models/class.go`
- `modules/academics/classes.go`
- `modules/academics/classes_test.go`
- `modules/academics/module.go` (tabel + permission)
- `policies/school.go`

## 14. Keputusan terbuka

| Item | Status | Pemilik berikutnya |
| --- | --- | --- |
| Kapasitas final per grade/track | **`Belum ditetapkan`** | `classes_sections` v2 |
| Section naming dan kode final | **`Belum ditetapkan`** | `classes_sections` v2 |
| Placement manual/random/recommendation | **`Belum ditetapkan`** | `enrollment` |
| Class transfer dan impact | **`Belum ditetapkan`** | `enrollment` |
| Homeroom teacher/co-advisor/counselor | **`Belum ditetapkan`** | `teacher_assignments` |
| Room assignment | **`Belum ditetapkan`** | `school_facilities` |
| Class subjects dan teacher assignments | **`Belum ditetapkan`** | `teacher_assignments` |
| Schedule generation/copy | **`Belum ditetapkan`** | `scheduling_timetable` |
| Archive/restore/effective dating/rollover | **`Belum ditetapkan`** | `classes_sections` v2 |
| Snapshot roster historis | **`Belum ditetapkan`** | `report_cards` |
| Custom fields kelas | **`Belum ditetapkan`** | `custom_fields` |
| Audit | **`Belum ditetapkan`** | `audit_logs` |
| UI/form | **`Belum ditetapkan`** | `school_admin_portal` |
