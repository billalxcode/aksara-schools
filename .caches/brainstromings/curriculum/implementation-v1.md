---
title: "Curriculum Implementation"
feature: "curriculum"
slug: "curriculum"
version: "v1"
status: "draft"
created_at: "2026-12-13T13:00:00Z"
updated_at: "2026-12-13T13:00:00Z"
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
  - platform_admin
  - student
  - parent
  - developer
priority: "high"
owner: "user"
requested_by: "user"
source: "user_brainstorming_request"
related_features:
  - subjects_courses
  - classes_sections
  - learning_management
  - exams_assessments
  - report_cards
  - academic_year_terms
dependencies:
  - subjects_courses
  - academic_year_terms
tags:
  - curriculum
  - syllabus
  - standards
  - learning-objectives
supersedes: null
superseded_by: null
change_summary: "Spesifikasi implementasi pertama curriculum: kurikulum per sekolah+tahun ajaran dengan tipe dan status, publish/archive, copy forward antar tahun, permission + policy, kriteria, dan rencana test backend untuk AKSAR-179 sampai AKSAR-182. CP/TP/ATP ditunda sampai subjects ada."
versioning_policy: "Do not overwrite; create v2/v3 for changes."
---

# Curriculum — Implementation Specification v1

Spesifikasi ini menerjemahkan keputusan user pada `.caches/brainstromings/curriculum/v1.md` menjadi rancangan implementasi backend untuk tugas AKSAR-179 sampai AKSAR-182. Slice pertama: **kurikulum per sekolah dan tahun ajaran dengan status dan copy-forward**. CP/TP/ATP membutuhkan tabel `subjects` yang belum ada, sehingga ditunda ke fase `subjects_courses`.

## 1. Ringkasan

Tujuan fase ini (backend saja, tanpa halaman baru):

1. Tabel `curricula` per sekolah dan tahun ajaran.
2. Tipe `merdeka`/`custom`/`others` dan status `draft`/`published`/`archived`.
3. API buat, daftar, publish, archive, dan copy ke tahun ajaran lain.
4. Validasi tahun ajaran school-scoped, nama unik per tahun, dan transisi status.
5. Permission `academics.curriculum.manage` + policy.
6. Test lifecycle, copy-forward, isolasi, dan policy.

Fase ini sengaja **tidak** membangun:

- `learning_outcomes` (CP/TP/ATP), fase, competency, Profil Pelajar Pancasila, dimensi lulusan.
- Subjects, kelas, jam pelajaran, kredit, prerequisite, elective.
- Syllabus, pacing, lesson plan, assessment plan, rubric, material, remedial/enrichment.
- Inclusion, accommodation, religious/local content.
- Approval workflow, diff, rollback, version history selain `source_template_id`.
- Snapshot kurikulum pada rapor/transkrip.
- Import template nasional.
- Audit, retensi, dan UI.

Semua yang belum diputuskan ditandai **`Belum ditetapkan`**.

## 2. Sumber keputusan dan aturan kepatuhan

| Sumber | Dipakai untuk |
| --- | --- |
| `.caches/brainstromings/curriculum/v1.md` | Sumber kurikulum, komponen, elemen Merdeka, multi-curriculum, versioning, inclusion |
| `.caches/brainstromings/academic_year_terms/implementation-v1.md` | Tahun ajaran dan semester |
| `.caches/brainstromings/school_structure/implementation-v1.md` | Track dan grade |
| `.caches/brainstromings/database_schema/v1.md` | `curricula`, `learning_outcomes` |
| `.caches/brainstromings/multi_tenancy/implementation-v1.md` | Tenant context |
| `go.laravel.com v0.3.0` docs | `models.md`, `schema.md`, `testing.md` |

Aturan:

- Keputusan user pada `v1` tidak diubah.
- Setiap default teknis diberi label **DEFAULT TEKNIS**.
- Yang tidak diputuskan diberi label **`Belum ditetapkan`**.

## 3. Ruang lingkup dan fase

| Fase | Cakupan | Status |
| --- | --- | --- |
| AKSAR-179 | Spesifikasi ini | Dikerjakan |
| AKSAR-180 | Tabel, model, API, permission, policy, test dasar | Menunggu AKSAR-179 |
| AKSAR-181 | Test matrix lifecycle/copy/isolasi, check proyek | Menunggu AKSAR-180 |
| AKSAR-182 | Review kesiapan, risiko, readback | Menunggu AKSAR-181 |
| Fase lanjutan | CP/TP/ATP, subjects, syllabus, pacing, lesson plan, assessment, snapshot, import, UI | `Belum ditetapkan` |

