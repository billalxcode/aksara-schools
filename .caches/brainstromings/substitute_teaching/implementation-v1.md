---
title: "Substitute Teaching Implementation"
feature: "substitute_teaching"
slug: "substitute_teaching"
version: "v1"
status: "draft"
created_at: "2026-12-14T00:00:00Z"
updated_at: "2026-12-14T00:00:00Z"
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
  - hr
  - student
  - developer
priority: "high"
owner: "user"
requested_by: "user"
source: "user_brainstorming_request"
related_features:
  - teacher_assignments
  - scheduling_timetable
  - leave_management
  - attendance_teacher_staff
  - payroll
  - notifications
dependencies:
  - teacher_assignments
  - scheduling_timetable
  - leave_management
tags:
  - substitute
  - cover
  - scheduling
  - teaching
supersedes: null
superseded_by: null
change_summary: "Spesifikasi implementasi pertama substitute_teaching: penugasan guru pengganti per slot jadwal dan tanggal dengan cek konflik jadwal pengganti, status assigned/completed/cancelled, daftar per tanggal/guru, permission + policy, kriteria, dan rencana test backend untuk AKSAR-234 sampai AKSAR-237. Handoff, approval, dan payroll ditunda."
versioning_policy: "Do not overwrite; create v2/v3 for changes."
---

# Substitute Teaching Implementation Specification v1

## 1. Ringkasan

Tujuan fase ini (backend saja, tanpa halaman baru):

1. Tabel `substitute_assignments` per sekolah.
2. Penugasan pengganti untuk satu slot jadwal pada satu tanggal.
3. Cek guru pengganti aktif, bukan guru asli, dan tidak punya jadwal lain pada slot yang sama.
4. Status `assigned` → `completed`/`cancelled`.
5. API `AssignSubstitute`, `CompleteSubstitute`, `CancelSubstitute`, `SubstituteAssignments`.
6. Permission `scheduling.substitutes.manage` + policy.
7. Test penugasan, validasi, konflik, duplikasi, isolasi, status, dan policy.

Fase ini sengaja **tidak** membangun:

- Request/approval workflow, principal approval, substitute accepts.
- Matching otomatis, availability penuh, workload, qualification, preference.
- Lesson plan handoff, materials, attachments, class notes, pacing.
- Notifikasi guru/siswa/orang tua.
- Kehadiran oleh pengganti, grading, homework, return checklist.
- Pay, rate, hours, payroll, reimbursement.
- Reports, evaluation, safeguarding incident, audit, retensi.
- External substitute, long-term, co-teaching detail.
- UI/form.

Semua yang belum diputuskan ditandai **`Belum ditetapkan`**.

## 2. Sumber keputusan dan aturan kepatuhan

| Sumber | Dipakai untuk |
| --- | --- |
| `.caches/brainstromings/substitute_teaching/v1.md` | Tipe, trigger, scope, requester, assigner, eligibility, approval, handoff, permission, pay, reports, safeguarding |
| `.caches/brainstromings/scheduling_timetable/implementation-v1.md` | Slot jadwal dan konflik |
| `.caches/brainstromings/teacher_management/implementation-v1.md` | Guru aktif |
| `.caches/brainstromings/leave_management/v1.md` | Alasan cuti `Belum ditetapkan` |
| `go.laravel.com v0.3.0` docs | `models.md`, `schema.md`, `testing.md` |

Keputusan user tidak diubah; default teknis diberi label **DEFAULT TEKNIS**; yang belum diputuskan **`Belum ditetapkan`**.

## 3. Fase

| Fase | Cakupan | Status |
| --- | --- | --- |
| AKSAR-234 | Spesifikasi ini | Dikerjakan |
| AKSAR-235 | Tabel, model, API, permission, policy, test dasar | Menunggu AKSAR-234 |
| AKSAR-236 | Test matrix konflik/isolasi/validasi/status, check proyek | Menunggu AKSAR-235 |
| AKSAR-237 | Review kesiapan, risiko, readback | Menunggu AKSAR-236 |
| Lanjutan | Approval, matching, handoff, attendance, grading, payroll, report, safeguarding, audit, UI | `Belum ditetapkan` |

