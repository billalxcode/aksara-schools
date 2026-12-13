---
title: "Events Implementation"
feature: "events"
slug: "events"
version: "v1"
status: "draft"
created_at: "2026-12-14T16:00:00Z"
updated_at: "2026-12-14T16:00:00Z"
document_type: "implementation_specification"
project: "aksara-schools"
product: "SaaS School Management System"
tenant_model: "school"
architecture: "shared_database_multi_tenant"
scope: "full_feature"
language: "id"
audience: [school_admin, teacher, staff, student, parent, community, developer]
priority: "high"
owner: "user"
requested_by: "user"
source: "user_brainstorming_request"
related_features: [calendar, announcements, extracurricular, student_fees_invoices, payments, file_documents]
dependencies: [calendar, roles_permissions, notifications, file_documents]
tags: [events, registration, tickets, check-in]
supersedes: null
superseded_by: null
change_summary: "Spesifikasi implementasi pertama events: event sekolah dengan status draft/published, registrasi peserta internal (siswa/guru/staff) dengan kapasitas dan status registered/attended/cancelled, permission view/manage, kriteria, dan rencana test backend untuk AKSAR-314 sampai AKSAR-317. Tiket, pembayaran, check-in QR, sesi, sertifikat, dan feedback ditunda."
versioning_policy: "Do not overwrite; create v2/v3 for changes."
---

# Events Implementation Specification v1

## 1. Ringkasan

Tujuan fase ini (backend saja, tanpa halaman baru):

1. Tabel `school_events` dan `event_registrations` di modul `communication`.
2. Event dengan judul, deskripsi, waktu mulai/selesai, lokasi, publikasi, kapasitas, status.
3. Registrasi peserta internal (tepat satu siswa/guru/staff) dengan jumlah tiket.
4. Cek kapasitas, duplikasi, pembatalan, dan penandaan hadir.
5. Permission `communication.events.view`/`manage` + policy.
6. Test validasi, publish, registrasi, kapasitas, isolasi, status, dan policy.

Fase ini sengaja **tidak** membangun:

- Tiket berbayar, tipe tiket, diskon, pembayaran, receipt, refund, donasi/sponsor.
- Form registrasi publik, guest/family/sibling, dietary, accessibility, pickup.
- Waitlist dan promosi otomatis.
- Sesi/agenda/speaker/sponsor/vendor, konflik jadwal, reservasi ruang, virtual link, recurrence/exception.
- Check-in QR, check-out, sertifikat, media, feedback.
- Reminder, notifikasi, kalender sync.
- Laporan, ekspor, PDF.
- Visibilitas per role/child/guardian, safeguarding.
- Audit, retensi, dan UI.

Semua yang belum diputuskan ditandai **`Belum ditetapkan`**.

## 2. Sumber keputusan

| Sumber | Dipakai untuk |
| --- | --- |
| `.caches/brainstromings/events/v1.md` | Tipe event, registrasi, audience, tiket/pembayaran, jadwal/venue/program, check-in, komunikasi/feedback/laporan/permission/dokumen, scope |
| `.caches/brainstromings/calendar/implementation-v1.md` | Pola event kalender |
| `.caches/brainstromings/student_management/implementation-v1.md` | Peserta siswa |
| `.caches/brainstromings/teacher_management/implementation-v1.md` | Peserta guru |
| `.caches/brainstromings/staff_management/implementation-v1.md` | Peserta staff |
| `go.laravel.com v0.3.0` docs | `models.md`, `schema.md`, `testing.md` |

Keputusan user tidak diubah; default teknis diberi label **DEFAULT TEKNIS**; yang belum diputuskan **`Belum ditetapkan`**.

## 3. Fase

| Fase | Cakupan | Status |
| --- | --- | --- |
| AKSAR-314 | Spesifikasi ini | Dikerjakan |
| AKSAR-315 | Tabel, model, API, permission, policy, test dasar | Menunggu AKSAR-314 |
| AKSAR-316 | Test matrix validasi/kapasitas/isolasi/status, check proyek | Menunggu AKSAR-315 |
| AKSAR-317 | Review kesiapan, risiko, readback | Menunggu AKSAR-316 |
| Lanjutan | Tiket/pembayaran, waitlist, sesi/agenda, check-in QR, sertifikat, feedback, laporan, audit, UI | `Belum ditetapkan` |

## 4. Fungsi

| ID | Fungsi | Komponen | Modul |
| --- | --- | --- | --- |
| F1 | Event | `school_events` | `communication` |
| F2 | Registrasi | `event_registrations` | `communication` |
| F3 | Buat/publish event | `CreateEvent`, `PublishEvent` | `communication` |
| F4 | Registrasi | `RegisterEvent` | `communication` |
| F5 | Batal/hadir | `CancelRegistration`, `MarkAttended` | `communication` |
| F6 | Daftar | `Events`, `EventRegistrations` | `communication` |
| F7 | Permission + policy | `ViewEvents`/`ManageEvents` | `communication` |

