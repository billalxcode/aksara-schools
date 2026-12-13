---
title: "Alumni Implementation"
feature: "alumni"
slug: "alumni"
version: "v1"
status: "draft"
created_at: "2026-12-14T19:00:00Z"
updated_at: "2026-12-14T19:00:00Z"
document_type: "implementation_specification"
project: "aksara-schools"
product: "SaaS School Management System"
tenant_model: "school"
architecture: "shared_database_multi_tenant"
scope: "full_feature"
language: "id"
audience: [school_admin, registrar, student, alumni, parent, staff, donor, developer]
priority: "high"
owner: "user"
requested_by: "user"
source: "user_brainstorming_request"
related_features: [promotions_graduation, student_management, guardian_management, events, notifications, reporting_analytics]
dependencies: [student_management, promotions_graduation, roles_permissions]
tags: [alumni, graduates, network, engagement]
supersedes: null
superseded_by: null
change_summary: "Spesifikasi implementasi pertama alumni: profil alumni per sekolah dari siswa lulus atau data impor, tahun kelulusan, kontak, status, pembaruan kontak, arsip, permission view/manage, kriteria, dan rencana test backend untuk AKSAR-329 sampai AKSAR-332. Consent, event, karier, fundraising, dan self-service ditunda."
versioning_policy: "Do not overwrite; create v2/v3 for changes."
---

# Alumni Implementation Specification v1

## 1. Ringkasan

Fase ini membangun backend profil alumni per sekolah:

1. Tabel `alumni` dengan siswa sumber opsional, tahun kelulusan, nama, NISN, email, telepon, tanggal lulus, status.
2. Konversi dari siswa berstatus `graduated` atau impor data tanpa siswa.
3. API `CreateAlumnus`, `Alumni`, `Alumnus`, `UpdateAlumniContact`, `ArchiveAlumnus`.
4. Permission `people.alumni.view`/`manage` + policy.
5. Test validasi, isolasi, duplikasi, filter, kontak, arsip, dan policy.

Tidak dibangun: consent/privasi bertingkat, event/reunion/newsletter, mentoring, job board, donation/sponsorship, employer directory, self-service, laporan, audit, retensi, UI.

Semua yang belum diputuskan ditandai **`Belum ditetapkan`**.

## 2. Sumber keputusan

| Sumber | Dipakai untuk |
| --- | --- |
| `.caches/brainstromings/alumni/v1.md` | Profil, cohort, privasi/consent, engagement, karier, fundraising, lifecycle, laporan, permission, retensi |
| `.caches/brainstromings/student_management/implementation-v1.md` | Siswa sumber |
| `.caches/brainstromings/promotions_graduation/implementation-v1.md` | Status lulus |
| `go.laravel.com v0.3.0` docs | `models.md`, `schema.md`, `testing.md` |

Keputusan user tidak diubah; default teknis **DEFAULT TEKNIS**; yang belum diputuskan **`Belum ditetapkan`**.

## 3. Fase

| Fase | Cakupan | Status |
| --- | --- | --- |
| AKSAR-329 | Spesifikasi ini | Dikerjakan |
| AKSAR-330 | Tabel, model, API, permission, policy, test dasar | Menunggu AKSAR-329 |
| AKSAR-331 | Test matrix validasi/isolasi/kontak/arsip, check proyek | Menunggu AKSAR-330 |
| AKSAR-332 | Review kesiapan, risiko, readback | Menunggu AKSAR-331 |
| Lanjutan | Consent, engagement, karier, fundraising, self-service, laporan, audit, retensi, UI | `Belum ditetapkan` |

## 4. Fungsi

| ID | Fungsi | Komponen | Modul |
| --- | --- | --- | --- |
| F1 | Profil alumni | `alumni` | `people` |
| F2 | Buat/daftar/detail | `CreateAlumnus`, `Alumni`, `Alumnus` | `people` |
| F3 | Kontak | `UpdateAlumniContact` | `people` |
| F4 | Arsip | `ArchiveAlumnus` | `people` |
| F5 | Permission + policy | `ViewAlumni`/`ManageAlumni` | `people` |

