---
title: "Homework & Assignments Implementation"
feature: "homework_assignments"
slug: "homework_assignments"
version: "v1"
status: "draft"
created_at: "2026-12-14T04:00:00Z"
updated_at: "2026-12-14T04:00:00Z"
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
  - learning_management
  - gradebook
  - calendar
  - notifications
  - file_documents
  - classes_sections
dependencies:
  - classes_sections
  - subjects_courses
  - teacher_assignments
  - file_documents
  - notifications
tags:
  - homework
  - assignments
  - submissions
  - grading
supersedes: null
superseded_by: null
change_summary: "Spesifikasi implementasi pertama homework_assignments: assignment per kelas+mapel+guru dengan due date dan publish, submission siswa (teks/link/file) dengan status late, penilaian + feedback, daftar, permission + policy, kriteria, dan rencana test backend untuk AKSAR-254 sampai AKSAR-257. Group, rubric, versioning, dan reminder ditunda."
versioning_policy: "Do not overwrite; create v2/v3 for changes."
---

# Homework & Assignments Implementation Specification v1

## 1. Ringkasan

Tujuan fase ini (backend saja, tanpa halaman baru):

1. Tabel `assignments` dan `assignment_submissions`.
2. Assignment per kelas + mapel + guru + semester opsional, due date, skor maksimum, status draft/published.
3. Submission siswa berupa teks, link, dan/atau file dari modul dokumen.
4. Status `submitted`/`late`/`graded`.
5. Penilaian dengan skor dan feedback.
6. API create/publish/list, submit, daftar submission, grade.
7. Permission `academics.assignments.manage` + policy.
8. Test validasi, isolasi, late, resubmission, grading, dan policy.

Fase ini sengaja **tidak** membangun:

- Group assignment, group member, shared grading.
- Rubric, rubric score, peer review, plagiarism/originality, AI assistance.
- File scanning, preview, versioning submission, attachment multi-file.
- Resubmission limit, revision-request workflow, original preservation, rework loop penuh.
- Reminder otomatis, notifikasi, kalender, parent portal.
- Recurrence, template assignment.
- Late penalty, cutoff, no-late policy.
- Gradebook sync, kategori, bobot, letter grade otomatis, release/return.
- Analytics, export, print/PDF.
- Quiz/exam integration.
- Audit, retensi, dan UI.

Semua yang belum diputuskan ditandai **`Belum ditetapkan`**.

## 2. Sumber keputusan dan aturan kepatuhan

| Sumber | Dipakai untuk |
| --- | --- |
| `.caches/brainstromings/homework_assignments/v1.md` | Tipe, submission, late/rework, grading, group, notifikasi/visibilitas, recurrence/template, scope |
| `.caches/brainstromings/classes_sections/implementation-v1.md` | Kelas |
| `.caches/brainstromings/subjects_courses/implementation-v1.md` | Mapel |
| `.caches/brainstromings/teacher_assignments/implementation-v1.md` | Guru |
| `.caches/brainstromings/file_documents/implementation-v1.md` | File submission |
| `go.laravel.com v0.3.0` docs | `models.md`, `schema.md`, `testing.md` |

Keputusan user tidak diubah; default teknis diberi label **DEFAULT TEKNIS**; yang belum diputuskan **`Belum ditetapkan`**.

## 3. Fase

| Fase | Cakupan | Status |
| --- | --- | --- |
| AKSAR-254 | Spesifikasi ini | Dikerjakan |
| AKSAR-255 | Tabel, model, API, permission, policy, test dasar | Menunggu AKSAR-254 |
| AKSAR-256 | Test matrix validasi/isolasi/late/grading, check proyek | Menunggu AKSAR-255 |
| AKSAR-257 | Review kesiapan, risiko, readback | Menunggu AKSAR-256 |
| Lanjutan | Group, rubric, versioning, reminder, notifikasi, gradebook, analitik, UI | `Belum ditetapkan` |

## 4. Fungsi

| ID | Fungsi | Komponen | Modul |
| --- | --- | --- | --- |
| F1 | Assignment | `assignments` | `learning` |
| F2 | Submission | `assignment_submissions` | `learning` |
| F3 | Buat/publish/daftar | `learning.CreateAssignment`, `PublishAssignment`, `Assignments` | `learning` |
| F4 | Submit | `learning.SubmitAssignment` | `learning` |
| F5 | Daftar submission + nilai | `learning.Submissions`, `GradeSubmission` | `learning` |
| F6 | Permission + policy | `learning.assignments.manage`, `policies.ManageAssignments` | `learning` |

## 5. Pengguna dan permission

| Pengguna | Dampak |
| --- | --- |
| Guru | Membuat assignment dan menilai bila role memiliki permission. |
| Siswa | Menyerahkan tugas bila terdaftar di kelas. |
| Orang tua | Melihat `Belum ditetapkan`. |
| `school_admin` | Sesuai permission; matrix **`Belum ditetapkan`**. |
| Platform admin | Tidak mendapat akses tenant tanpa membership. |

