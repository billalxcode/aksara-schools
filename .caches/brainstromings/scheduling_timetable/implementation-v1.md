---
title: "Scheduling & Timetable Implementation"
feature: "scheduling_timetable"
slug: "scheduling_timetable"
version: "v1"
status: "draft"
created_at: "2026-12-13T23:00:00Z"
updated_at: "2026-12-13T23:00:00Z"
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
  - student
  - parent
  - registrar
  - staff
  - developer
priority: "high"
owner: "user"
requested_by: "user"
source: "user_brainstorming_request"
related_features:
  - teacher_assignments
  - classes_sections
  - school_structure
  - substitute_teaching
  - calendar
  - exams_assessments
dependencies:
  - teacher_assignments
  - classes_sections
  - school_structure
  - academic_year_terms
tags:
  - schedule
  - timetable
  - periods
  - conflicts
  - rooms
supersedes: null
superseded_by: null
change_summary: "Spesifikasi implementasi pertama scheduling_timetable: period waktu per sekolah, entri jadwal kelas+mapel+guru+hari+period, cek konflik kelas/guru, daftar/hapus, permission + policy, kriteria, dan rencana test backend untuk AKSAR-229 sampai AKSAR-232. Ruang, versi, publish, dan exception ditunda."
versioning_policy: "Do not overwrite; create v2/v3 for changes."
---

# Scheduling & Timetable Implementation Specification v1

## 1. Ringkasan

Tujuan fase ini (backend saja, tanpa halaman baru):

1. Tabel `timetable_periods` dan `schedules` per sekolah.
2. Period waktu (menit) dengan urutan unik.
3. Entri jadwal kelas + mapel + guru + hari + period.
4. Cek konflik kelas dan guru pada slot yang sama.
5. API `CreatePeriod`, `Periods`, `CreateSchedule`, `Schedules`, `DeleteSchedule`.
6. Permission `scheduling.timetable.manage` + policy.
7. Test period, jadwal, konflik, isolasi, guru nonaktif, semester, hapus, dan policy.

Fase ini sengaja **tidak** membangun:

- Room assignment dan konflik ruang.
- Availability, leave, holiday, workload, preference, double period, no consecutive.
- Status draft/published/locked, versi jadwal, approval perubahan, audit.
- Exception per tanggal (libur, batal, reschedule, ruang/guru pengganti, event, exam, short day).
- Generate otomatis, import, copy template antar kelas.
- Exam/event schedule integration.
- Substitute teaching dan leave integration.
- Print/share, calendar sync, permission per class/teacher/room.
- UI/form.

Semua yang belum diputuskan ditandai **`Belum ditetapkan`**.

## 2. Sumber keputusan dan aturan kepatuhan

| Sumber | Dipakai untuk |
| --- | --- |
| `.caches/brainstromings/scheduling_timetable/v1.md` | Days/periods, cycle, constraints, rooms, changes, publishing, effective period, scope |
| `.caches/brainstromings/teacher_assignments/implementation-v1.md` | Guru dan penugasan |
| `.caches/brainstromings/classes_sections/implementation-v1.md` | Kelas |
| `.caches/brainstromings/subjects_courses/implementation-v1.md` | Mapel |
| `.caches/brainstromings/academic_year_terms/implementation-v1.md` | Tahun dan semester |
| `go.laravel.com v0.3.0` docs | `models.md`, `schema.md`, `testing.md` |

Keputusan user tidak diubah; default teknis diberi label **DEFAULT TEKNIS**; yang belum diputuskan **`Belum ditetapkan`**.

## 3. Fase

| Fase | Cakupan | Status |
| --- | --- | --- |
| AKSAR-229 | Spesifikasi ini | Dikerjakan |
| AKSAR-230 | Tabel, model, API, permission, policy, test dasar | Menunggu AKSAR-229 |
| AKSAR-231 | Test matrix period/konflik/isolasi/validasi, check proyek | Menunggu AKSAR-230 |
| AKSAR-232 | Review kesiapan, risiko, readback | Menunggu AKSAR-231 |
| Lanjutan | Room, publish/version/approval, exception, auto-generate, exam/event, substitute, sync, permission per scope, UI | `Belum ditetapkan` |

## 4. Fungsi

| ID | Fungsi | Komponen | Modul |
| --- | --- | --- | --- |
| F1 | Period waktu | `timetable_periods` | `academics` |
| F2 | Entri jadwal | `schedules` | `academics` |
| F3 | Buat period | `scheduling.CreatePeriod` | `academics` |
| F4 | Buat jadwal | `scheduling.CreateSchedule` | `academics` |
| F5 | Daftar jadwal | `scheduling.Schedules` | `academics` |
| F6 | Hapus jadwal | `scheduling.DeleteSchedule` | `academics` |
| F7 | Permission + policy | `scheduling.timetable.manage`, `policies.ManageTimetable` | `academics` |

