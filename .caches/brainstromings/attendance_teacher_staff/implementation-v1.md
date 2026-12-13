---
title: "Teacher & Staff Attendance Implementation"
feature: "attendance_teacher_staff"
slug: "attendance_teacher_staff"
version: "v1"
status: "draft"
created_at: "2026-12-14T02:00:00Z"
updated_at: "2026-12-14T02:00:00Z"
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
  - teacher
  - staff
  - principal
  - finance
  - developer
priority: "high"
owner: "user"
requested_by: "user"
source: "user_brainstorming_request"
related_features:
  - leave_management
  - payroll
  - scheduling_timetable
  - audit_logs
  - reporting_analytics
dependencies:
  - teacher_management
  - staff_management
  - scheduling_timetable
  - leave_management
tags:
  - employee-attendance
  - clock-in
  - shifts
  - payroll
supersedes: null
superseded_by: null
change_summary: "Spesifikasi implementasi pertama attendance_teacher_staff: catatan kehadiran harian guru atau staff dengan status, jam masuk/keluar, upsert, validasi tepat satu pegawai, daftar per tanggal, permission bersama, kriteria, dan rencana test backend untuk AKSAR-244 sampai AKSAR-247. Shift, QR, koreksi, dan payroll ditunda."
versioning_policy: "Do not overwrite; create v2/v3 for changes."
---

# Teacher & Staff Attendance Implementation Specification v1

## 1. Ringkasan

Tujuan fase ini (backend saja, tanpa halaman baru):

1. Tabel `employee_attendances` untuk guru **atau** staff per tanggal.
2. Status kehadiran bersama dengan modul attendance, jam masuk/keluar opsional, catatan, pencatat.
3. Upsert per pegawai+tanggal.
4. Daftar kehadiran per tanggal.
5. Test validasi, isolasi, upsert, dan jam.
6. Memakai permission/policy `scheduling.attendance.manage`/`ManageAttendance` yang sudah ada.

Fase ini sengaja **tidak** membangun:

- Shift, jadwal shift, break, overtime, minimum hours, auto checkout.
- QR/barcode/RFID/NFC/biometric/GPS/kiosk/mobile check-in, photo proof, geofence, IP restriction.
- Late/early threshold dan menit keterlambatan.
- Leave integration dan holiday calendar.
- Correction request/approval, lock period, payroll integration.
- Reports, alerts, notifikasi.
- Audit.
- UI/form.

Semua yang belum diputuskan ditandai **`Belum ditetapkan`**.

## 2. Sumber keputusan dan aturan kepatuhan

| Sumber | Dipakai untuk |
| --- | --- |
| `.caches/brainstromings/attendance_teacher_staff/v1.md` | Scope, check-in/out, shift, time policy, verification, correction, leave, reports, payroll |
| `.caches/brainstromings/teacher_management/implementation-v1.md` | Guru |
| `.caches/brainstromings/staff_management/implementation-v1.md` | Staff |
| `.caches/brainstromings/attendance_student/implementation-v1.md` | Status dan pola attendance |
| `go.laravel.com v0.3.0` docs | `models.md`, `schema.md`, `testing.md` |

Keputusan user tidak diubah; default teknis diberi label **DEFAULT TEKNIS**; yang belum diputuskan **`Belum ditetapkan`**.

## 3. Fase

| Fase | Cakupan | Status |
| --- | --- | --- |
| AKSAR-244 | Spesifikasi ini | Dikerjakan |
| AKSAR-245 | Tabel, model, API, test dasar | Menunggu AKSAR-244 |
| AKSAR-246 | Test matrix validasi/isolasi/upsert/jam, check proyek | Menunggu AKSAR-245 |
| AKSAR-247 | Review kesiapan, risiko, readback | Menunggu AKSAR-246 |
| Lanjutan | Shift, QR/photo/geofence, koreksi/approval, payroll, report, notifikasi, audit, UI | `Belum ditetapkan` |

## 4. Fungsi

| ID | Fungsi | Komponen | Modul |
| --- | --- | --- | --- |
| F1 | Catatan kehadiran pegawai | `employee_attendances` | `scheduling` |
| F2 | Catat/upsert | `scheduling.RecordEmployeeAttendance` | `scheduling` |
| F3 | Daftar per tanggal | `scheduling.EmployeeAttendance` | `scheduling` |
| F4 | Permission + policy | `scheduling.attendance.manage`, `policies.ManageAttendance` | `scheduling` |

## 5. Pengguna dan permission

| Pengguna | Dampak |
| --- | --- |
| `school_admin` | Mencatat/mengoreksi kehadiran pegawai bila role memiliki permission. |
| HR | Sesuai permission; matrix **`Belum ditetapkan`**. |
| Guru/staff | Melihat kehadiran sendiri `Belum ditetapkan`. |
| Principal | Sesuai permission. |
| Platform admin | Tidak mendapat akses tenant tanpa membership. |

- Memakai permission `scheduling.attendance.manage` yang sudah ada (satu domain kehadiran).
- Matrix role **`Belum ditetapkan`**.

## 6. Data dan model

### 6.1 `employee_attendances`

| Kolom | Tipe | Constraint |
| --- | --- | --- |
| `id` | bigint identity | PK |
| `school_id` | bigint | FK `schools(id)` cascade |
| `teacher_id` | bigint | NULLABLE FK `teachers(id)` cascade |
| `staff_id` | bigint | NULLABLE FK `staff(id)` cascade |
| `date` | date | NOT NULL |
| `status` | varchar(20) | CHECK (7 status kehadiran) |
| `check_in_at` | timestamp UTC | NULLABLE |
| `check_out_at` | timestamp UTC | NULLABLE |
| `note` | varchar(255) | NULLABLE |
| `recorded_by` | bigint | NULLABLE FK `users(id)` null on delete |
| `created_at`, `updated_at` | timestamp UTC | |

