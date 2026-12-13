---
title: "Learning Management Implementation"
feature: "learning_management"
slug: "learning_management"
version: "v1"
status: "draft"
created_at: "2026-12-14T05:00:00Z"
updated_at: "2026-12-14T05:00:00Z"
document_type: "implementation_specification"
project: "aksara-schools"
product: "SaaS School Management System"
tenant_model: "school"
architecture: "shared_database_multi_tenant"
scope: "full_feature"
language: "id"
audience:
  - teacher
  - student
  - parent
  - school_admin
  - developer
priority: "high"
owner: "user"
requested_by: "user"
source: "user_brainstorming_request"
related_features:
  - curriculum
  - homework_assignments
  - exams_assessments
  - file_documents
  - messaging
  - reporting_analytics
dependencies:
  - classes_sections
  - subjects_courses
  - teacher_assignments
  - file_documents
  - roles_permissions
tags:
  - lms
  - learning
  - materials
  - progress
supersedes: null
superseded_by: null
change_summary: "Spesifikasi implementasi pertama learning_management: course + lesson per kelas/mapel/guru/tahun dengan status dan jadwal rilis, progres siswa per lesson, ringkasan course, permission + policy, kriteria, dan rencana test backend untuk AKSAR-259 sampai AKSAR-262. Resource file, diskusi, kuis, dan integrasi rapor ditunda."
versioning_policy: "Do not overwrite; create v2/v3 for changes."
---

# Learning Management Implementation Specification v1

## 1. Ringkasan

Tujuan fase ini (backend saja, tanpa halaman baru):

1. Tabel `learning_courses`, `learning_lessons`, `learning_progress` per sekolah.
2. Course per kelas + mapel + guru + tahun ajaran + semester opsional, status draft/published.
3. Lesson berurutan di dalam course, status draft/published, jadwal rilis opsional.
4. Progres siswa per lesson: waktu belajar dan penanda selesai.
5. Ringkasan progres course.
6. Permission `learning.materials.manage` + policy.
7. Test validasi, isolasi, publish, urutan, enrollment, progres, ringkasan, dan policy.

Fase ini sengaja **tidak** membangun:

- Resource file/video/embed dan lampiran lesson.
- Modul/topic hierarchy di luar course → lesson.
- Prerequisite, sequential unlock, completion threshold video/read.
- Kuis/checkpoint dan integrasi `exams_assessments`.
- Diskusi/komentar/moderasi.
- Integrasi gradebook, rapor, kurikulum CP/TP/ATP, lesson plan.
- Parent view dan notifikasi.
- Library berbagi antar guru, template, versi konten, restore.
- SCORM/LTI/xAPI/QTI, live class, attendance.
- Analytics, export, retensi, audit, UI.

Semua yang belum diputuskan ditandai **`Belum ditetapkan`**.

## 2. Sumber keputusan dan aturan kepatuhan

| Sumber | Dipakai untuk |
| --- | --- |
| `.caches/brainstromings/learning_management/v1.md` | Scope LMS, tipe konten, struktur, rilis, progres, sharing/versi, diskusi, assessment, inclusion |
| `.caches/brainstromings/homework_assignments/implementation-v1.md` | Pola assignment dan submission |
| `.caches/brainstromings/file_documents/implementation-v1.md` | File (belum dipakai) |
| `.caches/brainstromings/multi_tenancy/implementation-v1.md` | Tenant context |
| `go.laravel.com v0.3.0` docs | `models.md`, `schema.md`, `testing.md` |

Keputusan user tidak diubah; default teknis diberi label **DEFAULT TEKNIS**; yang belum diputuskan **`Belum ditetapkan`**.

## 3. Fase

