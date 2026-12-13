---
title: "Exams & Assessments Implementation"
feature: "exams_assessments"
slug: "exams_assessments"
version: "v1"
status: "draft"
created_at: "2026-12-14T06:00:00Z"
updated_at: "2026-12-14T06:00:00Z"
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
  - registrar
  - staff
  - developer
priority: "high"
owner: "user"
requested_by: "user"
source: "user_brainstorming_request"
related_features:
  - gradebook
  - scheduling_timetable
  - calendar
  - file_documents
  - templates_documents
  - reporting_analytics
dependencies:
  - classes_sections
  - subjects_courses
  - teacher_assignments
  - scheduling_timetable
tags:
  - exams
  - assessments
  - testing
  - results
supersedes: null
superseded_by: null
change_summary: "Spesifikasi implementasi pertama exams_assessments: kategori penilaian, asesmen per kelas+mapel+guru dengan tipe dan skor maksimum, skor siswa dengan upsert dan validasi enrollment, permission + policy, kriteria, dan rencana test backend untuk AKSAR-264 sampai AKSAR-267. Penjadwalan ujian, kertas soal, online exam, dan analisis ditunda."
versioning_policy: "Do not overwrite; create v2/v3 for changes."
---

# Exams & Assessments Implementation Specification v1

## 1. Ringkasan

Tujuan fase ini (backend saja, tanpa halaman baru):

1. Tabel `assessment_categories`, `assessments`, `assessment_scores`.
2. Asesmen per kelas + mapel + guru + semester opsional + kategori opsional.
3. Tipe asesmen minimal dan skor maksimum.
4. Skor siswa dengan upsert, validasi enrollment dan maksimum.
5. API kategori, asesmen, publish, daftar, skor.
6. Permission `learning.assessments.manage` + policy.
7. Test validasi, isolasi, publish, skor, dan policy.

Fase ini sengaja **tidak** membangun:

- Jadwal ujian, sesi, ruang, seating, invigilator, konflik jadwal.
- Kertas soal, question bank, upload/generate/print, randomized questions, answer key, rubrik.
- Online exam, lockdown, proctoring, camera/mic, incident, consent.
- Akomodasi khusus, extra time, makeup, remedial re-exam.
- Grading workflow penuh, moderation, bulk grading, auto grade, konversi nilai.
- Publish hasil, parent view, rapor, transkrip, promosi, remedial trigger.
- Analisis butir soal, statistik, export, print/PDF.
- Lock, koreksi setelah lock, audit.
- UI/form.

Semua yang belum diputuskan ditandai **`Belum ditetapkan`**.

## 2. Sumber keputusan dan aturan kepatuhan

| Sumber | Dipakai untuk |
| --- | --- |
| `.caches/brainstromings/exams_assessments/v1.md` | Tipe asesmen, penjadwalan, kertas soal, grading, online, akomodasi, integritas, template, permission |
| `.caches/brainstromings/learning_management/implementation-v1.md` | Pola course dan progres |
| `.caches/brainstromings/classes_sections/implementation-v1.md` | Kelas |
| `.caches/brainstromings/subjects_courses/implementation-v1.md` | Mapel |
| `go.laravel.com v0.3.0` docs | `models.md`, `schema.md`, `testing.md` |

Keputusan user tidak diubah; default teknis diberi label **DEFAULT TEKNIS**; yang belum diputuskan **`Belum ditetapkan`**.

## 3. Fase

| Fase | Cakupan | Status |
| --- | --- | --- |
| AKSAR-264 | Spesifikasi ini | Dikerjakan |
| AKSAR-265 | Tabel, model, API, permission, policy, test dasar | Menunggu AKSAR-264 |
| AKSAR-266 | Test matrix validasi/isolasi/skor, check proyek | Menunggu AKSAR-265 |
| AKSAR-267 | Review kesiapan, risiko, readback | Menunggu AKSAR-266 |
| Lanjutan | Jadwal/sesi/ruang, kertas soal, online exam, akomodasi, grading penuh, rapor, analisis, audit, UI | `Belum ditetapkan` |

## 4. Fungsi

| ID | Fungsi | Komponen | Modul |
| --- | --- | --- | --- |
| F1 | Kategori penilaian | `assessment_categories` | `learning` |
| F2 | Asesmen | `assessments` | `learning` |
| F3 | Skor asesmen | `assessment_scores` | `learning` |
| F4 | Buat/publish/daftar asesmen | `learning.CreateAssessment`, `PublishAssessment`, `Assessments` | `learning` |
| F5 | Catat/daftar skor | `learning.RecordScore`, `Scores` | `learning` |
| F6 | Kategori | `learning.CreateAssessmentCategory`, `AssessmentCategories` | `learning` |
| F7 | Permission + policy | `learning.assessments.manage`, `policies.ManageAssessments` | `learning` |

## 5. Pengguna dan permission

