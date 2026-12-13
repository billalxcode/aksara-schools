---
title: "Teacher Assignments Implementation"
feature: "teacher_assignments"
slug: "teacher_assignments"
version: "v1"
status: "draft"
created_at: "2026-12-13T22:00:00Z"
updated_at: "2026-12-13T22:00:00Z"
document_type: "implementation_specification"
project: "aksara-schools"
product: "SaaS School Management System"
tenant_model: "school"
architecture: "shared_database_multi_tenant"
scope: "full_feature"
language: "id"
audience:
  - school_admin
  - principal
  - teacher
  - registrar
  - developer
priority: "high"
owner: "user"
requested_by: "user"
source: "user_brainstorming_request"
related_features:
  - teacher_management
  - classes_sections
  - subjects_courses
  - scheduling_timetable
  - substitute_teaching
  - reporting_analytics
dependencies:
  - teacher_management
  - classes_sections
  - subjects_courses
  - academic_year_terms
tags:
  - assignments
  - teaching-load
  - workload
  - homeroom
supersedes: null
superseded_by: null
change_summary: "Spesifikasi implementasi pertama teacher_assignments: penugasan guru ke mapel+kelas+tahun+semester dengan role, tanggal efektif, partial unique aktif, assign/end/list, permission + policy, kriteria, dan rencana test backend untuk AKSAR-224 sampai AKSAR-227. Workload, konflik jadwal, dan substitute ditunda."
versioning_policy: "Do not overwrite; create v2/v3 for changes."
---

# Teacher Assignments Implementation Specification v1

## 1. Ringkasan

Tujuan fase ini (backend saja, tanpa halaman baru):

1. Tabel `teacher_assignments` per sekolah.
2. Penugasan guru ke mapel + kelas + tahun ajaran + semester opsional dengan role.
3. Tanggal mulai/selesai efektif dan partial unique untuk penugasan aktif.
4. API `AssignTeacher`, `TeacherAssignments`, `ClassAssignments`, `EndAssignment`.
5. Validasi relasi school-scoped, status guru aktif, dan semester dalam tahun yang sama.
6. Permission `people.teacher_assignments.manage` + policy.
7. Test penugasan, duplikasi, guru nonaktif, semester beda tahun, isolasi, end, dan policy.

Fase ini sengaja **tidak** membangun:

- Workload target/max, balancing, periods per week, max per day/class/student.
- Konflik jadwal/ruang/kelas, availability, leave, holiday, substitute fallback.
- Approval, audit, notifikasi perubahan.
- Team teaching detail, co-teaching, department lead workflow.
- Gradebook/attendance/report permission otomatis dari assignment.
- Snapshot historis dan laporan workload.
- Import/export.
- UI/form.

Semua yang belum diputuskan ditandai **`Belum ditetapkan`**.

## 2. Sumber keputusan dan aturan kepatuhan

| Sumber | Dipakai untuk |
| --- | --- |
| `.caches/brainstromings/teacher_assignments/v1.md` | Tipe assignment, scope, workload, eligibility, conflict, history, permission, report |
| `.caches/brainstromings/teacher_management/implementation-v1.md` | Guru dan status |
| `.caches/brainstromings/classes_sections/implementation-v1.md` | Kelas dan tahun ajaran |
| `.caches/brainstromings/subjects_courses/implementation-v1.md` | Mapel |
| `.caches/brainstromings/academic_year_terms/implementation-v1.md` | Semester |
| `go.laravel.com v0.3.0` docs | `models.md`, `schema.md`, `testing.md` |

Keputusan user tidak diubah; default teknis diberi label **DEFAULT TEKNIS**; yang belum diputuskan **`Belum ditetapkan`**.

## 3. Fase

| Fase | Cakupan | Status |
| --- | --- | --- |
| AKSAR-224 | Spesifikasi ini | Dikerjakan |
| AKSAR-225 | Tabel, model, API, permission, policy, test dasar | Menunggu AKSAR-224 |
| AKSAR-226 | Test matrix validasi/duplikasi/isolasi/end, check proyek | Menunggu AKSAR-225 |
| AKSAR-227 | Review kesiapan, risiko, readback | Menunggu AKSAR-226 |
| Lanjutan | Workload, konflik, approval, substitute, permission turunan, snapshot, report, import, audit, UI | `Belum ditetapkan` |

