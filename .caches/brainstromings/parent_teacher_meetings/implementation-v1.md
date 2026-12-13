---
title: "Parent-Teacher Meetings Implementation"
feature: "parent_teacher_meetings"
slug: "parent_teacher_meetings"
version: "v1"
status: "draft"
created_at: "2026-12-14T17:00:00Z"
updated_at: "2026-12-14T17:00:00Z"
document_type: "implementation_specification"
project: "aksara-schools"
product: "SaaS School Management System"
tenant_model: "school"
architecture: "shared_database_multi_tenant"
scope: "full_feature"
language: "id"
audience: [school_admin, teacher, parent, student, registrar, developer]
priority: "high"
owner: "user"
requested_by: "user"
source: "user_brainstorming_request"
related_features: [calendar, messaging, notifications, report_cards, student_discipline, counseling]
dependencies: [guardian_management, teacher_assignments, calendar, notifications]
tags: [meetings, appointments, parent-teacher, follow-up]
supersedes: null
superseded_by: null
change_summary: "Spesifikasi implementasi pertama parent_teacher_meetings: slot pertemuan per guru, pemesanan oleh orang tua untuk siswa, agenda, catatan, pembatalan, penyelesaian, permission view/manage, kriteria, dan rencana test backend untuk AKSAR-319 sampai AKSAR-322. Reminder, virtual link, attachment, dan confidentiality bertingkat ditunda."
versioning_policy: "Do not overwrite; create v2/v3 for changes."
---

# Parent-Teacher Meetings Implementation Specification v1

## 1. Ringkasan

Tujuan fase ini (backend saja, tanpa halaman baru):

1. Tabel `parent_teacher_meetings` di modul `communication` (slot + pemesanan dalam satu baris).
2. Slot per guru dengan waktu mulai/selesai, lokasi, dan cek overlap.
3. Pemesanan oleh orang tua/admin untuk satu siswa dengan agenda.
4. Pembatalan dan penyelesaian dengan catatan.
5. API buat slot, daftar slot per guru, pesan, batal, selesai.
6. Permission `communication.meetings.view`/`manage` + policy.
7. Test validasi, overlap, pemesanan, isolasi, status, dan policy.

Fase ini sengaja **tidak** membangun:

- Mode penjadwalan lain, booking window, kapasitas, waitlist.
- Konflik jadwal kelas/guru/ruang, availability, calendar sync.
- Peserta ganda, invitation accept/decline, tipe wali.
- Reminder, notifikasi, cancellation policy.
- Virtual meeting link/recording/transcript.
- Attachment, template agenda, shared summary.
- Confidentiality bertingkat dan safeguarding.
- Follow-up task/outcome/deadline/owner.
- No-show history, reschedule, laporan, ekspor.
- Audit dan UI.

Semua yang belum diputuskan ditandai **`Belum ditetapkan`**.

## 2. Sumber keputusan

| Sumber | Dipakai untuk |
| --- | --- |
| `.caches/brainstromings/parent_teacher_meetings/v1.md` | Tipe, scheduling mode, peserta, agenda/notes/follow-up, reliability, virtual, attachment, reports, permission |
| `.caches/brainstromings/guardian_management/implementation-v1.md` | Wali |
| `.caches/brainstromings/teacher_management/implementation-v1.md` | Guru |
| `.caches/brainstromings/student_management/implementation-v1.md` | Siswa |
| `go.laravel.com v0.3.0` docs | `models.md`, `schema.md`, `testing.md` |

Keputusan user tidak diubah; default teknis diberi label **DEFAULT TEKNIS**; yang belum diputuskan **`Belum ditetapkan`**.

## 3. Fase

| Fase | Cakupan | Status |
| --- | --- | --- |
| AKSAR-319 | Spesifikasi ini | Dikerjakan |
| AKSAR-320 | Tabel, model, API, permission, policy, test dasar | Menunggu AKSAR-319 |
| AKSAR-321 | Test matrix overlap/booking/isolasi/status, check proyek | Menunggu AKSAR-320 |
| AKSAR-322 | Review kesiapan, risiko, readback | Menunggu AKSAR-321 |
| Lanjutan | Reminder, konflik, virtual, attachment, confidentiality, follow-up, laporan, audit, UI | `Belum ditetapkan` |

## 4. Fungsi