## 4. Fungsi

| ID | Fungsi | Komponen | Modul |
| --- | --- | --- | --- |
| F1 | Penugasan pengganti | `substitute_assignments` | `scheduling` |
| F2 | Assign | `scheduling.AssignSubstitute` | `scheduling` |
| F3 | Complete/cancel | `CompleteSubstitute`, `CancelSubstitute` | `scheduling` |
| F4 | Daftar | `SubstituteAssignments` | `scheduling` |
| F5 | Permission + policy | `scheduling.substitutes.manage`, `policies.ManageSubstitutes` | `scheduling` |

## 5. Pengguna dan permission

| Pengguna | Dampak |
| --- | --- |
| `school_admin` | Menugaskan pengganti bila role memiliki permission. |
| Guru asli | Mengajukan `Belum ditetapkan`. |
| Guru pengganti | Melihat penugasan sendiri `Belum ditetapkan`. |
| Principal/HR | Sesuai permission; matrix **`Belum ditetapkan`**. |
| Platform admin | Tidak mendapat akses tenant tanpa membership. |

- Permission `scheduling.substitutes.manage` dideklarasikan; seeding **`Belum ditetapkan`**.
- Matrix role **`Belum ditetapkan`**.

## 6. Data dan model

### 6.1 `substitute_assignments`

| Kolom | Tipe | Constraint |
| --- | --- | --- |
| `id` | bigint identity | PK |
| `school_id` | bigint | FK `schools(id)` cascade |
| `schedule_id` | bigint | FK `schedules(id)` cascade |
| `original_teacher_id` | bigint | FK `teachers(id)` cascade |
| `substitute_teacher_id` | bigint | FK `teachers(id)` cascade |
| `date` | date | NOT NULL |
| `reason` | varchar(255) | NOT NULL |
| `status` | varchar(20) | CHECK (`assigned`, `completed`, `cancelled`), DEFAULT `assigned` |
| `created_at`, `updated_at` | timestamp UTC | |

Index:

- `UNIQUE(schedule_id, date)`.
- `substitute_teacher_id, date`.
- `school_id, date`.

- `original_teacher_id` adalah snapshot dari `schedules.teacher_id` saat penugasan dibuat.

### 6.2 Model

`scheduling/models.SubstituteAssignment` dengan enum `SubstituteStatus`.

## 7. API

File: `modules/scheduling/substitutes.go`.

```go
type SubstituteInput struct {
	ScheduleID         int64
	SubstituteTeacherID int64
	Date               date.Date
	Reason             string
}

func AssignSubstitute(ctx context.Context, in SubstituteInput) (*models.SubstituteAssignment, error)
func CompleteSubstitute(ctx context.Context, id int64) (*models.SubstituteAssignment, error)
func CancelSubstitute(ctx context.Context, id int64) error
func SubstituteAssignments(ctx context.Context, on date.Date) ([]models.SubstituteAssignment, error)
```

Aturan:

1. Sekolah dari context.
2. Schedule dan guru pengganti harus sekolah context → `404`.
3. Guru pengganti harus aktif → `422`.
4. Guru pengganti tidak boleh sama dengan guru asli → `422`.
5. `date` wajib.
6. `reason` wajib 1–255.
7. Guru pengganti tidak boleh sudah punya jadwal pada hari + period yang sama → `422`.
8. Slot + tanggal yang sama tidak boleh punya dua penugasan → `422` (unique).
9. `CompleteSubstitute` hanya dari `assigned`; kedua `422`.
10. `CancelSubstitute` hanya dari `assigned`; kedua `422`.
11. `SubstituteAssignments(date)` school-scoped; tanggal kosong = semua, urut tanggal terbaru lalu id.
12. Tidak ada perubahan jadwal asli pada fase ini.

## 8. Policy

File: `policies/school.go`.

```go
func ManageSubstitutes(school *platformmodels.School) auth.Ability[appmodels.User]
```

- Wajib `scheduling.substitutes.manage`.
- Sekolah context sama; default deny.

## 9. Tenant isolation dan keamanan

