---
title: "Teacher Management Implementation"
feature: "teacher_management"
slug: "teacher_management"
version: "v1"
status: "draft"
created_at: "2026-12-13T20:00:00Z"
updated_at: "2026-12-13T20:00:00Z"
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
  - staff
  - student
  - parent
  - hr
  - developer
priority: "high"
owner: "user"
requested_by: "user"
source: "user_brainstorming_request"
related_features:
  - staff_management
  - teacher_assignments
  - scheduling_timetable
  - attendance_teacher_staff
  - leave_management
  - payroll
dependencies:
  - multi_tenancy
  - roles_permissions
  - user_accounts_authentication
  - file_documents
tags:
  - teachers
  - employees
  - profiles
  - qualifications
supersedes: null
superseded_by: null
change_summary: "Spesifikasi implementasi pertama teacher_management: profil guru per sekolah dengan NIP/NUPTK unik, akun dan foto opsional, tipe/status kepegawaian, update/status/archive, permission + policy, kriteria, dan rencana test backend untuk AKSAR-214 sampai AKSAR-217. Penugasan, kualifikasi, evaluasi, dan payroll ditunda."
versioning_policy: "Do not overwrite; create v2/v3 for changes."
---

# Teacher Management Implementation Specification v1

## 1. Ringkasan

Tujuan fase ini (backend saja, tanpa halaman baru):

1. Tabel `teachers` per sekolah.
2. NIP unik per sekolah dan NUPTK unik saat terisi.
3. Akun user dan foto opsional (school-scoped).
4. Tipe dan status kepegawaian.
5. API `CreateTeacher`, `UpdateTeacher`, `Teachers`, `Teacher`, `SetTeacherStatus`, `ArchiveTeacher`.
6. Permission `people.teachers.view`/`manage` + policy.
7. Test validasi, duplikasi, isolasi, filter, status, archive, dan policy.

Fase ini sengaja **tidak** membangun:

- Penugasan mapel/kelas/homeroom, workload, jadwal, konflik.
- Kualifikasi, sertifikasi, pengalaman, pelatihan, bahasa, skill, award.
- Evaluasi kinerja dan observasi.
- Kehadiran, cuti, guru pengganti.
- Kontrak, payroll, dokumen HR.
- Invitation, verifikasi email, portal guru.
- Custom fields, import/export, history/audit.
- Per-field permission dan masking data HR.
- UI/form.

Semua yang belum diputuskan ditandai **`Belum ditetapkan`**.

## 2. Sumber keputusan dan aturan kepatuhan

| Sumber | Dipakai untuk |
| --- | --- |
| `.caches/brainstromings/teacher_management/v1.md` | Profile data, employment types, qualifications, assignments, workload, evaluation, attendance, documents, account linking |
| `.caches/brainstromings/student_management/implementation-v1.md` | Pola profil orang dan uniqueness per sekolah |
| `.caches/brainstromings/file_documents/implementation-v1.md` | Foto |
| `.caches/brainstromings/multi_tenancy/implementation-v1.md` | Tenant dan uniqueness |
| `go.laravel.com v0.3.0` docs | `models.md`, `schema.md`, `testing.md` |

Keputusan user tidak diubah; default teknis diberi label **DEFAULT TEKNIS**; yang belum diputuskan **`Belum ditetapkan`**.

## 3. Fase

| Fase | Cakupan | Status |
| --- | --- | --- |
| AKSAR-214 | Spesifikasi ini | Dikerjakan |
| AKSAR-215 | Tabel, model, API, permission, policy, test dasar | Menunggu AKSAR-214 |
| AKSAR-216 | Test matrix validasi/duplikasi/isolasi/status, check proyek | Menunggu AKSAR-215 |
| AKSAR-217 | Review kesiapan, risiko, readback | Menunggu AKSAR-216 |
| Lanjutan | Penugasan, kualifikasi, evaluasi, attendance/leave, payroll, dokumen, portal, audit, UI | `Belum ditetapkan` |

## 4. Fungsi

| ID | Fungsi | Komponen | Modul |
| --- | --- | --- | --- |
| F1 | Profil guru | `teachers` | `people` |
| F2 | Buat/ubah/daftar/detail | `CreateTeacher`, `UpdateTeacher`, `Teachers`, `Teacher` | `people` |
| F3 | Status dan archive | `SetTeacherStatus`, `ArchiveTeacher` | `people` |
| F4 | Permission + policy | `people.teachers.view/manage`, `policies.ViewTeachers`/`ManageTeachers` | `people` |
| F5 | Isolasi sekolah | `school_id` context | `people` |

## 5. Pengguna dan permission