Index:

- `CHECK ((teacher_id IS NOT NULL AND staff_id IS NULL) OR (teacher_id IS NULL AND staff_id IS NOT NULL))`.
- `UNIQUE (teacher_id, date) WHERE teacher_id IS NOT NULL`.
- `UNIQUE (staff_id, date) WHERE staff_id IS NOT NULL`.
- `school_id, date`.

**DEFAULT TEKNIS:** satu baris per pegawai per hari; status memakai enum yang sama dengan kehadiran siswa.

### 6.2 Model

`scheduling/models.EmployeeAttendance` dengan relasi `School`, `Teacher`, `Staff`, `Recorder`.

## 7. API

File: `modules/scheduling/employee_attendance.go`.

```go
type EmployeeAttendanceInput struct {
	TeacherID  *int64
	StaffID    *int64
	Date       date.Date
	Status     models.AttendanceStatus
	CheckInAt  *time.Time
	CheckOutAt *time.Time
	Note       string
	RecordedBy *int64
}

func RecordEmployeeAttendance(ctx context.Context, in EmployeeAttendanceInput) (*models.EmployeeAttendance, error)
func EmployeeAttendance(ctx context.Context, on date.Date) ([]models.EmployeeAttendance, error)
```

Aturan:

1. Sekolah dari context.
2. Tepat satu dari `TeacherID`/`StaffID`; keduanya atau tidak keduanya → `422`.
3. Guru/staff harus sekolah context → `404`.
4. Status harus valid.
5. Tanggal wajib.
6. Bila kedua jam diisi, `check_out_at` harus setelah `check_in_at` → `422`.
7. Catatan maks 255.
8. Upsert per pegawai+tanggal.
9. `EmployeeAttendance(on)` school-scoped, urut ID pegawai; tanggal wajib.

## 8. Tenant isolation dan keamanan

- Baris selalu sekolah context; guru/staff lintas sekolah ditolak.
- Data foto/lokasi/biometrik tidak ada pada slice ini.
- Jam disimpan UTC.

## 9. Risiko dan mitigasi

| Risiko | Dampak | Mitigasi |
| --- | --- | --- |
| Lintas sekolah | Kebocoran kehadiran | Context + FK + test |
| Dua pegawai dalam satu baris | Data ambigu | CHECK constraint + test |
| Duplikasi harian | Rekap ganda | Partial unique + upsert |
| Jam terbalik | Data rusak | Validasi + test |
| Tanpa shift | Payroll tidak akurat | `Belum ditetapkan` |
| Tanpa audit | Tidak terlacak | `Belum ditetapkan` |

## 10. Kriteria selesai AKSAR-245

- [ ] Migration berjalan dengan CHECK dan partial unique.
- [ ] Kehadiran guru dan staff tersimpan.
- [ ] Kedua/tiada pegawai `422`.
- [ ] Guru/staff sekolah lain `404`.
- [ ] Status invalid `422`.
- [ ] Jam terbalik `422`.
- [ ] Upsert tidak membuat baris ganda.
- [ ] Daftar per tanggal ter-scope.
- [ ] Semua check proyek lulus.

## 11. Rencana test

### 11.1 Package `scheduling`

File: `modules/scheduling/employee_attendance_test.go`, package `scheduling_test`.

| Test | Isi |
| --- | --- |
| `TestRecordTeacherAttendance` | Baris guru |
| `TestRecordStaffAttendance` | Baris staff |
| `TestRecordRequiresExactlyOneEmployee` | Kedua/tiada `422` |
| `TestRecordRejectsOtherSchoolEmployee` | `404` |
| `TestRecordValidatesStatus` | `422` |
| `TestRecordValidatesTimes` | `422` |
| `TestRecordUpserts` | Satu baris |
| `TestEmployeeAttendanceFiltersDate` | Isolasi + tanggal |

### 11.2 Test yang tidak dijalankan

- Shift, QR/photo/geofence, late/early, leave, koreksi/approval, lock, payroll, report, notifikasi, audit, UI.

## 12. Rencana implementasi file

- `modules/scheduling/database/migrations/2026_12_14_003900_scheduling_create_employee_attendances_table.go`
- `modules/scheduling/database/migrations/migrations.go`
- `modules/scheduling/models/employee_attendance.go`
- `modules/scheduling/employee_attendance.go`
- `modules/scheduling/employee_attendance_test.go`
- `modules/scheduling/module.go` (tabel)

## 13. Keputusan terbuka

| Item | Status | Pemilik berikutnya |
| --- | --- | --- |
| Shift dan jadwal shift | **`Belum ditetapkan`** | `attendance_teacher_staff` v2 |
| Check-in method, photo, geofence | **`Belum ditetapkan`** | `attendance_teacher_staff` v2 |
| Late/early threshold, break, overtime | **`Belum ditetapkan`** | `attendance_teacher_staff` v2 |
| Leave dan holiday integration | **`Belum ditetapkan`** | `leave_management` |
| Koreksi dan approval | **`Belum ditetapkan`** | `attendance_teacher_staff` v2 |
| Lock period dan payroll | **`Belum ditetapkan`** | `payroll` |
| Report dan notifikasi | **`Belum ditetapkan`** | `reporting_analytics` + `notifications` |
| Audit | **`Belum ditetapkan`** | `audit_logs` |
| UI/form | **`Belum ditetapkan`** | portal terkait |