## 5. Pengguna dan permission

| Pengguna | Dampak |
| --- | --- |
| `school_admin` | Mengelola data alumni bila role memiliki permission. |
| Registrar | Sesuai permission; matrix **`Belum ditetapkan`**. |
| Alumni | Self-service `Belum ditetapkan`. |
| Parent/staff | Sesuai permission. |
| Platform admin | Tidak mendapat akses tenant tanpa membership. |

Permission `people.alumni.view`/`manage` dideklarasikan; seeding **`Belum ditetapkan`**; matrix **`Belum ditetapkan`**.

## 6. Data dan model

### 6.1 `alumni`

| Kolom | Tipe | Constraint |
| --- | --- | --- |
| `id` | bigint identity | PK |
| `school_id` | bigint | FK cascade |
| `student_id` | bigint | NULLABLE FK `students(id)` null on delete |
| `graduation_year_id` | bigint | NULLABLE FK `academic_years(id)` null on delete |
| `name` | varchar(150) | NOT NULL |
| `nisn` | varchar(30) | NULLABLE |
| `email` | varchar(150) | NULLABLE |
| `phone` | varchar(30) | NULLABLE |
| `graduated_on` | date | NULLABLE |
| `status` | varchar(20) | CHECK (`active`, `inactive`, `archived`), DEFAULT `active` |
| `created_at`, `updated_at` | timestamp UTC | |

Index: `UNIQUE (school_id, student_id) WHERE student_id IS NOT NULL`, `school_id, graduation_year_id`, `school_id, name`.

### 6.2 Model

`people/models.Alumnus` dengan enum `AlumniStatus` dan `TableName()` mengembalikan `alumni`, relasi `School`, `Student`, `GraduationYear`.

## 7. API

File: `modules/people/alumni.go`.

```go
type AlumniInput struct {
	StudentID        *int64
	Name             string
	NISN             string
	Email            string
	Phone            string
	GraduationYearID *int64
	GraduatedOn      *date.Date
}

func CreateAlumnus(ctx context.Context, in AlumniInput) (*models.Alumnus, error)
func Alumni(ctx context.Context, graduationYearID int64) ([]models.Alumnus, error)
func Alumnus(ctx context.Context, id int64) (*models.Alumnus, error)
func UpdateAlumniContact(ctx context.Context, id int64, email, phone string) (*models.Alumnus, error)
func ArchiveAlumnus(ctx context.Context, id int64) (*models.Alumnus, error)
```

Aturan:

1. Sekolah dari context; semua baris school-scoped.
2. `student_id` bila ada harus siswa sekolah context → `404` dan berstatus `graduated` → `422`.
3. Bila siswa diberikan dan nama kosong, nama diambil dari siswa; bila tidak, nama wajib 1–150.
4. NISN maks 30 (digit bila terisi); email valid lowercase maks 150; telepon pola `^[0-9 +()-]+$` maks 30.
5. Tahun kelulusan bila ada harus sekolah context → `404`.
6. Satu siswa hanya satu baris alumni → `422`.
7. `graduated_on` opsional; tidak boleh masa depan → `422`.
8. `Alumni(yearID)` filter opsional; urut nama.
9. `UpdateAlumniContact` school-scoped, validasi kontak.
10. `ArchiveAlumnus`: aktif → `archived`; kedua `422`.
11. Consent dan field sharing belum ada: data kontak disimpan untuk operasional sekolah.

## 8. Policy

File: `policies/school.go`.

```go
func ViewAlumni(school *platformmodels.School) auth.Ability[appmodels.User]
func ManageAlumni(school *platformmodels.School) auth.Ability[appmodels.User]
```

- View wajib `people.alumni.view`; manage wajib `people.alumni.manage`.
- Sekolah context sama; default deny.

## 9. Tenant isolation dan keamanan

