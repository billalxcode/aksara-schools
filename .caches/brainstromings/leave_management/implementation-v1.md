---
title: "Leave Management Implementation"
feature: "leave_management"
slug: "leave_management"
version: "v1"
status: "draft"
created_at: "2026-12-14T03:00:00Z"
updated_at: "2026-12-14T03:00:00Z"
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
  - student
  - parent
  - principal
  - developer
priority: "high"
owner: "user"
requested_by: "user"
source: "user_brainstorming_request"
related_features:
  - attendance_student
  - attendance_teacher_staff
  - calendar
  - workflows_automation
  - payroll
  - substitute_teaching
dependencies:
  - roles_permissions
  - notifications
  - workflows_automation
  - calendar
tags:
  - leave
  - permission
  - approval
  - absence
supersedes: null
superseded_by: null
change_summary: "Spesifikasi implementasi pertama leave_management: tipe cuti per sekolah, pengajuan untuk siswa/guru/staff, pencegahan overlap, approval/reject/cancel, daftar per status, permission + policy, kriteria, dan rencana test backend untuk AKSAR-249 sampai AKSAR-252. Saldo, accrual, bukti, dan dampak attendance/payroll ditunda."
versioning_policy: Do not overwrite; create v2/v3 for changes.
---

# Leave Management Implementation Specification v1

## 1. Ringkasan

Tujuan fase ini (backend saja, tanpa halaman baru):

1. Tabel `leave_types` dan `leave_requests` per sekolah.
2. Pengajuan cuti/izin untuk siswa, guru, atau staff (tepat satu).
3. Pencegahan overlap pengajuan aktif.
4. Status `pending` → `approved`/`rejected`/`cancelled`.
5. API tipe, pengajuan, keputusan, pembatalan, dan daftar.
6. Permission `scheduling.leave.manage` + policy.
7. Test validasi, overlap, transisi, isolasi, dan policy.

Fase ini sengaja **tidak** membangun:

- Saldo, accrual, kuota, carryover, paid/unpaid calculation.
- Bukti medis/attachment dan verifikasi.
- Multi-step approval, approver resolution, SLA, escalation, notifikasi.
- Dampak otomatis ke attendance, jadwal, guru pengganti, payroll, kalender.
- Half-day/hourly leave, blackout, notice period.
- Recall/withdraw/revisi dan riwayat approval.
- Parent-submitted student leave.
- Reports, export, audit, retensi, UI.

Semua yang belum diputuskan ditandai **`Belum ditetapkan`**.

## 2. Sumber keputusan dan aturan kepatuhan

| Sumber | Dipakai untuk |
| --- | --- |
| `.caches/brainstromings/leave_management/v1.md` | Scope, tipe, saldo, approval, bukti, dampak, policy, request |
| `.caches/brainstromings/attendance_student/implementation-v1.md` | Status kehadiran siswa |
| `.caches/brainstromings/attendance_teacher_staff/implementation-v1.md` | Status kehadiran pegawai |
| `.caches/brainstromings/multi_tenancy/implementation-v1.md` | Tenant context |
| `go.laravel.com v0.3.0` docs | `models.md`, `schema.md`, `testing.md` |

Keputusan user tidak diubah; default teknis diberi label **DEFAULT TEKNIS**; yang belum diputuskan **`Belum ditetapkan`**.

## 3. Fase

| Fase | Cakupan | Status |
| --- | --- | --- |
| AKSAR-249 | Spesifikasi ini | Dikerjakan |
| AKSAR-250 | Tabel, model, API, permission, policy, test dasar | Menunggu AKSAR-249 |
| AKSAR-251 | Test matrix overlap/transisi/isolasi, check proyek | Menunggu AKSAR-250 |
| AKSAR-252 | Review kesiapan, risiko, readback | Menunggu AKSAR-251 |
| Lanjutan | Saldo/accrual, bukti, approval chain, dampak attendance/schedule/payroll, notifikasi, report, audit, UI | `Belum ditetapkan` |

## 4. Fungsi

| ID | Fungsi | Komponen | Modul |
| --- | --- | --- | --- |
| F1 | Tipe cuti | `leave_types` | `scheduling` |
| F2 | Pengajuan | `leave_requests` | `scheduling` |
| F3 | Buat tipe | `scheduling.CreateLeaveType` | `scheduling` |
| F4 | Ajukan | `scheduling.RequestLeave` | `scheduling` |
| F5 | Keputusan | `scheduling.ApproveLeave`, `RejectLeave` | `scheduling` |
| F6 | Pembatalan | `scheduling.CancelLeave` | `scheduling` |
| F7 | Daftar | `scheduling.LeaveRequests`, `LeaveTypes` | `scheduling` |
| F8 | Permission + policy | `scheduling.leave.manage`, `policies.ManageLeave` | `scheduling` |

## 5. Pengguna dan permission

