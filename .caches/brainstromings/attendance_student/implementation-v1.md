---
title: "Student Attendance Implementation"
feature: "attendance_student"
slug: "attendance_student"
version: "v1"
status: "draft"
created_at: "2026-12-14T01:00:00Z"
updated_at: "2026-12-14T01:00:00Z"
document_type: "implementation_specification"
project: "aksara-schools"
product: "SaaS School Management System"
tenant_model: "school"
architecture: "shared_database_multi_tenant"
scope: "full_feature"
language: "id"
audience:
  - school_admin
  - teacher
  - staff
  - student
  - parent
  - registrar
  - developer
priority: "high"
owner: "user"
requested_by: "user"
source: "user_brainstorming_request"
related_features:
  - scheduling_timetable
  - leave_management
  - notifications
  - reporting_analytics
  - gradebook
  - promotions_graduation
dependencies:
  - classes_sections
  - scheduling_timetable
  - roles_permissions
  - notifications
tags:
  - attendance
  - check-in
  - absence
  - recap
supersedes: null
superseded_by: null
change_summary: "Spesifikasi implementasi pertama attendance_student: catatan kehadiran harian/periode per siswa dan kelas dengan status, upsert, validasi enrollment, daftar kelas/siswa, ringkasan, permission + policy, kriteria, dan rencana test backend untuk AKSAR-239 sampai AKSAR-242. QR, koreksi/approval, lock, dan notifikasi ditunda."
versioning_policy: "Do not overwrite; create v2/v3 for changes."
---

# Student Attendance Implementation Specification v1

## 1. Ringkasan

Tujuan fase ini (backend saja, tanpa halaman baru):

1. Tabel `attendance_records` per sekolah.
2. Kehadiran harian (tanpa period) dan per period.
3. Upsert per siswa+tanggal+period.
4. Validasi siswa terdaftar aktif di kelas.
5. Daftar per kelas dan riwayat per siswa, plus ringkasan status.
6. Permission `scheduling.attendance.manage` + policy.
7. Test pencatatan, upsert, validasi, isolasi, daftar, ringkasan, dan policy.

Fase ini sengaja **tidak** membangun:

- Checklist period otomatis, QR/barcode/RFID/NFC/biometric/kiosk/gate, check-in/out timestamp.
- Alasan terstruktur, evidence attachment, auto-absent, late threshold.
- Parent request, catatan sakit/izin, makeup/remedial.
- Verifikasi homeroom/subject teacher, approval koreksi, history koreksi, lock/unlock.
- Notifikasi orang tua, rekap harian/term/tahun, tren, risk, dampak nilai/promosi.
- Export PDF/XLSX/CSV.
- Offline sync.
- Snapshot teacher/subject pada baris (hanya kelas).
- UI/form.

Semua yang belum diputuskan ditandai **`Belum ditetapkan`**.

## 2. Sumber keputusan dan aturan kepatuhan

| Sumber | Dipakai untuk |
| --- | --- |
| `.caches/brainstromings/attendance_student/v1.md` | Frekuensi, status, check-in, policy, verifikasi, koreksi, notifikasi, laporan, snapshot |
| `.caches/brainstromings/scheduling_timetable/implementation-v1.md` | Period dan jadwal |
| `.caches/brainstromings/classes_sections/implementation-v1.md` | Kelas |
| `.caches/brainstromings/enrollment/implementation-v1.md` | Siswa aktif di kelas |
| `go.laravel.com v0.3.0` docs | `models.md`, `schema.md`, `testing.md` |

Keputusan user tidak diubah; default teknis diberi label **DEFAULT TEKNIS**; yang belum diputuskan **`Belum ditetapkan`**.

## 3. Fase

| Fase | Cakupan | Status |
| --- | --- | --- |
| AKSAR-239 | Spesifikasi ini | Dikerjakan |
| AKSAR-240 | Tabel, model, API, permission, policy, test dasar | Menunggu AKSAR-239 |
| AKSAR-241 | Test matrix status/upsert/enrollment/isolasi/ringkasan, check proyek | Menunggu AKSAR-240 |
| AKSAR-242 | Review kesiapan, risiko, readback | Menunggu AKSAR-241 |
| Lanjutan | QR, koreksi/approval, lock, notifikasi, rekap, report, export, offline, UI | `Belum ditetapkan` |

## 4. Fungsi

