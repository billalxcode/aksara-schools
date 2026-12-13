---
title: "Announcements Implementation"
feature: "announcements"
slug: "announcements"
version: "v1"
status: "draft"
created_at: "2026-12-13T04:30:00Z"
updated_at: "2026-12-13T04:30:00Z"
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
  - notifications
  - messaging
  - calendar
  - file_documents
  - roles_permissions
dependencies:
  - multi_tenancy
  - roles_permissions
  - notifications
  - file_documents
tags:
  - announcements
  - broadcast
  - communication
supersedes: null
superseded_by: null
change_summary: "Spesifikasi implementasi pertama announcements: pengumuman per sekolah dengan recipient snapshot, draft/publish/expiry, baca per penerima, permission + policy, kriteria, dan rencana test backend untuk AKSAR-104 sampai AKSAR-107."
versioning_policy: "Do not overwrite; create v2/v3 for changes."
---

# Announcements — Implementation Specification v1

Spesifikasi ini menerjemahkan keputusan user pada `.caches/brainstromings/announcements/v1.md` menjadi rancangan implementasi backend untuk tugas AKSAR-104 sampai AKSAR-107. Slice pertama membatasi ke pengumuman teks dengan recipient eksplisit (snapshot); audience targeting dinamis, approval, attachment, dan acknowledgement bertahap tetap **`Belum ditetapkan`**.

## 1. Ringkasan

Tujuan fase ini (backend saja, tanpa halaman baru):

1. Tabel `announcements` dan `announcement_recipients`.
2. API `CreateAnnouncement`, `PublishAnnouncement`, `Announcements`, `MarkAnnouncementRead`.
3. Status draft/published/archived, jadwal expiry, pinned/urgent flag.
4. Recipient snapshot tervalidasi membership sekolah.
5. Permission `communication.announcements.manage` + policy.
6. Test lifecycle, isolasi tenant/user, read, expiry, dan validasi.

Fase ini sengaja **tidak** membangun:

- Audience targeting otomatis (semua sekolah, grade, class, subject, event, role, club, team) dan dynamic vs snapshot policy.
- Approval workflow, revision, recall, correction, reissue, revocation.
- Recurring schedule, timezone schedule, auto-publish/expire job.
- Attachment, rich text, template, branding, localization, comments, reaction.
- Acknowledgement, reminder, read reports, export, retention.
- Notifikasi in-app/email/push ke penerima.
- Audit.
- Restriction/confidential/safeguarding detail.
- UI/form.

Semua yang belum diputuskan ditandai **`Belum ditetapkan`**.

## 2. Sumber keputusan dan aturan kepatuhan

| Sumber | Dipakai untuk |
| --- | --- |
| `.caches/brainstromings/announcements/v1.md` | Tipe, audience, konten, workflow, tracking, ack, komentar, notifikasi, laporan, permission, retensi |
| `.caches/brainstromings/roles_permissions/implementation-v1.md` | Permission, policy, default deny |
| `.caches/brainstromings/multi_tenancy/implementation-v1.md` | Tenant context dan isolasi |
| `.caches/brainstromings/notifications/implementation-v1.md` | Integrasi notifikasi (belum dipasang) |
| `go.laravel.com v0.3.0` docs | `models.md`, `schema.md`, `queries.md`, `authorization.md`, `testing.md` |

Aturan:

- Keputusan user pada `v1` tidak diubah.
- Setiap default teknis diberi label **DEFAULT TEKNIS**.
- Yang tidak diputuskan diberi label **`Belum ditetapkan`**.

## 3. Ruang lingkup dan fase

| Fase | Cakupan | Status |
| --- | --- | --- |
| AKSAR-104 | Spesifikasi ini | Dikerjakan |
| AKSAR-105 | Tabel, model, API, policy, test dasar | Menunggu AKSAR-104 |
| AKSAR-106 | Test matrix lifecycle/tenant/read/expiry/validasi, check proyek | Menunggu AKSAR-105 |
| AKSAR-107 | Review kesiapan, risiko, readback | Menunggu AKSAR-106 |
| Fase lanjutan | Audience otomatis, approval, attachment, ack, report, notifikasi, retensi, audit, UI | `Belum ditetapkan` |

## 4. Pemetaan fungsi

| ID | Fungsi | Komponen | Modul |
| --- | --- | --- | --- |
| F1 | Pengumuman | `announcements` | `communication` |
| F2 | Penerima snapshot | `announcement_recipients` | `communication` |
| F3 | Buat draft | `communication.CreateAnnouncement` | `communication` |
| F4 | Publish + expiry | `communication.PublishAnnouncement` | `communication` |
| F5 | Daftar pengumuman penerima | `communication.Announcements` | `communication` |
| F6 | Tandai dibaca | `communication.MarkAnnouncementRead` | `communication` |
| F7 | Permission + policy | `communication.PermissionAnnouncementsManage`, `policies.ManageAnnouncements` | `communication` |
| F8 | Isolasi tenant + penerima | Context + recipient snapshot | `communication` |