| Pengguna | Dampak |
| --- | --- |
| `school_admin` | Mengelola guru bila role memiliki permission. |
| Principal/HR | Sesuai permission; matrix **`Belum ditetapkan`**. |
| Guru | Melihat profil sendiri `Belum ditetapkan`. |
| Platform admin | Tidak mendapat akses tenant tanpa membership. |

- Permission `people.teachers.view`/`manage` dideklarasikan; seeding **`Belum ditetapkan`**.
- Matrix role **`Belum ditetapkan`**.

## 6. Data dan model

### 6.1 `teachers`

| Kolom | Tipe | Constraint |
| --- | --- | --- |
| `id` | bigint identity | PK |
| `school_id` | bigint | FK `schools(id)` cascade |
| `user_id` | bigint | NULLABLE FK `users(id)` null on delete |
| `photo_file_id` | bigint | NULLABLE FK `files(id)` null on delete |
| `employee_number` | varchar(30) | NOT NULL (NIP) |
| `nuptk` | varchar(30) | NULLABLE |
| `name` | varchar(150) | NOT NULL |
| `gender` | varchar(10) | CHECK (`male`, `female`) |
| `date_of_birth` | date | NULLABLE |
| `email` | varchar(150) | NULLABLE |
| `phone` | varchar(30) | NULLABLE |
| `employment_type` | varchar(20) | CHECK (`permanent`, `temporary`, `contract`, `honorary`, `intern`, `retired`, `part_time`, `volunteer`) |
| `employment_status` | varchar(20) | CHECK (`active`, `inactive`, `suspended`, `on_leave`, `resigned`, `retired`, `archived`), DEFAULT `active` |
| `joined_on` | date | NULLABLE |
| `archived_at` | timestamp UTC | NULLABLE |
| `created_at`, `updated_at` | timestamp UTC | |

Index:

- `UNIQUE(school_id, employee_number)`.
- `UNIQUE (school_id, nuptk) WHERE nuptk IS NOT NULL`.
- `school_id, employment_status`, `user_id`.

**DEFAULT TEKNIS:** NIP dan NUPTK unik per sekolah mengikuti keputusan uniqueness `multi_tenancy`; email tidak unik.

### 6.2 Model

`people/models.Teacher` dengan enum `EmploymentType`, `EmploymentStatus`, relasi `School`, `User`, `Photo`.

## 7. API

File: `modules/people/teachers.go`.

```go
type TeacherInput struct {
	EmployeeNumber   string
	NUPTK            string
	Name             string
	Gender           models.Gender
	DateOfBirth      *date.Date
	Email            string
	Phone            string
	EmploymentType   models.EmploymentType
	UserID           *int64
	PhotoFileID      *int64
	JoinedOn         *date.Date
}

type TeacherFilter struct {
	EmploymentType   models.EmploymentType
	EmploymentStatus models.EmploymentStatus
}

func CreateTeacher(ctx context.Context, in TeacherInput) (*models.Teacher, error)
func UpdateTeacher(ctx context.Context, id int64, in TeacherInput) (*models.Teacher, error)
func Teachers(ctx context.Context, filter TeacherFilter) ([]models.Teacher, error)
func Teacher(ctx context.Context, id int64) (*models.Teacher, error)
func SetTeacherStatus(ctx context.Context, id int64, status models.EmploymentStatus) (*models.Teacher, error)
func ArchiveTeacher(ctx context.Context, id int64) (*models.Teacher, error)
```

Aturan:

1. Sekolah dari context.
2. NIP wajib pola `^[A-Za-z0-9_-]+$` maks 30, unik per sekolah → `422`.
3. NUPTK opsional pola sama, unik per sekolah saat terisi → `422`.
4. Nama wajib 1–150.
5. Gender harus valid; DOB opsional tidak boleh masa depan.
6. Email opsional valid lowercase maks 150; telepon opsional pola `^[0-9 +()-]+$` maks 30.
7. Employment type default **DEFAULT TEKNIS** `permanent`; harus valid.
8. `user_id` bila ada harus membership aktif sekolah → `404`.
9. `photo_file_id` bila ada harus file sekolah → `404`.
10. Update school-scoped → `404`.
11. Filter opsional; urut nama.
12. Status harus valid; `archived` hanya lewat `ArchiveTeacher` → `422`.
13. `ArchiveTeacher` mengisi `archived_at` + status `archived`; kedua `422`.
14. Tidak ada hard delete.

## 8. Policy

File: `policies/school.go`.

```go
func ViewTeachers(school *platformmodels.School) auth.Ability[appmodels.User]
func ManageTeachers(school *platformmodels.School) auth.Ability[appmodels.User]
```