| Pengguna | Dampak |
| --- | --- |
| `school_admin` | Membuat tipe, mengajukan atas nama, memutuskan, membatalkan bila permission. |
| HR/principal | Sesuai permission; matrix **`Belum ditetapkan`**. |
| Guru/staff | Mengajukan sendiri `Belum ditetapkan`. |
| Siswa/orang tua | Mengajukan izin siswa `Belum ditetapkan`. |
| Platform admin | Tidak mendapat akses tenant tanpa membership. |

- Permission `scheduling.leave.manage` dideklarasikan; seeding **`Belum ditetapkan`**.
- Matrix role dan self-service **`Belum ditetapkan`**.

## 6. Data dan model

### 6.1 `leave_types`

| Kolom | Tipe | Constraint |
| --- | --- | --- |
| `id` | bigint identity | PK |
| `school_id` | bigint | FK `schools(id)` cascade |
| `code` | varchar(30) | NOT NULL |
| `name` | varchar(100) | NOT NULL |
| `is_paid` | boolean | NOT NULL DEFAULT false |
| `created_at`, `updated_at` | timestamp UTC | |

Index: `UNIQUE(school_id, code)`.

### 6.2 `leave_requests`

| Kolom | Tipe | Constraint |
| --- | --- | --- |
| `id` | bigint identity | PK |
| `school_id` | bigint | FK cascade |
| `leave_type_id` | bigint | FK `leave_types(id)` restrict |
| `student_id` | bigint | NULLABLE FK `students(id)` cascade |
| `teacher_id` | bigint | NULLABLE FK `teachers(id)` cascade |
| `staff_id` | bigint | NULLABLE FK `staff(id)` cascade |
| `starts_on` | date | NOT NULL |
| `ends_on` | date | NOT NULL |
| `reason` | text | NOT NULL |
| `status` | varchar(20) | CHECK (`pending`, `approved`, `rejected`, `cancelled`), DEFAULT `pending` |
| `decided_by` | bigint | NULLABLE FK `users(id)` null on delete |
| `decided_at` | timestamp UTC | NULLABLE |
| `decision_note` | varchar(255) | NULLABLE |
| `created_at`, `updated_at` | timestamp UTC | |

Index:

- `CHECK ((student_id IS NOT NULL)::int + (teacher_id IS NOT NULL)::int + (staff_id IS NOT NULL)::int = 1)`.
- `school_id, status`.
- `student_id, starts_on`, `teacher_id, starts_on`, `staff_id, starts_on`.

**DEFAULT TEKNIS:** satu tabel permintaan untuk siswa dan pegawai; overlap dicegah aplikasi (tidak bisa partial unique pada rentang).

### 6.3 Model

- `scheduling/models.LeaveType`
- `scheduling/models.LeaveRequest` dengan enum `LeaveStatus` dan relasi type/student/teacher/staff/decider.

## 7. API

File: `modules/scheduling/leave.go`.

```go
type LeaveTypeInput struct {
	Code   string
	Name   string
	IsPaid bool
}

type LeaveRequestInput struct {
	LeaveTypeID int64
	StudentID   *int64
	TeacherID   *int64
	StaffID     *int64
	StartsOn    date.Date
	EndsOn      date.Date
	Reason      string
}

func CreateLeaveType(ctx context.Context, in LeaveTypeInput) (*models.LeaveType, error)
func LeaveTypes(ctx context.Context) ([]models.LeaveType, error)
func RequestLeave(ctx context.Context, in LeaveRequestInput) (*models.LeaveRequest, error)
func ApproveLeave(ctx context.Context, id int64, decidedBy *int64, note string) (*models.LeaveRequest, error)
func RejectLeave(ctx context.Context, id int64, decidedBy *int64, note string) (*models.LeaveRequest, error)
func CancelLeave(ctx context.Context, id int64) (*models.LeaveRequest, error)
func LeaveRequests(ctx context.Context, status models.LeaveStatus) ([]models.LeaveRequest, error)
```

Aturan:

1. Sekolah dari context.
2. Tipe cuti: code pola `^[a-z][a-z0-9_]*$` maks 30 unik per sekolah; nama 1–100.
3. Pengajuan: tipe sekolah context → `404`; tepat satu requester → `422`; siswa/guru/staff sekolah context → `404`.
4. Tanggal wajib, `starts_on <= ends_on`, rentang maks 366 hari.
5. Alasan wajib 1–2000.
6. Overlap dengan pengajuan `pending`/`approved` untuk orang yang sama → `422`.
7. Status awal `pending`.
8. Approve/Reject hanya `pending`; mengisi `decided_by`, `decided_at`, `decision_note`; kedua `422`.
9. Cancel hanya `pending`/`approved`; status `cancelled`; kedua `422`.
10. Daftar filter status opsional, urut terbaru.

## 8. Policy

File: `policies/school.go`.

