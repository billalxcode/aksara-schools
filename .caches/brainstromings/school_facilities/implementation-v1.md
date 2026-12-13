---
title: "School Facilities Implementation"
feature: "school_facilities"
slug: "school_facilities"
version: "v1"
status: "draft"
created_at: "2026-12-14T20:00:00Z"
updated_at: "2026-12-14T20:00:00Z"
document_type: "implementation_specification"
project: "aksara-schools"
product: "SaaS School Management System"
tenant_model: "school"
architecture: "shared_database_multi_tenant"
scope: "full_feature"
language: "id"
audience: [school_admin, staff, teacher, platform_admin, developer]
priority: "high"
owner: "user"
requested_by: "user"
source: "user_brainstorming_request"
related_features: [school_structure, inventory_assets, calendar, reporting_analytics]
dependencies: [school_structure, roles_permissions, notifications]
tags: [facilities, maintenance, rooms, reservations]
supersedes: null
superseded_by: null
change_summary: "Spesifikasi implementasi pertama school_facilities: ruang fasilitas per sekolah dan reservasi ruang dengan cek overlap dan status, pembatalan, daftar, permission view/manage, kriteria, dan rencana test backend untuk AKSAR-334 sampai AKSAR-337. Maintenance, inspeksi, vendor, biaya, dan space planning ditunda."
versioning_policy: "Do not overwrite; create v2/v3 for changes."
---

# School Facilities Implementation Specification v1

## 1. Ringkasan

Fase ini membangun backend fasilitas per sekolah:

1. Tabel `facilities` dan `facility_reservations` di modul `operations`.
2. Ruang dengan kode unik per sekolah, tipe, kapasitas, lokasi, status.
3. Reservasi ruang dengan cek overlap, status, dan pembatalan.
4. API `CreateFacility`, `Facilities`, `ReserveFacility`, `CancelReservation`, `FacilityReservations`.
5. Permission `operations.facilities.view`/`manage` + policy.
6. Test validasi, duplikasi, overlap, status maintenance, isolasi, pembatalan, dan policy.

Tidak dibangun: maintenance/work order, inspeksi, safety, cleaning, vendor/contract, biaya/budget, dokumen/foto, recurrence/exception, setup/teardown, equipment checkout, kalender/notifikasi, laporan, audit, UI.

Semua yang belum diputuskan ditandai **`Belum ditetapkan`**.

## 2. Sumber keputusan

| Sumber | Dipakai untuk |
| --- | --- |
| `.caches/brainstromings/school_facilities/v1.md` | Scope, reservasi, maintenance, inspeksi, vendor, biaya, laporan, permission, space planning |
| `.caches/brainstromings/school_structure/implementation-v1.md` | Jenjang dan struktur |
| `.caches/brainstromings/multi_tenancy/implementation-v1.md` | Tenant context |
| `go.laravel.com v0.3.0` docs | `models.md`, `schema.md`, `testing.md` |

Keputusan user tidak diubah; default teknis **DEFAULT TEKNIS**; yang belum diputuskan **`Belum ditetapkan`**.

## 3. Fase

| Fase | Cakupan | Status |
| --- | --- | --- |
| AKSAR-334 | Spesifikasi ini | Dikerjakan |
| AKSAR-335 | Tabel, model, API, permission, policy, test dasar | Menunggu AKSAR-334 |
| AKSAR-336 | Test matrix validasi/overlap/status/isolasi, check proyek | Menunggu AKSAR-335 |
| AKSAR-337 | Review kesiapan, risiko, readback | Menunggu AKSAR-336 |
| Lanjutan | Maintenance, inspeksi, vendor, biaya, budget, dokumen, laporan, audit, UI | `Belum ditetapkan` |

## 4. Fungsi

| ID | Fungsi | Komponen | Modul |
| --- | --- | --- | --- |
| F1 | Ruang | `facilities` | `operations` |
| F2 | Reservasi | `facility_reservations` | `operations` |
| F3 | Buat/daftar ruang | `CreateFacility`, `Facilities` | `operations` |
| F4 | Reservasi/batal | `ReserveFacility`, `CancelReservation` | `operations` |
| F5 | Daftar reservasi | `FacilityReservations` | `operations` |
| F6 | Permission + policy | `ViewFacilities`/`ManageFacilities` | `operations` |

## 5. Pengguna dan permission