## 4. Fungsi

| ID | Fungsi | Komponen | Modul |
| --- | --- | --- | --- |
| F1 | Penugasan guru | `teacher_assignments` | `people` |
| F2 | Assign | `people.AssignTeacher` | `people` |
| F3 | End | `people.EndAssignment` | `people` |
| F4 | Daftar per guru/kelas | `TeacherAssignments`, `ClassAssignments` | `people` |
| F5 | Permission + policy | `people.teacher_assignments.manage`, `policies.ManageTeacherAssignments` | `people` |

## 5. Pengguna dan permission

| Pengguna | Dampak |
| --- | --- |
| `school_admin` | Menugaskan guru bila role memiliki permission. |
| Principal | Sesuai permission; matrix **`Belum ditetapkan`**. |
| Guru | Melihat penugasan sendiri `Belum ditetapkan`. |
| Platform admin | Tidak mendapat akses tenant tanpa membership. |

- Permission `people.teacher_assignments.manage` dideklarasikan; seeding **`Belum ditetapkan`**.
- Matrix role **`Belum ditetapkan`**.

## 6. Data dan model

### 6.1 `teacher_assignments`

| Kolom | Tipe | Constraint |
| --- | --- | --- |
| `id` | bigint identity | PK |
| `school_id` | bigint | FK `schools(id)` cascade |
| `teacher_id` | bigint | FK `teachers(id)` cascade |
| `subject_id` | bigint | FK `subjects(id)` cascade |
| `class_id` | bigint | FK `classes(id)` cascade |
| `academic_year_id` | bigint | FK `academic_years(id)` cascade |
| `term_id` | bigint | NULLABLE FK `terms(id)` null on delete |
| `role` | varchar(30) | CHECK (`subject_teacher`, `homeroom_teacher`, `co_teacher`, `team_teaching`, `department_lead`, `exam_invigilator`, `club_coach`, `event`, `substitute`) |
| `started_on` | date | NOT NULL |
| `ended_on` | date | NULLABLE |
| `created_at`, `updated_at` | timestamp UTC | |

Index:

- `UNIQUE (teacher_id, class_id, subject_id, role) WHERE ended_on IS NULL` (partial, raw SQL).
- `teacher_id`, `class_id`, `subject_id`, `school_id, academic_year_id`.

### 6.2 Model

`people/models.TeacherAssignment` dengan enum `AssignmentRole`, relasi `Teacher`, `Subject`, `Class`, `AcademicYear`, `Term`.

## 7. API

File: `modules/people/assignments.go`.

```go
type AssignmentInput struct {
	TeacherID int64
	SubjectID int64
	ClassID   int64
	TermID    *int64
	Role      models.AssignmentRole
	StartedOn date.Date
}

func AssignTeacher(ctx context.Context, in AssignmentInput) (*models.TeacherAssignment, error)
func TeacherAssignments(ctx context.Context, teacherID int64) ([]models.TeacherAssignment, error)
func ClassAssignments(ctx context.Context, classID int64) ([]models.TeacherAssignment, error)
func EndAssignment(ctx context.Context, id int64, endedOn date.Date) (*models.TeacherAssignment, error)
```

Aturan:

1. Sekolah dari context.
2. Guru, mapel, kelas, semester selalu school-scoped → `404`.
3. Guru harus berstatus `active` → selain itu `422`.
4. Tahun ajaran diambil dari kelas.
5. Semester bila ada harus milik tahun ajaran yang sama → `422`.
6. Role default **DEFAULT TEKNIS** `subject_teacher`; harus valid.
7. `started_on` default hari ini bila kosong.
8. Penugasan aktif duplikat (guru+kelas+mapel+role) → `422`.
9. `EndAssignment`: baris school-scoped, harus aktif, `ended_on` tidak sebelum `started_on`; kedua `422`.
10. Daftar guru/kelas school-scoped dan urut `id DESC`; hanya baris aktif untuk daftar kelas? **DEFAULT TEKNIS:** semua baris per guru (riwayat), aktif saja per kelas.

