---
title: "Subjects & Courses Implementation"
feature: "subjects_courses"
slug: "subjects_courses"
version: "v1"
status: "draft"
created_at: "2026-12-13T14:00:00Z"
updated_at: "2026-12-13T14:00:00Z"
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
  - registrar
  - student
  - parent
  - developer
priority: "high"
owner: "user"
requested_by: "user"
source: "user_brainstorming_request"
related_features:
  - curriculum
  - classes_sections
  - teacher_assignments
  - scheduling_timetable
  - gradebook
  - report_cards
dependencies:
  - multi_tenancy
  - academic_year_terms
  - school_structure
tags:
  - subjects
  - courses
  - syllabus
  - credits
supersedes: null
superseded_by: null
change_summary: "Spesifikasi implementasi pertama subjects_courses: mata pelajaran per sekolah dengan tipe, jam mingguan, kebutuhan lab/double period, relasi kurikulum/departemen, scope grade+track, permission + policy, kriteria, dan rencana test backend untuk AKSAR-184 sampai AKSAR-187. CP/TP/ATP dan kelas ditunda."
versioning_policy: "Do not overwrite; create v2/v3 for changes."
---

# Subjects & Courses — Implementation Specification v1

Spesifikasi ini menerjemahkan keputusan user pada `.caches/brainstromings/subjects_courses/v1.md` menjadi rancangan implementasi backend untuk tugas AKSAR-184 sampai AKSAR-187. Slice pertama: **mata pelajaran per sekolah dengan scope grade/track**. CP/TP/ATP, elective choice, dan kelas tetap **`Belum ditetapkan`** pada fase ini.

## 1. Ringkasan

Tujuan fase ini (backend saja, tanpa halaman baru):

1. Tabel `subjects` per sekolah.
2. Tabel `subject_grades` untuk scope grade level + track.
3. API `CreateSubject` dan `Subjects`.
4. Validasi kode unik per sekolah, tipe, jam mingguan, kurikulum/departemen/grade/track school-scoped.
5. Permission `academics.subjects.manage` + policy.
6. Test pembuatan, validasi, duplikasi, isolasi, dan policy.

Fase ini sengaja **tidak** membangun:

- Seed daftar mapel per jenis sekolah.
- Student elective choice, kelompok pilihan, kapasitas, deadline.
- Prerequisite, kredit, hours, teacher certification requirement.
- CP/TP/ATP, learning objectives, syllabus, pacing, materials, assessment plan.
- Penilaian per mapel, bobot, kategori, KKM, report card order/weight.
- Scheduling detail (room assignment, team teaching, preferred time, max per day).
- Multi-curriculum per class, effective dating, archive/restore, rename policy.
- Import mapel.
- Snapshot historis rapor/transkrip.
- Audit dan UI.
- `learning_outcomes` (masih menunggu keputusan lanjutan walau subjects kini ada).

Semua yang belum diputuskan ditandai **`Belum ditetapkan`**.

## 2. Sumber keputusan dan aturan kepatuhan

| Sumber | Dipakai untuk |
| --- | --- |
| `.caches/brainstromings/subjects_courses/v1.md` | Seed per school type, electives, klasifikasi, scheduling, grading link, curriculum link, scope |
| `.caches/brainstromings/curriculum/implementation-v1.md` | Kurikulum per tahun |
| `.caches/brainstromings/school_structure/implementation-v1.md` | Grade level dan track |
| `.caches/brainstromings/database_schema/v1.md` | `subjects`, `subject_grades` |
| `.caches/brainstromings/multi_tenancy/implementation-v1.md` | Tenant context |
| `go.laravel.com v0.3.0` docs | `models.md`, `schema.md`, `testing.md` |

Aturan:

- Keputusan user pada `v1` tidak diubah.
- Setiap default teknis diberi label **DEFAULT TEKNIS**.
- Yang tidak diputuskan diberi label **`Belum ditetapkan`**.

## 3. Ruang lingkup dan fase

| Fase | Cakupan | Status |
| --- | --- | --- |
| AKSAR-184 | Spesifikasi ini | Dikerjakan |
| AKSAR-185 | Tabel, model, CreateSubject/Subjects, permission, policy, test dasar | Menunggu AKSAR-184 |
| AKSAR-186 | Test matrix validasi/duplikasi/isolasi, check proyek | Menunggu AKSAR-185 |
| AKSAR-187 | Review kesiapan, risiko, readback | Menunggu AKSAR-186 |
| Fase lanjutan | Seed mapel, elective, CP/TP/ATP, assessment, scheduling, archive, snapshot, import, UI | `Belum ditetapkan` |

## 4. Pemetaan fungsi