## 5. Pengguna dan permission

| Pengguna | Dampak |
| --- | --- |
| `school_admin` | Mengatur period dan jadwal bila role memiliki permission. |
| Registrar | Sesuai permission; matrix **`Belum ditetapkan`**. |
| Guru | Melihat jadwal sendiri `Belum ditetapkan`. |
| Siswa/orang tua | Melihat jadwal `Belum ditetapkan`. |
| Platform admin | Tidak mendapat akses tenant tanpa membership. |

- Permission `scheduling.timetable.manage` dideklarasikan; seeding **`Belum ditetapkan`**.
- Matrix role **`Belum ditetapkan`**.

## 6. Data dan model

### 6.1 `timetable_periods`

| Kolom | Tipe | Constraint |
| --- | --- | --- |
| `id` | bigint identity | PK |
| `school_id` | bigint | FK `schools(id)` cascade |
| `name` | varchar(50) | NOT NULL |
| `sequence` | integer | NOT NULL |
| `starts_at_minute` | integer | CHECK 0–1439 |
| `ends_at_minute` | integer | CHECK 0–1439 |
| `is_break` | boolean | NOT NULL DEFAULT false |
| `created_at`, `updated_at` | timestamp UTC | |

Index: `UNIQUE(school_id, sequence)`.

**DEFAULT TEKNIS:** waktu disimpan menit dari tengah malam agar tidak bergantung tipe `time`; `ends_at_minute` harus lebih besar dari `starts_at_minute`.

### 6.2 `schedules`

| Kolom | Tipe | Constraint |
| --- | --- | --- |
| `id` | bigint identity | PK |
| `school_id` | bigint | FK cascade |
| `academic_year_id` | bigint | FK `academic_years(id)` cascade |
| `term_id` | bigint | NULLABLE FK `terms(id)` null on delete |
| `class_id` | bigint | FK `classes(id)` cascade |
| `subject_id` | bigint | FK `subjects(id)` cascade |
| `teacher_id` | bigint | FK `teachers(id)` cascade |
| `period_id` | bigint | FK `timetable_periods(id)` cascade |
| `day_of_week` | integer | CHECK 1–7 |
| `created_at`, `updated_at` | timestamp UTC | |

Index:

- `UNIQUE(class_id, day_of_week, period_id)`.
- `UNIQUE(teacher_id, day_of_week, period_id)`.
- `school_id, class_id`, `school_id, teacher_id`, `period_id`.

### 6.3 Model

- `scheduling/models/TimetablePeriod`
- `scheduling/models/Schedule` dengan relasi `Class`, `Subject`, `Teacher`, `Period`, `AcademicYear`, `Term`.

## 7. API

File: `modules/scheduling/timetable.go`.

```go
type PeriodInput struct {
	Name          string
	Sequence      int
	StartsAtMinute int
	EndsAtMinute   int
	IsBreak        bool
}

type ScheduleInput struct {
	ClassID   int64
	SubjectID int64
	TeacherID int64
	PeriodID  int64
	DayOfWeek int
	TermID    *int64
}

func CreatePeriod(ctx context.Context, in PeriodInput) (*models.TimetablePeriod, error)
func Periods(ctx context.Context) ([]models.TimetablePeriod, error)
func CreateSchedule(ctx context.Context, in ScheduleInput) (*models.Schedule, error)
func Schedules(ctx context.Context, classID int64) ([]models.Schedule, error)
func DeleteSchedule(ctx context.Context, id int64) error
```

Aturan:

1. Sekolah dari context.
2. Period: nama 1–50; sequence ≥ 1; menit 0–1439 dan end > start; sequence unik → `422`.
3. Jadwal: kelas, mapel, guru, period harus sekolah context → `404`.
4. Guru harus aktif → `422`.
5. Tahun ajaran dari kelas; semester bila ada harus milik tahun itu → `422`.
6. `day_of_week` 1–7 (**DEFAULT TEKNIS:** 1 = Senin; workweek final `Belum ditetapkan`).
7. Konflik slot kelas → `422`; konflik slot guru → `422`.
8. `Schedules(classID)` school-scoped, urut hari lalu period ID.
9. `DeleteSchedule` school-scoped → `404`.
10. Room, availability, holiday, leave, workload tidak dicek pada fase ini.

## 8. Policy

File: `policies/school.go`.

```go
func ManageTimetable(school *platformmodels.School) auth.Ability[appmodels.User]
```

- Wajib `scheduling.timetable.manage`.
- Sekolah context sama; default deny.

