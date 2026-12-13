---
title: "Transportation Implementation"
feature: "transportation"
slug: "transportation"
version: "v1"
status: "draft"
created_at: "2026-12-14T23:00:00Z"
updated_at: "2026-12-14T23:00:00Z"
document_type: "implementation_specification"
project: "aksara-schools"
product: "SaaS School Management System"
tenant_model: "school"
architecture: "shared_database_multi_tenant"
scope: "full_feature"
language: "id"
audience: [school_admin, driver, student, parent, staff, operations, developer]
priority: "high"
owner: "user"
requested_by: "user"
source: "user_brainstorming_request"
related_features: [attendance_student, school_facilities, inventory_assets, notifications, reporting_analytics]
dependencies: [student_management, roles_permissions, notifications]
tags: [transportation, routes, vehicles, pickup]
supersedes: null
superseded_by: null
change_summary: "Spesifikasi implementasi pertama transportation: rute per sekolah, halte berurutan, penugasan siswa ke rute/halte dengan join/leave/reaktivasi, permission view/manage, kriteria, dan rencana test backend untuk AKSAR-349 sampai AKSAR-352. Kendaraan, pengemudi, check-in, GPS, insiden, maintenance, dan biaya ditunda."
versioning_policy: "Do not overwrite; create v2/v3 for changes."
---

# Transportation Implementation Specification v1

## 1. Ringkasan

Fase ini membangun backend transportasi per sekolah:

1. Tabel `transport_routes`, `transport_stops`, `transport_members` di modul `operations`.
2. Rute dengan kode unik per sekolah dan status aktif.
3. Halte berurutan per rute.
4. Penugasan siswa ke rute dengan halte opsional, tanggal gabung/keluar, status, dan reaktivasi.
5. API rute, halte, join/leave, daftar anggota.
6. Permission `operations.transportation.view`/`manage` + policy.
7. Test validasi, duplikasi, isolasi, urutan halte, join/leave/rejoin, dan policy.

Tidak dibangun: kendaraan, pengemudi, kondektur, kapasitas, jadwal/shift/sesi, check-in/out, GPS/ETA, notifikasi, pickup authorization, insiden, darurat, safety, maintenance, insurance, biaya, laporan, audit, UI.

Semua yang belum diputuskan ditandai **`Belum ditetapkan`**.

## 2. Sumber keputusan

| Sumber | Dipakai untuk |
| --- | --- |
| `.caches/brainstromings/transportation/v1.md` | Scope, rute/halte/jadwal, kendaraan/pengemudi/kapasitas, penugasan siswa/pickup, check-in/tracking/notifikasi/insiden, safety/maintenance/compliance/reports, permissions, costs, parent info |
| `.caches/brainstromings/student_management/implementation-v1.md` | Siswa |
| `.caches/brainstromings/guardian_management/implementation-v1.md` | Wali |
| `go.laravel.com v0.3.0` docs | `models.md`, `schema.md`, `testing.md` |

Keputusan user tidak diubah; default teknis **DEFAULT TEKNIS**; yang belum diputuskan **`Belum ditetapkan`**.

## 3. Fase

| Fase | Cakupan | Status |
| --- | --- | --- |
| AKSAR-349 | Spesifikasi ini | Dikerjakan |
| AKSAR-350 | Tabel, model, API, permission, policy, test dasar | Menunggu AKSAR-349 |
| AKSAR-351 | Test matrix validasi/isolasi/join/leave, check proyek | Menunggu AKSAR-350 |
| AKSAR-352 | Review kesiapan, risiko, readback | Menunggu AKSAR-351 |
| Lanjutan | Kendaraan, pengemudi, jadwal, check-in, GPS, notifikasi, insiden, maintenance, biaya, laporan, audit, UI | `Belum ditetapkan` |

## 4. Fungsi

| ID | Fungsi | Komponen | Modul |
| --- | --- | --- | --- |
| F1 | Rute | `transport_routes` | `operations` |
| F2 | Halte | `transport_stops` | `operations` |
| F3 | Anggota | `transport_members` | `operations` |
| F4 | Buat/daftar rute | `CreateTransportRoute`, `TransportRoutes` | `operations` |
| F5 | Tambah/daftar halte | `AddTransportStop`, `TransportStops` | `operations` |
| F6 | Join/leave/daftar anggota | `JoinTransport`, `LeaveTransport`, `TransportMembers` | `operations` |
| F7 | Permission + policy | `ViewTransportation`/`ManageTransportation` | `operations` |

## 5. Pengguna dan permission

