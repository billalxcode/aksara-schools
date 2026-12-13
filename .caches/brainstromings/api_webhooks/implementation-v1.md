---
title: "API & Webhooks Implementation"
feature: "api_webhooks"
slug: "api_webhooks"
version: "v1"
status: "draft"
created_at: "2026-12-13T06:40:00Z"
updated_at: "2026-12-13T06:40:00Z"
document_type: "implementation_specification"
project: "aksara-schools"
product: "SaaS School Management System"
tenant_model: "school"
architecture: "shared_database_multi_tenant"
scope: "full_feature"
language: "id"
audience:
  - school_admin
  - platform_admin
  - developer
  - it
  - security
  - integrator
priority: "high"
owner: "user"
requested_by: "user"
source: "user_brainstorming_request"
related_features:
  - multi_tenancy
  - roles_permissions
  - integrations
  - security_compliance
  - audit_logs
dependencies:
  - multi_tenancy
  - roles_permissions
  - audit_logs
tags:
  - api
  - webhooks
  - rest
  - events
  - integrations
supersedes: null
superseded_by: null
change_summary: "Spesifikasi implementasi pertama api_webhooks: API token per sekolah dan user dengan hash SHA-256, guard bearer stateless, issue/revoke, permission + policy, kriteria, dan rencana test backend untuk AKSAR-124 sampai AKSAR-127. Webhook delivery ditunda."
versioning_policy: "Do not overwrite; create v2/v3 for changes."
---

# API & Webhooks — Implementation Specification v1

`.caches/brainstromings/api_webhooks/v1.md` belum mencatat keputusan final. Spesifikasi ini membangun bagian API yang sudah menjadi prasyarat multi-tenancy: **API token tenant** dengan guard bearer stateless. Webhook, scopes, rate limit, versioning, dan dokumentasi tetap **`Belum ditetapkan`**.

## 1. Ringkasan

Tujuan fase ini (backend saja, tanpa halaman baru):

1. Tabel `api_tokens` per sekolah dan user.
2. Token plaintext dibuat sekali, disimpan sebagai hash SHA-256.
3. Guard `identity.APITokenUser` untuk `auth.Via` pada route API.
4. Aksi `IssueAPIToken` dan `RevokeAPIToken`.
5. Permission `identity.api_tokens.manage` + policy.
6. Test hash, guard, expiry, mismatch tenant, revoke, dan policy.

Fase ini sengaja **tidak** membangun:

- Scope/ability per token, service account, token rotation.
- Webhook endpoint, subscription, event, secret, signature, replay protection, retry, delivery log.
- Rate limit, quota plan, idempotency, error format, versioning, docs, SDK, sandbox.
- Route API tenant produk.
- Audit pemakaian token (last used hanya timestamp).
- UI/form.

Semua yang belum diputuskan ditandai **`Belum ditetapkan`**.

## 2. Sumber keputusan dan aturan kepatuhan

| Sumber | Dipakai untuk |
| --- | --- |
| `.caches/brainstromings/api_webhooks/v1.md` | Consumer, resources, auth, scopes, webhook, versioning, security |
| `.caches/brainstromings/multi_tenancy/implementation-v1.md` | Header `X-School-ID`, tenant context, API tenant |
| `.caches/brainstromings/roles_permissions/implementation-v1.md` | Permission, policy, membership |
| `.caches/brainstromings/user_accounts_authentication/implementation-v1.md` | User dan session |
| `go.laravel.com v0.3.0` docs | `authentication.md` (request guard), `hashing.md`, `models.md`, `testing.md` |

Aturan:

- Keputusan user pada `v1` tidak diubah; belum ada keputusan final yang bisa dilanggar.
- Setiap default teknis diberi label **DEFAULT TEKNIS**.
- Yang tidak diputuskan diberi label **`Belum ditetapkan`**.

## 3. Ruang lingkup dan fase

| Fase | Cakupan | Status |
| --- | --- | --- |
| AKSAR-124 | Spesifikasi ini | Dikerjakan |
| AKSAR-125 | Tabel, model, guard, aksi, policy, test dasar | Menunggu AKSAR-124 |
| AKSAR-126 | Test matrix hash/guard/expiry/tenant/revoke/policy, check proyek | Menunggu AKSAR-125 |
| AKSAR-127 | Review kesiapan, risiko, readback | Menunggu AKSAR-126 |
| Fase lanjutan | Scopes, webhook, rate limit, versioning, docs, SDK, sandbox, UI | `Belum ditetapkan` |

