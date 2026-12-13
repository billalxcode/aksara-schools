---
title: "Student Management Implementation"
feature: "student_management"
slug: "student_management"
version: "v1"
status: "draft"
created_at: "2026-12-13T16:00:00Z"
updated_at: "2026-12-13T16:00:00Z"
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
  - staff
  - student
  - parent
  - platform_admin
  - developer
priority: "high"
owner: "user"
requested_by: "user"
source: "user_brainstorming_request"
related_features:
  - student_admissions
  - enrollment
  - guardian_management
  - attendance_student
  - gradebook
  - student_fees_invoices
  - file_documents
dependencies:
  - multi_tenancy
  - roles_permissions
  - classes_sections
  - guardian_management
tags:
  - students
  - profile
  - registration
  - lifecycle
supersedes: null
superseded_by: null
change_summary: "Spesifikasi implementasi pertama student_management: profil siswa inti per sekolah, NIS/NISN unik per sekolah, kelas opsional, foto via file module, status lifecycle, archive, permission + policy, kriteria, dan rencana test backend untuk AKSAR-194 sampai AKSAR-197. Guardian, alamat, dan dokumen ditunda."
versioning_policy: "Do not overwrite; create v2/v3 for changes."
---

# Student Management — Implementation Specification v1

Spesifikasi ini menerjemahkan keputusan user pada `.caches/brainstromings/student_management/v1.md` menjadi rancangan implementasi backend untuk tugas AKSAR-194 sampai AKSAR-197. Slice pertama: **profil siswa inti**. Guardian, alamat, kontak darurat, dokumen, kesehatan, dan lifecycle transfer bertahap tetap **`Belum ditetapkan`**.

## 1. Ringkasan

Tujuan fase ini (backend saja, tanpa halaman baru):

1. Tabel `students` per sekolah.
2. NIS unik per sekolah dan NISN unik per sekolah saat terisi.
3. Kelas opsional dan foto opsional lewat modul file.
4. API `CreateStudent`, `UpdateStudent`, `Students`, `Student`, `SetStudentStatus`, `ArchiveStudent`.
5. Permission `people.students.view`/`people.students.manage` + policy.
6. Test validasi, duplikasi, isolasi, filter, status, archive, dan policy.

Fase ini sengaja **tidak** membangun:

- User account siswa, login siswa, parent linking.
- Guardian/wali, sibling, kontak darurat, alamat, kontak siswa.
- NIK/identitas kependudukan, agama, kewarganegaraan, golongan darah.
- Dokumen siswa selain foto (akta, KK, rapor, transkrip, surat rekomendasi).
- Kesehatan, disabilitas, kebutuhan khusus, konseling, disiplin.
- Admission, enrollment, class placement, transfer in/out workflow, promotion, graduation, alumni transition.
- Student number generator, QR/barcode.
- Custom fields, import/export, history/changelog, audit.
- Anonymization/deletion privacy workflow.
- Per-field permission dan masking.
- UI/form.

Semua yang belum diputuskan ditandai **`Belum ditetapkan`**.

## 2. Sumber keputusan dan aturan kepatuhan

| Sumber | Dipakai untuk |
| --- | --- |
| `.caches/brainstromings/student_management/v1.md` | Profil, numbering, status, dokumen, kesehatan, guardian, lifecycle, scope |
| `.caches/brainstromings/multi_tenancy/v1.md` + `implementation-v1.md` | Tenant, uniqueness per sekolah, satu sekolah per user |
| `.caches/brainstromings/classes_sections/implementation-v1.md` | Kelas |
| `.caches/brainstromings/file_documents/implementation-v1.md` | Foto siswa |
| `.caches/brainstromings/roles_permissions/implementation-v1.md` | Permission, policy |
| `go.laravel.com v0.3.0` docs | `models.md`, `schema.md`, `testing.md` |

Aturan:

- Keputusan user pada `v1` tidak diubah.
- Setiap default teknis diberi label **DEFAULT TEKNIS**.
- Yang tidak diputuskan diberi label **`Belum ditetapkan`**.

## 3. Ruang lingkup dan fase

| Fase | Cakupan | Status |
| --- | --- | --- |
| AKSAR-194 | Spesifikasi ini | Dikerjakan |
| AKSAR-195 | Tabel, model, API, permission, policy, test dasar | Menunggu AKSAR-194 |
| AKSAR-196 | Test matrix validasi/duplikasi/isolasi/status, check proyek | Menunggu AKSAR-195 |
| AKSAR-197 | Review kesiapan, risiko, readback | Menunggu AKSAR-196 |
| Fase lanjutan | Guardian, kontak/alamat, dokumen, kesehatan, admission/enrollment, transfer, promotion, alumni, custom fields, import, audit, UI | `Belum ditetapkan` |

## 4. Pemetaan fungsi