```go
func ManageLeave(school *platformmodels.School) auth.Ability[appmodels.User]
```

- Wajib `scheduling.leave.manage`.
- Sekolah context sama; default deny.

## 9. Tenant isolation dan keamanan

- Tipe dan pengajuan selalu sekolah context.
- Orang lintas sekolah ditolak.
- Alasan cuti dapat sensitif: akses school-scoped + permission; per-field permission `Belum ditetapkan`.

## 10. Risiko dan mitigasi

| Risiko | Dampak | Mitigasi |
| --- | --- | --- |
| Lintas sekolah | Kebocoran data cuti | Context + FK + test |
| Overlap | Saldo/attendance ganda | Cek overlap + test |
| Requester ganda | Data ambigu | CHECK + validasi + test |
| Transisi liar | Status tidak konsisten | Aturan transisi + test |
| Tanpa saldo | Kuota tidak terkontrol | `Belum ditetapkan` |
| Tanpa dampak attendance | Kehadiran salah | Fase berikutnya |

## 11. Kriteria selesai AKSAR-250

- [ ] Migration dua tabel berjalan.
- [ ] Tipe cuti dibuat dan duplikat `422`.
- [ ] Pengajuan siswa/guru/staff tersimpan dengan status pending.
- [ ] Tepat satu requester divalidasi.
- [ ] Relasi sekolah lain `404`.
- [ ] Tanggal invalid `422`.
- [ ] Overlap ditolak.
- [ ] Approve/reject/cancel bekerja dan transisi ganda `422`.
- [ ] Daftar filter ter-scope.
- [ ] Policy allow/deny benar.
- [ ] Semua check proyek lulus.

## 12. Rencana test

### 12.1 Package `scheduling`

File: `modules/scheduling/leave_test.go`, package `scheduling_test`.

| Test | Isi |
| --- | --- |
| `TestCreateLeaveType` | Tersimpan + daftar |
| `TestLeaveTypeValidates` | Code/nama |
| `TestLeaveTypeDuplicate` | `422` |
| `TestRequestLeaveForStudent` | Tersimpan |
| `TestRequestLeaveForTeacher` | Tersimpan |
| `TestRequestLeaveForStaff` | Tersimpan |
| `TestRequestRequiresExactlyOneRequester` | `422` |
| `TestRequestRejectsOtherSchoolPeople` | `404` |
| `TestRequestValidatesDatesAndReason` | `422` |
| `TestRequestRejectsOverlap` | `422` |
| `TestApproveLeave` | Status + decision |
| `TestRejectLeave` | Status + note |
| `TestCancelLeave` | Pending/approved; kedua `422` |
| `TestDecideTwice` | `422` |
| `TestLeaveRequestsFilter` | Status |
| `TestLeaveRequestsAreSchoolScoped` | A vs B |
| `TestManageLeavePolicy` | Allow/deny/other school |

### 12.2 Test yang tidak dijalankan

- Saldo/accrual, bukti, multi-step approval, notifikasi, dampak attendance/schedule/substitute/payroll/calendar, half-day, blackout, notice, recall/revisi, parent submission, report, export, audit, retensi, UI.

## 13. Rencana implementasi file

- `modules/scheduling/database/migrations/2026_12_14_004000_scheduling_create_leave_types_table.go`
- `modules/scheduling/database/migrations/2026_12_14_004010_scheduling_create_leave_requests_table.go`
- `modules/scheduling/database/migrations/migrations.go`
- `modules/scheduling/models/leave_type.go`
- `modules/scheduling/models/leave_request.go`
- `modules/scheduling/leave.go`
- `modules/scheduling/leave_test.go`
- `modules/scheduling/module.go` (tabel + permission)
- `policies/school.go`

## 14. Keputusan terbuka

| Item | Status | Pemilik berikutnya |
| --- | --- | --- |
| Leave types final per sekolah | **`Belum ditetapkan`** | `leave_management` v2 |
| Saldo, accrual, carryover, paid/unpaid | **`Belum ditetapkan`** | `leave_management` v2 |
| Bukti dan verifikasi | **`Belum ditetapkan`** | `leave_management` v2 |
| Alur approval, approver, SLA | **`Belum ditetapkan`** | `workflows_automation` |
| Dampak attendance/schedule/substitute/payroll | **`Belum ditetapkan`** | modul terkait |
| Half-day/hourly, blackout, notice | **`Belum ditetapkan`** | `leave_management` v2 |
| Recall/revisi/withdraw | **`Belum ditetapkan`** | `leave_management` v2 |
| Parent submission | **`Belum ditetapkan`** | `parent_portal` |
| Reports dan export | **`Belum ditetapkan`** | `reporting_analytics` |
| Audit dan retensi | **`Belum ditetapkan`** | `audit_logs` + `data_privacy` |
| UI/form | **`Belum ditetapkan`** | portal terkait |