- Alumni selalu sekolah context; siswa/tahun lintas sekolah ditolak.
- Kontak alumni adalah PII: akses school-scoped + permission; consent/field sharing `Belum ditetapkan`.

## 10. Risiko dan mitigasi

| Risiko | Dampak | Mitigasi |
| --- | --- | --- |
| Lintas sekolah | Kebocoran data alumni | Context + FK + test |
| Alumni ganda | Data ganda | Partial unique + test |
| Siswa belum lulus | Data salah | Status check |
| PII berlebih | Privasi | Field minimal + permission |
| Tanpa consent | Pelanggaran | `Belum ditetapkan` |
| Tanpa audit | Tidak terlacak | `Belum ditetapkan` |

## 11. Kriteria selesai AKSAR-330

- [ ] Migration `alumni` berjalan.
- [ ] Alumni dibuat dari siswa lulus dengan nama default.
- [ ] Siswa belum lulus `422`; siswa ganda `422`.
- [ ] Alumni impor tanpa siswa berhasil dengan nama wajib.
- [ ] Tahun sekolah lain `404`; tanggal masa depan `422`.
- [ ] Kontak divalidasi dan dapat diperbarui.
- [ ] Daftar filter ter-scope.
- [ ] Arsip bekerja; kedua `422`.
- [ ] Policy view/manage allow/deny benar.
- [ ] Semua check proyek lulus.

## 12. Rencana test

### 12.1 Package `people`

File: `modules/people/alumni_test.go`, package `people_test`.

| Test | Isi |
| --- | --- |
| `TestCreateAlumnusFromStudent` | Nama default + tahun |
| `TestCreateAlumnusWithoutStudent` | Impor manual |
| `TestAlumnusRequiresGraduatedStudent` | `422` |
| `TestAlumnusValidates` | Nama/NISN/email/phone/tanggal |
| `TestAlumnusDuplicateStudent` | `422` |
| `TestGraduationYearIsSchoolScoped` | `404` |
| `TestAlumniFilterYear` | Filter |
| `TestUpdateAlumniContact` | Kontak baru |
| `TestArchiveAlumnus` | Archived; kedua `422` |
| `TestAlumniIsSchoolScoped` | `404` |
| `TestViewAlumniPolicy` | Allow/deny |
| `TestManageAlumniPolicy` | Allow/deny |

### 12.2 Test yang tidak dijalankan

- Consent, event, newsletter, mentoring, job board, donation, self-service, laporan, audit, retensi, UI.

## 13. Rencana implementasi file

- `modules/people/database/migrations/2026_12_14_005600_people_create_alumni_table.go`
- `modules/people/database/migrations/migrations.go`
- `modules/people/models/alumnus.go`
- `modules/people/alumni.go`
- `modules/people/alumni_test.go`
- `modules/people/module.go` (tabel + permission)
- `policies/school.go`

## 14. Keputusan terbuka

| Item | Status | Pemilik berikutnya |
| --- | --- | --- |
| Profil alumni final | **`Belum ditetapkan`** | `alumni` v2 |
| Consent dan field sharing | **`Belum ditetapkan`** | `data_privacy` |
| Cohort/reunion/event/newsletter | **`Belum ditetapkan`** | `alumni` v2 |
| Mentoring/job board/referral | **`Belum ditetapkan`** | `alumni` v2 |
| Donation/sponsorship | **`Belum ditetapkan`** | `payments` |
| Self-service dan verifikasi | **`Belum ditetapkan`** | `alumni` v2 |
| Employment/education/achievement | **`Belum ditetapkan`** | `alumni` v2 |
| Laporan dan ekspor | **`Belum ditetapkan`** | `reporting_analytics` |
| Retensi, anonimisasi, legal hold | **`Belum ditetapkan`** | `data_privacy` |
| Audit | **`Belum ditetapkan`** | `audit_logs` |
| UI/form | **`Belum ditetapkan`** | portal terkait |