| ID | Fungsi | Komponen | Modul |
| --- | --- | --- | --- |
| F1 | Profil siswa | `students` | `people` |
| F2 | Buat siswa | `people.CreateStudent` | `people` |
| F3 | Ubah siswa | `people.UpdateStudent` | `people` |
| F4 | Daftar/detail | `people.Students`, `people.Student` | `people` |
| F5 | Status + archive | `people.SetStudentStatus`, `people.ArchiveStudent` | `people` |
| F6 | Permission + policy | `people.students.view/manage`, `policies.ViewStudents`/`ManageStudents` | `people` |
| F7 | Isolasi sekolah | `school_id` context | `people` |

## 5. Pengguna dan permission

| Pengguna | Dampak |
| --- | --- |
| `school_admin` | Mengelola siswa bila role memiliki permission. |
| Registrar | Sesuai permission; matrix **`Belum ditetapkan`**. |
| Guru/staff | Hanya bila diberi permission; scope kelas `Belum ditetapkan`. |
| Siswa/orang tua | Melihat data sendiri/anak `Belum ditetapkan`. |
| Platform admin | Tidak mendapat akses tenant tanpa membership. |

- `people.students.view` dan `people.students.manage` dideklarasikan; seeding **`Belum ditetapkan`**.
- Matrix role **`Belum ditetapkan`**.

## 6. Data dan model

### 6.1 `students`

| Kolom | Tipe | Constraint |
| --- | --- | --- |
| `id` | bigint identity | PK |
| `school_id` | bigint | FK `schools(id)` cascade |
| `class_id` | bigint | NULLABLE FK `classes(id)` null on delete |
| `photo_file_id` | bigint | NULLABLE FK `files(id)` null on delete |
| `nis` | varchar(30) | NOT NULL |
| `nisn` | varchar(30) | NULLABLE |
| `name` | varchar(150) | NOT NULL |
| `preferred_name` | varchar(100) | NULLABLE |
| `gender` | varchar(10) | CHECK (`male`, `female`) |
| `date_of_birth` | date | NOT NULL |
| `admission_date` | date | NULLABLE |
| `status` | varchar(30) | CHECK (lifecycle), DEFAULT `active` |
| `archived_at` | timestamp UTC | NULLABLE |
| `created_at`, `updated_at` | timestamp UTC | |

Index:

- `UNIQUE(school_id, nis)`.
- `UNIQUE (school_id, nisn) WHERE nisn IS NOT NULL`.
- `school_id, class_id`, `school_id, status`.

**DEFAULT TEKNIS:**

- NIS unik per sekolah mengikuti keputusan uniqueness `multi_tenancy` terbaru.
- Status enum: `prospective`, `applicant`, `accepted`, `enrolled`, `active`, `inactive`, `suspended`, `transferred_in`, `transferred_out`, `withdrawn`, `graduated`, `alumni`, `archived`.
- Status default `active`.
- `student_number` generator, NIK, alamat, kontak, agama, dan foto metadata lain **`Belum ditetapkan`**.

### 6.2 Model

`people/models.Student` dengan enum `Gender`, `StudentStatus`, relasi `School`, `Class`, `Photo`.

## 7. API siswa

File: `modules/people/students.go`.

```go
type StudentInput struct {
	NIS           string
	NISN          string
	Name          string
	PreferredName string
	Gender        models.Gender
	DateOfBirth   date.Date
	ClassID       *int64
	PhotoFileID   *int64
	AdmissionDate *date.Date
}

type StudentFilter struct {
	ClassID *int64
	Status  models.StudentStatus
}

func CreateStudent(ctx context.Context, in StudentInput) (*models.Student, error)
func UpdateStudent(ctx context.Context, id int64, in StudentInput) (*models.Student, error)
func Students(ctx context.Context, filter StudentFilter) ([]models.Student, error)
func Student(ctx context.Context, id int64) (*models.Student, error)
func SetStudentStatus(ctx context.Context, id int64, status models.StudentStatus) (*models.Student, error)
func ArchiveStudent(ctx context.Context, id int64) (*models.Student, error)
```

Aturan:

1. Sekolah dari context.
2. NIS wajib pola `^[A-Za-z0-9_-]+$`, maks 30, unik per sekolah → `422`.
3. NISN opsional, hanya digit, maks 30, unik per sekolah saat terisi → `422`.
4. Nama wajib 1–150; preferred maks 100.
5. Gender harus valid.
6. Tanggal lahir wajib, tidak boleh di masa depan.
7. `admission_date` opsional.
8. `class_id` bila ada harus sekolah context → `404`.
9. `photo_file_id` bila ada harus file sekolah context → `404`.
10. `UpdateStudent` school-scoped → `404`.
11. `Students` filter class/status opsional, urut nama.
12. `SetStudentStatus` hanya enum valid; transisi dibatasi? **`Belum ditetapkan`**; status `archived` lewat `ArchiveStudent`.
13. `ArchiveStudent` mengisi `archived_at` + status `archived`; idempotent? **DEFAULT TEKNIS:** archive kedua `422`.
14. Tidak ada hard delete.

