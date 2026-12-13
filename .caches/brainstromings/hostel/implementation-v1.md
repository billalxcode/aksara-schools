---
title: "Hostel Implementation"
feature: "hostel"
slug: "hostel"
version: "v1"
status: "draft"
created_at: "2026-12-15T00:00:00Z"
updated_at: "2026-12-15T00:00:00Z"
document_type: "implementation_specification"
project: "aksara-schools"
product: "SaaS School Management System"
tenant_model: "school"
architecture: "shared_database_multi_tenant"
scope: "full_feature"
language: "id"
audience: [school_admin, warden, student, parent, staff, finance, developer]
priority: "high"
owner: "user"
requested_by: "user"
source: "user_brainstorming_request"
related_features: [student_management, attendance_student, student_discipline, student_fees_invoices, school_facilities, leave_management]
dependencies: [student_management, school_structure, roles_permissions, notifications]
tags: [hostel, dormitory, boarding, residence]
supersedes: null
superseded_by: null
change_summary: "Spesifikasi implementasi pertama hostel: kamar asrama per sekolah dan penempatan siswa dengan kapasitas, join/leave/reaktivasi, permission view/manage, kriteria, dan rencana test backend untuk AKSAR-354 sampai AKSAR-357. Check-in, roll call, cuti, kurfew, safeguarding, biaya, dan inventaris ditunda."
versioning_policy: "Do not overwrite; create v2/v3 for changes."
---

# Hostel Implementation Specification v1

## 1. Ringkasan

Fase ini membangun backend asrama per sekolah:

1. Tabel `hostel_rooms` dan `hostel_residents` di modul `operations`.
2. Kamar dengan kode unik per sekolah, kapasitas, jenis kelamin, status aktif.
3. Penempatan siswa dengan kapasitas, tanggal masuk/keluar, status, dan reaktivasi.
4. API kamar, penempatan, pelepasan, daftar penghuni.
5. Permission `operations.hostel.view`/`manage` + policy.
6. Test validasi, duplikasi, kapasitas, isolasi, leave/rejoin, dan policy.

Tidak dibangun: gedung/bed detail, check-in/out, roll call, cuti asrama, kurfew, visitor, aturan, insiden, safeguarding, komunikasi, biaya, inventaris, maintenance, laporan, audit, UI.

Semua yang belum diputuskan ditandai **`Belum ditetapkan`**.

## 2. Sumber keputusan

| Sumber | Dipakai untuk |
| --- | --- |
| `.caches/brainstromings/hostel/v1.md` | Scope, tipe kamar, penempatan, check-in, roll call, cuti, kurfew, insiden, safeguarding, aturan, komunikasi, biaya, inventaris, maintenance, laporan, permission, audit |
| `.caches/brainstromings/student_management/implementation-v1.md` | Siswa |
| `.caches/brainstromings/school_facilities/implementation-v1.md` | Ruang dan bangunan |
| `go.laravel.com v0.3.0` docs | `models.md`, `schema.md`, `testing.md` |

Keputusan user tidak diubah; default teknis **DEFAULT TEKNIS**; yang belum diputuskan **`Belum ditetapkan`**.

## 3. Fase

| Fase | Cakupan | Status |
| --- | --- | --- |
| AKSAR-354 | Spesifikasi ini | Dikerjakan |
| AKSAR-355 | Tabel, model, API, permission, policy, test dasar | Menunggu AKSAR-354 |
| AKSAR-356 | Test matrix validasi/kapasitas/isolasi/leave, check proyek | Menunggu AKSAR-355 |
| AKSAR-357 | Review kesiapan, risiko, readback | Menunggu AKSAR-356 |
| Lanjutan | Bed detail, check-in/out, roll call, cuti, kurfew, safeguarding, biaya, inventaris, maintenance, laporan, audit, UI | `Belum ditetapkan` |

## 4. Fungsi

| ID | Fungsi | Komponen | Modul |
| --- | --- | --- | --- |
| F1 | Kamar | `hostel_rooms` | `operations` |
| F2 | Penghuni | `hostel_residents` | `operations` |
| F3 | Buat/daftar kamar | `CreateHostelRoom`, `HostelRooms` | `operations` |
| F4 | Tempatkan | `AssignHostelResident` | `operations` |
| F5 | Lepas/daftar | `RemoveHostelResident`, `HostelResidents` | `operations` |
| F6 | Permission + policy | `ViewHostel`/`ManageHostel` | `operations` |

