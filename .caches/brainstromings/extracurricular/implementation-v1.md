---
title: "Extracurricular Activities Implementation"
feature: "extracurricular"
slug: "extracurricular"
version: "v1"
status: "draft"
created_at: "2026-12-14T15:00:00Z"
updated_at: "2026-12-14T15:00:00Z"
document_type: "implementation_specification"
project: "aksara-schools"
product: "SaaS School Management System"
tenant_model: "school"
architecture: "shared_database_multi_tenant"
scope: "full_feature"
language: "id"
audience: [school_admin, teacher, staff, student, parent, club_coach, developer]
priority: "high"
owner: "user"
requested_by: "user"
source: "user_brainstorming_request"
related_features: [events, calendar, attendance_student, student_fees_invoices, inventory_assets, notifications]
dependencies: [student_management, teacher_management, calendar, roles_permissions]
tags: [extracurricular, clubs, sports, activities]
supersedes: null
superseded_by: null
change_summary: "Spesifikasi implementasi pertama extracurricular: aktivitas per sekolah dengan penasihat guru, keanggotaan siswa dengan join/leave dan reaktivasi, permission view/manage, kriteria, dan rencana test backend untuk AKSAR-309 sampai AKSAR-312. Jadwal, absensi, biaya, peralatan, consent, dan safeguarding ditunda."
versioning_policy: "Do not overwrite; create v2/v3 for changes."
---

# Extracurricular Activities Implementation Specification v1

## 1. Ringkasan

Tujuan fase ini (backend saja, tanpa halaman baru):

1. Tabel `extracurriculars` dan `extracurricular_members` di modul `operations`.
2. Aktivitas dengan nama, deskripsi, kategori, penasihat guru, status.
3. Keanggotaan siswa dengan tanggal gabung/keluar dan status.
4. Reaktivasi baris yang sudah keluar.
5. Permission `operations.extracurricular.view`/`manage` + policy.
6. Test validasi, isolasi, join/leave/reaktivasi, daftar anggota, dan policy.

Fase ini sengaja **tidak** membangun:

- Pendaftaran dengan formulir/dokumen/eligibility/tes/capacity/waitlist.
- Jadwal latihan/kompetisi, ruang, peralatan, konflik jadwal.
- Roster posisi/role/kapten, coach tambahan.
- Absensi kegiatan.
- Biaya, invoice, pembayaran, beasiswa, reimbursement.
- Peralatan/seragam.
- Komunikasi, pengumuman, file, foto/video.
- Consent, publikasi foto, emergency, medical sharing.
- Insiden, cedera, disiplin, safeguarding.
- Prestasi, sertifikat, portofolio.
- Laporan, print/export.
- Custom fields, archive/restore, audit, retensi.
- UI/form.

Semua yang belum diputuskan ditandai **`Belum ditetapkan`**.

## 2. Sumber keputusan

| Sumber | Dipakai untuk |
| --- | --- |
| `.caches/brainstromings/extracurricular/v1.md` | Tipe aktivitas, membership, jadwal, roster, biaya, resources, komunikasi, consent, safeguarding, reports, scope |
| `.caches/brainstromings/student_management/implementation-v1.md` | Siswa |
| `.caches/brainstromings/teacher_management/implementation-v1.md` | Penasihat |
| `go.laravel.com v0.3.0` docs | `models.md`, `schema.md`, `testing.md` |

Keputusan user tidak diubah; default teknis diberi label **DEFAULT TEKNIS**; yang belum diputuskan **`Belum ditetapkan`**.

## 3. Fase

| Fase | Cakupan | Status |
| --- | --- | --- |
| AKSAR-309 | Spesifikasi ini | Dikerjakan |
| AKSAR-310 | Tabel, model, API, permission, policy, test dasar | Menunggu AKSAR-309 |
| AKSAR-311 | Test matrix validasi/isolasi/join/leave, check proyek | Menunggu AKSAR-310 |
| AKSAR-312 | Review kesiapan, risiko, readback | Menunggu AKSAR-311 |
| Lanjutan | Pendaftaran, jadwal, absensi, biaya, peralatan, komunikasi, consent, safeguarding, prestasi, laporan, audit, UI | `Belum ditetapkan` |

## 4. Fungsi

| ID | Fungsi | Komponen | Modul |
| --- | --- | --- | --- |
| F1 | Aktivitas | `extracurriculars` | `operations` |
| F2 | Keanggotaan | `extracurricular_members` | `operations` |
| F3 | Buat/daftar aktivitas | `CreateExtracurricular`, `Extracurriculars` | `operations` |
| F4 | Join/leave | `JoinExtracurricular`, `LeaveExtracurricular` | `operations` |
| F5 | Anggota | `ExtracurricularMembers` | `operations` |
| F6 | Permission + policy | `ViewExtracurricular`/`ManageExtracurricular` | `operations` |