- Penugasan selalu sekolah context; jadwal dan guru lintas sekolah ditolak.
- Konflik dicek dalam sekolah yang sama.
- Tidak ada data payroll atau catatan siswa pada slice ini.

## 10. Risiko dan mitigasi

| Risiko | Dampak | Mitigasi |
| --- | --- | --- |
| Lintas sekolah | Kebocoran | Context + FK + test |
| Pengganti bentrok | Guru di dua kelas | Cek jadwal + test |
| Pengganti tidak aktif | Data salah | Status check |
| Duplikasi slot | Data ganda | Unique + test |
| Tanpa handoff | Pengganti tidak siap | `Belum ditetapkan` |
| Tanpa approval | Penugasan salah | `Belum ditetapkan` |
| Tanpa pay | Kompensasi tidak jelas | `Belum ditetapkan` |

## 11. Kriteria selesai AKSAR-235

- [ ] Migration `substitute_assignments` berjalan dengan unique slot+tanggal.
- [ ] Assign menyimpan guru asli snapshot + pengganti + tanggal + alasan.
- [ ] Guru pengganti nonaktif `422`.
- [ ] Pengganti sama dengan asli `422`.
- [ ] Konflik jadwal pengganti `422`.
- [ ] Duplikasi slot+tanggal `422`.
- [ ] Relasi sekolah lain `404`.
- [ ] Complete/cancel hanya dari assigned; kedua `422`.
- [ ] Daftar per tanggal ter-scope.
- [ ] Policy allow/deny benar.
- [ ] Semua check proyek lulus.

## 12. Rencana test

### 12.1 Package `scheduling`

File: `modules/scheduling/substitutes_test.go`, package `scheduling_test`.

| Test | Isi |
| --- | --- |
| `TestAssignSubstitute` | Baris + guru asli snapshot |
| `TestAssignRejectsSameTeacher` | `422` |
| `TestAssignRejectsInactiveTeacher` | `422` |
| `TestAssignRejectsConflictingSchedule` | `422` |
| `TestAssignRejectsDuplicateSlot` | `422` |
| `TestAssignRejectsOtherSchoolRelations` | `404` |
| `TestAssignValidates` | Tanggal/alasan |
| `TestCompleteSubstitute` | completed; kedua `422` |
| `TestCancelSubstitute` | cancelled; kedua `422` |
| `TestSubstituteAssignmentsFiltersDate` | Isolasi + filter |
| `TestManageSubstitutesPolicy` | Allow/deny/other school |

### 12.2 Test yang tidak dijalankan

- Request/approval, matching, handoff, notifikasi, attendance, grading, homework, return, pay, report, evaluation, safeguarding, audit, UI.

## 13. Rencana implementasi file

- `modules/scheduling/database/migrations/2026_12_14_003700_scheduling_create_substitute_assignments_table.go`
- `modules/scheduling/database/migrations/migrations.go`
- `modules/scheduling/models/substitute_assignment.go`
- `modules/scheduling/substitutes.go`
- `modules/scheduling/substitutes_test.go`
- `modules/scheduling/module.go` (tabel + permission)
- `policies/school.go`

## 14. Keputusan terbuka

| Item | Status | Pemilik berikutnya |
| --- | --- | --- |
| Request/approval workflow | **`Belum ditetapkan`** | `substitute_teaching` v2 |
| Matching, availability, workload, qualification | **`Belum ditetapkan`** | `substitute_teaching` v2 |
| Lesson plan handoff dan materials | **`Belum ditetapkan`** | `substitute_teaching` v2 |
| Notifikasi | **`Belum ditetapkan`** | `notifications` v2 |
| Attendance, grading, homework, return | **`Belum ditetapkan`** | `substitute_teaching` v2 |
| Pay, rate, payroll | **`Belum ditetapkan`** | `payroll` |
| Reports dan evaluation | **`Belum ditetapkan`** | `reporting_analytics` |
| Safeguarding incident | **`Belum ditetapkan`** | `security_compliance` |
| Audit dan retensi | **`Belum ditetapkan`** | `audit_logs` + `data_privacy` |
| UI/form | **`Belum ditetapkan`** | portal terkait |
