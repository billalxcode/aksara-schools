---
title: "Calendar Implementation"
feature: "calendar"
slug: "calendar"
version: "v1"
status: "draft"
created_at: "2026-12-13T05:40:00Z"
updated_at: "2026-12-13T05:40:00Z"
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
  - staff
  - developer
priority: "high"
owner: "user"
requested_by: "user"
source: "user_brainstorming_request"
related_features:
  - scheduling_timetable
  - events
  - academic_year_terms
  - notifications
  - parent_teacher_meetings
  - exams_assessments
dependencies:
  - multi_tenancy
  - roles_permissions
  - notifications
tags:
  - calendar
  - events
  - schedule
  - reminders
supersedes: null
superseded_by: null
change_summary: "Spesifikasi implementasi pertama calendar: event kalender per sekolah dengan visibilitas sekolah/pribadi, rentang waktu, validasi, update/delete oleh pembuat, permission + policy, kriteria, dan rencana test backend untuk AKSAR-114 sampai AKSAR-117."
versioning_policy: "Do not overwrite; create v2/v3 for changes."
---

# Calendar — Implementation Specification v1

Spesifikasi ini menerjemahkan keputusan user pada `.caches/brainstromings/calendar/v1.md` menjadi rancangan implementasi backend untuk tugas AKSAR-114 sampai AKSAR-117. Slice pertama membatasi ke event kalender inti; recurrence, peserta, room booking, reminder, sync, dan source otomatis tetap **`Belum ditetapkan`**.

## 1. Ringkasan

Tujuan fase ini (backend saja, tanpa halaman baru):

1. Tabel `calendar_events` pada modul `academics`.
2. Model event dengan visibilitas `school`/`private`.
3. API `CreateEvent`, `UpdateEvent`, `DeleteEvent`, `Event`, `Events` dengan rentang waktu.
4. Validasi waktu, judul, tipe, dan visibilitas.
5. Permission `academics.calendar.manage` + policy.
6. Test visibilitas, isolasi sekolah, kepemilikan, rentang, dan validasi.

Fase ini sengaja **tidak** membangun:

- Academic year/term link sampai tabelnya ada.
- Recurrence, exception, edit one/future/all.
- Peserta, invitation, RSVP, check-in, no-show.
- Room booking, konflik ruang/guru/kelas/siswa, reservasi.
- Reminder, notifikasi, digest, quiet hours.
- Source otomatis dari timetable, exam, assignment, rapor, event, club.
- Attachment, conference link, warna, template.
- Import/export, iCal/Google/Microsoft sync.
- Confidential/safeguarding event detail.
- Views, print/PDF, audit, retensi, koreksi.
- UI/form.

Semua yang belum diputuskan ditandai **`Belum ditetapkan`**.

## 2. Sumber keputusan dan aturan kepatuhan

| Sumber | Dipakai untuk |
| --- | --- |
| `.caches/brainstromings/calendar/v1.md` | Scope, event types, fields, recurrence, conflict, permission, reminder, views, sync, retention |
| `.caches/brainstromings/roles_permissions/implementation-v1.md` | Permission, policy, default deny |
| `.caches/brainstromings/multi_tenancy/implementation-v1.md` | Tenant context |
| `.caches/brainstromings/database_schema/v1.md` | `calendar_events` |
| `go.laravel.com v0.3.0` docs | `models.md`, `schema.md`, `queries.md`, `time.md`, `testing.md` |

Aturan:

- Keputusan user pada `v1` tidak diubah.
- Setiap default teknis diberi label **DEFAULT TEKNIS**.
- Yang tidak diputuskan diberi label **`Belum ditetapkan`**.

## 3. Ruang lingkup dan fase

| Fase | Cakupan | Status |
| --- | --- | --- |
| AKSAR-114 | Spesifikasi ini | Dikerjakan |
| AKSAR-115 | Tabel, model, API, policy, test dasar | Menunggu AKSAR-114 |
| AKSAR-116 | Test matrix visibilitas/tenant/rentang/validasi, check proyek | Menunggu AKSAR-115 |
| AKSAR-117 | Review kesiapan, risiko, readback | Menunggu AKSAR-116 |
| Fase lanjutan | Recurrence, peserta, room, reminder, sync, source otomatis, view, audit, UI | `Belum ditetapkan` |

## 4. Pemetaan fungsi