| ID | Fungsi | Komponen | Modul |
| --- | --- | --- | --- |
| F1 | Catatan kehadiran | `attendance_records` | `scheduling` |
| F2 | Catat/upsert | `scheduling.RecordAttendance` | `scheduling` |
| F3 | Daftar kelas | `scheduling.ClassAttendance` | `scheduling` |
| F4 | Riwayat siswa | `scheduling.StudentAttendance` | `scheduling` |
| F5 | Ringkasan | `scheduling.AttendanceSummaryOf` | `scheduling` |
| F6 | Permission + policy | `scheduling.attendance.manage`, `policies.ManageAttendance` | `scheduling` |

## 5. Pengguna dan permission

| Pengguna | Dampak |
| --- | --- |
| `school_admin` | Mencatat/mengoreksi kehadiran bila role memiliki permission. |
| Guru kelas/mapel | Sesuai permission dan scope; matrix **`Belum ditetapkan`**. |
| Siswa/orang tua | Melihat sendiri/anak `Belum ditetapkan`. |
| Platform admin | Tidak mendapat akses tenant tanpa membership. |

- Permission `scheduling.attendance.manage` dideklarasikan; seeding **`Belum ditetapkan`**.
- Matrix role dan scope guru **`Belum ditetapkan`**.

## 6. Data dan model

### 6.1 `attendance_records`

| Kolom | Tipe | Constraint |
| --- | --- | --- |
| `id` | bigint identity | PK |
| `school_id` | bigint | FK `schools(id)` cascade |
| `student_id` | bigint | FK `students(id)` cascade |
| `class_id` | bigint | FK `classes(id)` cascade |
| `academic_year_id` | bigint | FK `academic_years(id)` cascade |
| `term_id` | bigint | NULLABLE FK `terms(id)` null on delete |
| `date` | date | NOT NULL |
| `period_id` | bigint | NULLABLE FK `timetable_periods(id)` null on delete |
| `status` | varchar(20) | CHECK (`present`, `absent`, `late`, `excused`, `sick`, `permission`, `early_leave`) |
| `note` | varchar(255) | NULLABLE |
| `recorded_by` | bigint | NULLABLE FK `users(id)` null on delete |
| `created_at`, `updated_at` | timestamp UTC | |

Index:

- `UNIQUE (student_id, date) WHERE period_id IS NULL`.
- `UNIQUE (student_id, date, period_id) WHERE period_id IS NOT NULL`.
- `school_id, class_id, date`.
- `school_id, student_id, date`.

**DEFAULT TEKNIS:** status mengikuti daftar keputusan; `term_id` disiapkan tetapi belum diisi otomatis; `recorded_by` diberikan pemanggil.

### 6.2 Model

`scheduling/models.AttendanceRecord` dengan enum `AttendanceStatus`.

## 7. API

File: `modules/scheduling/attendance.go`.

```go
type AttendanceInput struct {
	StudentID  int64
	ClassID    int64
	Date       date.Date
	PeriodID   *int64
	Status     models.AttendanceStatus
	Note       string
	RecordedBy *int64
}

func RecordAttendance(ctx context.Context, in AttendanceInput) (*models.AttendanceRecord, error)
func ClassAttendance(ctx context.Context, classID int64, on date.Date) ([]models.AttendanceRecord, error)
func StudentAttendance(ctx context.Context, studentID int64, from, to date.Date) ([]models.AttendanceRecord, error)
func AttendanceSummaryOf(ctx context.Context, studentID int64, from, to date.Date) (map[models.AttendanceStatus]int, error)
```

Aturan:

1. Sekolah dari context.
2. Siswa, kelas, dan period harus sekolah context → `404`.
3. Siswa harus memiliki enrollment aktif di kelas tersebut → `422`.
4. Status harus valid.
5. Tanggal wajib.
6. Catatan maks 255, di-trim.
7. Tahun ajaran dari kelas; semester tidak diisi otomatis.
8. Upsert berdasarkan siswa+tanggal+period (period NULL = harian).
9. `ClassAttendance(classID, on)`: sekolah-scoped, filter tanggal, urut siswa.
10. `StudentAttendance`: rentang opsional; default 30 hari terakhir sampai hari ini; urut tanggal terbaru.
11. Ringkasan menghitung jumlah per status pada rentang yang sama.
12. Tidak ada QR, check-in/out timestamp, evidence, verifikasi, atau lock.