## 5. Pengguna dan permission

| Pengguna | Dampak |
| --- | --- |
| `school_admin` | Mengelola event bila role memiliki permission. |
| Guru/staff | Sesuai permission; matrix **`Belum ditetapkan`**. |
| Siswa/orang tua | Melihat/mendaftar `Belum ditetapkan`. |
| Komunitas/eksternal | `Belum ditetapkan`. |
| Platform admin | Tidak mendapat akses tenant tanpa membership. |

Permission `communication.events.view`/`manage` dideklarasikan; seeding **`Belum ditetapkan`**; matrix **`Belum ditetapkan`**.

## 6. Data dan model

### 6.1 `school_events`

| Kolom | Tipe | Constraint |
| --- | --- | --- |
| `id` | bigint identity | PK |
| `school_id` | bigint | FK cascade |
| `title` | varchar(150) | NOT NULL |
| `description` | text | NULLABLE |
| `starts_at` | timestamp UTC | NOT NULL |
| `ends_at` | timestamp UTC | NOT NULL |
| `location` | varchar(255) | NULLABLE |
| `is_public` | boolean | NOT NULL DEFAULT false |
| `capacity` | integer | NULLABLE |
| `status` | varchar(20) | CHECK (`draft`, `published`, `cancelled`, `archived`), DEFAULT `draft` |
| `created_by` | bigint | NULLABLE FK `users(id)` null on delete |
| `created_at`, `updated_at` | timestamp UTC | |

Index: `school_id, starts_at`, `school_id, status`.

### 6.2 `event_registrations`

| Kolom | Tipe | Constraint |
| --- | --- | --- |
| `id` | bigint identity | PK |
| `school_id` | bigint | FK cascade |
| `event_id` | bigint | FK cascade |
| `student_id` | bigint | NULLABLE FK `students(id)` cascade |
| `teacher_id` | bigint | NULLABLE FK `teachers(id)` cascade |
| `staff_id` | bigint | NULLABLE FK `staff(id)` cascade |
| `ticket_count` | integer | NOT NULL DEFAULT 1 |
| `status` | varchar(20) | CHECK (`registered`, `waitlisted`, `attended`, `cancelled`), DEFAULT `registered` |
| `registered_at` | timestamp UTC | NOT NULL |
| `created_at`, `updated_at` | timestamp UTC | |

Index: CHECK tepat satu peserta, `event_id, status`, index per peserta.

**DEFAULT TEKNIS:** satu baris per peserta per event untuk status aktif dicek aplikasi; tidak ada tiket terpisah.

### 6.3 Model

`communication/models.SchoolEvent` dengan enum `EventStatus`, relasi `Registrations`.
`communication/models.EventRegistration` dengan enum `RegistrationStatus`, relasi `Event`, `Student`, `Teacher`, `Staff`.

## 7. API

File: `modules/communication/events.go`.

```go
type EventInput struct {
	Title       string
	Description string
	StartsAt    time.Time
	EndsAt      time.Time
	Location    string
	IsPublic    bool
	Capacity    *int
	CreatedBy   *int64
}

type AttendeeInput struct {
	StudentID *int64
	TeacherID *int64
	StaffID   *int64
}

func CreateEvent(ctx context.Context, in EventInput) (*models.SchoolEvent, error)
func PublishEvent(ctx context.Context, id int64) (*models.SchoolEvent, error)
func Events(ctx context.Context) ([]models.SchoolEvent, error)
func RegisterEvent(ctx context.Context, eventID int64, attendee AttendeeInput, ticketCount int) (*models.EventRegistration, error)
func CancelRegistration(ctx context.Context, id int64) (*models.EventRegistration, error)
func MarkAttended(ctx context.Context, id int64) (*models.EventRegistration, error)
func EventRegistrations(ctx context.Context, eventID int64) ([]models.EventRegistration, error)
```

Aturan:

1. Sekolah dari context; semua baris school-scoped.
2. Event: judul 1–150; deskripsi maks 5000; waktu wajib dan selesai setelah mulai → `422`; lokasi maks 255; kapasitas bila ada 1–10000; status awal `draft`.
3. `PublishEvent`: hanya draft → published; kedua `422`.
4. Registrasi: event school-scoped dan **published** → `422` bila tidak; tepat satu peserta dan peserta school-scoped → `404`/`422`; `ticket_count` 1–10; kapasitas: jumlah tiket registrasi aktif (`registered`/`attended`) + tiket baru tidak boleh melebihi kapasitas → `422` (waitlist `Belum ditetapkan`); peserta tidak boleh punya registrasi aktif pada event yang sama → `422`; `registered_at` sekarang.
5. `CancelRegistration`: hanya `registered` → `422`; status `cancelled`.
6. `MarkAttended`: hanya `registered` → `422`; status `attended`.
7. `Events`: school-scoped, urut waktu mulai terbaru.
8. `EventRegistrations`: event school-scoped, urut id.

## 8. Policy

File: `policies/school.go`.