## 8. Policy

File: `policies/school.go`.

```go
func ManageTeacherAssignments(school *platformmodels.School) auth.Ability[appmodels.User]
```

- Wajib `people.teacher_assignments.manage`.
- Sekolah context sama; default deny.

## 9. Tenant isolation dan keamanan

- Semua relasi harus satu sekolah.
- Tidak ada data jadwal/nilai pada slice ini.
- Konflik jadwal belum dicek karena jadwal belum ada.

## 10. Risiko dan mitigasi

| Risiko | Dampak | Mitigasi |
| --- | --- | --- |
| Lintas sekolah | Kebocoran | Scoped + FK + test |
| Penugasan ganda | Ambiguitas | Partial unique |
| Guru nonaktif ditugaskan | Data salah | Status check |
| Semester beda tahun | Laporan salah | Validasi tahun |
| Konflik jadwal | Jadwal bentrok | `Belum ditetapkan` |
| Tanpa audit | Tidak terlacak | `Belum ditetapkan` |

## 11. Kriteria selesai AKSAR-225

- [ ] Migration `teacher_assignments` berjalan dengan partial unique aktif.
- [ ] Assign menyimpan guru/mapel/kelas/tahun/semester/role/tanggal.
- [ ] Guru nonaktif `422`.
- [ ] Semester beda tahun `422`.
- [ ] Duplikat aktif `422`.
- [ ] Relasi sekolah lain `404`.
- [ ] End mengisi `ended_on`; kedua `422`.
- [ ] Daftar per guru/kelas ter-scope.
- [ ] Policy allow/deny benar.
- [ ] Semua check proyek lulus.

## 12. Rencana test

### 12.1 Package `people`

File: `modules/people/assignments_test.go`, package `people_test`.

| Test | Isi |
| --- | --- |
| `TestAssignTeacher` | Baris + tahun dari kelas |
| `TestAssignRequiresActiveTeacher` | `422` |
| `TestAssignRejectsOtherSchoolRelations` | Guru/mapel/kelas/semester `404` |
| `TestAssignRejectsTermFromAnotherYear` | `422` |
| `TestAssignRejectsDuplicate` | `422` |
| `TestAssignValidatesRole` | `422` |
| `TestEndAssignment` | `ended_on`; kedua `422` |
| `TestTeacherAssignmentsListsHistory` | Semua baris |
| `TestClassAssignmentsListsActive` | Hanya aktif |
| `TestManageTeacherAssignmentsPolicy` | Allow/deny/other school |

### 12.2 Test yang tidak dijalankan

- Workload, konflik, approval, substitute, permission turunan, snapshot, report, import/export, audit, UI.

## 13. Rencana implementasi file

- `modules/people/database/migrations/2026_12_13_003500_people_create_teacher_assignments_table.go`
- `modules/people/database/migrations/migrations.go`
- `modules/people/models/teacher_assignment.go`
- `modules/people/assignments.go`
- `modules/people/assignments_test.go`
- `modules/people/module.go` (tabel + permission)
- `policies/school.go`

## 14. Keputusan terbuka

| Item | Status | Pemilik berikutnya |
| --- | --- | --- |
| Role taxonomy final | **`Belum ditetapkan`** | `teacher_assignments` v2 |
| Workload target/max/balancing | **`Belum ditetapkan`** | `teacher_assignments` v2 |
| Konflik jadwal/ruang/kelas | **`Belum ditetapkan`** | `scheduling_timetable` |
| Approval perubahan penugasan | **`Belum ditetapkan`** | `teacher_assignments` v2 |
| Substitute dan leave fallback | **`Belum ditetapkan`** | `substitute_teaching` |
| Permission turunan untuk gradebook/attendance/rapor | **`Belum ditetapkan`** | `roles_permissions` v2 |
| Snapshot historis dan report workload | **`Belum ditetapkan`** | `reporting_analytics` |
| Import/export | **`Belum ditetapkan`** | `data_import_export` |
| Audit | **`Belum ditetapkan`** | `audit_logs` |
| UI/form | **`Belum ditetapkan`** | `school_admin_portal` |