| ID | Fungsi | Komponen | Modul |
| --- | --- | --- | --- |
| F1 | Slot pertemuan | `parent_teacher_meetings` | `communication` |
| F2 | Buat slot | `CreateMeetingSlot` | `communication` |
| F3 | Daftar slot | `MeetingSlots` | `communication` |
| F4 | Pemesanan | `BookMeeting` | `communication` |
| F5 | Batal/selesai | `CancelMeeting`, `CompleteMeeting` | `communication` |
| F6 | Permission + policy | `ViewMeetings`/`ManageMeetings` | `communication` |

## 5. Pengguna dan permission

| Pengguna | Dampak |
| --- | --- |
| `school_admin` | Membuat slot dan memesan bila role memiliki permission. |
| Homeroom/registrar | Sesuai permission; matrix **`Belum ditetapkan`**. |
| Guru | Melihat slot sendiri `Belum ditetapkan`. |
| Orang tua | Memesan `Belum ditetapkan`; permission per anak belum ada. |
| Siswa | `Belum ditetapkan`. |
| Platform admin | Tidak mendapat akses tenant tanpa membership. |

Permission `communication.meetings.view`/`manage` dideklarasikan; seeding **`Belum ditetapkan`**; matrix **`Belum ditetapkan`**.

## 6. Data dan model

### 6.1 `parent_teacher_meetings`

| Kolom | Tipe | Constraint |
| --- | --- | --- |
| `id` | bigint identity | PK |
| `school_id` | bigint | FK cascade |
| `teacher_id` | bigint | FK `teachers(id)` cascade |
| `student_id` | bigint | NULLABLE FK `students(id)` null on delete |
| `booked_by` | bigint | NULLABLE FK `users(id)` null on delete |
| `starts_at` | timestamp UTC | NOT NULL |
| `ends_at` | timestamp UTC | NOT NULL |
| `location` | varchar(255) | NULLABLE |
| `agenda` | text | NULLABLE |
| `notes` | text | NULLABLE |
| `status` | varchar(20) | CHECK (`available`, `booked`, `completed`, `cancelled`), DEFAULT `available` |
| `booked_at` | timestamp UTC | NULLABLE |
| `completed_at` | timestamp UTC | NULLABLE |
| `created_at`, `updated_at` | timestamp UTC | |

Index: `school_id, teacher_id, starts_at`, `UNIQUE(teacher_id, starts_at)`.

**DEFAULT TEKNIS:** satu baris mewakili slot dan pemesanannya; peserta lain (orang tua/wali) hanya `booked_by`.

### 6.2 Model

`communication/models.ParentTeacherMeeting` dengan enum `MeetingStatus`, relasi `Teacher`, `Student`, `BookedByUser`.

## 7. API

File: `modules/communication/meetings.go`.

```go
type MeetingSlotInput struct {
	TeacherID int64
	StartsAt  time.Time
	EndsAt    time.Time
	Location  string
}

type MeetingBookingInput struct {
	StudentID int64
	BookedBy  *int64
	Agenda    string
}

func CreateMeetingSlot(ctx context.Context, in MeetingSlotInput) (*models.ParentTeacherMeeting, error)
func MeetingSlots(ctx context.Context, teacherID int64) ([]models.ParentTeacherMeeting, error)
func BookMeeting(ctx context.Context, slotID int64, in MeetingBookingInput) (*models.ParentTeacherMeeting, error)
func CancelMeeting(ctx context.Context, slotID int64) (*models.ParentTeacherMeeting, error)
func CompleteMeeting(ctx context.Context, slotID int64, notes string) (*models.ParentTeacherMeeting, error)
```

Aturan:

1. Sekolah dari context; semua baris school-scoped.
2. Guru harus sekolah context dan aktif → `404`/`422`.
3. Slot: waktu wajib, selesai setelah mulai → `422`; lokasi maks 255; overlap slot guru lain pada rentang yang sama ditolak → `422`; `starts_at` unik per guru.
4. Daftar slot per guru urut mulai.
5. Book: slot sekolah context → `404`; harus `available` → `422`; siswa sekolah context → `404`; agenda maks 5000; mengisi siswa, pemesan, waktu, status `booked`.
6. Cancel: hanya `booked`; status `cancelled`; kedua `422`.
7. Complete: hanya `booked`; catatan maks 5000; status `completed` + waktu; kedua `422`.

## 8. Policy

File: `policies/school.go`.

```go
func ViewMeetings(school *platformmodels.School) auth.Ability[appmodels.User]
func ManageMeetings(school *platformmodels.School) auth.Ability[appmodels.User]
```