- Permission `learning.assignments.manage` dideklarasikan; seeding **`Belum ditetapkan`**.
- Permission submit siswa **`Belum ditetapkan`**; fase ini hanya validasi enrollment.

## 6. Data dan model

### 6.1 `assignments`

| Kolom | Tipe | Constraint |
| --- | --- | --- |
| `id` | bigint identity | PK |
| `school_id` | bigint | FK cascade |
| `class_id` | bigint | FK `classes(id)` cascade |
| `subject_id` | bigint | FK `subjects(id)` cascade |
| `teacher_id` | bigint | FK `teachers(id)` cascade |
| `term_id` | bigint | NULLABLE FK `terms(id)` null on delete |
| `title` | varchar(150) | NOT NULL |
| `instructions` | text | NULLABLE |
| `assigned_on` | date | NOT NULL |
| `due_at` | timestamp UTC | NOT NULL |
| `max_score` | decimal(6,2) | NULLABLE |
| `status` | varchar(20) | CHECK (`draft`, `published`, `closed`, `archived`), DEFAULT `draft` |
| `created_at`, `updated_at` | timestamp UTC | |

Index: `school_id, class_id`, `subject_id`, `teacher_id`.

### 6.2 `assignment_submissions`

| Kolom | Tipe | Constraint |
| --- | --- | --- |
| `id` | bigint identity | PK |
| `school_id` | bigint | FK cascade |
| `assignment_id` | bigint | FK `assignments(id)` cascade |
| `student_id` | bigint | FK `students(id)` cascade |
| `content` | text | NULLABLE |
| `link` | varchar(255) | NULLABLE |
| `file_id` | bigint | NULLABLE FK `files(id)` null on delete |
| `submitted_at` | timestamp UTC | NOT NULL |
| `status` | varchar(20) | CHECK (`submitted`, `late`, `graded`), DEFAULT `submitted` |
| `score` | decimal(6,2) | NULLABLE |
| `feedback` | text | NULLABLE |
| `graded_by` | bigint | NULLABLE FK `users(id)` null on delete |
| `graded_at` | timestamp UTC | NULLABLE |
| `created_at`, `updated_at` | timestamp UTC | |

Index: `UNIQUE(assignment_id, student_id)`, `school_id, student_id`.

**DEFAULT TEKNIS:** satu submission aktif per siswa per assignment; versi submission tidak disimpan pada fase ini.

### 6.3 Model

- `learning/models.Assignment` dengan enum `AssignmentStatus`.
- `learning/models.AssignmentSubmission` dengan enum `SubmissionStatus`.

## 7. API

File: `modules/learning/assignments.go`.

```go
type AssignmentInput struct {
	ClassID      int64
	SubjectID    int64
	TeacherID    int64
	TermID       *int64
	Title        string
	Instructions string
	AssignedOn   date.Date
	DueAt        time.Time
	MaxScore     *numeric.Decimal
}

type SubmissionInput struct {
	AssignmentID int64
	StudentID    int64
	Content      string
	Link         string
	FileID       *int64
}

func CreateAssignment(ctx context.Context, in AssignmentInput) (*models.Assignment, error)
func PublishAssignment(ctx context.Context, id int64) (*models.Assignment, error)
func Assignments(ctx context.Context, classID int64) ([]models.Assignment, error)
func SubmitAssignment(ctx context.Context, in SubmissionInput) (*models.AssignmentSubmission, error)
func Submissions(ctx context.Context, assignmentID int64) ([]models.AssignmentSubmission, error)
func GradeSubmission(ctx context.Context, submissionID int64, score numeric.Decimal, feedback string, gradedBy *int64) (*models.AssignmentSubmission, error)
```

Aturan:

1. Sekolah dari context.
2. Assignment: kelas, mapel, guru sekolah context → `404`; guru aktif → `422`; semester harus satu tahun dengan kelas → `422`; judul 1–150; instruksi maks 10000; `assigned_on` wajib; `due_at` setelah awal hari `assigned_on` (UTC) → `422`; `max_score` bila ada harus > 0 dan maks 9999.99; status awal draft.
3. `PublishAssignment`: hanya draft → published; kedua `422`.
4. Submission: assignment sekolah context → `404`; harus published; siswa sekolah context → `404`; siswa harus enrollment aktif di kelas assignment → `422`; minimal salah satu content/link/file → `422`; link maks 255; file sekolah context → `404`; content maks 20000; due date menentukan status `late`; submission yang sudah graded tidak dapat diubah → `422`; resubmission sebelum graded menimpa baris.
5. `GradeSubmission`: submission sekolah context → `404`; skor 0..max_score (bila max ada) → `422`; feedback maks 5000; status `graded`, `graded_by`/`graded_at`; regrade diizinkan pada fase ini.
6. `Assignments(classID)` dan `Submissions(assignmentID)` school-scoped.

## 8. Policy

File: `policies/school.go`.

```go
func ManageAssignments(school *platformmodels.School) auth.Ability[appmodels.User]
```

- Wajib `learning.assignments.manage`.
- Sekolah context sama; default deny.

## 9. Tenant isolation dan keamanan

