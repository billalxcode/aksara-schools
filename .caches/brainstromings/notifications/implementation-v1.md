---
title: "Notifications Implementation"
feature: "notifications"
slug: "notifications"
version: "v1"
status: "draft"
created_at: "2026-12-13T03:30:00Z"
updated_at: "2026-12-13T03:30:00Z"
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
  - platform_admin
  - developer
priority: "high"
owner: "user"
requested_by: "user"
source: "user_brainstorming_request"
related_features:
  - messaging
  - announcements
  - templates_documents
  - localization_internationalization
  - multi_tenancy
dependencies:
  - multi_tenancy
  - templates_documents
  - roles_permissions
tags:
  - notifications
  - email
  - sms
  - whatsapp
  - push
  - preferences
supersedes: null
superseded_by: null
change_summary: "Spesifikasi implementasi pertama notifications: notifikasi in-app per user + delivery email, pencatatan delivery, API kirim/baca/read/unread, isolasi tenant dan user, kriteria, dan rencana test backend untuk AKSAR-94 sampai AKSAR-97."
versioning_policy: "Do not overwrite; create v2/v3 for changes."
---

# Notifications — Implementation Specification v1

Spesifikasi ini menerjemahkan keputusan user pada `.caches/brainstromings/notifications/v1.md` menjadi rancangan implementasi backend untuk tugas AKSAR-94 sampai AKSAR-97. Slice pertama membatasi saluran ke **in-app + email** (MVP yang disebut `school_settings/v1.md`); push, SMS, WhatsApp, dan preferensi lengkap ditandai **`Belum ditetapkan`**.

## 1. Ringkasan

Tujuan fase ini (backend saja, tanpa halaman baru):

1. Tabel `notifications` per sekolah dan user.
2. Tabel `notification_deliveries` per saluran (in-app, email).
3. API `Notify`, `Notifications`, `UnreadCount`, `MarkRead`.
4. Pengiriman email memakai framework mail; kegagalan dicatat sebagai delivery `failed`.
5. Test recipient, isolasi tenant/user, delivery, read, dan validasi.

Fase ini sengaja **tidak** membangun:

- Template notifikasi per sekolah/channel/bahasa, variable/conditional, preview, test send.
- Preferensi per user/role/event/child, quiet hours, digest, reminder, schedule.
- Push mobile/web, SMS, WhatsApp, Telegram, webhook, print, kiosk.
- Recipient resolution otomatis dari role/scope/permission; parent/guardian linking.
- Retry/backoff, suppression, bounce handling, provider, rate limit/quota, idempotency.
- Attachment, secure link, ack/read receipt, recall/cancel.
- Audit notifikasi dan retensi.
- UI/form dan halaman inbox.

Semua yang belum diputuskan ditandai **`Belum ditetapkan`**.

## 2. Sumber keputusan dan aturan kepatuhan

| Sumber | Dipakai untuk |
| --- | --- |
| `.caches/brainstromings/notifications/v1.md` | Channel, event per role, recipients, preferences, templates, delivery, verification, retention, privacy |
| `.caches/brainstromings/school_settings/v1.md` | In-app + email MVP |
| `.caches/brainstromings/module_architecture/v1.md` | `automation` memiliki notification delivery |
| `.caches/brainstromings/multi_tenancy/implementation-v1.md` | Tenant context |
| `.caches/brainstromings/roles_permissions/implementation-v1.md` | Recipient dan permission di masa depan |
| `go.laravel.com v0.3.0` docs | `mail.md`, `models.md`, `schema.md`, `testing.md` |

Aturan:

- Keputusan user pada `v1` tidak diubah.
- Setiap default teknis diberi label **DEFAULT TEKNIS**.
- Yang tidak diputuskan diberi label **`Belum ditetapkan`**.

## 3. Ruang lingkup dan fase

| Fase | Cakupan | Status |
| --- | --- | --- |
| AKSAR-94 | Spesifikasi ini | Dikerjakan |
| AKSAR-95 | Tabel, model, API, email delivery, test dasar | Menunggu AKSAR-94 |
| AKSAR-96 | Test matrix tenant/user/channel/read/validasi, check proyek | Menunggu AKSAR-95 |
| AKSAR-97 | Review kesiapan, risiko, readback | Menunggu AKSAR-96 |
| Fase lanjutan | Template, preferensi, digest, push/SMS/WhatsApp, recipient resolution, retry, provider, audit, UI | `Belum ditetapkan` |

## 4. Pemetaan fungsi