| Fase | Cakupan | Status |
| --- | --- | --- |
| AKSAR-259 | Spesifikasi ini | Dikerjakan |
| AKSAR-260 | Tabel, model, API, permission, policy, test dasar | Menunggu AKSAR-259 |
| AKSAR-261 | Test matrix validasi/publish/progres/isolasi, check proyek | Menunggu AKSAR-260 |
| AKSAR-262 | Review kesiapan, risiko, readback | Menunggu AKSAR-261 |
| Lanjutan | Resource, prerequisite, kuis, diskusi, rapor, versi, library, SCORM/LTI, analytics, UI | `Belum ditetapkan` |

## 4. Fungsi

| ID | Fungsi | Komponen | Modul |
| --- | --- | --- | --- |
| F1 | Course | `learning_courses` | `learning` |
| F2 | Lesson | `learning_lessons` | `learning` |
| F3 | Progres | `learning_progress` | `learning` |
| F4 | Buat/publish course | `learning.CreateCourse`, `PublishCourse` | `learning` |
| F5 | Buat/publish lesson + daftar | `learning.CreateLesson`, `PublishLesson`, `Lessons` | `learning` |
| F6 | Catat progres + ringkasan | `learning.RecordLessonProgress`, `CourseProgress` | `learning` |
| F7 | Permission + policy | `learning.materials.manage`, `policies.ManageLearning` | `learning` |

## 5. Pengguna dan permission

| Pengguna | Dampak |
| --- | --- |
| Guru | Membuat course/lesson bila role memiliki permission. |
| Siswa | Mencatat progres bila terdaftar di kelas. |
| Orang tua | Melihat `Belum ditetapkan`. |
| `school_admin` | Sesuai permission; matrix **`Belum ditetapkan`**. |
| Platform admin | Tidak mendapat akses tenant tanpa membership. |

- Permission `learning.materials.manage` dideklarasikan; seeding **`Belum ditetapkan`**.
- Permission siswa untuk progres **`Belum ditetapkan`**; fase ini memvalidasi enrollment.

## 6. Data dan model

### 6.1 `learning_courses`

| Kolom | Tipe | Constraint |
| --- | --- | --- |
| `id` | bigint identity | PK |
| `school_id` | bigint | FK cascade |
| `class_id` | bigint | FK `classes(id)` cascade |
| `subject_id` | bigint | FK `subjects(id)` cascade |
| `teacher_id` | bigint | FK `teachers(id)` cascade |
| `academic_year_id` | bigint | FK `academic_years(id)` cascade |
| `term_id` | bigint | NULLABLE FK `terms(id)` null on delete |
| `title` | varchar(150) | NOT NULL |
| `description` | text | NULLABLE |
| `status` | varchar(20) | CHECK (`draft`, `published`, `scheduled`, `archived`), DEFAULT `draft` |
| `release_at` | timestamp UTC | NULLABLE |
| `created_at`, `updated_at` | timestamp UTC | |

Index: `school_id, class_id`, `subject_id`, `teacher_id`.

### 6.2 `learning_lessons`

| Kolom | Tipe | Constraint |
| --- | --- | --- |
| `id` | bigint identity | PK |
| `school_id` | bigint | FK cascade |
| `course_id` | bigint | FK `learning_courses(id)` cascade |
| `title` | varchar(150) | NOT NULL |
| `content` | text | NULLABLE |
| `position` | integer | NOT NULL |
| `status` | varchar(20) | CHECK (`draft`, `published`, `archived`), DEFAULT `draft` |
| `release_at` | timestamp UTC | NULLABLE |
| `created_at`, `updated_at` | timestamp UTC | |

Index: `UNIQUE(course_id, position)`.

### 6.3 `learning_progress`

| Kolom | Tipe | Constraint |
| --- | --- | --- |
| `id` | bigint identity | PK |
| `school_id` | bigint | FK cascade |
| `lesson_id` | bigint | FK `learning_lessons(id)` cascade |
| `student_id` | bigint | FK `students(id)` cascade |
| `seconds_spent` | integer | NOT NULL DEFAULT 0 |
| `completed_at` | timestamp UTC | NULLABLE |
| `created_at`, `updated_at` | timestamp UTC | |