## 5. Pengguna dan permission

| Pengguna | Dampak |
| --- | --- |
| `school_admin` | Membuat/menerbitkan pengumuman bila role memiliki `communication.announcements.manage`. |
| Guru/staff | Hanya bila diberi permission; matrix **`Belum ditetapkan`**. |
| Siswa/orang tua | Menerima pengumuman yang ditujukan kepada mereka. |
| Platform admin | Tidak mendapat akses tenant tanpa membership. |

- Permission `communication.announcements.manage` dideklarasikan modul; seeding **`Belum ditetapkan`** (test membuat baris lewat factory).
- Approval per tipe/severity **`Belum ditetapkan`**.

## 6. Data dan model

### 6.1 `announcements`

| Kolom | Tipe | Constraint |
| --- | --- | --- |
| `id` | bigint identity | PK |
| `school_id` | bigint | FK `schools(id)` cascade |
| `author_id` | bigint | NULLABLE FK `users(id)` null on delete |
| `title` | varchar(150) | NOT NULL |
| `body` | text | NOT NULL |
| `status` | varchar(20) | CHECK (`draft`, `published`, `archived`), DEFAULT `draft` |
| `pinned` | boolean | NOT NULL DEFAULT false |
| `urgent` | boolean | NOT NULL DEFAULT false |
| `published_at` | timestamp UTC | NULLABLE |
| `expires_at` | timestamp UTC | NULLABLE |
| `created_at`, `updated_at` | timestamp UTC | |

Index: `school_id, status, published_at`, `school_id, id`.

### 6.2 `announcement_recipients`

| Kolom | Tipe | Constraint |
| --- | --- | --- |
| `id` | bigint identity | PK |
| `announcement_id` | bigint | FK `announcements(id)` cascade |
| `user_id` | bigint | FK `users(id)` cascade |
| `read_at` | timestamp UTC | NULLABLE |
| `created_at`, `updated_at` | timestamp UTC | |

Index: `UNIQUE(announcement_id, user_id)`, `user_id`.

**DEFAULT TEKNIS:** recipient disimpan sebagai snapshot saat dibuat; perubahan keanggotaan kelas setelah publish tidak mengubah penerima. Dynamic audience **`Belum ditetapkan`**.

### 6.3 Model

- `communication/models.Announcement`
- `communication/models.AnnouncementRecipient`
- Enum `AnnouncementStatus`.

## 7. API pengumuman

File: `modules/communication/announcements.go`.

```go
type AnnouncementInput struct {
	Title        string
	Body         string
	RecipientIDs []int64
	Pinned       bool
	Urgent       bool
}

func CreateAnnouncement(ctx context.Context, in AnnouncementInput) (*models.Announcement, error)
func PublishAnnouncement(ctx context.Context, announcementID int64, expiresAt *time.Time) (*models.Announcement, error)
func Announcements(ctx context.Context) ([]models.Announcement, error)
func MarkAnnouncementRead(ctx context.Context, announcementID int64) (*models.AnnouncementRecipient, error)
```

Aturan umum:

1. Sekolah dari context.
2. User saat ini dari `appmodels.CurrentUser(ctx)`.
3. Semua pengumuman school-scoped; bukan sekolah context → `404`.

`CreateAnnouncement`:

1. Title wajib 1–150; body wajib 1–10000.
2. Recipient unik, 1–500, semua membership aktif sekolah yang sama; selain itu `422`.
3. Status `draft`, author user saat ini.
4. Dibuat transaksional: announcement + recipient rows.
5. Attachment/audience otomatis tidak ada.

`PublishAnnouncement`:

1. Hanya status `draft`; selain itu `422`.
2. `expiresAt` opsional; harus setelah waktu sekarang.
3. Status menjadi `published`, `published_at = now`.
4. Tidak mengirim notifikasi pada fase ini.
5. Idempotensi publish kedua `422`.

`Announcements`:

1. Hanya `status = published` dan belum expired (`expires_at IS NULL OR expires_at > now`).
2. Hanya pengumuman dengan recipient row untuk user saat ini.
3. Urut `pinned DESC`, `published_at DESC`, `id DESC`.
4. Limit tidak dipakai pada fase ini? **DEFAULT TEKNIS:** semua hasil; pagination **`Belum ditetapkan`**.

`MarkAnnouncementRead`:

1. Announcement school-scoped.
2. Recipient row untuk user saat ini; selain itu `404`.
3. `read_at` diisi bila masih NULL; idempotent.

## 8. Policy

File: `policies/school.go`.