| ID | Fungsi | Komponen | Modul |
| --- | --- | --- | --- |
| F1 | Event kalender | `calendar_events` | `academics` |
| F2 | Buat event | `academics.CreateEvent` | `academics` |
| F3 | Ubah event | `academics.UpdateEvent` | `academics` |
| F4 | Hapus event | `academics.DeleteEvent` | `academics` |
| F5 | Baca event | `academics.Event` | `academics` |
| F6 | Rentang event | `academics.Events` | `academics` |
| F7 | Permission + policy | `academics.PermissionCalendarManage`, `policies.ManageCalendar` | `academics` |

## 5. Pengguna dan permission

| Pengguna | Dampak |
| --- | --- |
| `school_admin` | Mengelola event bila role memiliki `academics.calendar.manage`. |
| Guru/staff | Sesuai permission; matrix **`Belum ditetapkan`**. |
| Siswa/orang tua | Melihat event sekolah yang relevan; audience detail **`Belum ditetapkan`**. |
| Platform admin | Tidak mendapat akses tenant tanpa membership. |

- Permission `academics.calendar.manage` dideklarasikan; seeding **`Belum ditetapkan`** (test memakai factory).
- Visibilitas `school` = semua anggota aktif sekolah; `private` = pembuat.

## 6. Data dan model

### 6.1 `calendar_events`

| Kolom | Tipe | Constraint |
| --- | --- | --- |
| `id` | bigint identity | PK |
| `school_id` | bigint | FK `schools(id)` cascade |
| `created_by` | bigint | NULLABLE FK `users(id)` null on delete |
| `title` | varchar(150) | NOT NULL |
| `description` | text | NULLABLE |
| `location` | varchar(255) | NULLABLE |
| `type` | varchar(40) | NOT NULL DEFAULT `event` |
| `starts_at` | timestamp UTC | NOT NULL |
| `ends_at` | timestamp UTC | NOT NULL |
| `all_day` | boolean | NOT NULL DEFAULT false |
| `visibility` | varchar(20) | CHECK (`school`, `private`), DEFAULT `school` |
| `created_at`, `updated_at` | timestamp UTC | |

Index: `school_id, starts_at`, `school_id, visibility`, `created_by`.

- Kolom `academic_year_id`, `term_id`, dan `source_template_id` dari skema ditunda sampai `academic_years`/`terms` ada: **`Belum ditetapkan`**.

### 6.2 Model

`academics/models.CalendarEvent` dengan enum `EventVisibility`, relasi `School` dan `Creator`.

## 7. API kalender

File: `modules/academics/calendar.go`.

```go
type EventInput struct {
	Title       string
	Description string
	Location    string
	Type        string
	StartsAt    time.Time
	EndsAt      time.Time
	AllDay      bool
	Visibility  models.EventVisibility
}

func CreateEvent(ctx context.Context, in EventInput) (*models.CalendarEvent, error)
func UpdateEvent(ctx context.Context, eventID int64, in EventInput) (*models.CalendarEvent, error)
func DeleteEvent(ctx context.Context, eventID int64) error
func Event(ctx context.Context, eventID int64) (*models.CalendarEvent, error)
func Events(ctx context.Context, from, to time.Time) ([]models.CalendarEvent, error)
```

Aturan umum:

1. Sekolah dari context.
2. User saat ini dari `appmodels.CurrentUser(ctx)`.
3. User harus membership aktif sekolah.
4. Event selalu school-scoped; sekolah lain → `404`.
5. `school` event terlihat semua anggota; `private` hanya pembuat.
6. Update/delete hanya pembuat pada fase ini; moderasi admin **`Belum ditetapkan`**.

`CreateEvent`:

1. Title wajib 1–150; description maks 5000; location maks 255.
2. `StartsAt` wajib, `EndsAt` wajib dan tidak sebelum `StartsAt`.
3. Type opsional pola `^[a-z][a-z0-9_]*$`, maks 40, default `event`.
4. Visibility default `school`; harus valid.
5. `all_day` hanya metadata; waktu tetap disimpan.
6. Dibuat dengan creator user saat ini.

`UpdateEvent`:

1. Event harus terlihat dan dibuat oleh user.
2. Validasi sama dengan create.
3. Creator tidak berubah.

`DeleteEvent`:

1. Hanya pembuat.
2. Hard delete pada fase ini; retensi/soft delete **`Belum ditetapkan`**.

`Events`:

1. Rentang `from`/`to`; `from` kosong = 30 hari lalu, `to` kosong = 90 hari ke depan (**DEFAULT TEKNIS**).
2. `to` harus setelah `from`; rentang maks 366 hari.
3. Filter event yang overlap rentang: `starts_at <= to AND ends_at >= from`.
4. Visibilitas: `school` atau (`private` dan `created_by = user`).
5. Urut `starts_at ASC`, `id ASC`.

## 8. Policy

File: `policies/school.go`.