## 8. Policy

File: `policies/school.go`.

```go
func ManageAttendance(school *platformmodels.School) auth.Ability[appmodels.User]
```

- Wajib `scheduling.attendance.manage`.
- Sekolah context sama; default deny.

## 9. Tenant isolation dan keamanan

- Semua baris dan query sekolah context.
- Siswa/kelas/period lintas sekolah ditolak.
- Tidak ada data sensitif health pada slice ini (alasan sakit hanya string).
- Per-field permission `Belum ditetapkan`.

## 10. Risiko dan mitigasi

| Risiko | Dampak | Mitigasi |
| --- | --- | --- |
| Lintas sekolah | Kebocoran kehadiran | Context + FK + test |
| Siswa bukan anggota kelas | Data salah | Cek enrollment + test |
| Duplikasi harian/period | Rekap ganda | Partial unique + upsert |
| Status liar | Laporan rusak | Enum + test |
| Tanpa lock | Koreksi sembarang | `Belum ditetapkan` |
| Tanpa audit | Tidak terlacak | `Belum ditetapkan` |

## 11. Kriteria selesai AKSAR-240

- [ ] Migration `attendance_records` berjalan dengan partial unique.
- [ ] Catatan harian dan period tersimpan.
- [ ] Upsert tidak membuat baris ganda.
- [ ] Siswa tanpa enrollment aktif di kelas `422`.
- [ ] Status invalid `422`.
- [ ] Relasi sekolah lain `404`.
- [ ] Daftar kelas per tanggal dan riwayat siswa ter-scope.
- [ ] Ringkasan status benar.
- [ ] Policy allow/deny benar.
- [ ] Semua check proyek lulus.

## 12. Rencana test

### 12.1 Package `scheduling`

File: `modules/scheduling/attendance_test.go`, package `scheduling_test`.

| Test | Isi |
| --- | --- |
| `TestRecordDailyAttendance` | Baris + tahun dari kelas |
| `TestRecordPeriodAttendance` | Baris period, harian tetap terpisah |
| `TestRecordAttendanceUpserts` | Satu baris, status baru |
| `TestRecordRejectsNonEnrolledStudent` | `422` |
| `TestRecordValidatesStatus` | `422` |
| `TestRecordRejectsOtherSchoolRelations` | `404` |
| `TestClassAttendanceFiltersDate` | Isolasi + tanggal |
| `TestStudentAttendanceRange` | Default dan rentang |
| `TestAttendanceSummary` | Hitungan per status |
| `TestManageAttendancePolicy` | Allow/deny/other school |

### 12.2 Test yang tidak dijalankan

- QR, check-in/out, evidence, verifikasi, koreksi/approval, lock, notifikasi, rekap, report, export, offline, UI.

## 13. Rencana implementasi file

- `modules/scheduling/database/migrations/2026_12_14_003800_scheduling_create_attendance_records_table.go`
- `modules/scheduling/database/migrations/migrations.go`
- `modules/scheduling/models/attendance_record.go`
- `modules/scheduling/attendance.go`
- `modules/scheduling/attendance_test.go`
- `modules/scheduling/module.go` (tabel + permission)
- `policies/school.go`

## 14. Keputusan terbuka

| Item | Status | Pemilik berikutnya |
| --- | --- | --- |
| Status dan alasan final | **`Belum ditetapkan`** | `attendance_student` v2 |
| Check-in/out method dan timestamp | **`Belum ditetapkan`** | `attendance_student` v2 |
| Auto-absent, late threshold | **`Belum ditetapkan`** | `attendance_student` v2 |
| Verifikasi dan approval koreksi | **`Belum ditetapkan`** | `attendance_student` v2 |
| Lock per period/day/term | **`Belum ditetapkan`** | `attendance_student` v2 |
| Notifikasi orang tua | **`Belum ditetapkan`** | `notifications` v2 |
| Rekap dan risk | **`Belum ditetapkan`** | `reporting_analytics` |
| Dampak nilai/promosi | **`Belum ditetapkan`** | `gradebook` + `promotions_graduation` |
| Export | **`Belum ditetapkan`** | `data_import_export` |
| Offline sync | **`Belum ditetapkan`** | `attendance_student` v2 |
| UI/form | **`Belum ditetapkan`** | portal terkait |