- View wajib `people.teachers.view`; manage wajib `people.teachers.manage`.
- Sekolah context sama; default deny.

## 9. Tenant isolation dan keamanan

- Guru selalu sekolah context; user/foto lintas sekolah ditolak.
- Data HR/payroll tidak ada pada slice ini.
- Per-field permission `Belum ditetapkan`.

## 10. Risiko dan mitigasi

| Risiko | Dampak | Mitigasi |
| --- | --- | --- |
| Lintas sekolah | Kebocoran data guru | Context + FK + test |
| NIP/NUPTK duplikat | Ambiguitas | Unique per sekolah |
| PII berlebih | Privasi | Field minimal; payroll dokumen ditunda |
| Per-field permission | Kebocoran | `Belum ditetapkan` |
| Tanpa audit | Tidak terlacak | `Belum ditetapkan` |

## 11. Kriteria selesai AKSAR-215

- [ ] Migration `teachers` berjalan.
- [ ] Guru dibuat dengan NIP unik per sekolah.
- [ ] NUPTK duplikat `422`.
- [ ] User/foto sekolah lain `404`.
- [ ] Validasi field `422`.
- [ ] Update/list/detail school-scoped.
- [ ] Filter tipe/status bekerja.
- [ ] Status invalid `422`; archive mengisi `archived_at`, kedua `422`.
- [ ] Policy view/manage allow/deny benar.
- [ ] Semua check proyek lulus.

## 12. Rencana test

### 12.1 Package `people`

File: `modules/people/teachers_test.go`, package `people_test`.

| Test | Isi |
| --- | --- |
| `TestCreateTeacher` | Tersimpan + user + foto |
| `TestCreateTeacherValidates` | NIP/NUPTK/nama/gender/DOB/email/phone/type |
| `TestDuplicateEmployeeNumber` | `422` |
| `TestDuplicateNUPTK` | `422`; NUPTK kosong ganda diizinkan |
| `TestTeacherUserIsSchoolScoped` | `404` vs membership |
| `TestTeacherPhotoIsSchoolScoped` | `404` |
| `TestUpdateTeacher` | Field berubah |
| `TestTeacherIsSchoolScoped` | A vs B |
| `TestTeachersFilters` | Tipe/status |
| `TestSetTeacherStatus` | Valid/invalid/archived |
| `TestArchiveTeacher` | `archived_at`; kedua `422` |
| `TestViewTeachersPolicy` | Allow/deny |
| `TestManageTeachersPolicy` | Allow/deny |

### 12.2 Test yang tidak dijalankan

- Penugasan, workload, jadwal, kualifikasi, sertifikasi, evaluasi, attendance/leave, payroll, dokumen, invitation, portal, custom fields, import, history, audit, per-field permission, UI.

## 13. Rencana implementasi file

- `modules/people/database/migrations/2026_12_13_003300_people_create_teachers_table.go`
- `modules/people/database/migrations/migrations.go`
- `modules/people/models/teacher.go`
- `modules/people/teachers.go`
- `modules/people/teachers_test.go`
- `modules/people/module.go` (tabel + permission)
- `policies/school.go`

## 14. Keputusan terbuka

| Item | Status | Pemilik berikutnya |
| --- | --- | --- |
| Field wajib/opsional final | **`Belum ditetapkan`** | `teacher_management` v2 |
| Status transition rules | **`Belum ditetapkan`** | `teacher_management` v2 |
| Kualifikasi/sertifikasi/pengalaman | **`Belum ditetapkan`** | `teacher_management` v2 |
| Penugasan mapel/kelas/homeroom | **`Belum ditetapkan`** | `teacher_assignments` |
| Workload dan jadwal | **`Belum ditetapkan`** | `scheduling_timetable` |
| Evaluasi kinerja | **`Belum ditetapkan`** | `teacher_management` v2 |
| Attendance/leave/substitute | **`Belum ditetapkan`** | `attendance_teacher_staff` + `leave_management` |
| Kontrak dan payroll | **`Belum ditetapkan`** | `payroll` |
| Dokumen HR | **`Belum ditetapkan`** | `file_documents` |
| Portal dan invitation | **`Belum ditetapkan`** | `user_accounts_authentication` v2 |
| Custom fields | **`Belum ditetapkan`** | `custom_fields` |
| Import/export | **`Belum ditetapkan`** | `data_import_export` |
| History dan audit | **`Belum ditetapkan`** | `audit_logs` |
| Per-field permission | **`Belum ditetapkan`** | `roles_permissions` v2 |
| UI/form | **`Belum ditetapkan`** | `school_admin_portal` |