## 8. Policy

File: `policies/school.go`.

```go
func ViewStudents(school *platformmodels.School) auth.Ability[appmodels.User]
func ManageStudents(school *platformmodels.School) auth.Ability[appmodels.User]
```

- `ViewStudents` wajib `people.students.view`.
- `ManageStudents` wajib `people.students.manage`.
- Sekolah context harus sama; default deny; tanpa bypass platform admin.

## 9. Tenant isolation dan keamanan

- Siswa selalu sekolah context.
- Kelas dan foto lintas sekolah ditolak.
- NIS/NISN unik per sekolah, bukan global.
- PII minimal pada slice ini; alamat/kontak/guardian ditunda.
- Per-field permission dan masking `Belum ditetapkan`.

## 10. Risiko dan mitigasi

| Risiko | Dampak | Mitigasi |
| --- | --- | --- |
| Lintas sekolah | Kebocoran data anak | Context + FK + test |
| NIS/NISN duplikat | Ambiguitas | Unique per sekolah + test |
| PII berlebih | Privasi | Field minimal; dokumen/kontak ditunda |
| Per-field permission | Kebocoran | `Belum ditetapkan` |
| Tanpa audit | Tidak terlacak | `Belum ditetapkan` |
| Archive tanpa retensi | Data hilang/tertahan | `Belum ditetapkan` |

## 11. Kriteria selesai AKSAR-195

- [ ] Migration `students` berjalan.
- [ ] Siswa dibuat dengan NIS unik per sekolah.
- [ ] NISN duplikat `422`.
- [ ] Kelas/foto sekolah lain `404`.
- [ ] Validasi field `422`.
- [ ] Update/list/detail school-scoped.
- [ ] Filter class/status bekerja.
- [ ] Status invalid `422`; archive mengisi `archived_at` dan kedua kali `422`.
- [ ] Policy view/manage allow/deny benar.
- [ ] Semua check proyek lulus.

## 12. Rencana test

### 12.1 Package `people`

File: `modules/people/students_test.go`, package `people_test`.

| Test | Isi |
| --- | --- |
| `TestCreateStudent` | Tersimpan + kelas + foto |
| `TestCreateStudentValidates` | NIS/NISN/nama/gender/DOB |
| `TestDuplicateNIS` | `422` |
| `TestDuplicateNISN` | `422`; NISN NULL ganda diizinkan |
| `TestClassIsSchoolScoped` | `404` |
| `TestPhotoIsSchoolScoped` | `404` |
| `TestUpdateStudent` | Field berubah |
| `TestStudentIsSchoolScoped` | A vs B |
| `TestStudentsFilters` | Class/status |
| `TestSetStudentStatus` | Valid + invalid |
| `TestArchiveStudent` | `archived_at` + status; kedua `422` |
| `TestViewStudentsPolicy` | Allow/deny |
| `TestManageStudentsPolicy` | Allow/deny |

### 12.2 Test yang tidak dijalankan

- Guardian, kontak/alamat, dokumen, kesehatan, admission/enrollment, transfer, promotion, alumni, custom fields, import/export, history, audit, anonymization, per-field permission, UI.

## 13. Rencana implementasi file

- `modules/people/database/migrations/2026_12_13_002900_people_create_students_table.go`
- `modules/people/database/migrations/migrations.go`
- `modules/people/models/student.go`
- `modules/people/students.go`
- `modules/people/students_test.go`
- `modules/people/module.go` (tabel + permission)
- `policies/school.go`

## 14. Keputusan terbuka

| Item | Status | Pemilik berikutnya |
| --- | --- | --- |
| Field wajib/opsional final dan profil lengkap | **`Belum ditetapkan`** | `student_management` v2 |
| Student number generator dan QR | **`Belum ditetapkan`** | `student_management` v2 |
| Status transition rules | **`Belum ditetapkan`** | `student_management` v2 |
| Guardian dan sibling | **`Belum ditetapkan`** | `guardian_management` |
| Alamat, kontak, kontak darurat | **`Belum ditetapkan`** | `student_management` v2 |
| Dokumen siswa | **`Belum ditetapkan`** | `file_documents` |
| Kesehatan dan kebutuhan khusus | **`Belum ditetapkan`** | `student_health` |
| Admission dan enrollment | **`Belum ditetapkan`** | `student_admissions` + `enrollment` |
| Transfer, promotion, graduation, alumni | **`Belum ditetapkan`** | `promotions_graduation` |
| Custom fields | **`Belum ditetapkan`** | `custom_fields` |
| Import/export | **`Belum ditetapkan`** | `data_import_export` |
| History, audit, retensi | **`Belum ditetapkan`** | `audit_logs` + `data_privacy` |
| Per-field permission | **`Belum ditetapkan`** | `roles_permissions` v2 |
| UI/form | **`Belum ditetapkan`** | `school_admin_portal` |