| Pengguna | Dampak |
| --- | --- |
| Guru | Membuat asesmen dan menilai bila role memiliki permission. |
| Siswa | Melihat nilainya `Belum ditetapkan`. |
| Orang tua | Melihat `Belum ditetapkan`. |
| `school_admin` | Sesuai permission; matrix **`Belum ditetapkan`**. |
| Platform admin | Tidak mendapat akses tenant tanpa membership. |

- Permission `learning.assessments.manage` dideklarasikan; seeding **`Belum ditetapkan`**.
- Matrix role **`Belum ditetapkan`**.

## 6. Data dan model

### 6.1 `assessment_categories`

| Kolom | Tipe | Constraint |
| --- | --- | --- |
| `id` | bigint identity | PK |
| `school_id` | bigint | FK cascade |
| `code` | varchar(30) | NOT NULL |
| `name` | varchar(100) | NOT NULL |
| `created_at`, `updated_at` | timestamp UTC | |

Index: `UNIQUE(school_id, code)`.

### 6.2 `assessments`

| Kolom | Tipe | Constraint |
| --- | --- | --- |
| `id` | bigint identity | PK |
| `school_id` | bigint | FK cascade |
| `class_id` | bigint | FK `classes(id)` cascade |
| `subject_id` | bigint | FK `subjects(id)` cascade |
| `teacher_id` | bigint | FK `teachers(id)` cascade |
| `term_id` | bigint | NULLABLE FK `terms(id)` null on delete |
| `category_id` | bigint | NULLABLE FK `assessment_categories(id)` null on delete |
| `title` | varchar(150) | NOT NULL |
| `type` | varchar(20) | CHECK (`formative`, `summative`, `quiz`, `midterm`, `final`, `practical`, `project`, `remedial`, `makeup`, `custom`) |
| `max_score` | decimal(6,2) | NOT NULL |
| `scheduled_at` | timestamp UTC | NULLABLE |
| `status` | varchar(20) | CHECK (`draft`, `published`, `locked`, `archived`), DEFAULT `draft` |
| `created_at`, `updated_at` | timestamp UTC | |

Index: `school_id, class_id`, `subject_id`, `teacher_id`, `category_id`.

### 6.3 `assessment_scores`

| Kolom | Tipe | Constraint |
| --- | --- | --- |
| `id` | bigint identity | PK |
| `school_id` | bigint | FK cascade |
| `assessment_id` | bigint | FK `assessments(id)` cascade |
| `student_id` | bigint | FK `students(id)` cascade |
| `score` | decimal(6,2) | NULLABLE |
| `graded_by` | bigint | NULLABLE FK `users(id)` null on delete |
| `graded_at` | timestamp UTC | NULLABLE |
| `created_at`, `updated_at` | timestamp UTC | |

Index: `UNIQUE(assessment_id, student_id)`, `school_id, student_id`.

### 6.4 Model

- `learning/models.AssessmentCategory`
- `learning/models.Assessment` dengan enum `AssessmentType`, `AssessmentStatus`
- `learning/models.AssessmentScore`

## 7. API

File: `modules/learning/assessments.go`.

```go
type CategoryInput struct {
	Code string
	Name string
}

type AssessmentInput struct {
	ClassID     int64
	SubjectID   int64
	TeacherID   int64
	TermID      *int64
	CategoryID  *int64
	Title       string
	Type        models.AssessmentType
	MaxScore    numeric.Decimal
	ScheduledAt *time.Time
}

func CreateAssessmentCategory(ctx context.Context, in CategoryInput) (*models.AssessmentCategory, error)
func AssessmentCategories(ctx context.Context) ([]models.AssessmentCategory, error)
func CreateAssessment(ctx context.Context, in AssessmentInput) (*models.Assessment, error)
func PublishAssessment(ctx context.Context, id int64) (*models.Assessment, error)
func Assessments(ctx context.Context, classID int64) ([]models.Assessment, error)
func RecordScore(ctx context.Context, assessmentID, studentID int64, score numeric.Decimal, gradedBy *int64) (*models.AssessmentScore, error)
func Scores(ctx context.Context, assessmentID int64) ([]models.AssessmentScore, error)
```

Aturan:

1. Sekolah dari context; semua baris school-scoped.
2. Kategori: kode pola `^[a-z][a-z0-9_]*$` maks 30 unik per sekolah; nama 1–100.
3. Asesmen: kelas, mapel, guru, semester, kategori sekolah context → `404`; guru aktif → `422`; semester satu tahun dengan kelas → `422`; judul 1–150; tipe default **DEFAULT TEKNIS** `formative`; `max_score` > 0 dan ≤ 9999.99; `scheduled_at` opsional UTC; tahun dari kelas.
4. `PublishAssessment`: hanya draft → published; kedua `422`.
5. Skor: asesmen sekolah context → `404`; harus published; siswa sekolah context → `404`; siswa harus enrollment aktif di kelas asesmen → `422`; skor 0..max → `422`; upsert per asesmen+siswa; `graded_by`/`graded_at` diisi.
6. `Assessments(classID)` filter opsional; `Scores(assessmentID)` school-scoped.

## 8. Policy

