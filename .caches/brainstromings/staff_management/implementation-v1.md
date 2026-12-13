---
title: "Staff Management Implementation"
feature: "staff_management"
slug: "staff_management"
version: "v1"
status: "draft"
created_at: "2026-12-13T21:00:00Z"
updated_at: "2026-12-13T21:00:00Z"
document_type: "implementation_specification"
project: "aksara-schools"
product: "SaaS School Management System"
tenant_model: "school"
architecture: "shared_database_multi_tenant"
scope: "full_feature"
language: "id"
audience:
  - school_admin
  - hr
  - staff
  - platform_admin
  - developer
priority: "high"
owner: "user"
requested_by: "user"
source: "user_brainstorming_request"
related_features:
  - teacher_management
  - roles_permissions
  - attendance_teacher_staff
  - leave_management
  - payroll
  - expenses_procurement
dependencies:
  - multi_tenancy
  - roles_permissions
  - user_accounts_authentication
tags:
  - staff
  - employees
  - hr
  - profiles
supersedes: null
superseded_by: null
change_summary: "Spesifikasi implementasi pertama staff_management: profil staff non-guru per sekolah dengan NIP unik, akun/foto/departemen opsional, posisi, tipe/status kepegawaian, update/status/archive, permission + policy, kriteria, dan rencana test backend untuk AKSAR-219 sampai AKSAR-222. Shift, payroll, dan dokumen ditunda."
versioning_policy: "Do not overwrite; create v2/v3 for changes."
---

# Staff Management Implementation Specification v1

## 1. Ringkasan

Tujuan fase ini (backend saja, tanpa halaman baru):

1. Tabel `staff` per sekolah.
2. NIP unik per sekolah.
3. Akun user, foto, dan departemen opsional (school-scoped).
4. Posisi/jabatan, tipe dan status kepegawaian.
5. API `CreateStaff`, `UpdateStaff`, `Staff`, `StaffMember`, `SetStaffStatus`, `ArchiveStaff`.
6. Permission `people.staff.view`/`manage` + policy.
7. Test validasi, duplikasi, isolasi, filter, status, archive, dan policy.

Fase ini sengaja **tidak** membangun:

- Shift, jadwal, availability, work location.
- Attendance, leave, payroll, overtime, evaluation.
- Kontrak dan dokumen HR.
- Asset checkout, training, onboarding/offboarding, disiplin.
- Vendor management.
- Invitation, portal staff, verifikasi email.
- Custom fields, import/export, history/audit.
- Per-field permission dan masking data HR.
- UI/form.

Semua yang belum diputuskan ditandai **`Belum ditetapkan`**.

## 2. Sumber keputusan dan aturan kepatuhan

| Sumber | Dipakai untuk |
| --- | --- |
| `.caches/brainstromings/staff_management/v1.md` | Staff roles, profile fields, employment types, scheduling, HR links, extras, permissions, account linking |
| `.caches/brainstromings/teacher_management/implementation-v1.md` | Pola profil pegawai dan enum kepegawaian |
| `.caches/brainstromings/roles_permissions/implementation-v1.md` | Permission, policy |
| `.caches/brainstromings/multi_tenancy/implementation-v1.md` | Tenant context |
| `go.laravel.com v0.3.0` docs | `models.md`, `schema.md`, `testing.md` |

Keputusan user tidak diubah; default teknis diberi label **DEFAULT TEKNIS**; yang belum diputuskan **`Belum ditetapkan`**.

## 3. Fase

| Fase | Cakupan | Status |
| --- | --- | --- |
| AKSAR-219 | Spesifikasi ini | Dikerjakan |
| AKSAR-220 | Tabel, model, API, permission, policy, test dasar | Menunggu AKSAR-219 |
| AKSAR-221 | Test matrix validasi/duplikasi/isolasi/status, check proyek | Menunggu AKSAR-220 |
| AKSAR-222 | Review kesiapan, risiko, readback | Menunggu AKSAR-221 |
| Lanjutan | Shift, attendance/leave, payroll, kontrak, asset, training, onboarding, portal, audit, UI | `Belum ditetapkan` |

## 4. Fungsi

| ID | Fungsi | Komponen | Modul |
| --- | --- | --- | --- |
| F1 | Profil staff | `staff` | `people` |
| F2 | Buat/ubah/daftar/detail | `CreateStaff`, `UpdateStaff`, `StaffMember`, `Staff` | `people` |
| F3 | Status dan archive | `SetStaffStatus`, `ArchiveStaff` | `people` |
| F4 | Permission + policy | `people.staff.view/manage`, `policies.ViewStaff`/`ManageStaff` | `people` |
| F5 | Isolasi sekolah | `school_id` context | `people` |