- View wajib `communication.meetings.view`; manage wajib `communication.meetings.manage`.
- Sekolah context sama; default deny.

## 9. Tenant isolation dan keamanan

- Slot dan pemesanan selalu sekolah context.
- Guru/siswa lintas sekolah ditolak.
- Catatan pertemuan sensitif: akses school-scoped + permission; confidentiality bertingkat `Belum ditetapkan`.

## 10. Risiko dan mitigasi

| Risiko | Dampak | Mitigasi |
| --- | --- | --- |
| Lintas sekolah | Kebocoran catatan | Context + FK + test |
| Slot bentrok | Guru dobel | Cek overlap + unique + test |
| Slot dipesan ganda | Data ganda | Status check + unique |
| Guru nonaktif | Data salah | Status check |
| Catatan sensitif bocor | Privasi | Permission; sharing bertingkat ditunda |
| Tanpa reminder | Orang tua lupa | `Belum ditetapkan` |

## 11. Kriteria selesai AKSAR-320

- [ ] Migration berjalan dengan unique guru+waktu.
- [ ] Slot dibuat; overlap `422`; waktu invalid `422`.
- [ ] Guru nonaktif `422`; sekolah lain `404`.
- [ ] Book mengisi siswa/agenda/waktu/status.
- [ ] Book slot tidak tersedia `422`; siswa sekolah lain `404`.
- [ ] Cancel dan complete hanya dari booked; kedua `422`.
- [ ] Daftar slot per guru ter-scope.
- [ ] Policy view/manage allow/deny benar.
- [ ] Semua check proyek lulus.

## 12. Rencana test

### 12.1 Package `communication`

File: `modules/communication/meetings_test.go`, package `communication_test`.

| Test | Isi |
| --- | --- |
| `TestCreateMeetingSlot` | Tersimpan + daftar |
| `TestSlotValidates` | Waktu/lokasi |
| `TestSlotRejectsOverlap` | `422` |
| `TestSlotRejectsInactiveTeacher` | `422` |
| `TestSlotTeacherIsSchoolScoped` | `404` |
| `TestBookMeeting` | Siswa/agenda/status |
| `TestBookUnavailableSlot` | `422` |
| `TestBookStudentIsSchoolScoped` | `404` |
| `TestCancelMeeting` | Cancelled; kedua `422` |
| `TestCompleteMeeting` | Completed + notes; kedua `422` |
| `TestBookValidatesAgenda` | `422` |
| `TestViewMeetingsPolicy` | Allow/deny |
| `TestManageMeetingsPolicy` | Allow/deny |

### 12.2 Test yang tidak dijalankan

- Mode penjadwalan lain, konflik jadwal, peserta ganda, invitation, reminder, virtual, attachment, confidentiality, follow-up, no-show, laporan, audit, UI.

## 13. Rencana implementasi file

- `modules/communication/database/migrations/2026_12_14_005400_communication_create_parent_teacher_meetings_table.go`
- `modules/communication/database/migrations/migrations.go`
- `modules/communication/models/parent_teacher_meeting.go`
- `modules/communication/meetings.go`
- `modules/communication/meetings_test.go`
- `modules/communication/module.go` (tabel + permission)
- `policies/school.go`

## 14. Keputusan terbuka

| Item | Status | Pemilik berikutnya |
| --- | --- | --- |
| Tipe pertemuan final | **`Belum ditetapkan`** | `parent_teacher_meetings` v2 |
| Mode penjadwalan dan booking window | **`Belum ditetapkan`** | `parent_teacher_meetings` v2 |
| Peserta dan tipe wali | **`Belum ditetapkan`** | `guardian_management` |
| Konflik jadwal dan ruang | **`Belum ditetapkan`** | `scheduling_timetable` |
| Reminder dan notifikasi | **`Belum ditetapkan`** | `notifications` v2 |
| Virtual meeting, recording, transcript | **`Belum ditetapkan`** | `parent_teacher_meetings` v2 |
| Attachment dan template agenda | **`Belum ditetapkan`** | `file_documents` |
| Confidentiality dan safeguarding | **`Belum ditetapkan`** | `data_privacy` |
| Follow-up dan outcome | **`Belum ditetapkan`** | `parent_teacher_meetings` v2 |
| Laporan dan ekspor | **`Belum ditetapkan`** | `reporting_analytics` |
| Audit dan retensi | **`Belum ditetapkan`** | `audit_logs` + `data_privacy` |
| UI/form | **`Belum ditetapkan`** | portal terkait |
