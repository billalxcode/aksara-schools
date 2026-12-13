---
title: "Academic Year & Terms Implementation"
feature: "academic_year_terms"
slug: "academic_year_terms"
version: "v1"
status: "draft"
created_at: "2026-12-13T12:20:00Z"
updated_at: "2026-12-13T12:20:00Z"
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
  - parent
  - student
  - developer
priority: "high"
owner: "user"
requested_by: "user"
source: "user_brainstorming_request"
related_features:
  - calendar
  - scheduling_timetable
  - gradebook
  - report_cards
  - enrollment
  - promotions_graduation
dependencies:
  - multi_tenancy
  - calendar
tags:
  - academic-year
  - term
  - semester
  - period
supersedes: null
superseded_by: null
change_summary: "Spesifikasi implementasi pertama academic_year_terms: tahun ajaran berlabel 2026/2027 dengan status dan satu aktif per sekolah, semester Ganjil/Genap di dalam rentang tahun, validasi tanggal, permission + policy, kriteria, dan rencana test backend untuk AKSAR-174 sampai AKSAR-177. Lock, grading period, holiday, dan rollover ditunda."
versioning_policy: "Do not overwrite; create v2/v3 for changes."
---

# Academic Year & Terms — Implementation Specification v1

Spesifikasi ini menerjemahkan keputusan user pada `.caches/brainstromings/academic_year_terms/v1.md` menjadi rancangan implementasi backend untuk tugas AKSAR-174 sampai AKSAR-177. Slice pertama: **tahun ajaran + semester dengan status**, validasi tanggal, dan satu tahun aktif per sekolah. Lock period, grading/reporting/exam period, holiday, dan rollover tetap **`Belum ditetapkan`**.

## 1. Ringkasan

Tujuan fase ini (backend saja, tanpa halaman baru):

1. Tabel `academic_years` dan `terms`.
2. Tahun ajaran berlabel `2026/2027`, rentang tanggal school-defined, status.
3. Semester Ganjil/Genap di dalam rentang tahun.
4. Satu tahun ajaran aktif per sekolah (partial unique index).
5. API buat/daftar + set status.
6. Permission `academics.academic_year.manage` + policy.
7. Test validasi, duplikasi, status aktif, semester, isolasi, dan policy.

Fase ini sengaja **tidak** membangun:

- Grading period, reporting period, exam period, attendance period.
- Hari libur nasional/keagamaan/sekolah dan kalender akademik lanjutan.
- Lock per period/grades/report cards/attendance/schedule/exam/finance, approval unlock, dual control.
- Rollover, promotion, graduation, archive/restore.
- Classes, enrollment, teacher assignment, schedule copy, curriculum version, fee schedule.
- Status transition rules selain validasi enum.
- Snapshot historis dan perubahan kalender historis.
- Audit lock/status.
- UI/form.

Semua yang belum diputuskan ditandai **`Belum ditetapkan`**.

## 2. Sumber keputusan dan aturan kepatuhan

| Sumber | Dipakai untuk |
| --- | --- |
| `.caches/brainstromings/academic_year_terms/v1.md` | Format tahun, start/end school-defined, semester Ganjil/Genap, term dates, calendar sources, locks, rollover, single campus |
| `.caches/brainstromings/database_schema/v1.md` | `academic_years`, `terms` |
| `.caches/brainstromings/multi_tenancy/implementation-v1.md` | Tenant context |
| `.caches/brainstromings/school_structure/implementation-v1.md` | Struktur sekolah |
| `.caches/brainstromings/roles_permissions/implementation-v1.md` | Permission, policy |
| `go.laravel.com v0.3.0` docs | `time.md`, `models.md`, `schema.md`, `testing.md` |

Aturan:

- Keputusan user pada `v1` tidak diubah.
- Setiap default teknis diberi label **DEFAULT TEKNIS**.
- Yang tidak diputuskan diberi label **`Belum ditetapkan`**.

## 3. Ruang lingkup dan fase

| Fase | Cakupan | Status |
| --- | --- | --- |
| AKSAR-174 | Spesifikasi ini | Dikerjakan |
| AKSAR-175 | Tabel, model, API, permission, policy, test dasar | Menunggu AKSAR-174 |
| AKSAR-176 | Test matrix label/tanggal/status/semester/isolasi, check proyek | Menunggu AKSAR-175 |
| AKSAR-177 | Review kesiapan, risiko, readback | Menunggu AKSAR-176 |
| Fase lanjutan | Period, lock, holiday, rollover, archive, UI | `Belum ditetapkan` |

## 4. Pemetaan fungsi