| ID | Fungsi | Komponen | Modul |
| --- | --- | --- | --- |
| F1 | Mata pelajaran | `subjects` | `academics` |
| F2 | Scope grade/track | `subject_grades` | `academics` |
| F3 | Buat mapel | `academics.CreateSubject` | `academics` |
| F4 | Daftar mapel | `academics.Subjects` | `academics` |
| F5 | Permission + policy | `academics.subjects.manage`, `policies.ManageSubjects` | `academics` |
| F6 | Isolasi sekolah | `school_id` context | `academics` |

## 5. Pengguna dan permission

| Pengguna | Dampak |
| --- | --- |
| `school_admin` | Mengelola mapel bila role memiliki permission. |
| Registrar | Sesuai permission; matrix **`Belum ditetapkan`**. |
| Guru | Melihat mapel `Belum ditetapkan`. |
| Siswa/orang tua | Melihat mapel `Belum ditetapkan`. |
| Platform admin | Tidak mendapat akses tenant tanpa membership. |

- Permission `academics.subjects.manage` dideklarasikan; seeding **`Belum ditetapkan`**.
- Matrix role **`Belum ditetapkan`**.

## 6. Data dan model

### 6.1 `subjects`

| Kolom | Tipe | Constraint |
| --- | --- | --- |
| `id` | bigint identity | PK |
| `school_id` | bigint | FK `schools(id)` cascade |
| `curriculum_id` | bigint | NULLABLE FK `curricula(id)` null on delete |
| `department_id` | bigint | NULLABLE FK `departments(id)` null on delete |
| `code` | varchar(30) | NOT NULL |
| `name` | varchar(100) | NOT NULL |
| `short_name` | varchar(30) | NULLABLE |
| `description` | text | NULLABLE |
| `type` | varchar(20) | CHECK (`core`, `elective`, `track`, `religious`, `remedial`, `enrichment`, `extracurricular`, `practice`, `custom`) |
| `weekly_periods` | integer | NOT NULL DEFAULT 2 |
| `requires_double_period` | boolean | NOT NULL DEFAULT false |
| `requires_lab` | boolean | NOT NULL DEFAULT false |
| `room_type` | varchar(40) | NULLABLE |
| `status` | varchar(20) | CHECK (`active`, `inactive`), DEFAULT `active` |
| `created_at`, `updated_at` | timestamp UTC | |

Index: `UNIQUE(school_id, code)`, `department_id`, `curriculum_id`.

### 6.2 `subject_grades`

| Kolom | Tipe | Constraint |
| --- | --- | --- |
| `id` | bigint identity | PK |
| `school_id` | bigint | FK cascade |
| `subject_id` | bigint | FK `subjects(id)` cascade |
| `grade_level_id` | bigint | FK `grade_levels(id)` cascade |
| `track_id` | bigint | NULLABLE FK `tracks(id)` null on delete |
| `created_at`, `updated_at` | timestamp UTC | |

Index:

- `UNIQUE (subject_id, grade_level_id) WHERE track_id IS NULL` (partial, raw SQL).
- `UNIQUE (subject_id, grade_level_id, track_id) WHERE track_id IS NOT NULL`.
- `grade_level_id`, `track_id`.

### 6.3 Model

- `academics/models.Subject` dengan enum `SubjectType`, `StructureStatus`, relasi `Curriculum`, `Department`, `Grades`.
- `academics/models.SubjectGrade` dengan relasi `Subject`, `GradeLevel`, `Track`.

## 7. API mapel

File: `modules/academics/subjects.go`.

```go
type SubjectGradeInput struct {
	GradeLevelID int64
	TrackID      *int64
}

type SubjectInput struct {
	Code                 string
	Name                 string
	ShortName            string
	Description          string
	CurriculumID         *int64
	DepartmentID         *int64
	Type                 models.SubjectType
	WeeklyPeriods        int
	RequiresDoublePeriod bool
	RequiresLab          bool
	RoomType             string
	Grades               []SubjectGradeInput
}

func CreateSubject(ctx context.Context, in SubjectInput) (*models.Subject, error)
func Subjects(ctx context.Context) ([]models.Subject, error)
```

Aturan:

1. Sekolah dari context.
2. `code` pola `^[A-Za-z0-9_-]+$`, maks 30, unik per sekolah → `422`.
3. `name` wajib 1–100; `short_name` maks 30; `description` maks 5000.
4. `type` default **DEFAULT TEKNIS** `core`; harus valid.
5. `weekly_periods` 1–40.
6. `room_type` opsional pola `^[a-z][a-z0-9_]*$`, maks 40.
7. `curriculum_id`/`department_id` bila ada harus sekolah context → `404`.
8. `Grades` wajib 1–50; grade dan track harus sekolah context → `404`; pasangan duplikat → `422`.
9. Semua dibuat dalam satu transaksi; kegagalan tidak menyisakan subject.
10. `Subjects` school-scoped, urut `code`.