| Pengguna | Dampak |
| --- | --- |
| `school_admin` | Mengelola ruang/reservasi bila role memiliki permission. |
| Staff/operations | Sesuai permission; matrix **`Belum ditetapkan`**. |
| Guru | Reservasi `Belum ditetapkan`. |
| Platform admin | Tidak mendapat akses tenant tanpa membership. |

Permission `operations.facilities.view`/`manage` dideklarasikan; seeding **`Belum ditetapkan`**; matrix **`Belum ditetapkan`**.

## 6. Data dan model

### 6.1 `facilities`

| Kolom | Tipe | Constraint |
| --- | --- | --- |
| `id` | bigint identity | PK |
| `school_id` | bigint | FK cascade |
| `code` | varchar(30) | NOT NULL |
| `name` | varchar(100) | NOT NULL |
| `type` | varchar(30) | CHECK (`classroom`, `lab`, `library`, `hall`, `gym`, `studio`, `office`, `meeting`, `canteen`, `dormitory`, `other`) |
| `capacity` | integer | NOT NULL DEFAULT 0 |
| `location` | varchar(150) | NULLABLE |
| `status` | varchar(20) | CHECK (`active`, `maintenance`, `inactive`), DEFAULT `active` |
| `created_at`, `updated_at` | timestamp UTC | |

Index: `UNIQUE(school_id, code)`, `school_id, type`.

### 6.2 `facility_reservations`

| Kolom | Tipe | Constraint |
| --- | --- | --- |
| `id` | bigint identity | PK |
| `school_id` | bigint | FK cascade |
| `facility_id` | bigint | FK `facilities(id)` cascade |
| `booked_by` | bigint | NULLABLE FK `users(id)` null on delete |
| `title` | varchar(150) | NOT NULL |
| `purpose` | text | NULLABLE |
| `starts_at` | timestamp UTC | NOT NULL |
| `ends_at` | timestamp UTC | NOT NULL |
| `status` | varchar(20) | CHECK (`scheduled`, `completed`, `cancelled`), DEFAULT `scheduled` |
| `created_at`, `updated_at` | timestamp UTC | |

Index: `facility_id, starts_at`, `school_id`.

### 6.3 Model

`operations/models.Facility` dengan enum `FacilityType`, `FacilityStatus`, relasi `Reservations`.
`operations/models.FacilityReservation` dengan enum `ReservationStatus`, relasi `Facility`, `BookedByUser`.

## 7. API

File: `modules/operations/facilities.go`.

```go
type FacilityInput struct {
	Code     string
	Name     string
	Type     models.FacilityType
	Capacity int
	Location string
}

type FacilityFilter struct {
	Type   models.FacilityType
	Status models.FacilityStatus
}

type ReservationInput struct {
	FacilityID int64
	Title      string
	Purpose    string
	StartsAt   time.Time
	EndsAt     time.Time
	BookedBy   *int64
}

func CreateFacility(ctx context.Context, in FacilityInput) (*models.Facility, error)
func Facilities(ctx context.Context, filter FacilityFilter) ([]models.Facility, error)
func ReserveFacility(ctx context.Context, in ReservationInput) (*models.FacilityReservation, error)
func CancelReservation(ctx context.Context, id int64) (*models.FacilityReservation, error)
func FacilityReservations(ctx context.Context, facilityID int64, from, to time.Time) ([]models.FacilityReservation, error)
```

Aturan:

1. Sekolah dari context; semua baris school-scoped.
2. Ruang: kode pola `^[A-Za-z0-9_-]+$` maks 30 unik per sekolah → `422`; nama 1–100; tipe harus valid (default **DEFAULT TEKNIS** `other`); kapasitas 0–5000; lokasi maks 150.
3. Reservasi: ruang sekolah context → `404`; ruang berstatus `active` → selain itu `422`; judul 1–150; tujuan maks 2000; waktu wajib dan selesai setelah mulai; overlap dengan reservasi `scheduled` pada ruang yang sama → `422`.
4. `FacilityReservations`: ruang school-scoped; filter rentang opsional (overlap); urut `starts_at`.
5. `CancelReservation`: hanya `scheduled` → `422`; status `cancelled`; kedua `422`.

## 8. Policy

File: `policies/school.go`.