| Pengguna | Dampak |
| --- | --- |
| `school_admin` | Mengelola rute/anggota bila role memiliki permission. |
| Operations staff | Sesuai permission; matrix **`Belum ditetapkan`**. |
| Driver/conductor | Melihat rute `Belum ditetapkan`. |
| Siswa/orang tua | Melihat rute sendiri `Belum ditetapkan`. |
| Platform admin | Tidak mendapat akses tenant tanpa membership. |

Permission `operations.transportation.view`/`manage` dideklarasikan; seeding **`Belum ditetapkan`**; matrix **`Belum ditetapkan`**.

## 6. Data dan model

### 6.1 `transport_routes`

| Kolom | Tipe | Constraint |
| --- | --- | --- |
| `id` | bigint identity | PK |
| `school_id` | bigint | FK cascade |
| `code` | varchar(30) | NOT NULL |
| `name` | varchar(100) | NOT NULL |
| `description` | text | NULLABLE |
| `is_active` | boolean | NOT NULL DEFAULT true |
| `created_at`, `updated_at` | timestamp UTC | |

Index: `UNIQUE(school_id, code)`.

### 6.2 `transport_stops`

| Kolom | Tipe | Constraint |
| --- | --- | --- |
| `id` | bigint identity | PK |
| `school_id` | bigint | FK cascade |
| `route_id` | bigint | FK `transport_routes(id)` cascade |
| `name` | varchar(100) | NOT NULL |
| `sequence` | integer | NOT NULL |
| `address` | varchar(255) | NULLABLE |
| `created_at`, `updated_at` | timestamp UTC | |

Index: `UNIQUE(route_id, sequence)`.

### 6.3 `transport_members`

| Kolom | Tipe | Constraint |
| --- | --- | --- |
| `id` | bigint identity | PK |
| `school_id` | bigint | FK cascade |
| `route_id` | bigint | FK cascade |
| `student_id` | bigint | FK `students(id)` cascade |
| `stop_id` | bigint | NULLABLE FK `transport_stops(id)` null on delete |
| `joined_on` | date | NOT NULL |
| `left_on` | date | NULLABLE |
| `status` | varchar(20) | CHECK (`active`, `left`), DEFAULT `active` |
| `created_at`, `updated_at` | timestamp UTC | |

Index: `UNIQUE(route_id, student_id)`, `student_id`.

### 6.4 Model

`operations/models.TransportRoute`, `TransportStop`, `TransportMember` (memakai ulang enum `MemberStatus`).

## 7. API

File: `modules/operations/transportation.go`.

```go
type RouteInput struct {
	Code        string
	Name        string
	Description string
}

type StopInput struct {
	Name     string
	Sequence int
	Address  string
}

type TransportMemberInput struct {
	StudentID int64
	StopID    *int64
	JoinedOn  date.Date
}

func CreateTransportRoute(ctx context.Context, in RouteInput) (*models.TransportRoute, error)
func TransportRoutes(ctx context.Context) ([]models.TransportRoute, error)
func AddTransportStop(ctx context.Context, routeID int64, in StopInput) (*models.TransportStop, error)
func TransportStops(ctx context.Context, routeID int64) ([]models.TransportStop, error)
func JoinTransport(ctx context.Context, routeID int64, in TransportMemberInput) (*models.TransportMember, error)
func LeaveTransport(ctx context.Context, routeID, studentID int64, leftOn date.Date) (*models.TransportMember, error)
func TransportMembers(ctx context.Context, routeID int64) ([]models.TransportMember, error)
```

Aturan:

1. Sekolah dari context; semua baris school-scoped.
2. Rute: kode pola `^[A-Za-z0-9_-]+$` maks 30 unik → `422`; nama 1–100; deskripsi maks 2000.
3. Halte: rute school-scoped → `404`; nama 1–100; sequence ≥ 1 unik per rute → `422`; alamat maks 255.
4. Anggota: rute dan siswa school-scoped → `404`; halte bila ada harus milik rute itu → `404`; `joined_on` default hari ini, tidak masa depan → `422`; duplikat aktif `422`; rejoin mengaktifkan baris `left` yang sama.
5. Leave: baris harus aktif → `422`; `left_on` default hari ini, tidak sebelum `joined_on` → `422`.
6. Daftar halte urut sequence; anggota urut joined_on lalu id.
7. Tidak ada pengecekan kapasitas kendaraan pada fase ini.

## 8. Policy

File: `policies/school.go`.

```go
func ViewTransportation(school *platformmodels.School) auth.Ability[appmodels.User]
func ManageTransportation(school *platformmodels.School) auth.Ability[appmodels.User]
```

- View wajib `operations.transportation.view`; manage wajib `operations.transportation.manage`.
- Sekolah context sama; default deny.

## 9. Tenant isolation dan keamanan