## 4. Pemetaan fungsi

| ID | Fungsi | Komponen | Modul |
| --- | --- | --- | --- |
| F1 | Token per tenant/user | `api_tokens` | `identity` |
| F2 | Hash token | SHA-256 hex | `identity` |
| F3 | Issue token | `identity.IssueAPIToken` | `identity` |
| F4 | Revoke token | `identity.RevokeAPIToken` | `identity` |
| F5 | Guard bearer | `identity.APITokenUser` + `auth.Via` | `identity` |
| F6 | Permission + policy | `identity.api_tokens.manage`, `policies.ManageAPITokens` | `identity` |
| F7 | Tenant check | Token `school_id` vs context | `identity` |

## 5. Pengguna dan permission

| Pengguna | Dampak |
| --- | --- |
| `school_admin` | Menerbitkan/mencabut token bila role memiliki `identity.api_tokens.manage`. |
| Guru/staff | Sesuai permission; matrix **`Belum ditetapkan`**. |
| Integrator | Memakai bearer token untuk API tenant. |
| Platform admin | Tidak mendapat token tenant tanpa membership. |
| `security` | Memeriksa hash, expiry, dan tenant mismatch. |

- Permission `identity.api_tokens.manage` masuk katalog identity dan di-seed seeder yang ada.
- Matrix role **`Belum ditetapkan`**.

## 6. Data dan model

### 6.1 `api_tokens`

| Kolom | Tipe | Constraint |
| --- | --- | --- |
| `id` | bigint identity | PK |
| `school_id` | bigint | FK `schools(id)` cascade |
| `user_id` | bigint | FK `users(id)` cascade |
| `name` | varchar(100) | NOT NULL |
| `token_hash` | varchar(64) | NOT NULL UNIQUE |
| `last_used_at` | timestamp UTC | NULLABLE |
| `expires_at` | timestamp UTC | NULLABLE |
| `created_at`, `updated_at` | timestamp UTC | |

Index: `school_id`, `user_id`.

- Plaintext token **tidak pernah** disimpan.
- `token_hash` adalah SHA-256 hex.

### 6.2 Model

`identity/models.APIToken` dengan relasi `School` dan `User`. Field `TokenHash` memakai `json:"-"`.

## 7. Format token

**DEFAULT TEKNIS:**

- Plaintext: `aks_` + 32 byte acak hex (68 karakter).
- Disimpan: `sha256(plaintext)` hex 64 karakter.
- Prefix `aks_` membantu deteksi secret scanning.

## 8. API token

File: `modules/identity/apitokens.go`.

```go
func IssueAPIToken(ctx context.Context, name string, expiresAt *time.Time) (string, *models.APIToken, error)
func RevokeAPIToken(ctx context.Context, tokenID int64) error
func APITokenUser(r *web.Request) (*appmodels.User, error)
```

Aturan issue:

1. Tenant dari context; user saat ini wajib; membership aktif wajib.
2. `name` wajib 1–100.
3. `expiresAt` opsional; bila ada harus di masa depan.
4. Membuat hash, menyimpan baris, dan mengembalikan plaintext sekali.
5. Permission dicek handler/policy sebelum memanggil aksi.

Aturan revoke:

1. Tenant + user saat ini.
2. Token harus milik user dan sekolah context; selain itu `404`.
3. Baris dihapus (hard delete); audit/retensi **`Belum ditetapkan`**.

Aturan guard `APITokenUser`:

1. Membaca `Authorization: Bearer` via `r.BearerToken()`.
2. Tanpa token → `nil, nil` (request ditolak `401` oleh `auth.Via`).
3. Hash token, cari baris.
4. Tidak ada / expired → `nil, nil`.
5. Bila context memiliki sekolah (dari host/header), token `school_id` harus sama; mismatch → `nil, nil`.
6. Memperbarui `last_used_at`.
7. Mengembalikan user pemilik token.
8. Membership tetap diperiksa `identity.RequireMembership` pada route.

## 9. Policy

File: `modules/identity/policies/apitoken.go`.

```go
func ManageAPITokens() auth.Ability[appmodels.User]
```

- Wajib `identity.api_tokens.manage`.
- Scope sekolah diperiksa context oleh aksi tenant.
- Default deny.