## 9. Tenant isolation dan keamanan

- Period dan jadwal selalu sekolah context.
- Relasi lintas sekolah ditolak.
- Konflik dicek dalam sekolah yang sama.
- Tidak ada data siswa pada slice ini.

## 10. Risiko dan mitigasi

| Risiko | Dampak | Mitigasi |
| --- | --- | --- |
| Lintas sekolah | Kebocoran jadwal | Context + FK + test |
| Bentrok kelas/guru | Jadwal tidak mungkin | Unique + pre-check + test |
| Race konflik | Bentrok lolos | Unique database |
| Guru nonaktif | Jadwal salah | Status check |
| Semester beda tahun | Laporan salah | Validasi tahun |
| Room belum ada | Bentrok ruang | `Belum ditetapkan` |
| Tanpa versi/publish | Perubahan tidak terkontrol | Fase berikutnya |

## 11. Kriteria selesai AKSAR-230

- [ ] Migration dua tabel berjalan dengan unique.
- [ ] Period dibuat dan divalidasi.
- [ ] Jadwal dibuat dengan tahun dari kelas.
- [ ] Konflik kelas dan guru `422`.
- [ ] Guru nonaktif `422`.
- [ ] Semester beda tahun `422`.
- [ ] Relasi sekolah lain `404`.
- [ ] Hari invalid `422`.
- [ ] Daftar per kelas dan hapus school-scoped.
- [ ] Policy allow/deny benar.
- [ ] Semua check proyek lulus.

## 12. Rencana test

### 12.1 Package `academics`

File: `modules/scheduling/timetable_test.go`, package `scheduling_test`.

| Test | Isi |
| --- | --- |
| `TestCreatePeriod` | Tersimpan + daftar urut |
| `TestPeriodValidates` | Nama, sequence, menit |
| `TestPeriodSequenceUnique` | `422` |
| `TestCreateSchedule` | Entri + tahun dari kelas |
| `TestScheduleRejectsInactiveTeacher` | `422` |
| `TestScheduleRejectsOtherSchoolRelations` | Kelas/mapel/guru/period `404` |
| `TestScheduleRejectsTermFromAnotherYear` | `422` |
| `TestScheduleRejectsClassConflict` | `422` |
| `TestScheduleRejectsTeacherConflict` | `422` |
| `TestScheduleAllowsSameTeacherOtherDay` | Sukses |
| `TestScheduleValidatesDay` | `422` |
| `TestSchedulesFiltersClass` | Isolasi + urutan |
| `TestDeleteSchedule` | Hilang; sekolah lain `404` |
| `TestManageTimetablePolicy` | Allow/deny/other school |

### 12.2 Test yang tidak dijalankan

- Room, availability, leave, holiday, workload, preference, double period, publish/version/approval, exception, auto-generate, exam/event, substitute, print/share, sync, permission per scope, UI.

## 13. Rencana implementasi file

- `modules/scheduling/database/migrations/2026_12_13_003600_scheduling_create_timetable_periods_table.go`
- `modules/scheduling/database/migrations/2026_12_13_003610_scheduling_create_schedules_table.go`
- `modules/scheduling/database/migrations/migrations.go`
- `modules/academics/models/timetable_period.go`
- `modules/academics/models/schedule.go`
- `modules/scheduling/timetable.go`
- `modules/scheduling/timetable_test.go`
- `modules/scheduling/module.go` (tabel + permission)
- `policies/school.go`

## 14. Keputusan terbuka

| Item | Status | Pemilik berikutnya |
| --- | --- | --- |
| Workdays, period, break, bell final | **`Belum ditetapkan`** | `scheduling_timetable` v2 |
| Cycle (weekly/rotating/block) | **`Belum ditetapkan`** | `scheduling_timetable` v2 |
| Constraint enforcement dan approval | **`Belum ditetapkan`** | `scheduling_timetable` v2 |
| Room assignment dan konflik ruang | **`Belum ditetapkan`** | `school_facilities` |
| Versi, publish, lock, archive | **`Belum ditetapkan`** | `scheduling_timetable` v2 |
| Exception per tanggal | **`Belum ditetapkan`** | `scheduling_timetable` v2 |
| Auto-generate dan import | **`Belum ditetapkan`** | `scheduling_timetable` v2 |
| Exam/event schedule | **`Belum ditetapkan`** | `exams_assessments` |
| Substitute dan leave | **`Belum ditetapkan`** | `substitute_teaching` |
| Print/share/calendar sync | **`Belum ditetapkan`** | `scheduling_timetable` v2 |
| Permission per class/teacher/room | **`Belum ditetapkan`** | `roles_permissions` v2 |
| UI/form | **`Belum ditetapkan`** | portal terkait |