```go
func ViewFacilities(school *platformmodels.School) auth.Ability[appmodels.User]
func ManageFacilities(school *platformmodels.School) auth.Ability[appmodels.User]
```

- View wajib `operations.facilities.view`; manage wajib `operations.facilities.manage`.
- Sekolah context sama; default deny.

## 9. Tenant isolation dan keamanan

- Ruang dan reservasi selalu sekolah context.
- Tidak ada konflik lintas sekolah.
- Data biaya/insiden belum ada.

## 10. Risiko dan mitigasi

| Risiko | Dampak | Mitigasi |
| --- | --- | --- |
| Lintas sekolah | Kebocoran jadwal ruang | Context + FK + test |
| Reservasi bentrok | Ruang ganda | Overlap check + test |
| Ruang maintenance dipesan | Bahaya | Status check |
| Duplikasi kode | Ambiguitas | Unique |
| Tanpa recurrence | Pemesanan manual | `Belum ditetapkan` |
| Tanpa maintenance | Kerusakan | Fase berikutnya |

## 11. Kriteria selesai AKSAR-335

- [ ] Migration dua tabel berjalan.
- [ ] Ruang dibuat; duplikat `422`; validasi `422`.
- [ ] Reservasi tersimpan.
- [ ] Overlap `422`; ruang nonaktif/maintenance `422`.
- [ ] Ruang sekolah lain `404`.
- [ ] Pembatalan bekerja; kedua `422`.
- [ ] Daftar reservasi ter-scope dan terfilter.
- [ ] Policy view/manage allow/deny benar.
- [ ] Semua check proyek lulus.

## 12. Rencana test

### 12.1 Package `operations`

File: `modules/operations/facilities_test.go`, package `operations_test`.

| Test | Isi |
| --- | --- |
| `TestCreateFacility` | Tersimpan + daftar |
| `TestFacilityValidates` | Kode/nama/tipe/kapasitas |
| `TestFacilityDuplicateCode` | `422` |
| `TestReserveFacility` | Tersimpan |
| `TestReserveRejectsOverlap` | `422` |
| `TestReserveRejectsInactiveFacility` | `422` |
| `TestReserveValidatesTimes` | `422` |
| `TestFacilityIsSchoolScoped` | `404` |
| `TestCancelReservation` | Cancelled; kedua `422` |
| `TestFacilityReservationsFilterRange` | Filter + isolasi |
| `TestViewFacilitiesPolicy` | Allow/deny |
| `TestManageFacilitiesPolicy` | Allow/deny |

### 12.2 Test yang tidak dijalankan

- Maintenance, inspeksi, safety, cleaning, vendor, biaya, budget, dokumen, recurrence, setup/teardown, equipment, kalender, notifikasi, laporan, audit, UI.

## 13. Rencana implementasi file

- `modules/operations/database/migrations/2026_12_14_005700_operations_create_facilities_table.go`
- `modules/operations/database/migrations/2026_12_14_005710_operations_create_facility_reservations_table.go`
- `modules/operations/database/migrations/migrations.go`
- `modules/operations/models/facility.go`
- `modules/operations/models/facility_reservation.go`
- `modules/operations/facilities.go`
- `modules/operations/facilities_test.go`
- `modules/operations/module.go` (tabel + permission)
- `policies/school.go`

## 14. Keputusan terbuka

| Item | Status | Pemilik berikutnya |
| --- | --- | --- |
| Tipe ruang dan fasilitas final | **`Belum ditetapkan`** | `school_facilities` v2 |
| Recurrence, setup/teardown, exception | **`Belum ditetapkan`** | `school_facilities` v2 |
| Approval reservasi dan conflict override | **`Belum ditetapkan`** | `school_facilities` v2 |
| Maintenance/work order | **`Belum ditetapkan`** | `school_facilities` v2 |
| Inspeksi, safety, cleaning | **`Belum ditetapkan`** | `school_facilities` v2 |
| Vendor, kontrak, biaya, budget | **`Belum ditetapkan`** | `expenses_procurement` |
| Dokumen dan foto | **`Belum ditetapkan`** | `file_documents` |
| Kalender dan notifikasi | **`Belum ditetapkan`** | `calendar` + `notifications` |
| Laporan | **`Belum ditetapkan`** | `reporting_analytics` |
| Audit | **`Belum ditetapkan`** | `audit_logs` |
| UI/form | **`Belum ditetapkan`** | portal terkait |