| ID | Fungsi | Komponen | Modul |
| --- | --- | --- | --- |
| F1 | Notifikasi in-app | `notifications` | `automation` |
| F2 | Delivery per channel | `notification_deliveries` | `automation` |
| F3 | Kirim notifikasi | `automation.Notify` | `automation` |
| F4 | Inbox user | `automation.Notifications` | `automation` |
| F5 | Unread count | `automation.UnreadCount` | `automation` |
| F6 | Tandai dibaca | `automation.MarkRead` | `automation` |
| F7 | Email delivery | `mail.To(...).Send` | `automation` |
| F8 | Isolasi tenant + user | Context + FK | `automation` |

## 5. Pengguna dan permission

| Pengguna | Dampak |
| --- | --- |
| Semua user sekolah | Membaca notifikasi sendiri pada sekolah context. |
| Modul lain / event | Memanggil `Notify` dengan recipient eksplisit. |
| `school_admin` | Rekap/announcement `Belum ditetapkan`. |
| Platform admin | Tidak mendapat akses notifikasi tenant tanpa membership. |
| `developer` | Memakai API. |

- Permission untuk mengirim notifikasi massal **`Belum ditetapkan`**; `Notify` adalah API internal yang dipanggil kode server, bukan route user.
- Membaca notifikasi sendiri tidak membutuhkan permission tambahan selain login + membership.

## 6. Data dan model

### 6.1 `notifications`

| Kolom | Tipe | Constraint |
| --- | --- | --- |
| `id` | bigint identity | PK |
| `school_id` | bigint | FK `schools(id)` cascade |
| `user_id` | bigint | FK `users(id)` cascade |
| `type` | varchar(100) | NOT NULL |
| `title` | varchar(150) | NOT NULL |
| `body` | text | NOT NULL |
| `data` | jsonb | NULLABLE |
| `read_at` | timestamp UTC | NULLABLE |
| `created_at`, `updated_at` | timestamp UTC | |

Index: `(school_id, user_id, read_at)`, `(user_id, id)`.

### 6.2 `notification_deliveries`

| Kolom | Tipe | Constraint |
| --- | --- | --- |
| `id` | bigint identity | PK |
| `notification_id` | bigint | FK `notifications(id)` cascade |
| `channel` | varchar(20) | CHECK (`in_app`, `email`) |
| `status` | varchar(20) | CHECK (`queued`, `sent`, `failed`), DEFAULT `queued` |
| `error` | varchar(255) | NULLABLE |
| `sent_at` | timestamp UTC | NULLABLE |
| `created_at`, `updated_at` | timestamp UTC | |

Index: `UNIQUE(notification_id, channel)`.

### 6.3 Model

- `automation/models.Notification`
- `automation/models.NotificationDelivery`
- Enum `Channel` dan `DeliveryStatus` di package models.

## 7. API notifikasi

File: `modules/automation/notifications.go`.

```go
type NotificationInput struct {
	UserIDs  []int64
	Type     string
	Title    string
	Body     string
	Data     any
	Channels []models.Channel
}

func Notify(ctx context.Context, in NotificationInput) ([]models.Notification, error)

type NotificationFilter struct {
	UnreadOnly bool
	Limit      int
}

func Notifications(ctx context.Context, filter NotificationFilter) ([]models.Notification, error)
func UnreadCount(ctx context.Context) (int, error)
func MarkRead(ctx context.Context, notificationID int64) (*models.Notification, error)
```

Aturan `Notify`:

1. Sekolah dari context (`platform.SchoolID`); tidak ada sekolah → error.
2. `UserIDs` wajib, unik, maksimal **DEFAULT TEKNIS** 100.
3. Semua user harus ada di tabel `users`; jika tidak → `422`.
4. `Type` wajib pola `^[a-z][a-z0-9_]*(\.[a-z][a-z0-9_]*)+$`, maks 100.
5. `Title` wajib maks 150; `Body` wajib maks **DEFAULT TEKNIS** 5000.
6. `Data` dinormalkan JSON dan diredaksi key sensitif memakai helper audit.
7. `Channels` default `[in_app]`; hanya `in_app` dan `email`.
8. Untuk setiap user dibuat satu baris `notifications` dan delivery per channel.
9. `in_app` langsung `sent`; `email` `queued` lalu dikirim dengan `mail.Message{Subject: title, Text: body}` ke alamat user.
10. Email sukses → `sent` + `sent_at`; gagal → `failed` + error (maks 255). Kegagalan email tidak membatalkan notifikasi in-app dan tidak menggagalkan seluruh batch; status tersimpan.
11. Semua baris `school_id` dari context.
12. Tidak ada pengiriman ke user sekolah lain yang bisa dibaca di context lain.

Aturan baca:

1. `Notifications` memakai sekolah context + `appmodels.CurrentUser(ctx)`.
2. Filter unread dan limit (default 50, maks 200, urut `id DESC`).
3. `UnreadCount` hanya baris user + sekolah.
4. `MarkRead` school + user scoped; sudah dibaca → idempotent; bukan milik user → `404`.
5. Tidak ada akses lintas user atau lintas sekolah.