Index: `UNIQUE(lesson_id, student_id)`, `school_id, student_id`.

### 6.4 Model

- `learning/models.LearningCourse` dengan enum `CourseStatus`.
- `learning/models.LearningLesson` dengan enum `LessonStatus`.
- `learning/models.LearningProgress`.

## 7. API

File: `modules/learning/materials.go`.

```go
type CourseInput struct {
	ClassID      int64
	SubjectID    int64
	TeacherID    int64
	TermID       *int64
	Title        string
	Description  string
}

type LessonInput struct {
	Title     string
	Content   string
	Position  int
	ReleaseAt *time.Time
}

type ProgressInput struct {
	LessonID     int64
	StudentID    int64
	SecondsSpent int
	Completed    bool
}

type CourseProgressSummary struct {
	TotalLessons     int
	CompletedLessons int
	SecondsSpent     int
}

func CreateCourse(ctx context.Context, in CourseInput) (*models.LearningCourse, error)
func PublishCourse(ctx context.Context, id int64) (*models.LearningCourse, error)
func Courses(ctx context.Context, classID int64) ([]models.LearningCourse, error)
func CreateLesson(ctx context.Context, courseID int64, in LessonInput) (*models.LearningLesson, error)
func PublishLesson(ctx context.Context, id int64) (*models.LearningLesson, error)
func Lessons(ctx context.Context, courseID int64) ([]models.LearningLesson, error)
func RecordLessonProgress(ctx context.Context, in ProgressInput) (*models.LearningProgress, error)
func CourseProgress(ctx context.Context, courseID, studentID int64) (CourseProgressSummary, error)
```

Aturan:

1. Sekolah dari context; semua baris school-scoped.
2. Course: kelas, mapel, guru sekolah context → `404`; guru aktif → `422`; semester satu tahun → `422`; judul 1–150; deskripsi maks 10000; tahun dari kelas.
3. `PublishCourse`: hanya draft → published; kedua `422`.
4. Lesson: course sekolah context → `404`; judul 1–150; konten maks 50000; position ≥1 dan unik per course → `422`; `release_at` opsional.
5. `PublishLesson`: hanya draft → published; kedua `422`.
6. `Lessons`: school-scoped, urut position.
7. Progres: lesson sekolah context → `404`; lesson harus published; siswa sekolah context → `404`; siswa harus enrollment aktif di kelas course → `422`; `seconds_spent` 0–86400 per panggilan; upsert menambah detik; `Completed` mengisi `completed_at` sekali.
8. `CourseProgress`: course dan siswa school-scoped; hitung jumlah lesson published, lesson completed, total detik.
9. Tidak ada file/embed pada fase ini.

## 8. Policy

File: `policies/school.go`.

```go
func ManageLearning(school *platformmodels.School) auth.Ability[appmodels.User]
```

- Wajib `learning.materials.manage`.
- Sekolah context sama; default deny.

## 9. Tenant isolation dan keamanan

- Course, lesson, dan progress selalu sekolah context.
- Siswa hanya dapat progres pada course kelasnya.
- Tidak ada berbagi konten antar sekolah.
- Konten disimpan teks biasa; render aman di frontend.

## 10. Risiko dan mitigasi

| Risiko | Dampak | Mitigasi |
| --- | --- | --- |
| Lintas sekolah | Kebocoran materi | Context + FK + test |
| Progres siswa lain | Data salah | Cek enrollment |
| Lesson draft diakses | Kebocoran | Cek published |
| Duplikasi progres | Data ganda | Unique + upsert |
| Detik negatif | Data rusak | Validasi |
| Tanpa versi | Materi lama berubah | `Belum ditetapkan` |

## 11. Kriteria selesai AKSAR-260