```go
func ManageAnnouncements(school *platformmodels.School) auth.Ability[appmodels.User]
```

- Wajib `communication.announcements.manage`.
- Sekolah context harus sama.
- Default deny; tanpa bypass platform admin.

## 9. Tenant isolation dan keamanan

- Pengumuman dan penerima selalu membawa `school_id` context.
- Penerima divalidasi membership saat dibuat.
- User hanya melihat pengumuman yang ditujukan kepadanya.
- Read hanya milik penerima.
- Body disimpan sebagai teks biasa; rich text/sanitization `Belum ditetapkan`.
- Pengumuman confidential/safeguarding belum didukung.

## 10. Risiko dan mitigasi

| Risiko | Dampak | Mitigasi |
| --- | --- | --- |
| Pengumuman lintas sekolah | Kebocoran | School-scoped + test |
| Penerima sekolah lain | Kebocoran | Validasi membership |
| Non-penerima membaca | Kebocoran | Recipient check + test |
| Expired tetap tampil | Informasi usang | Filter expiry + test |
| Publish ganda | Duplikasi | Status check |
| Konten HTML/XSS | XSS | Teks biasa; render aman di frontend |
| Tanpa audit | Tidak terlacak | `Belum ditetapkan` |
| Tanpa notifikasi | Penerima tidak tahu | Integrasi `Belum ditetapkan` |

## 11. Kriteria selesai AKSAR-105

- [ ] Migration dua tabel berjalan.
- [ ] Draft dibuat dengan recipient tervalidasi.
- [ ] Publish mengisi `published_at`; publish kedua `422`.
- [ ] Expiry di masa lalu `422`; expired tidak tampil.
- [ ] Penerima melihat pengumuman; non-penerima tidak.
- [ ] Sekolah lain `404`.
- [ ] Read idempotent dan hanya penerima.
- [ ] Validasi title/body/recipient `422`.
- [ ] Policy allow hanya dengan permission dan sekolah sama.
- [ ] Semua check proyek lulus.

## 12. Rencana test

### 12.1 Package `communication`

File: `modules/communication/announcements_test.go`, package `communication_test`.

| Test | Isi |
| --- | --- |
| `TestCreateAnnouncement` | Draft + recipient + author |
| `TestCreateRejectsOtherSchoolRecipient` | `422` |
| `TestCreateValidatesContent` | Title/body kosong/panjang, recipient kosong |
| `TestPublishAnnouncement` | Status + waktu |
| `TestPublishTwice` | `422` |
| `TestPublishRejectsPastExpiry` | `422` |
| `TestAnnouncementsOnlyForRecipients` | Penerima vs bukan |
| `TestAnnouncementsHideExpired` | Expired tidak tampil |
| `TestAnnouncementsAreSchoolScoped` | Sekolah lain `404`/kosong |
| `TestMarkAnnouncementRead` | Read + idempotent |
| `TestMarkAnnouncementReadIsRecipientOnly` | User lain `404` |
| `TestManageAnnouncementsPolicy` | Allow/deny/other school |

### 12.2 Test yang tidak dijalankan

- Audience otomatis, approval, attachment, komentar, ack, reminder, notifikasi, laporan, retensi, audit, UI.

## 13. Rencana implementasi file

- `modules/communication/database/migrations/2026_12_13_001400_communication_create_announcements_table.go`
- `modules/communication/database/migrations/2026_12_13_001410_communication_create_announcement_recipients_table.go`
- `modules/communication/database/migrations/migrations.go`
- `modules/communication/models/announcement.go`
- `modules/communication/models/announcement_recipient.go`
- `modules/communication/database/factories/announcement.go`
- `modules/communication/announcements.go`
- `modules/communication/announcements_test.go`
- `modules/communication/module.go` (tabel + permission)
- `policies/school.go`

## 14. Keputusan terbuka

| Item | Status | Pemilik berikutnya |
| --- | --- | --- |
| Audience targeting dan snapshot vs dynamic | **`Belum ditetapkan`** | `announcements` v2 |
| Approval workflow dan revisi | **`Belum ditetapkan`** | `announcements` v2 |
| Schedule, recurrence, auto-expire | **`Belum ditetapkan`** | `announcements` v2 |
| Attachment, rich text, template, branding, bahasa | **`Belum ditetapkan`** | `templates_documents` + `localization_internationalization` |
| Komentar, reaction, acknowledgement | **`Belum ditetapkan`** | `announcements` v2 |
| Notifikasi dan reminder | **`Belum ditetapkan`** | `notifications` v2 |
| Read report, export, retensi, audit | **`Belum ditetapkan`** | `announcements` v2 + `audit_logs` |
| Confidential/safeguarding | **`Belum ditetapkan`** | `data_privacy` |
| UI/portal | **`Belum ditetapkan`** | portal terkait |