## 5. Pengguna dan permission

| Pengguna | Dampak |
| --- | --- |
| `school_admin` | Mengelola staff bila role memiliki permission. |
| HR | Sesuai permission; matrix **`Belum ditetapkan`**. |
| Staff | Melihat profil sendiri `Belum ditetapkan`. |
| Platform admin | Tidak mendapat akses tenant tanpa membership. |

- Permission `people.staff.view`/`manage` dideklarasikan; seeding **`Belum ditetapkan`**.
- Matrix role **`Belum ditetapkan`**.

## 6. Data dan model

### 6.1 `staff`

| Kolom | Tipe | Constraint |
| --- | --- | --- |
| `id` | bigint identity | PK |
| `school_id` | bigint | FK `schools(id)` cascade |
| `user_id` | bigint | NULLABLE FK `users(id)` null on delete |
| `photo_file_id` | bigint | NULLABLE FK `files(id)` null on delete |
| `department_id` | bigint | NULLABLE FK `departments(id)` null on delete |
| `employee_number` | varchar(30) | NOT NULL |
| `name` | varchar(150) | NOT NULL |
| `gender` | varchar(10) | CHECK (`male`, `female`) |
| `date_of_birth` | date | NULLABLE |
| `email` | varchar(150) | NULLABLE |
| `phone` | varchar(30) | NULLABLE |
| `position` | varchar(100) | NOT NULL |
| `employment_type` | varchar(20) | CHECK (delapan nilai yang sama dengan guru) |
| `employment_status` | varchar(20) | CHECK (tujuh nilai yang sama dengan guru), DEFAULT `active` |
| `joined_on` | date | NULLABLE |
| `archived_at` | timestamp UTC | NULLABLE |
| `created_at`, `updated_at` | timestamp UTC | |

Index: `UNIQUE(school_id, employee_number)`, `school_id, employment_status`, `user_id`, `department_id`.

**DEFAULT TEKNIS:** enum kepegawaian memakai ulang `models.EmploymentType`/`EmploymentStatus` dari profil guru.

### 6.2 Model

`people/models.Staff` dengan relasi `School`, `User`, `Photo`, `Department`.

## 7. API

File: `modules/people/staff.go`.

```go
type StaffInput struct {
	EmployeeNumber string
	Name           string
	Gender         models.Gender
	DateOfBirth    *date.Date
	Email          string
	Phone          string
	Position       string
	EmploymentType models.EmploymentType
	UserID         *int64
	PhotoFileID    *int64
	DepartmentID   *int64
	JoinedOn       *date.Date
}

type StaffFilter struct {
	EmploymentType   models.EmploymentType
	EmploymentStatus models.EmploymentStatus
	DepartmentID     *int64
}

func CreateStaff(ctx context.Context, in StaffInput) (*models.Staff, error)
func UpdateStaff(ctx context.Context, id int64, in StaffInput) (*models.Staff, error)
func Staff(ctx context.Context, filter StaffFilter) ([]models.Staff, error)
func StaffMember(ctx context.Context, id int64) (*models.Staff, error)
func SetStaffStatus(ctx context.Context, id int64, status models.EmploymentStatus) (*models.Staff, error)
func ArchiveStaff(ctx context.Context, id int64) (*models.Staff, error)
```

Aturan:

1. Sekolah dari context.
2. NIP wajib pola `^[A-Za-z0-9_-]+$` maks 30, unik per sekolah → `422`.
3. Nama wajib 1–150; posisi wajib 1–100.
4. Gender harus valid; DOB opsional tidak masa depan.
5. Email opsional valid lowercase; telepon opsional pola sama dengan guru.
6. Employment type default `permanent`; harus valid.
7. `user_id` harus membership aktif sekolah → `404`.
8. `photo_file_id` harus file sekolah → `404`.
9. `department_id` harus departemen sekolah → `404`.
10. Update school-scoped → `404`.
11. Filter opsional; urut nama.
12. Status valid; `archived` hanya lewat archive; archive kedua `422`.

## 8. Policy

File: `policies/school.go`.

```go
func ViewStaff(school *platformmodels.School) auth.Ability[appmodels.User]
func ManageStaff(school *platformmodels.School) auth.Ability[appmodels.User]
```

