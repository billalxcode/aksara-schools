---
title: "Messaging Implementation"
feature: "messaging"
slug: "messaging"
version: "v1"
status: "draft"
created_at: "2026-12-13T04:00:00Z"
updated_at: "2026-12-13T04:00:00Z"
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
  - announcements
  - file_documents
  - roles_permissions
  - audit_logs
dependencies:
  - multi_tenancy
  - roles_permissions
  - file_documents
tags:
  - messaging
  - chat
  - communication
  - threads
supersedes: null
superseded_by: null
change_summary: "Spesifikasi implementasi pertama messaging: percakapan direct/group per sekolah, anggota, pesan dengan reply, API buat/kirim/baca, isolasi tenant + anggota, kriteria, dan rencana test backend untuk AKSAR-99 sampai AKSAR-102."
versioning_policy: "Do not overwrite; create v2/v3 for changes."
---

# Messaging — Implementation Specification v1

Spesifikasi ini menerjemahkan keputusan user pada `.caches/brainstromings/messaging/v1.md` menjadi rancangan implementasi backend untuk tugas AKSAR-99 sampai AKSAR-102. Slice pertama membatasi ke percakapan dan pesan teks; attachment, realtime, moderasi, dan child-safety restriction bertahap tetap **`Belum ditetapkan`**.

## 1. Ringkasan

Tujuan fase ini (backend saja, tanpa halaman baru):

1. Tabel `conversations`, `conversation_members`, dan `messages`.
2. API `CreateConversation`, `SendMessage`, `Messages`, `Conversations`.
3. Isolasi tenant + keanggotaan percakapan pada setiap operasi.
4. Validasi anggota aktif sekolah, tipe percakapan, dan isi pesan.
5. Test permission akses, reply, isolasi, dan validasi.

Fase ini sengaja **tidak** membangun:

- Attachment, voice/video, link preview, scanning file.
- Realtime, presence, typing, offline sync, read receipt.
- Edit/delete/recall, history, reaction, pin, mute, archive.
- Moderasi, report, block/restrict, profanity filter, child-safety restriction.
- Broadcast/announcement, class/subject/event group otomatis, membership dari enrollment.
- Scheduled message, reminder, search.
- Preferensi notifikasi, digest, quiet hours.
- Audit, retensi, ekspor, dan laporan.
- Permission matrix messaging dan policy per role.
- UI/form.

Semua yang belum diputuskan ditandai **`Belum ditetapkan`**.

## 2. Sumber keputusan dan aturan kepatuhan

| Sumber | Dipakai untuk |
| --- | --- |
| `.caches/brainstromings/messaging/v1.md` | Conversation types, permission/restriction, konten, moderasi, realtime, read, retention, audit |
| `.caches/brainstromings/roles_permissions/implementation-v1.md` | Membership, permission, default deny |
| `.caches/brainstromings/multi_tenancy/implementation-v1.md` | Tenant context |
| `.caches/brainstromings/notifications/implementation-v1.md` | Pola delivery notifikasi (belum diintegrasikan) |
| `go.laravel.com v0.3.0` docs | `models.md`, `schema.md`, `queries.md`, `testing.md` |

Aturan:

- Keputusan user pada `v1` tidak diubah.
- Setiap default teknis diberi label **DEFAULT TEKNIS**.
- Yang tidak diputuskan diberi label **`Belum ditetapkan`**.

## 3. Ruang lingkup dan fase

| Fase | Cakupan | Status |
| --- | --- | --- |
| AKSAR-99 | Spesifikasi ini | Dikerjakan |
| AKSAR-100 | Tabel, model, API, test dasar | Menunggu AKSAR-99 |
| AKSAR-101 | Test matrix anggota/tenant/reply/validasi, check proyek | Menunggu AKSAR-100 |
| AKSAR-102 | Review kesiapan, risiko, readback | Menunggu AKSAR-101 |
| Fase lanjutan | Attachment, realtime, read, moderasi, child safety, search, retensi, audit, UI | `Belum ditetapkan` |

## 4. Pemetaan fungsi

| ID | Fungsi | Komponen | Modul |
| --- | --- | --- | --- |
| F1 | Percakapan | `conversations` | `communication` |
| F2 | Anggota percakapan | `conversation_members` | `communication` |
| F3 | Pesan + reply | `messages` | `communication` |
| F4 | Buat percakapan | `communication.CreateConversation` | `communication` |
| F5 | Kirim pesan | `communication.SendMessage` | `communication` |
| F6 | Daftar pesan | `communication.Messages` | `communication` |
| F7 | Daftar percakapan user | `communication.Conversations` | `communication` |
| F8 | Isolasi tenant + anggota | Context + membership | `communication` |

## 5. Pengguna dan permission