- Semua baris sekolah context; relasi lintas sekolah ditolak.
- Submission file divalidasi ke sekolah yang sama.
- Konten disimpan teks biasa; render aman di frontend.

## 10. Risiko dan mitigasi

| Risiko | Dampak | Mitigasi |
| --- | --- | --- |
| Lintas sekolah | Kebocoran tugas/nilai | Context + FK + test |
| Siswa bukan anggota kelas | Submission salah | Cek enrollment |
| Submission ganda | Data ganda | Unique + upsert |
| Late salah | Nilai salah | Bandingkan due_at |
| Skor melebihi maksimum | Data salah | Validasi |
| File berbahaya | Malware | Scanning `Belum ditetapkan` |
| Tanpa versi | Kehilangan submission asli | `Belum ditetapkan` |

## 11. Kriteria selesai AKSAR-255

- [ ] Migration dua tabel berjalan.
- [ ] Assignment dibuat dan dipublikasikan.
- [ ] Relasi sekolah lain `404`; guru nonaktif `422`.
- [ ] Tanggal/skor maksimum tervalidasi.
- [ ] Submission hanya untuk siswa terdaftar dan assignment published.
- [ ] Late ditandai dari due date.
- [ ] Submission minimal satu konten/link/file.
- [ ] Resubmission sebelum graded menimpa; setelah graded `422`.
- [ ] Grading memvalidasi skor dan mengisi metadata.
- [ ] Daftar assignment/submission ter-scope.
- [ ] Policy allow/deny benar.
- [ ] Semua check proyek lulus.

## 12. Rencana test

### 12.1 Package `learning`

File: `modules/learning/assignments_test.go`, package `learning_test`.

| Test | Isi |
| --- | --- |
| `TestCreateAssignment` | Tersimpan draft |
| `TestCreateAssignmentValidates` | Judul, due, skor |
| `TestAssignmentRelationsAreSchoolScoped` | Kelas/mapel/guru `404` |
| `TestAssignmentRejectsInactiveTeacher` | `422` |
| `TestTermFromAnotherYear` | `422` |
| `TestPublishAssignment` | Published; kedua `422` |
| `TestSubmitAssignment` | Submitted |
| `TestSubmitLate` | Late |
| `TestSubmitRequiresEnrollment` | `422` |
| `TestSubmitRequiresPublished` | `422` |
| `TestSubmitValidatesContent` | `422` |
| `TestSubmitFileIsSchoolScoped` | `404` |
| `TestResubmitBeforeGraded` | Satu baris |
| `TestResubmitAfterGraded` | `422` |
| `TestGradeSubmission` | Skor + feedback + metadata |
| `TestGradeRejectsScoreAboveMax` | `422` |
| `TestAssignmentsFilterClass` | Isolasi |
| `TestSubmissionsFilterAssignment` | Isolasi |
| `TestManageAssignmentsPolicy` | Allow/deny/other school |

### 12.2 Test yang tidak dijalankan

- Group, rubric, peer review, plagiarism, AI, scanning/preview, versi submission, resubmission limit, revisi penuh, reminder/notifikasi, kalender, parent portal, recurrence, template, late penalty/cutoff, gradebook sync, letter grade, release/return, analytics, export, print, quiz integration, audit, retention, UI.

## 13. Rencana implementasi file

- `modules/learning/database/migrations/2026_12_14_004100_learning_create_assignments_table.go`
- `modules/learning/database/migrations/2026_12_14_004110_learning_create_assignment_submissions_table.go`
- `modules/learning/database/migrations/migrations.go`
- `modules/learning/models/assignment.go`
- `modules/learning/models/assignment_submission.go`
- `modules/learning/assignments.go`
- `modules/learning/assignments_test.go`
- `modules/learning/module.go` (tabel + permission)
- `policies/school.go`

## 14. Keputusan terbuka

| Item | Status | Pemilik berikutnya |
| --- | --- | --- |
| Tipe assignment final | **`Belum ditetapkan`** | `homework_assignments` v2 |
| Submission multi-file dan versioning | **`Belum ditetapkan`** | `file_documents` |
| Late policy/penalty/cutoff | **`Belum ditetapkan`** | `homework_assignments` v2 |
| Resubmission limit dan revision workflow | **`Belum ditetapkan`** | `homework_assignments` v2 |
| Group assignment | **`Belum ditetapkan`** | `homework_assignments` v2 |
| Rubric dan grading method final | **`Belum ditetapkan`** | `homework_assignments` v2 |
| Gradebook sync/kategori/bobot/release | **`Belum ditetapkan`** | `gradebook` |
| Reminder dan notifikasi | **`Belum ditetapkan`** | `notifications` v2 |
| Parent visibility | **`Belum ditetapkan`** | `parent_portal` |
| Recurrence dan template | **`Belum ditetapkan`** | `homework_assignments` v2 |
| Analytics dan export | **`Belum ditetapkan`** | `reporting_analytics` |
| Audit dan retensi | **`Belum ditetapkan`** | `audit_logs` + `data_privacy` |
| UI/form | **`Belum ditetapkan`** | portal terkait |