- View wajib `people.staff.view`; manage wajib `people.staff.manage`.
- Sekolah context sama; default deny.

## 9. Tenant isolation dan keamanan

- Staff selalu sekolah context; user/foto/departemen lintas sekolah ditolak.
- Data payroll tidak ada pada slice ini.
- Per-field permission `Belum ditetapkan`.

## 10. Risiko dan mitigasi

| Risiko | Dampak | Mitigasi |
| --- | --- | --- |
| Lintas sekolah | Kebocoran data pegawai | Context + FK + test |
| NIP duplikat | Ambiguitas | Unique per sekolah |
| PII berlebih | Privasi | Field minimal; payroll dokumen ditunda |
| Per-field permission | Kebocoran | `Belum ditetapkan` |
| Tanpa audit | Tidak terlacak | `Belum ditetapkan` |

## 11. Kriteria selesai AKSAR-220

- [ ] Migration `staff` berjalan.
- [ ] Staff dibuat dengan NIP unik per sekolah.
- [ ] User/foto/departemen sekolah lain `404`.
- [ ] Validasi field `422`.
- [ ] Update/list/detail school-scoped.
- [ ] Filter tipe/status/departemen bekerja.
- [ ] Status invalid `422`; archive mengisi `archived_at`, kedua `422`.
- [ ] Policy view/manage allow/deny benar.
- [ ] Semua check proyek lulus.

## 12. Rencana test

### 12.1 Package `people`

File: `modules/people/staff_test.go`, package `people_test`.

| Test | Isi |
| --- | --- |
| `TestCreateStaff` | Tersimpan + user + foto + departemen |
| `TestCreateStaffValidates` | NIP/nama/posisi/gender/DOB/email/phone/type |
| `TestDuplicateStaffNumber` | `422` |
| `TestStaffUserIsSchoolScoped` | `404` vs membership |
| `TestStaffPhotoIsSchoolScoped` | `404` |
| `TestStaffDepartmentIsSchoolScoped` | `404` |
| `TestUpdateStaff` | Field berubah |
| `TestStaffIsSchoolScoped` | A vs B |
| `TestStaffFilters` | Tipe/status/departemen |
| `TestSetStaffStatus` | Valid/invalid/archived |
| `TestArchiveStaff` | `archived_at`; kedua `422` |
| `TestViewStaffPolicy` | Allow/deny |
| `TestManageStaffPolicy` | Allow/deny |

### 12.2 Test yang tidak dijalankan

- Shift, jadwal, attendance/leave, payroll, kontrak, dokumen, asset, training, onboarding/offboarding, disiplin, evaluasi, portal, custom fields, import, history, audit, per-field permission, UI.

## 13. Rencana implementasi file

- `modules/people/database/migrations/2026_12_13_003400_people_create_staff_table.go`
- `modules/people/database/migrations/migrations.go`
- `modules/people/models/staff.go`
- `modules/people/staff.go`
- `modules/people/staff_test.go`
- `modules/people/module.go` (tabel + permission)
- `policies/school.go`

## 14. Keputusan terbuka

| Item | Status | Pemilik berikutnya |
| --- | --- | --- |
| Daftar role staff final | **`Belum ditetapkan`** | `staff_management` v2 |
| Field wajib/opsional final | **`Belum ditetapkan`** | `staff_management` v2 |
| Status transition rules | **`Belum ditetapkan`** | `staff_management` v2 |
| Shift dan jadwal | **`Belum ditetapkan`** | `scheduling_timetable` |
| Attendance/leave | **`Belum ditetapkan`** | `attendance_teacher_staff` + `leave_management` |
| Payroll dan kontrak | **`Belum ditetapkan`** | `payroll` |
| Dokumen HR | **`Belum ditetapkan`** | `file_documents` |
| Asset, training, onboarding/offboarding, disiplin, evaluasi | **`Belum ditetapkan`** | `staff_management` v2 |
| Vendor management | **`Belum ditetapkan`** | `expenses_procurement` |
| Portal dan invitation | **`Belum ditetapkan`** | `user_accounts_authentication` v2 |
| Custom fields | **`Belum ditetapkan`** | `custom_fields` |
| Import/export | **`Belum ditetapkan`** | `data_import_export` |
| History dan audit | **`Belum ditetapkan`** | `audit_logs` |
| Per-field permission | **`Belum ditetapkan`** | `roles_permissions` v2 |
| UI/form | **`Belum ditetapkan`** | `school_admin_portal` |