- [ ] Migration tiga tabel berjalan.
- [ ] Course dibuat dan dipublikasikan.
- [ ] Relasi sekolah lain `404`; guru nonaktif `422`.
- [ ] Lesson dibuat dengan position unik dan urut.
- [ ] Lesson draft tidak dapat diproses.
- [ ] Progres hanya siswa terdaftar; upsert menambah detik; completed mengisi waktu.
- [ ] Ringkasan course benar.
- [ ] Semua data school-scoped.
- [ ] Policy allow/deny benar.
- [ ] Semua check proyek lulus.

## 12. Rencana test

### 12.1 Package `learning`

File: `modules/learning/materials_test.go`, package `learning_test`.

| Test | Isi |
| --- | --- |
| `TestCreateCourse` | Tersimpan draft |
| `TestCourseValidates` | Judul, relasi, semester |
| `TestCourseRelationIsSchoolScoped` | `404` |
| `TestCourseRejectsInactiveTeacher` | `422` |
| `TestPublishCourse` | Published; kedua `422` |
| `TestCreateLesson` | Tersimpan |
| `TestLessonPositionUnique` | `422` |
| `TestLessonsOrdered` | Urut position |
| `TestPublishLesson` | Published; kedua `422` |
| `TestLessonValidates` | Judul/konten/position |
| `TestRecordProgress` | Baris baru |
| `TestProgressAccumulates` | Detik bertambah |
| `TestProgressCompletes` | `completed_at` terisi |
| `TestProgressRequiresEnrollment` | `422` |
| `TestProgressRequiresPublishedLesson` | `422` |
| `TestProgressIsSchoolScoped` | `404` |
| `TestCourseProgressSummary` | Hitungan |
| `TestManageLearningPolicy` | Allow/deny/other school |

### 12.2 Test yang tidak dijalankan

- Resource file/video/embed, prerequisite/unlock, kuis, diskusi, rapor, versi, library, SCORM/LTI, live class, analytics, audit, UI.

## 13. Rencana implementasi file

- `modules/learning/database/migrations/2026_12_14_004200_learning_create_learning_courses_table.go`
- `modules/learning/database/migrations/2026_12_14_004210_learning_create_learning_lessons_table.go`
- `modules/learning/database/migrations/2026_12_14_004220_learning_create_learning_progress_table.go`
- `modules/learning/database/migrations/migrations.go`
- `modules/learning/models/learning_course.go`
- `modules/learning/models/learning_lesson.go`
- `modules/learning/models/learning_progress.go`
- `modules/learning/materials.go`
- `modules/learning/materials_test.go`
- `modules/learning/module.go` (tabel + permission)
- `policies/school.go`

## 14. Keputusan terbuka

| Item | Status | Pemilik berikutnya |
| --- | --- | --- |
| Tipe resource dan embed | **`Belum ditetapkan`** | `file_documents` |
| Prerequisite/sequential unlock | **`Belum ditetapkan`** | `learning_management` v2 |
| Completion criteria dan threshold | **`Belum ditetapkan`** | `learning_management` v2 |
| Kuis/checkpoint | **`Belum ditetapkan`** | `exams_assessments` |
| Diskusi dan moderasi | **`Belum ditetapkan`** | `learning_management` v2 |
| Integrasi gradebook/rapor/kurikulum | **`Belum ditetapkan`** | `gradebook` + `report_cards` |
| Parent view | **`Belum ditetapkan`** | `parent_portal` |
| Library berbagi, template, versi | **`Belum ditetapkan`** | `learning_management` v2 |
| SCORM/LTI/xAPI/QTI | **`Belum ditetapkan`** | `learning_management` v2 |
| Analytics | **`Belum ditetapkan`** | `reporting_analytics` |
| Audit dan retensi | **`Belum ditetapkan`** | `audit_logs` + `data_privacy` |
| UI/form | **`Belum ditetapkan`** | portal terkait |