## 5. Pengguna dan permission

| Pengguna | Dampak |
| --- | --- |
| `school_admin` | Mengelola kamar/penempatan bila role memiliki permission. |
| Warden | Sesuai permission; matrix **`Belum ditetapkan`**. |
| Siswa/orang tua | Melihat penempatan sendiri `Belum ditetapkan`. |
| Finance | Biaya asrama `Belum ditetapkan`. |
| Platform admin | Tidak mendapat akses tenant tanpa membership. |

Permission `operations.hostel.view`/`manage` dideklarasikan; seeding **`Belum ditetapkan`**; matrix **`Belum ditetapkan`**.

## 6. Data dan model

### 6.1 `hostel_rooms`

| Kolom | Tipe | Constraint |
| --- | --- | --- |
| `id` | bigint identity | PK |
| `school_id` | bigint | FK cascade |
| `code` | varchar(30) | NOT NULL |
| `name` | varchar(100) | NOT NULL |
| `capacity` | integer | NOT NULL |
| `gender` | varchar(10) | CHECK (`male`, `female`, `mixed`), DEFAULT `mixed` |
| `is_active` | boolean | NOT NULL DEFAULT true |
| `created_at`, `updated_at` | timestamp UTC | |

Index: `UNIQUE(school_id, code)`.

### 6.2 `hostel_residents`

| Kolom | Tipe | Constraint |
| --- | --- | --- |
| `id` | bigint identity | PK |
| `school_id` | bigint | FK cascade |
| `room_id` | bigint | FK `hostel_rooms(id)` cascade |
| `student_id` | bigint | FK `students(id)` cascade |
| `joined_on` | date | NOT NULL |
| `left_on` | date | NULLABLE |
| `status` | varchar(20) | CHECK (`active`, `left`), DEFAULT `active` |
| `created_at`, `updated_at` | timestamp UTC | |

Index: `UNIQUE(room_id, student_id)`, `student_id`.

### 6.3 Model

`operations/models.HostelRoom` dengan enum `HostelGender`, relasi `Residents`.
`operations/models.HostelResident` (memakai ulang `MemberStatus`), relasi `Room`, `Student`.

## 7. API

File: `modules/operations/hostel.go`.

```go
type HostelRoomInput struct {
	Code     string
	Name     string
	Capacity int
	Gender   models.HostelGender
}

type ResidentInput struct {
	StudentID int64
	JoinedOn  date.Date
}

func CreateHostelRoom(ctx context.Context, in HostelRoomInput) (*models.HostelRoom, error)
func HostelRooms(ctx context.Context) ([]models.HostelRoom, error)
func AssignHostelResident(ctx context.Context, roomID int64, in ResidentInput) (*models.HostelResident, error)
func RemoveHostelResident(ctx context.Context, roomID, studentID int64, leftOn date.Date) (*models.HostelResident, error)
func HostelResidents(ctx context.Context, roomID int64) ([]models.HostelResident, error)
```

Aturan:

1. Sekolah dari context; semua baris school-scoped.
2. Kamar: kode pola `^[A-Za-z0-9_-]+$` maks 30 unik → `422`; nama 1–100; kapasitas 1–100; gender default `mixed` dan harus valid.
3. Penempatan: kamar dan siswa school-scoped → `404`; kamar harus aktif → `422`; kapasitas dihitung dari penghuni aktif → `422` bila penuh; `joined_on` default hari ini, tidak masa depan → `422`; duplikat aktif `422`; rejoin mengaktifkan baris `left` yang sama.
4. Pelepasan: baris harus aktif → `422`; `left_on` default hari ini, tidak sebelum `joined_on` → `422`.
5. Daftar penghuni urut `joined_on`, `id`.
6. Tidak ada cek gender siswa terhadap gender kamar pada fase ini (data gender siswa ada; keputusan pencocokan `Belum ditetapkan`).

## 8. Policy

File: `policies/school.go`.

```go
func ViewHostel(school *platformmodels.School) auth.Ability[appmodels.User]
func ManageHostel(school *platformmodels.School) auth.Ability[appmodels.User]
```

- View wajib `operations.hostel.view`; manage wajib `operations.hostel.manage`.
- Sekolah context sama; default deny.

## 9. Tenant isolation dan keamanan