| Pengguna | Dampak |
| --- | --- |
| User sekolah aktif | Dapat membuat percakapan dengan anggota sekolah yang sama dan mengirim pesan. |
| Parent/guardian | Menghubungi guru `Belum ditetapkan` (child safety dan scope anak belum dibangun). |
| Student | Direct/student chat `Belum ditetapkan`. |
| `school_admin` | Moderasi/akses admin `Belum ditetapkan`. |
| Platform admin | Tidak mendapat akses pesan tenant tanpa membership. |

- Permission messaging per role **`Belum ditetapkan`**. Fase ini memakai satu syarat: user terautentikasi + membership aktif sekolah.
- Policy `Belum ditetapkan`; handler/policy wajib ditambahkan saat route dibuat.

## 6. Data dan model

### 6.1 `conversations`

| Kolom | Tipe | Constraint |
| --- | --- | --- |
| `id` | bigint identity | PK |
| `school_id` | bigint | FK `schools(id)` cascade |
| `type` | varchar(20) | CHECK (`direct`, `group`) |
| `title` | varchar(100) | NULLABLE |
| `created_by` | bigint | NULLABLE FK `users(id)` null on delete |
| `last_message_at` | timestamp UTC | NULLABLE |
| `created_at`, `updated_at` | timestamp UTC | |

Index: `school_id, id`, `last_message_at`.

### 6.2 `conversation_members`

| Kolom | Tipe | Constraint |
| --- | --- | --- |
| `id` | bigint identity | PK |
| `conversation_id` | bigint | FK `conversations(id)` cascade |
| `user_id` | bigint | FK `users(id)` cascade |
| `joined_at` | timestamp UTC | NOT NULL |
| `created_at`, `updated_at` | timestamp UTC | |

Index: `UNIQUE(conversation_id, user_id)`, `user_id`.

### 6.3 `messages`

| Kolom | Tipe | Constraint |
| --- | --- | --- |
| `id` | bigint identity | PK |
| `conversation_id` | bigint | FK `conversations(id)` cascade |
| `sender_id` | bigint | NULLABLE FK `users(id)` null on delete |
| `body` | text | NOT NULL |
| `reply_to_id` | bigint | NULLABLE FK `messages(id)` null on delete |
| `edited_at` | timestamp UTC | NULLABLE |
| `created_at`, `updated_at` | timestamp UTC | |

Index: `conversation_id, id`, `sender_id`, `reply_to_id`.

### 6.4 Model

- `communication/models.Conversation`
- `communication/models.ConversationMember`
- `communication/models.Message`
- Enum `ConversationType` (`direct`, `group`).

## 7. API messaging

File: `modules/communication/messaging.go`.

```go
type ConversationInput struct {
	Type      models.ConversationType
	Title     string
	MemberIDs []int64
}

func CreateConversation(ctx context.Context, in ConversationInput) (*models.Conversation, error)
func SendMessage(ctx context.Context, conversationID int64, body string, replyToID *int64) (*models.Message, error)
func Messages(ctx context.Context, conversationID int64, limit int) ([]models.Message, error)
func Conversations(ctx context.Context) ([]models.Conversation, error)
```

Aturan umum:

1. Sekolah dari context (`platform.SchoolID`).
2. User saat ini dari `appmodels.CurrentUser(ctx)`; wajib ada.
3. Semua percakapan dibaca school-scoped; bukan sekolah context → `404`.
4. Setiap operasi pada percakapan wajib keanggotaan user → `404` bila bukan anggota.
5. Tidak ada akses lintas sekolah atau lintas anggota.

`CreateConversation`:

1. Tipe default `direct`; hanya `direct`/`group`.
2. Pembuat otomatis menjadi anggota; ID unik.
3. `direct` wajib tepat 2 anggota; `group` minimal 2 anggota.
4. `group` wajib `title` maks 100; `direct` title diabaikan/disimpan bila diberikan? **DEFAULT TEKNIS:** title hanya untuk group.
5. Semua anggota harus membership aktif sekolah yang sama; selain itu `422`.
6. Dibuat dalam satu transaksi: conversation + member rows.

`SendMessage`:

1. Body di-trim, wajib 1–5000 karakter.
2. `reply_to_id` bila ada harus pesan pada percakapan yang sama → selain itu `422`.
3. Pesan menyimpan sender dan conversation.
4. `last_message_at` percakapan diperbarui.
5. Body disimpan sebagai teks biasa (bukan HTML).

`Messages`:

1. Limit default 50, maks 200.
2. Urut `id DESC` (terbaru dulu).

`Conversations`:

1. Hanya percakapan user saat ini pada sekolah context.
2. Urut `id DESC`.

Deduplikasi percakapan direct antar pasangan yang sama **`Belum ditetapkan`**.

## 8. Tenant isolation dan keamanan