## 5. Pengguna dan permission

| Pengguna | Dampak |
| --- | --- |
| `school_admin` | Mengelola aktivitas/anggota bila role memiliki permission. |
| Coach/advisor | Sesuai permission; matrix **`Belum ditetapkan`**. |
| Siswa/orang tua | Melihat/mendaftar `Belum ditetapkan`. |
| Staff | Sesuai permission. |
| Platform admin | Tidak mendapat akses tenant tanpa membership. |

Permission `operations.extracurricular.view`/`manage` dideklarasikan; seeding **`Belum ditetapkan`**; matrix **`Belum ditetapkan`**.

## 6. Data dan model

### 6.1 `extracurriculars`

| Kolom | Tipe | Constraint |
| --- | --- | --- |
| `id` | bigint identity | PK |
| `school_id` | bigint | FK cascade |
| `name` | varchar(100) | NOT NULL |
| `description` | text | NULLABLE |
| `category` | varchar(60) | NULLABLE |
| `advisor_id` | bigint | NULLABLE FK `teachers(id)` null on delete |
| `status` | varchar(20) | CHECK (`active`, `inactive`), DEFAULT `active` |
| `created_at`, `updated_at` | timestamp UTC | |

Index: `school_id, name`, `advisor_id`.

### 6.2 `extracurricular_members`

| Kolom | Tipe | Constraint |
| --- | --- | --- |
| `id` | bigint identity | PK |
| `school_id` | bigint | FK cascade |
| `extracurricular_id` | bigint | FK cascade |
| `student_id` | bigint | FK `students(id)` cascade |
| `joined_on` | date | NOT NULL |
| `left_on` | date | NULLABLE |
| `status` | varchar(20) | CHECK (`active`, `left`), DEFAULT `active` |
| `created_at`, `updated_at` | timestamp UTC | |

Index: `UNIQUE(extracurricular_id, student_id)`, `student_id`.

### 6.3 Model

`operations/models.Extracurricular` dengan enum `ActivityStatus`, relasi `Advisor`, `Members`.
`operations/models.ExtracurricularMember` dengan enum `MemberStatus`, relasi `Activity`, `Student`.

## 7. API

File: `modules/operations/extracurricular.go`.

```go
type ExtracurricularInput struct {
	Name        string
	Description string
	Category    string
	AdvisorID   *int64
}

type MembershipInput struct {
	StudentID int64
	JoinedOn  date.Date
}

func CreateExtracurricular(ctx context.Context, in ExtracurricularInput) (*models.Extracurricular, error)
func Extracurriculars(ctx context.Context) ([]models.Extracurricular, error)
func JoinExtracurricular(ctx context.Context, activityID int64, in MembershipInput) (*models.ExtracurricularMember, error)
func LeaveExtracurricular(ctx context.Context, activityID, studentID int64, leftOn date.Date) (*models.ExtracurricularMember, error)
func ExtracurricularMembers(ctx context.Context, activityID int64) ([]models.ExtracurricularMember, error)
```

Aturan:

1. Sekolah dari context; semua baris school-scoped.
2. Aktivitas: nama 1–100; deskripsi maks 5000; kategori opsional pola `^[a-z][a-z0-9_]*$` maks 60; penasihat bila ada harus guru sekolah context dan aktif → `404`/`422`; status `active`.
3. Join: aktivitas dan siswa school-scoped → `404`; `joined_on` default hari ini dan tidak boleh masa depan → `422`; bila sudah aktif → `422`; bila baris `left` ada, reaktivasi baris itu (isi `joined_on`, kosongkan `left_on`, status aktif).
4. Leave: baris harus aktif → `422` bila tidak; `left_on` default hari ini, tidak sebelum `joined_on` → `422`; status `left`.
5. Daftar anggota: aktivitas school-scoped; urut `joined_on`, `id`; memuat baris aktif dan keluar.
6. Tidak ada kapasitas/eligibility pada fase ini.

## 8. Policy

File: `policies/school.go`.

```go
func ViewExtracurricular(school *platformmodels.School) auth.Ability[appmodels.User]
func ManageExtracurricular(school *platformmodels.School) auth.Ability[appmodels.User]
```

- View wajib `operations.extracurricular.view`; manage wajib `operations.extracurricular.manage`.
- Sekolah context sama; default deny.