## 8. Tenant isolation dan keamanan

- Notifikasi selalu membawa `school_id` context dan `user_id` penerima.
- Pembacaan mensyaratkan keduanya; baris sekolah lain tidak terlihat.
- Data notifikasi tidak memuat secret; redaksi dipakai.
- Email hanya ke alamat user yang diminta; validasi user.
- Tidak ada bypass platform admin.

## 9. Risiko dan mitigasi

| Risiko | Dampak | Mitigasi |
| --- | --- | --- |
| Notifikasi lintas sekolah | Kebocoran | Context + user scoped + test |
| User_id palsu | Email ke orang salah | Validasi user |
| Sensitive data di body/data | Kebocoran | Redaksi data; body caller responsibility |
| Email gagal diam-diam | Info hilang | Delivery failed tersimpan |
| Duplikasi channel | Data ganda | Unique |
| Tanpa preferensi | Spam | Fase berikutnya |
| Tanpa retensi | Data menumpuk | `Belum ditetapkan` |
| Tanpa audit | Tidak terlacak | `Belum ditetapkan` |

## 10. Kriteria selesai AKSAR-95

- [ ] Migration `notifications` dan `notification_deliveries` berjalan.
- [ ] `Notify` membuat notifikasi + delivery untuk setiap user/channel.
- [ ] Email terkirim dan delivery `sent`; kegagalan tercatat `failed`.
- [ ] `Data` sensitif diredaksi.
- [ ] User tidak dikenal, type invalid, title/body kosong, channel invalid → `422`.
- [ ] `Notifications`, `UnreadCount`, `MarkRead` hanya user + sekolah context.
- [ ] Cross-school/cross-user `MarkRead` → `404`.
- [ ] Tanpa tenant/auth ditolak.
- [ ] Semua check proyek lulus.

## 11. Rencana test

### 11.1 Package `automation`

File: `modules/automation/notifications_test.go`, package `automation_test`.

| Test | Isi |
| --- | --- |
| `TestNotifyInApp` | Dua user, dua notifikasi, delivery sent |
| `TestNotifyEmail` | Mail fake menerima satu email, delivery sent |
| `TestNotifyRedactsData` | Token/password `[REDACTED]` |
| `TestNotifyDefaultsInApp` | Tanpa channels |
| `TestNotifyValidatesUsers` | User tidak ada `422` |
| `TestNotifyValidatesInput` | Type/title/body/channel |
| `TestNotificationsAreUserScoped` | User lain tidak melihat |
| `TestNotificationsAreSchoolScoped` | Sekolah lain tidak melihat |
| `TestNotificationsFilters` | Unread only, limit |
| `TestMarkRead` | read_at terisi, idempotent |
| `TestMarkReadIsScoped` | User/sekolah lain `404` |
| `TestUnreadCount` | Hanya milik user |
| `TestDeliveryIsUniquePerChannel` | Unique violation |

### 11.2 Test yang tidak dijalankan

- Template, preferensi, quiet hours, digest, push/SMS/WhatsApp, recipient resolution, retry, provider, audit, retensi, UI.

## 12. Rencana implementasi file

- `modules/automation/database/migrations/2026_12_13_001200_automation_create_notifications_table.go`
- `modules/automation/database/migrations/2026_12_13_001210_automation_create_notification_deliveries_table.go`
- `modules/automation/database/migrations/migrations.go`
- `modules/automation/models/notification.go`
- `modules/automation/models/notification_delivery.go`
- `modules/automation/database/factories/notification.go`
- `modules/automation/notifications.go`
- `modules/automation/notifications_test.go`
- `modules/automation/module.go` (daftar tabel)

## 13. Keputusan terbuka

| Item | Status | Pemilik berikutnya |
| --- | --- | --- |
| Event inventory dan recipient resolution | **`Belum ditetapkan`** | `notifications` v2 |
| Template per sekolah/channel/bahasa, variable, preview | **`Belum ditetapkan`** | `templates_documents` |
| Preferensi user/role/event/child, quiet hours, digest | **`Belum ditetapkan`** | `notifications` v2 |
| Push mobile/web | **`Belum ditetapkan`** | `notifications` v2 + `mobile_apps` |
| SMS/WhatsApp/Telegram/webhook/print | **`Belum ditetapkan`** | `notifications` v2 |
| Retry, suppression, bounce, provider | **`Belum ditetapkan`** | `notifications` v2 |
| Rate limit dan quota | **`Belum ditetapkan`** | `notifications` v2 |
| Secure link, attachment, ack/read receipt | **`Belum ditetapkan`** | `notifications` v2 |
| Audit dan retensi | **`Belum ditetapkan`** | `audit_logs` + `data_privacy` |
| UI inbox dan preferensi | **`Belum ditetapkan`** | portall terkait |