| ID | Fungsi | Komponen | Modul |
| --- | --- | --- | --- |
| F1 | Tahun ajaran | `academic_years` | `academics` |
| F2 | Semester | `terms` | `academics` |
| F3 | Buat/daftar tahun | `academics.CreateAcademicYear`, `AcademicYears` | `academics` |
| F4 | Buat/daftar semester | `academics.CreateTerm`, `Terms` | `academics` |
| F5 | Status tahun | `academics.SetAcademicYearStatus` | `academics` |
| F6 | Permission + policy | `academics.academic_year.manage`, `policies.ManageAcademicYears` | `academics` |
| F7 | Isolasi sekolah | `school_id` context | `academics` |

## 5. Pengguna dan permission

| Pengguna | Dampak |
| --- | --- |
| `school_admin` | Mengelola tahun/semester bila role memiliki permission. |
| Registrar | Sesuai permission; matrix **`Belum ditetapkan`**. |
| Guru/siswa/orang tua | Melihat periode aktif `Belum ditetapkan`. |
| Platform admin | Tidak mendapat akses tenant tanpa membership. |
| `developer` | Memakai API dan test. |

- Permission `academics.academic_year.manage` dideklarasikan; seeding **`Belum ditetapkan`**.
- Matrix role **`Belum ditetapkan`**.

## 6. Data dan model

### 6.1 `academic_years`

| Kolom | Tipe | Constraint |
| --- | --- | --- |
| `id` | bigint identity | PK |
| `school_id` | bigint | FK `schools(id)` cascade |
| `label` | varchar(20) | NOT NULL |
| `starts_on` | date | NOT NULL |
| `ends_on` | date | NOT NULL |
| `status` | varchar(20) | CHECK (`draft`, `planning`, `active`, `locked`, `completed`, `archived`), DEFAULT `draft` |
| `created_at`, `updated_at` | timestamp UTC | |

Index: `UNIQUE(school_id, label)`, `UNIQUE (school_id) WHERE status = 'active'` (partial, raw SQL).

### 6.2 `terms`

| Kolom | Tipe | Constraint |
| --- | --- | --- |
| `id` | bigint identity | PK |
| `school_id` | bigint | FK cascade |
| `academic_year_id` | bigint | FK `academic_years(id)` cascade |
| `name` | varchar(50) | NOT NULL |
| `sequence` | integer | NOT NULL |
| `starts_on` | date | NOT NULL |
| `ends_on` | date | NOT NULL |
| `status` | varchar(20) | Enum yang sama dengan tahun, DEFAULT `draft` |
| `created_at`, `updated_at` | timestamp UTC | |

Index: `UNIQUE(academic_year_id, sequence)`, `school_id`.

### 6.3 Model

- `academics/models.AcademicYear` dengan enum `AcademicYearStatus` dan relasi `Terms`.
- `academics/models.Term` dengan relasi `AcademicYear`.
- Tanggal memakai `date.Date`.

## 7. API

File: `modules/academics/academic_years.go`.

```go
type AcademicYearInput struct {
	Label    string
	StartsOn date.Date
	EndsOn   date.Date
}

type TermInput struct {
	Name     string
	Sequence int
	StartsOn date.Date
	EndsOn   date.Date
}

func CreateAcademicYear(ctx context.Context, in AcademicYearInput) (*models.AcademicYear, error)
func AcademicYears(ctx context.Context) ([]models.AcademicYear, error)
func SetAcademicYearStatus(ctx context.Context, id int64, status models.AcademicYearStatus) (*models.AcademicYear, error)
func CreateTerm(ctx context.Context, academicYearID int64, in TermInput) (*models.Term, error)
func Terms(ctx context.Context, academicYearID int64) ([]models.Term, error)
```

Aturan:

1. Sekolah dari context.
2. Label wajib pola `^(\d{4})/(\d{4})$` dan tahun kedua = tahun pertama + 1; maks 20.
3. `starts_on` wajib sebelum `ends_on`.
4. Duplikasi label per sekolah → `422`.
5. Status harus valid; set `active` saat tahun aktif lain ada → unique violation → `422`. Status tahun lain tidak diubah otomatis (transisi `Belum ditetapkan`).
6. `CreateTerm`/`Terms`: tahun ajaran harus sekolah context → `404`.
7. Nama semester wajib 1–50.
8. `sequence` minimal 1; unik per tahun.
9. Tanggal semester harus di dalam rentang tahun dan `starts_on < ends_on`.
10. Status semester default `draft`; set status semester **`Belum ditetapkan`**.
11. Daftar tahun urut `starts_on DESC, id DESC`; semester urut `sequence ASC`.

## 8. Policy

File: `policies/school.go`.