## 4. Pemetaan fungsi

| ID | Fungsi | Komponen | Modul |
| --- | --- | --- | --- |
| F1 | Kurikulum per tahun | `curricula` | `academics` |
| F2 | Buat/daftar | `academics.CreateCurriculum`, `Curricula` | `academics` |
| F3 | Publish/archive | `academics.PublishCurriculum`, `ArchiveCurriculum` | `academics` |
| F4 | Copy forward | `academics.CopyCurriculumToYear` | `academics` |
| F5 | Permission + policy | `academics.curriculum.manage`, `policies.ManageCurriculum` | `academics` |
| F6 | Isolasi sekolah | `school_id` context | `academics` |

## 5. Pengguna dan permission

| Pengguna | Dampak |
| --- | --- |
| `school_admin` | Mengelola kurikulum bila role memiliki permission. |
| Guru | Melihat/menyusun `Belum ditetapkan`. |
| Registrar | Sesuai permission; matrix **`Belum ditetapkan`**. |
| Platform admin | Tidak mendapat akses tenant tanpa membership. |
| Siswa/orang tua | Melihat hasil `Belum ditetapkan`. |

- Permission `academics.curriculum.manage` dideklarasikan; seeding **`Belum ditetapkan`**.
- Matrix role **`Belum ditetapkan`**.

## 6. Data dan model

### 6.1 `curricula`

| Kolom | Tipe | Constraint |
| --- | --- | --- |
| `id` | bigint identity | PK |
| `school_id` | bigint | FK `schools(id)` cascade |
| `academic_year_id` | bigint | FK `academic_years(id)` cascade |
| `name` | varchar(100) | NOT NULL |
| `type` | varchar(20) | CHECK (`merdeka`, `custom`, `others`) |
| `source_template_id` | bigint | NULLABLE FK `curricula(id)` null on delete |
| `status` | varchar(20) | CHECK (`draft`, `published`, `archived`), DEFAULT `draft` |
| `created_at`, `updated_at` | timestamp UTC | |

Index: `UNIQUE(school_id, academic_year_id, name)`, `source_template_id`.

- `academic_year_id` wajib karena keputusan user menyatakan kurikulum adalah versi per tahun ajaran.
- `learning_outcomes` **tidak dibuat** sampai `subjects` ada.

### 6.2 Model

`academics/models.Curriculum` dengan enum `CurriculumType` dan `CurriculumStatus`, relasi `AcademicYear` dan `SourceTemplate`.

## 7. API kurikulum

File: `modules/academics/curriculum.go`.

```go
type CurriculumInput struct {
	AcademicYearID int64
	Name           string
	Type           models.CurriculumType
}

func CreateCurriculum(ctx context.Context, in CurriculumInput) (*models.Curriculum, error)
func Curricula(ctx context.Context, academicYearID int64) ([]models.Curriculum, error)
func PublishCurriculum(ctx context.Context, id int64) (*models.Curriculum, error)
func ArchiveCurriculum(ctx context.Context, id int64) (*models.Curriculum, error)
func CopyCurriculumToYear(ctx context.Context, id int64, academicYearID int64) (*models.Curriculum, error)
```

Aturan:

1. Sekolah dari context.
2. Tahun ajaran harus sekolah context → `404`.
3. Nama wajib 1–100; unik per sekolah+tahun → `422`.
4. Tipe harus valid; default **DEFAULT TEKNIS** `merdeka` bila kosong.
5. `Curricula(yearID)`: `0` = semua tahun sekolah, urut tahun terbaru lalu nama; selain itu tahun divalidasi dan diffilter.
6. `PublishCurriculum`: hanya `draft` → `published`; selain itu `422`.
7. `ArchiveCurriculum`: `draft`/`published` → `archived`; sudah `archived` → `422`.
8. `CopyCurriculumToYear`: sumber school-scoped; tahun target school-scoped; membuat `draft` baru dengan nama dan tipe sama, `source_template_id = sumber`. Duplikasi nama di tahun target → `422`.
9. Tidak ada perubahan konten CP/TP/ATP pada fase ini.

## 8. Policy

File: `policies/school.go`.

```go
func ManageCurriculum(school *platformmodels.School) auth.Ability[appmodels.User]
```