- Kamar dan penghuni selalu sekolah context.
- Siswa lintas sekolah ditolak.
- Data asrama sensitif (safeguarding); akses school-scoped + permission; per-field permission `Belum ditetapkan`.

## 10. Risiko dan mitigasi

| Risiko | Dampak | Mitigasi |
| --- | --- | --- |
| Lintas sekolah | Kebocoran data asrama | Context + FK + test |
| Over-capacity | Kamar penuh | Cek kapasitas + test |
| Penghuni ganda | Data ganda | Unique + test |
| Rejoin duplikat | Data ganda | Reaktivasi baris |
| Tanpa roll call | Keamanan siswa | `Belum ditetapkan` |
| Tanpa safeguarding | Risiko anak | `Belum ditetapkan` |

## 11. Kriteria selesai AKSAR-355

- [ ] Migration dua tabel berjalan.
- [ ] Kamar dibuat; duplikat `422`; validasi `422`.
- [ ] Penempatan menyimpan baris aktif.
- [ ] Kapasitas penuh `422`.
- [ ] Duplikat aktif `422`; rejoin mengaktifkan baris yang sama.
- [ ] Siswa sekolah lain `404`.
- [ ] Pelepasan mengisi tanggal/status; kedua `422`; tanggal invalid `422`.
- [ ] Daftar penghuni ter-scope.
- [ ] Policy view/manage allow/deny benar.
- [ ] Semua check proyek lulus.

## 12. Rencana test

### 12.1 Package `operations`

File: `modules/operations/hostel_test.go`, package `operations_test`.

| Test | Isi |
| --- | --- |
| `TestCreateHostelRoom` | Tersimpan + daftar |
| `TestHostelRoomValidates` | Kode/nama/kapasitas/gender |
| `TestHostelRoomDuplicateCode` | `422` |
| `TestAssignHostelResident` | Tersimpan |
| `TestAssignRespectsCapacity` | `422` |
| `TestAssignDuplicate` | `422` |
| `TestAssignAfterLeaveReactivates` | Baris sama |
| `TestAssignStudentIsSchoolScoped` | `404` |
| `TestAssignValidatesDate` | `422` |
| `TestRemoveHostelResident` | Status/tanggal; kedua `422`; tanggal invalid `422` |
| `TestHostelResidents` | Daftar ter-scope |
| `TestViewHostelPolicy` | Allow/deny |
| `TestManageHostelPolicy` | Allow/deny |

### 12.2 Test yang tidak dijalankan

- Bed detail, check-in/out, roll call, cuti, kurfew, visitor, aturan, insiden, safeguarding, komunikasi, biaya, inventaris, maintenance, laporan, audit, UI.

## 13. Rencana implementasi file

- `modules/operations/database/migrations/2026_12_15_006100_operations_create_hostel_rooms_table.go`
- `modules/operations/database/migrations/2026_12_15_006110_operations_create_hostel_residents_table.go`
- `modules/operations/database/migrations/migrations.go`
- `modules/operations/models/hostel_room.go`
- `modules/operations/models/hostel_resident.go`
- `modules/operations/hostel.go`
- `modules/operations/hostel_test.go`
- `modules/operations/module.go` (tabel + permission)
- `policies/school.go`

## 14. Keputusan terbuka

| Item | Status | Pemilik berikutnya |
| --- | --- | --- |
| Tipe kamar dan bed detail | **`Belum ditetapkan`** | `hostel` v2 |
| Pencocokan gender/grade/eligibility | **`Belum ditetapkan`** | `hostel` v2 |
| Check-in/out dan roll call | **`Belum ditetapkan`** | `hostel` v2 |
| Cuti asrama dan kurfew | **`Belum ditetapkan`** | `hostel` v2 |
| Visitor dan pickup authorization | **`Belum ditetapkan`** | `guardian_management` |
| Aturan asrama dan komunikasi | **`Belum ditetapkan`** | `hostel` v2 |
| Insiden dan safeguarding | **`Belum ditetapkan`** | `security_compliance` |
| Biaya asrama | **`Belum ditetapkan`** | `student_fees_invoices` |
| Inventaris dan maintenance | **`Belum ditetapkan`** | `inventory_assets` + `school_facilities` |
| Laporan | **`Belum ditetapkan`** | `reporting_analytics` |
| Audit | **`Belum ditetapkan`** | `audit_logs` |
| UI/form | **`Belum ditetapkan`** | portal terkait |