```go
func ManageAcademicYears(school *platformmodels.School) auth.Ability[appmodels.User]
```

- Wajib `academics.academic_year.manage`.
- Sekolah context harus sama.
- Default deny; tanpa bypass platform admin.

## 9. Tenant isolation dan keamanan

- Tahun dan semester selalu `school_id` context.
- Semester tidak dapat dibuat untuk tahun sekolah lain.
- Label unik per sekolah, bukan global.
- Tidak ada input `school_id`.

## 10. Risiko dan mitigasi

| Risiko | Dampak | Mitigasi |
| --- | --- | --- |
| Lintas sekolah | Kebocoran periode | Context + FK + test |
| Dua tahun aktif | Ambiguitas periode | Partial unique + test |
| Tanggal terbalik | Data rusak | Validasi |
| Semester di luar tahun | Laporan salah | Validasi rentang |
| Status tanpa aturan transisi | Status liar | Enum valid; transisi `Belum ditetapkan` |
| Histori berubah | Dokumen lama rusak | Snapshot `Belum ditetapkan` |

## 11. Kriteria selesai AKSAR-175

- [ ] Migration dua tabel berjalan.
- [ ] Tahun dibuat dengan label valid dan tanggal benar.
- [ ] Label invalid/tidak berurutan/duplikat ditolak `422`.
- [ ] Dua tahun aktif ditolak `422`.
- [ ] Semester dibuat di dalam tahun dan unik per sequence.
- [ ] Semester di luar rentang/tanggal terbalik/di tahun sekolah lain ditolak.
- [ ] Isolasi sekolah terbukti.
- [ ] Policy allow hanya dengan permission dan sekolah sama.
- [ ] Semua check proyek lulus.

## 12. Rencana test

### 12.1 Package `academics`

File: `modules/academics/academic_years_test.go`, package `academics_test`.

| Test | Isi |
| --- | --- |
| `TestCreateAcademicYear` | Tersimpan + daftar |
| `TestAcademicYearLabelValidation` | Format dan tahun tidak berurutan |
| `TestAcademicYearDateValidation` | Start ≥ end |
| `TestAcademicYearDuplicateLabel` | `422` |
| `TestOnlyOneActiveAcademicYear` | `422` untuk aktif kedua |
| `TestSetAcademicYearStatusValidates` | Status invalid `422` |
| `TestCreateTerm` | Dua semester urut |
| `TestTermMustBeInsideYear` | Di luar rentang `422` |
| `TestTermDateValidation` | Start ≥ end |
| `TestTermSequenceUnique` | `422` |
| `TestTermForAnotherSchoolYear` | `404` |
| `TestAcademicYearsAreSchoolScoped` | A vs B |
| `TestManageAcademicYearsPolicy` | Allow/deny/other school |

### 12.2 Test yang tidak dijalankan

- Grading/reporting/exam/attendance period, holiday, lock/unlock, rollover, promotion, archive, snapshot, audit, UI.

## 13. Rencana implementasi file

- `modules/academics/database/migrations/2026_12_13_002500_academics_create_academic_years_table.go`
- `modules/academics/database/migrations/2026_12_13_002510_academics_create_terms_table.go`
- `modules/academics/database/migrations/migrations.go`
- `modules/academics/models/academic_year.go`
- `modules/academics/models/term.go`
- `modules/academics/academic_years.go`
- `modules/academics/academic_years_test.go`
- `modules/academics/module.go` (tabel + permission)
- `policies/school.go`

## 14. Keputusan terbuka

| Item | Status | Pemilik berikutnya |
| --- | --- | --- |
| Tanggal mulai/akhir tahun dan semester per sekolah | **`Belum ditetapkan`** | operasional sekolah |
| Grading/reporting/exam/attendance period | **`Belum ditetapkan`** | `academic_year_terms` v2 |
| Hari libur nasional/keagamaan/sekolah | **`Belum ditetapkan`** | `calendar` v2 |
| Lock period, approval unlock, dual control | **`Belum ditetapkan`** | `academic_year_terms` v2 |
| Status transition rules | **`Belum ditetapkan`** | `academic_year_terms` v2 |
| Rollover, promotion, archive/restore | **`Belum ditetapkan`** | `promotions_graduation` |
| Curriculum version per tahun | **`Belum ditetapkan`** | `curriculum` |
| Fee schedule per tahun | **`Belum ditetapkan`** | `student_fees_invoices` |
| Snapshot historis | **`Belum ditetapkan`** | `academic_year_terms` v2 |
| Audit | **`Belum ditetapkan`** | `audit_logs` |
| UI/form | **`Belum ditetapkan`** | `school_admin_portal` |