File: `policies/school.go`.

```go
func ManageAssessments(school *platformmodels.School) auth.Ability[appmodels.User]
```

- Wajib `learning.assessments.manage`.
- Sekolah context sama; default deny.

## 9. Tenant isolation dan keamanan

- Semua relasi satu sekolah.
- Skor hanya untuk siswa di kelas asesmen.
- Answer key/paper tidak ada pada slice ini.
- PII minimal.

## 10. Risiko dan mitigasi

| Risiko | Dampak | Mitigasi |
| --- | --- | --- |
| Lintas sekolah | Kebocoran nilai | Context + FK + test |
| Skor siswa lain | Data salah | Enrollment check |
| Skor melebihi maksimum | Data salah | Validasi |
| Duplikasi skor | Data ganda | Unique + upsert |
| Asesmen draft dinilai | Data awal bocor | Status check |
| Tanpa lock | Koreksi sembarang | `Belum ditetapkan` |

## 11. Kriteria selesai AKSAR-265

- [ ] Migration tiga tabel berjalan.
- [ ] Kategori dibuat, divalidasi, dan unik.
- [ ] Asesmen dibuat dengan relasi valid dan guru aktif.
- [ ] Publish bekerja dan kedua `422`.
- [ ] Skor hanya untuk asesmen published + siswa terdaftar.
- [ ] Skor melebihi maksimum `422`.
- [ ] Upsert satu baris + metadata.
- [ ] Daftar asesmen/skor ter-scope.
- [ ] Policy allow/deny benar.
- [ ] Semua check proyek lulus.

## 12. Rencana test

### 12.1 Package `learning`

File: `modules/learning/assessments_test.go`, package `learning_test`.

| Test | Isi |
| --- | --- |
| `TestCreateAssessmentCategory` | Tersimpan + daftar |
| `TestCategoryValidates` | Kode/nama |
| `TestCategoryDuplicate` | `422` |
| `TestCreateAssessment` | Tersimpan draft |
| `TestAssessmentValidates` | Judul/tipe/skor |
| `TestAssessmentRelationsAreSchoolScoped` | Kelas/mapel/guru/kategori `404` |
| `TestAssessmentRejectsInactiveTeacher` | `422` |
| `TestAssessmentTermFromAnotherYear` | `422` |
| `TestPublishAssessment` | Published; kedua `422` |
| `TestRecordScore` | Tersimpan + metadata |
| `TestScoreRequiresPublished` | `422` |
| `TestScoreRequiresEnrollment` | `422` |
| `TestScoreAboveMax` | `422` |
| `TestScoreUpserts` | Satu baris |
| `TestScoreIsSchoolScoped` | `404` |
| `TestAssessmentsFilterClass` | Filter |
| `TestScoresFilterAssessment` | Filter |
| `TestManageAssessmentsPolicy` | Allow/deny/other school |

### 12.2 Test yang tidak dijalankan

- Jadwal/sesi/ruang/invigilator, kertas soal/question bank, online exam/proctoring, akomodasi/makeup/remedial, grading penuh/moderation, publish hasil, rapor/transkrip/promosi, analisis, export/print, lock/audit, UI.

## 13. Rencana implementasi file

- `modules/learning/database/migrations/2026_12_14_004300_learning_create_assessment_categories_table.go`
- `modules/learning/database/migrations/2026_12_14_004310_learning_create_assessments_table.go`
- `modules/learning/database/migrations/2026_12_14_004320_learning_create_assessment_scores_table.go`
- `modules/learning/database/migrations/migrations.go`
- `modules/learning/models/assessment_category.go`
- `modules/learning/models/assessment.go`
- `modules/learning/models/assessment_score.go`
- `modules/learning/assessments.go`
- `modules/learning/assessments_test.go`
- `modules/learning/module.go` (tabel + permission)
- `policies/school.go`

## 14. Keputusan terbuka

| Item | Status | Pemilik berikutnya |
| --- | --- | --- |
| Tipe asesmen final | **`Belum ditetapkan`** | `exams_assessments` v2 |
| Jadwal/sesi/ruang/seating/invigilator | **`Belum ditetapkan`** | `scheduling_timetable` |
| Kertas soal/question bank/answer key | **`Belum ditetapkan`** | `exams_assessments` v2 |
| Online exam/proctoring/consent | **`Belum ditetapkan`** | `security_compliance` |
| Akomodasi/makeup/remedial | **`Belum ditetapkan`** | `exams_assessments` v2 |
| Grading penuh/moderation/bulk/auto | **`Belum ditetapkan`** | `gradebook` |
| Publikasi hasil/parent view | **`Belum ditetapkan`** | `report_cards` |
| Rapor/transkrip/promosi | **`Belum ditetapkan`** | `report_cards` + `promotions_graduation` |
| Analisis butir/statistik | **`Belum ditetapkan`** | `reporting_analytics` |
| Lock/koreksi/audit | **`Belum ditetapkan`** | `audit_logs` |
| UI/form | **`Belum ditetapkan`** | portal terkait |