```go
func ViewEvents(school *platformmodels.School) auth.Ability[appmodels.User]
func ManageEvents(school *platformmodels.School) auth.Ability[appmodels.User]
```

- View wajib `communication.events.view`; manage wajib `communication.events.manage`.
- Sekolah context sama; default deny.

## 9. Tenant isolation dan keamanan

- Event dan registrasi selalu sekolah context.
- Peserta lintas sekolah ditolak.
- Data registrasi (keluarga, dietary, medis) belum ada.
- Publik/internal hanya flag; akses publik sebenarnya `Belum ditetapkan`.

## 10. Risiko dan mitigasi

| Risiko | Dampak | Mitigasi |
| --- | --- | --- |
| Lintas sekolah | Kebocoran peserta | Context + FK + test |
| Over-capacity | Event penuh | Cek jumlah tiket + test |
| Registrasi ganda | Data ganda | Cek aktif + test |
| Peserta ganda | Data ambigu | CHECK + validasi |
| Event draft dibuka | Kebocoran | Status check |
| Tanpa pembayaran | Tiket berbayar | `Belum ditetapkan` |
| Tanpa check-in | Kehadiran tidak akurat | `Belum ditetapkan` |

## 11. Kriteria selesai AKSAR-315

- [ ] Migration dua tabel berjalan.
- [ ] Event dibuat dengan validasi dan draft.
- [ ] Publish bekerja; kedua `422`.
- [ ] Registrasi hanya event published dan peserta tervalidasi.
- [ ] Kapasitas penuh `422`.
- [ ] Registrasi aktif ganda `422`.
- [ ] Cancel/attended status terbatas; kedua `422`.
- [ ] Daftar event/registrasi ter-scope.
- [ ] Policy view/manage allow/deny benar.
- [ ] Semua check proyek lulus.

## 12. Rencana test

### 12.1 Package `communication`

File: `modules/communication/events_test.go`, package `communication_test`.

| Test | Isi |
| --- | --- |
| `TestCreateEvent` | Tersimpan draft + daftar |
| `TestCreateEventValidates` | Judul/waktu/lokasi/kapasitas |
| `TestPublishEvent` | Published; kedua `422` |
| `TestRegisterEvent` | Tersimpan + tiket |
| `TestRegisterRequiresPublished` | `422` |
| `TestRegisterRequiresExactlyOneAttendee` | `422` |
| `TestRegisterAttendeeIsSchoolScoped` | `404` |
| `TestRegisterCapacity` | `422` |
| `TestRegisterDuplicate` | `422` |
| `TestRegisterValidatesTickets` | `422` |
| `TestCancelRegistration` | Cancelled; kedua `422` |
| `TestMarkAttended` | Attended; kedua `422` |
| `TestEventsAreSchoolScoped` | A vs B |
| `TestEventRegistrations` | Filter + urutan |
| `TestViewEventsPolicy` | Allow/deny |
| `TestManageEventsPolicy` | Allow/deny |

### 12.2 Test yang tidak dijalankan

- Tiket berbayar, pembayaran, refund, waitlist, form publik, sesi/agenda, check-in QR, sertifikat, media, feedback, reminder, laporan, audit, UI.

## 13. Rencana implementasi file

- `modules/communication/database/migrations/2026_12_14_005300_communication_create_school_events_table.go`
- `modules/communication/database/migrations/2026_12_14_005310_communication_create_event_registrations_table.go`
- `modules/communication/database/migrations/migrations.go`
- `modules/communication/models/school_event.go`
- `modules/communication/models/event_registration.go`
- `modules/communication/events.go`
- `modules/communication/events_test.go`
- `modules/communication/module.go` (tabel + permission)
- `policies/school.go`

## 14. Keputusan terbuka

| Item | Status | Pemilik berikutnya |
| --- | --- | --- |
| Tipe event final dan audience | **`Belum ditetapkan`** | `events` v2 |
| Tiket, pembayaran, refund, donasi | **`Belum ditetapkan`** | `payments` |
| Form registrasi publik dan guest/family | **`Belum ditetapkan`** | `events` v2 |
| Waitlist dan promosi | **`Belum ditetapkan`** | `events` v2 |
| Sesi/agenda/speaker/sponsor/vendor | **`Belum ditetapkan`** | `events` v2 |
| Konflik jadwal dan reservasi ruang | **`Belum ditetapkan`** | `scheduling_timetable` + `school_facilities` |
| Check-in QR dan sertifikat | **`Belum ditetapkan`** | `events` v2 |
| Feedback dan media | **`Belum ditetapkan`** | `events` v2 |
| Reminder dan notifikasi | **`Belum ditetapkan`** | `notifications` v2 |
| Laporan dan ekspor | **`Belum ditetapkan`** | `reporting_analytics` |
| Visibilitas publik/role/guardian | **`Belum ditetapkan`** | `roles_permissions` v2 |
| Audit dan retensi | **`Belum ditetapkan`** | `audit_logs` + `data_privacy` |
| UI/form | **`Belum ditetapkan`** | portal terkait |