## 8. Policy

File: `policies/school.go`.

```go
func ManageSubjects(school *platformmodels.School) auth.Ability[appmodels.User]
```

- Wajib `academics.subjects.manage`.
- Sekolah context harus sama.
- Default deny; tanpa bypass platform admin.

## 9. Tenant isolation dan keamanan

- Subject dan scope grade/track selalu sekolah context.
- Kurikulum, departemen, grade, dan track lintas sekolah ditolak.
- Kode unik per sekolah.
- Tidak ada data siswa/sensitif.

## 10. Risiko dan mitigasi

| Risiko | Dampak | Mitigasi |
| --- | --- | --- |
| Lintas sekolah | Kebocoran | Context + FK + test |
| Kode duplikat | Ambiguitas | Unique per sekolah |
| Scope grade/track ganda | Data ganda | Validasi pasangan + unique |
| Kurikulum/tahun salah | Mapel tidak konsisten | Scoped lookup |
| Tanpa CP/TP/ATP | Kurikulum belum lengkap | Fase berikutnya |
| Tanpa penilaian | Rapor belum bisa | Fase gradebook |

## 11. Kriteria selesai AKSAR-185

- [ ] Migration dua tabel berjalan.
- [ ] Subject dibuat dengan grade scope dan relasi valid.
- [ ] Kode duplikat `422`.
- [ ] Kurikulum/departemen/grade/track sekolah lain `404`.
- [ ] Pasangan grade/track duplikat `422`.
- [ ] Validasi field `422`.
- [ ] Daftar school-scoped.
- [ ] Policy allow hanya dengan permission dan sekolah sama.
- [ ] Semua check proyek lulus.

## 12. Rencana test

### 12.1 Package `academics`

File: `modules/academics/subjects_test.go`, package `academics_test`.

| Test | Isi |
| --- | --- |
| `TestCreateSubject` | Subject + grade scope + relasi |
| `TestCreateSubjectValidates` | Code/name/type/periods/room/grades |
| `TestSubjectDuplicateCode` | `422` |
| `TestSubjectCurriculumIsSchoolScoped` | `404` |
| `TestSubjectDepartmentIsSchoolScoped` | `404` |
| `TestSubjectGradeIsSchoolScoped` | `404` |
| `TestSubjectTrackIsSchoolScoped` | `404` |
| `TestSubjectDuplicateGradePair` | `422` |
| `TestSubjectsAreSchoolScoped` | A vs B |
| `TestManageSubjectsPolicy` | Allow/deny/other school |

### 12.2 Test yang tidak dijalankan

- Seed mapel, elective, CP/TP/ATP, assessment, scheduling detail, archive, effective dating, import, snapshot, audit, UI.

## 13. Rencana implementasi file

- `modules/academics/database/migrations/2026_12_13_002700_academics_create_subjects_table.go`
- `modules/academics/database/migrations/2026_12_13_002710_academics_create_subject_grades_table.go`
- `modules/academics/database/migrations/migrations.go`
- `modules/academics/models/subject.go`
- `modules/academics/models/subject_grade.go`
- `modules/academics/subjects.go`
- `modules/academics/subjects_test.go`
- `modules/academics/module.go` (tabel + permission)
- `policies/school.go`

## 14. Keputusan terbuka

| Item | Status | Pemilik berikutnya |
| --- | --- | --- |
| Daftar mapel final per jenis sekolah | **`Belum ditetapkan`** | `subjects_courses` v2 |
| Kode dan penamaan terlokalisasi | **`Belum ditetapkan`** | `subjects_courses` v2 |
| Jam mingguan final per mapel/grade | **`Belum ditetapkan`** | `subjects_courses` v2 |
| Elective group, kapasitas, deadline | **`Belum ditetapkan`** | `subjects_courses` v2 |
| Prerequisite, kredit, jam | **`Belum ditetapkan`** | `subjects_courses` v2 |
| CP/TP/ATP dan pemetaan kurikulum | **`Belum ditetapkan`** | `curriculum` v2 |
| Penilaian, bobot, kategori, rapor | **`Belum ditetapkan`** | `gradebook` + `report_cards` |
| Scheduling detail | **`Belum ditetapkan`** | `scheduling_timetable` |
| Archive/restore/rename/effective dating | **`Belum ditetapkan`** | `subjects_courses` v2 |
| Import mapel | **`Belum ditetapkan`** | `data_import_export` |
| Snapshot historis | **`Belum ditetapkan`** | `report_cards` |
| Audit | **`Belum ditetapkan`** | `audit_logs` |
| UI/form | **`Belum ditetapkan`** | `school_admin_portal` |