- Rute, halte, anggota selalu sekolah context.
- Siswa lintas sekolah ditolak.
- Lokasi/alamat adalah PII: akses school-scoped + permission; sharing ke orang tua `Belum ditetapkan`.

## 10. Risiko dan mitigasi

| Risiko | Dampak | Mitigasi |
| --- | --- | --- |
| Lintas sekolah | Kebocoran rute/siswa | Context + FK + test |
| Anggota ganda | Data ganda | Unique + test |
| Rejoin duplikat | Data ganda | Reaktivasi baris |
| Halte beda rute | Data salah | Validasi rute |
| Tanpa kapasitas | Overload kendaraan | Fase kendaraan |
| Tanpa consent pickup | Risiko anak | `Belum ditetapkan` |

## 11. Kriteria selesai AKSAR-350

- [ ] Migration tiga tabel berjalan.
- [ ] Rute dibuat; duplikat `422`; validasi `422`.
- [ ] Halte berurutan unik per rute; rute sekolah lain `404`.
- [ ] Anggota dibuat dengan rute/siswa/halte valid.
- [ ] Duplikat aktif `422`; rejoin mengaktifkan baris yang sama.
- [ ] Siswa sekolah lain `404`.
- [ ] Leave mengisi tanggal/status; kedua `422`; tanggal invalid `422`.
- [ ] Daftar halte/anggota ter-scope dan urut.
- [ ] Policy view/manage allow/deny benar.
- [ ] Semua check proyek lulus.

## 12. Rencana test

### 12.1 Package `operations`

File: `modules/operations/transportation_test.go`, package `operations_test`.

| Test | Isi |
| --- | --- |
| `TestCreateTransportRoute` | Tersimpan + daftar |
| `TestRouteValidates` | Kode/nama |
| `TestRouteDuplicateCode` | `422` |
| `TestAddTransportStop` | Tersimpan + urutan |
| `TestStopSequenceUnique` | `422` |
| `TestStopRouteIsSchoolScoped` | `404` |
| `TestJoinTransport` | Tersimpan |
| `TestJoinDuplicate` | `422` |
| `TestJoinAfterLeaveReactivates` | Baris sama |
| `TestJoinStopMustBelongToRoute` | `404` |
| `TestJoinStudentIsSchoolScoped` | `404` |
| `TestJoinValidatesDate` | `422` |
| `TestLeaveTransport` | Status/tanggal; kedua `422`; tanggal invalid `422` |
| `TestTransportMembers` | Daftar ter-scope |
| `TestViewTransportationPolicy` | Allow/deny |
| `TestManageTransportationPolicy` | Allow/deny |

### 12.2 Test yang tidak dijalankan

- Kendaraan, pengemudi, kapasitas, jadwal, check-in/out, GPS, notifikasi, pickup authorization, insiden, darurat, safety, maintenance, insurance, biaya, laporan, audit, UI.

## 13. Rencana implementasi file

- `modules/operations/database/migrations/2026_12_14_006000_operations_create_transport_routes_table.go`
- `modules/operations/database/migrations/2026_12_14_006010_operations_create_transport_stops_table.go`
- `modules/operations/database/migrations/2026_12_14_006020_operations_create_transport_members_table.go`
- `modules/operations/database/migrations/migrations.go`
- `modules/operations/models/transport_route.go`
- `modules/operations/models/transport_stop.go`
- `modules/operations/models/transport_member.go`
- `modules/operations/transportation.go`
- `modules/operations/transportation_test.go`
- `modules/operations/module.go` (tabel + permission)
- `policies/school.go`

## 14. Keputusan terbuka

| Item | Status | Pemilik berikutnya |
| --- | --- | --- |
| Kendaraan dan pengemudi | **`Belum ditetapkan`** | `transportation` v2 |
| Kapasitas dan overbooking | **`Belum ditetapkan`** | `transportation` v2 |
| Jadwal/shift/sesi | **`Belum ditetapkan`** | `transportation` v2 |
| Check-in/out dan GPS tracking | **`Belum ditetapkan`** | `transportation` v2 |
| Notifikasi orang tua | **`Belum ditetapkan`** | `notifications` v2 |
| Pickup authorization | **`Belum ditetapkan`** | `guardian_management` |
| Insiden dan darurat | **`Belum ditetapkan`** | `transportation` v2 |
| Safety, maintenance, insurance | **`Belum ditetapkan`** | `transportation` v2 |
| Biaya dan reimbursement | **`Belum ditetapkan`** | `expenses_procurement` |
| Laporan | **`Belum ditetapkan`** | `reporting_analytics` |
| Audit | **`Belum ditetapkan`** | `audit_logs` |
| UI/form | **`Belum ditetapkan`** | portal terkait |