- `school_id` selalu dari context.
- Anggota percakapan divalidasi ke membership sekolah.
- Pembacaan/pengiriman memeriksa keanggotaan percakapan.
- Pesan dari sekolah lain tidak pernah terlihat lewat ID.
- Body disimpan sebagai teks; render aman adalah tanggung jawab frontend.
- Attachment belum ada sehingga belum ada risiko file.
- Moderasi dan safeguarding `Belum ditetapkan`; aplikasi tidak boleh dirilis ke anak tanpa kebijakan itu.

## 9. Risiko dan mitigasi

| Risiko | Dampak | Mitigasi |
| --- | --- | --- |
| Pesan lintas sekolah | Kebocoran | School-scoped + test |
| Non-anggota membaca | Kebocoran | Membership check + test |
| Anggota sekolah lain | Kebocoran | Validasi membership saat create |
| Reply lintas percakapan | Data nyasar | Validasi conversation_id |
| Konten HTML/XSS | XSS | Simpan teks; render aman di frontend |
| Tanpa moderasi | Safety anak | `Belum ditetapkan`; jangan rilis ke minor |
| Tanpa retensi | Data menumpuk | `Belum ditetapkan` |
| Tanpa audit | Tidak terlacak | `Belum ditetapkan` |

## 10. Kriteria selesai AKSAR-100

- [ ] Migration tiga tabel berjalan.
- [ ] Direct/group dibuat dengan anggota valid dan pembuat ikut anggota.
- [ ] Anggota sekolah lain ditolak `422`.
- [ ] Direct >2 anggota dan group tanpa title ditolak `422`.
- [ ] Pesan tersimpan dan `last_message_at` diperbarui.
- [ ] Non-anggota/sekolah lain mendapat `404`.
- [ ] Reply lintas percakapan `422`; body kosong/terlalu panjang `422`.
- [ ] `Messages` dan `Conversations` hanya data anggota/user context.
- [ ] Semua check proyek lulus.

## 11. Rencana test

### 11.1 Package `communication`

File: `modules/communication/messaging_test.go`, package `communication_test`.

| Test | Isi |
| --- | --- |
| `TestCreateDirectConversation` | Dua anggota + timestamps |
| `TestCreateGroupConversation` | Title + 3 anggota |
| `TestCreateDirectRequiresTwoMembers` | `422` |
| `TestCreateGroupRequiresTitle` | `422` |
| `TestCreateRejectsOtherSchoolMember` | `422` |
| `TestCreateRejectsUnknownType` | `422` |
| `TestSendMessage` | Sender, body, last_message_at |
| `TestSendReply` | Reply id tersimpan |
| `TestSendReplyFromAnotherConversation` | `422` |
| `TestSendRejectsEmptyAndLongBody` | `422` |
| `TestNonMemberCannotSend` | `404` |
| `TestAnotherSchoolCannotRead` | `404` |
| `TestMessagesListsNewestFirst` | Limit + urutan |
| `TestConversationsListsOnlyMembership` | User lain tidak melihat |

### 11.2 Test yang tidak dijalankan

- Attachment, realtime, read receipt, edit/delete, reaction, moderasi, block/report, child safety, broadcast, group otomatis, search, schedule, notifikasi, retensi, audit, UI.

## 12. Rencana implementasi file

- `modules/communication/database/migrations/2026_12_13_001300_communication_create_conversations_table.go`
- `modules/communication/database/migrations/2026_12_13_001310_communication_create_conversation_members_table.go`
- `modules/communication/database/migrations/2026_12_13_001320_communication_create_messages_table.go`
- `modules/communication/database/migrations/migrations.go`
- `modules/communication/models/conversation.go`
- `modules/communication/models/conversation_member.go`
- `modules/communication/models/message.go`
- `modules/communication/database/factories/*.go`
- `modules/communication/messaging.go`
- `modules/communication/messaging_test.go`
- `modules/communication/module.go` (daftar tabel)

## 13. Keputusan terbuka

| Item | Status | Pemilik berikutnya |
| --- | --- | --- |
| Permission messaging per role + scope | **`Belum ditetapkan`** | `roles_permissions` v2 |
| Child safety, parent consent, restriction | **`Belum ditetapkan`** | `messaging` v2 + `guardian_management` |
| Conversation type final dan group otomatis | **`Belum ditetapkan`** | `messaging` v2 |
| Attachment, voice/video, scanning | **`Belum ditetapkan`** | `file_documents` |
| Realtime, presence, typing, offline sync | **`Belum ditetapkan`** | `messaging` v2 |
| Read receipt, edit/delete, reaction, pin, mute | **`Belum ditetapkan`** | `messaging` v2 |
| Moderasi, report, block, profanity | **`Belum ditetapkan`** | `messaging` v2 |
| Notifikasi, digest, quiet hours | **`Belum ditetapkan`** | `notifications` v2 |
| Search, schedule, retensi, audit, laporan | **`Belum ditetapkan`** | `messaging` v2 + `audit_logs` |
| UI/portal chat | **`Belum ditetapkan`** | portal terkait |