## 9. Tenant isolation dan keamanan

- Aktivitas dan anggota selalu sekolah context.
- Siswa/penasihat lintas sekolah ditolak.
- Consent dan data medis/darurat belum ada.

## 10. Risiko dan mitigasi

| Risiko | Dampak | Mitigasi |
| --- | --- | --- |
| Lintas sekolah | Kebocoran anggota | Context + FK + test |
| Anggota ganda | Data ganda | Unique + test |
| Rejoin membuat duplikat | Data ganda | Reaktivasi baris |
| Penasihat nonaktif | Data salah | Status check |
| Tanpa consent | Risiko anak | `Belum ditetapkan` |
| Tanpa safeguarding | Risiko anak | `Belum ditetapkan` |

## 11. Kriteria selesai AKSAR-310

- [ ] Migration dua tabel berjalan.
- [ ] Aktivitas dibuat dengan validasi dan penasihat tervalidasi.
- [ ] Join menyimpan baris aktif.
- [ ] Join ganda `422`; rejoin mengaktifkan baris yang sama.
- [ ] Relasi sekolah lain `404`.
- [ ] Leave mengisi tanggal dan status; kedua `422`; tanggal tidak valid `422`.
- [ ] Daftar anggota ter-scope dan urut.
- [ ] Policy view/manage allow/deny benar.
- [ ] Semua check proyek lulus.

## 12. Rencana test

### 12.1 Package `operations`

File: `modules/operations/extracurricular_test.go`, package `operations_test`.

| Test | Isi |
| --- | --- |
| `TestCreateExtracurricular` | Tersimpan + daftar |
| `TestExtracurricularValidates` | Nama/kategori |
| `TestAdvisorIsSchoolScoped` | `404` |
| `TestAdvisorMustBeActive` | `422` |
| `TestJoinExtracurricular` | Baris aktif |
| `TestJoinDuplicate` | `422` |
| `TestJoinAfterLeaveReactivates` | Baris sama, aktif |
| `TestJoinRelationScoping` | `404` |
| `TestJoinValidatesDate` | `422` |
| `TestLeaveExtracurricular` | Status/tanggal; kedua `422`; tanggal invalid `422` |
| `TestMembersList` | Dua siswa |
| `TestViewExtracurricularPolicy` | Allow/deny |
| `TestManageExtracurricularPolicy` | Allow/deny |

### 12.2 Test yang tidak dijalankan

- Pendaftaran, approval, capacity, eligibility, jadwal, absensi, biaya, peralatan, komunikasi, consent, safeguarding, prestasi, laporan, audit, UI.

## 13. Rencana implementasi file

- `modules/operations/database/migrations/2026_12_14_005200_operations_create_extracurriculars_table.go`
- `modules/operations/database/migrations/2026_12_14_005210_operations_create_extracurricular_members_table.go`
- `modules/operations/database/migrations/migrations.go`
- `modules/operations/models/extracurricular.go`
- `modules/operations/models/extracurricular_member.go`
- `modules/operations/extracurricular.go`
- `modules/operations/extracurricular_test.go`
- `modules/operations/module.go` (tabel + permission)
- `policies/school.go`

## 14. Keputusan terbuka

| Item | Status | Pemilik berikutnya |
| --- | --- | --- |
| Tipe aktivitas final | **`Belum ditetapkan`** | `extracurricular` v2 |
| Pendaftaran/eligibility/capacity/waitlist | **`Belum ditetapkan`** | `extracurricular` v2 |
| Jadwal latihan/kompetisi dan konflik | **`Belum ditetapkan`** | `calendar` |
| Roster posisi/role/kapten | **`Belum ditetapkan`** | `extracurricular` v2 |
| Absensi kegiatan | **`Belum ditetapkan`** | `attendance_student` |
| Biaya/invoice/pembayaran | **`Belum ditetapkan`** | `student_fees_invoices` + `payments` |
| Peralatan/seragam | **`Belum ditetapkan`** | `inventory_assets` |
| Komunikasi dan dokumen | **`Belum ditetapkan`** | `messaging` + `file_documents` |
| Consent dan safeguarding | **`Belum ditetapkan`** | `data_privacy` + `security_compliance` |
| Prestasi dan sertifikat | **`Belum ditetapkan`** | `certificates_awards` |
| Laporan | **`Belum ditetapkan`** | `reporting_analytics` |
| Audit dan retensi | **`Belum ditetapkan`** | `audit_logs` |
| UI/form | **`Belum ditetapkan`** | portal terkait |