```go
func ManageCalendar(school *platformmodels.School) auth.Ability[appmodels.User]
```

- Wajib `academics.calendar.manage`.
- Sekolah context harus sama.
- Default deny; tanpa bypass platform admin.

## 9. Tenant isolation dan keamanan

- `school_id` selalu dari context.
- Membership aktif divalidasi.
- Private event tidak terlihat user lain.
- Sekolah lain tidak terlihat lewat ID.
- Deskripsi disimpan teks biasa; rich text `Belum ditetapkan`.
- Confidential/safeguarding detail belum didukung.

## 10. Risiko dan mitigasi

| Risiko | Dampak | Mitigasi |
| --- | --- | --- |
| Event lintas sekolah | Kebocoran | School-scoped + test |
| Private event terlihat | Privasi | Filter owner + test |
| Non-member mengubah | Akses ilegal | Membership + creator check |
| Waktu tidak valid | Data rusak | Validasi urutan dan rentang |
| Recurrence belum ada | Event berulang manual | `Belum ditetapkan` |
| Conflict belum dicek | Bentrok jadwal/ruang | `Belum ditetapkan` |
| Tanpa audit | Tidak terlacak | `Belum ditetapkan` |

## 11. Kriteria selesai AKSAR-115

- [ ] Migration `calendar_events` berjalan.
- [ ] Event dibuat dengan creator dan validasi waktu.
- [ ] School event terlihat anggota lain; private tidak.
- [ ] Update/delete hanya pembuat; user lain `404`.
- [ ] Rentang dan limit rentang bekerja.
- [ ] Sekolah lain `404`.
- [ ] Non-member ditolak.
- [ ] Validasi title/type/visibility/waktu `422`.
- [ ] Policy allow hanya dengan permission dan sekolah sama.
- [ ] Semua check proyek lulus.

## 12. Rencana test

### 12.1 Package `academics`

File: `modules/academics/calendar_test.go`, package `academics_test`.

| Test | Isi |
| --- | --- |
| `TestCreateEvent` | Creator + field |
| `TestSchoolEventVisibleToMember` | Anggota lain melihat |
| `TestPrivateEventHiddenFromMember` | Hanya pembuat |
| `TestUpdateEvent` | Field berubah |
| `TestUpdateEventByOtherMember` | `404` |
| `TestDeleteEvent` | Hilang |
| `TestDeleteEventByOtherMember` | `404` |
| `TestEventsRange` | Overlap, urutan, default, rentang maks |
| `TestEventIsSchoolScoped` | Sekolah lain `404` |
| `TestCreateEventRejectsNonMember` | `403` |
| `TestCreateEventValidates` | Title/type/visibility/waktu |
| `TestManageCalendarPolicy` | Allow/deny/other school |

### 12.2 Test yang tidak dijalankan

- Recurrence, peserta, room booking, conflict, reminder, notifikasi, source otomatis, attachment, sync, import/export, view, print, audit, retensi, UI.

## 13. Rencana implementasi file

- `modules/academics/database/migrations/2026_12_13_001600_academics_create_calendar_events_table.go`
- `modules/academics/database/migrations/migrations.go`
- `modules/academics/models/calendar_event.go`
- `modules/academics/database/factories/calendar_event.go`
- `modules/academics/calendar.go`
- `modules/academics/calendar_test.go`
- `modules/academics/module.go` (tabel + permission)
- `policies/school.go`

## 14. Keputusan terbuka

| Item | Status | Pemilik berikutnya |
| --- | --- | --- |
| Scope/audience/event type final | **`Belum ditetapkan`** | `calendar` v2 |
| Recurrence + exception + edit scope | **`Belum ditetapkan`** | `calendar` v2 |
| Peserta, invitation, RSVP, check-in | **`Belum ditetapkan`** | `calendar` v2 |
| Room booking + conflict detection | **`Belum ditetapkan`** | `scheduling_timetable` + `school_facilities` |
| Reminder dan notifikasi | **`Belum ditetapkan`** | `notifications` v2 |
| Source otomatis event akademik | **`Belum ditetapkan`** | modul sumber masing-masing |
| Attachment, conference link, warna | **`Belum ditetapkan`** | `file_documents` |
| Sharing, public event, external invite | **`Belum ditetapkan`** | `calendar` v2 |
| iCal/Google/Microsoft sync | **`Belum ditetapkan`** | `calendar` v2 |
| Views, print/PDF, export | **`Belum ditetapkan`** | portal terkait |
| Audit, retensi, koreksi | **`Belum ditetapkan`** | `audit_logs` + `calendar` v2 |
| UI/form | **`Belum ditetapkan`** | portal terkait |