## 10. Tenant isolation dan keamanan

- Token terikat satu sekolah dan satu user.
- Guard menolak token pada host/tenant lain.
- Hash mencegah token mentah bocor dari database.
- Plaintext hanya dikembalikan sekali.
- Token bukan session; stateless.
- `last_used_at` bukan audit lengkap.

## 11. Risiko dan mitigasi

| Risiko | Dampak | Mitigasi |
| --- | --- | --- |
| Token bocor | Akses ilegal | Hash + sekali tampil + revoke |
| Cross-tenant token | Kebocoran | school_id check + membership |
| Token kedaluwarsa dipakai | Akses ilegal | Cek expires_at |
| Token tanpa expiry | Akses lama | Opsional; kebijakan `Belum ditetapkan` |
| Scope berlebih | Akses luas | Scopes `Belum ditetapkan` |
| Tanpa rate limit | Abuse | `Belum ditetapkan` |
| Tanpa audit | Tidak terlacak | `Belum ditetapkan` |

## 12. Kriteria selesai AKSAR-125

- [ ] Migration `api_tokens` berjalan.
- [ ] Issue menyimpan hash, bukan plaintext, dan mengembalikan plaintext.
- [ ] Guard menerima token valid dan menolak yang salah/expired/tenant mismatch.
- [ ] `last_used_at` diperbarui.
- [ ] Revoke hanya pemilik; lainnya `404`.
- [ ] Issue tanpa tenant/user/membership ditolak.
- [ ] Policy allow hanya dengan permission.
- [ ] Semua check proyek lulus.

## 13. Rencana test

### 13.1 Package `identity`

File: `modules/identity/apitokens_test.go`, package `identity_test`.

| Test | Isi |
| --- | --- |
| `TestIssueAPIToken` | Plaintext format, hash tersimpan, bukan plaintext |
| `TestIssueRequiresTenant` | Error tanpa tenant |
| `TestIssueRequiresMembership` | `403` |
| `TestIssueValidatesNameAndExpiry` | `422` |
| `TestAPITokenGuard` | Token valid → user + last used |
| `TestAPITokenGuardRejectsUnknown` | `nil, nil` |
| `TestAPITokenGuardRejectsExpired` | `nil, nil` |
| `TestAPITokenGuardRejectsTenantMismatch` | `nil, nil` |
| `TestAPITokenGuardRejectsRevoked` | `nil, nil` |
| `TestRevokeAPIToken` | Hilang; user lain `404` |
| `TestTokenHashIsUnique` | Unique violation |
| `TestManageAPITokensPolicy` | Allow/deny |

### 13.2 Test yang tidak dijalankan

- Scopes, rotation, webhook, rate limit, versioning, docs, SDK, sandbox, audit, UI.

## 14. Rencana implementasi file

- `modules/identity/database/migrations/2026_12_13_001800_identity_create_api_tokens_table.go`
- `modules/identity/database/migrations/migrations.go`
- `modules/identity/models/api_token.go`
- `modules/identity/database/factories/api_token.go`
- `modules/identity/apitokens.go`
- `modules/identity/apitokens_test.go`
- `modules/identity/permissions/catalog.go` (permission baru)
- `modules/identity/policies/apitoken.go`
- `modules/identity/module.go` (tabel)

## 15. Keputusan terbuka

| Item | Status | Pemilik berikutnya |
| --- | --- | --- |
| API resources dan operations | **`Belum ditetapkan`** | `api_webhooks` v2 |
| API style dan versioning | **`Belum ditetapkan`** | `api_webhooks` v2 |
| Token scopes/abilities | **`Belum ditetapkan`** | `api_webhooks` v2 |
| Service account | **`Belum ditetapkan`** | `api_webhooks` v2 |
| Rate limit dan quota | **`Belum ditetapkan`** | `api_webhooks` v2 + `subscription_billing` |
| Webhook event, secret, signature, retry | **`Belum ditetapkan`** | `api_webhooks` v2 |
| Idempotency dan error format | **`Belum ditetapkan`** | `api_webhooks` v2 |
| Docs, SDK, sandbox | **`Belum ditetapkan`** | `api_webhooks` v2 |
| Audit token | **`Belum ditetapkan`** | `audit_logs` |
| UI token management | **`Belum ditetapkan`** | portal terkait |