- Wajib `academics.curriculum.manage`.
- Sekolah context harus sama.
- Default deny; tanpa bypass platform admin.

## 9. Tenant isolation dan keamanan

- Semua kurikulum dan tahun selalu sekolah context.
- Copy hanya antar tahun sekolah yang sama.
- Tidak ada template nasional shared pada fase ini.
- Tidak ada data siswa/sensitif.

## 10. Risiko dan mitigasi

| Risiko | Dampak | Mitigasi |
| --- | --- | --- |
| Lintas sekolah | Kebocoran kurikulum | Context + FK + test |
| Copy lintas sekolah | Data salah | Tahun target scoped + test |
| Duplikasi nama | Ambiguitas | Unique per tahun + 422 |
| Status liar | Data tidak konsisten | Transisi terbatas + test |
| Versi lama ditimpa | Sejarah hilang | Baris baru + source id |
| Tanpa snapshot rapor | Nilai historis rusak | `Belum ditetapkan` |

## 11. Kriteria selesai AKSAR-180

- [ ] Migration `curricula` berjalan.
- [ ] Kurikulum dibuat dengan tahun school-scoped.
- [ ] Nama duplikat dalam tahun yang sama `422`.
- [ ] Publish/archive bekerja dan transisi ganda `422`.
- [ ] Copy ke tahun lain membuat draft baru dengan source id.
- [ ] Copy lintas sekolah `404`.
- [ ] Daftar terfilter dan school-scoped.
- [ ] Policy allow hanya dengan permission dan sekolah sama.
- [ ] Semua check proyek lulus.

## 12. Rencana test

### 12.1 Package `academics`

File: `modules/academics/curriculum_test.go`, package `academics_test`.

| Test | Isi |
| --- | --- |
| `TestCreateCurriculum` | Tersimpan + tipe default |
| `TestCurriculumValidates` | Nama/tipe |
| `TestCurriculumYearIsSchoolScoped` | `404` |
| `TestCurriculumDuplicateName` | `422` |
| `TestSameNameInAnotherYear` | Diizinkan |
| `TestPublishAndArchive` | Transisi |
| `TestPublishTwice` | `422` |
| `TestArchiveTwice` | `422` |
| `TestCopyCurriculumToYear` | Draft baru + source id |
| `TestCopyRejectsDuplicateName` | `422` |
| `TestCurriculaFiltersByYear` | Filter |
| `TestManageCurriculumPolicy` | Allow/deny/other school |

### 12.2 Test yang tidak dijalankan

- CP/TP/ATP, subjects, syllabus, pacing, lesson plan, assessment, inclusion, approval, diff/rollback, snapshot, import, audit, UI.

## 13. Rencana implementasi file

- `modules/academics/database/migrations/2026_12_13_002600_academics_create_curricula_table.go`
- `modules/academics/database/migrations/migrations.go`
- `modules/academics/models/curriculum.go`
- `modules/academics/curriculum.go`
- `modules/academics/curriculum_test.go`
- `modules/academics/module.go` (tabel + permission)
- `policies/school.go`

## 14. Keputusan terbuka

| Item | Status | Pemilik berikutnya |
| --- | --- | --- |
| National base source per jenjang | **`Belum ditetapkan`** | `curriculum` v2 |
| CP/TP/ATP content dan hierarchy | **`Belum ditetapkan`** | `subjects_courses` |
| Profil Pelajar Pancasila / dimensi lulusan mapping | **`Belum ditetapkan`** | `curriculum` v2 |
| Kokurikuler/P5 dan ekstrakurikuler | **`Belum ditetapkan`** | `curriculum` v2 |
| Syllabus, pacing, lesson plan, assessment plan, rubric | **`Belum ditetapkan`** | `curriculum` v2 |
| Remedial/enrichment, differentiation, inclusion | **`Belum ditetapkan`** | `curriculum` v2 |
| Kredit/jam/prerequisite | **`Belum ditetapkan`** | `subjects_courses` |
| Approval, diff, rollback, history | **`Belum ditetapkan`** | `curriculum` v2 |
| Import template nasional | **`Belum ditetapkan`** | `curriculum` v2 |
| Snapshot pada rapor/transkrip | **`Belum ditetapkan`** | `report_cards` |
| Audit dan retensi | **`Belum ditetapkan`** | `audit_logs` |
| UI/form | **`Belum ditetapkan`** | portal terkait |
