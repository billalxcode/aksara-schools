---
title: "Platform Administration Implementation"
feature: "platform_administration"
slug: "platform_administration"
version: "v1"
status: "draft"
created_at: "2026-12-12T16:05:00Z"
updated_at: "2026-12-12T16:05:00Z"
document_type: "implementation_specification"
project: "aksara-schools"
product: "SaaS School Management System"
tenant_model: "school"
architecture: "shared_database_multi_tenant"
scope: "full_feature"
language: "id"
audience:
  - platform_admin
  - support
  - security
  - finance
  - developer
priority: "high"
owner: "user"
requested_by: "user"
source: "user_brainstorming_request"
related_features:
  - platform_admin_portal
  - multi_tenancy
  - subscription_billing
  - audit_logs
  - observability_monitoring
dependencies:
  - multi_tenancy
  - roles_permissions
  - audit_logs
tags:
  - superadmin
  - platform
  - saas
  - administration
supersedes: null
superseded_by: null
change_summary: "Spesifikasi implementasi pertama platform_administration: identitas platform admin terpisah dari role sekolah, tabel platform_admins, helper context, middleware, CLI grant/revoke, larangan impersonation dan break-glass, kriteria, dan rencana test backend untuk AKSAR-39 sampai AKSAR-42."
versioning_policy: "Do not overwrite; create v2/v3 for changes."
---

# Platform Administration — Implementation Specification v1

Spesifikasi ini menerjemahkan keputusan user pada `.caches/brainstromings/platform_administration/v1.md` menjadi rancangan implementasi backend untuk tugas AKSAR-39 sampai AKSAR-42.

## 1. Ringkasan

Tujuan fase ini (backend saja, tanpa halaman baru):

1. Identitas platform admin yang terpisah dari role sekolah.
2. Tabel `platform_admins` dengan role platform minimal dan status aktif.
3. Helper context: `WithPlatformAdmin`, `PlatformAdminFrom`, `IsPlatformAdmin`, `HasPlatformRole`.
4. Middleware `RequirePlatformAdmin` untuk route platform.
5. Command CLI `platform:admin` untuk grant/update/revoke.
6. Test: pemisahan akses platform vs tenant, tanpa impersonation/break-glass, role support tidak mendapat akses admin penuh bila route memintanya.

Fase ini sengaja **tidak** membangun:

- UI/portal admin platform.
- Tenant lifecycle management (suspend, reactivate, archive, delete, export) dan status enum lengkap.
- Plans, subscriptions, kontrak, invoice, pembayaran, diskon, refund.
- Announcement, incident, maintenance, status page, support inbox.
- Metrics, reports, dashboard.
- Audit log dan security events (menunggu `audit_logs`).
- Dual approval, break-glass, dan reason workflow.
- Queue/job inspection, email/SMS delivery logs, webhook health, backup status.
- Template global dan localization strings.
- Impersonation, read-only tenant view, atau akses data tenant oleh support (secara keputusan: tidak dibangun).

Semua yang belum diputuskan ditandai **`Belum ditetapkan`**.

## 2. Sumber keputusan dan aturan kepatuhan

| Sumber | Dipakai untuk |
| --- | --- |
| `.caches/brainstromings/platform_administration/v1.md` | Internal platform roles, least privilege, dual approval, support ticket only, larangan impersonation/break-glass, tenant lifecycle, billing, announcement, audit, metrics |
| `.caches/brainstromings/roles_permissions/v1.md` + `implementation-v1.md` | Pemisahan platform vs school roles, permission, default deny |
| `.caches/brainstromings/multi_tenancy/v1.md` + `implementation-v1.md` | Tenant context, platform admin tanpa akses tenant |
| `.caches/brainstromings/user_accounts_authentication/v1.md` + `implementation-v1.md` | Akun user global, login, session |
| `.caches/brainstromings/database_schema/v1.md` | Tabel platform dan users |
| `go.laravel.com v0.3.0` docs | `authentication.md`, `authorization.md`, `console.md`, `models.md`, `schema.md`, `testing.md` |

Aturan:

- Keputusan user pada `v1` tidak diubah.
- Setiap default teknis diberi label **DEFAULT TEKNIS**.
- Yang tidak diputuskan diberi label **`Belum ditetapkan`**.

## 3. Ruang lingkup dan fase

| Fase | Cakupan | Status |
| --- | --- | --- |
| AKSAR-39 | Spesifikasi ini | Dikerjakan |
| AKSAR-40 | Tabel, model, context, middleware, command, test dasar | Menunggu AKSAR-39 |
| AKSAR-41 | Test matrix platform vs tenant, role, revoke, check proyek | Menunggu AKSAR-40 |
| AKSAR-42 | Review kesiapan, risiko, readback | Menunggu AKSAR-41 |
| Fase lanjutan | Portal, lifecycle tenant, billing, announcement, incident, support, metrics, audit, approval | `Belum ditetapkan` |

## 4. Pemetaan fungsi

| ID | Fungsi | Komponen | Modul |
| --- | --- | --- | --- |
| F1 | Identitas platform admin | `platform_admins` | `platform` |
| F2 | Context platform admin | `platform.WithPlatformAdmin`, `PlatformAdminFrom` | `platform` |
| F3 | Cek role platform | `platform.IsPlatformAdmin`, `HasPlatformRole` | `platform` |
| F4 | Gate route platform | `platform.RequirePlatformAdmin` | `platform` |
| F5 | Grant/revoke CLI | command `platform:admin` | core `commands` |
| F6 | Pemisahan dari role sekolah | Platform admin bukan membership; tidak ada akses tenant | `platform`, `identity` |
| F7 | Larangan impersonation/break-glass | Tidak ada fungsi atau route-nya | `platform` |

## 5. Pengguna dan permission

| Pengguna | Dampak |
| --- | --- |
| `platform_admin` | Dapat melewati gate route platform; tidak mendapat akses data tenant tanpa membership. |
| `platform_support` | Hanya route support; tidak boleh melewati gate admin penuh. Support ticket only. |
| `school_admin` | Tidak memiliki akses platform kecuali diberi baris `platform_admins`. |
| Guru/staff/siswa/orang tua | Tidak ada akses platform. |
| `security` | Memeriksa pemisahan akses dan tidak ada impersonation. |
| `developer` | Memakai helper dan command. |

Role platform yang dibangun pada fase ini: **DEFAULT TEKNIS** `admin` dan `support`. Daftar role internal final (finance, billing, sales, customer success, security, compliance, audit, engineering, operations, SRE, content, localization, template) **`Belum ditetapkan`**.

## 6. Data dan model

### 6.1 `platform_admins`

| Kolom | Tipe | Constraint |
| --- | --- | --- |
| `id` | bigint identity | PK |
| `user_id` | bigint | FK `users(id)` cascade, UNIQUE |
| `role` | varchar(20) | CHECK (`admin`, `support`) |
| `is_active` | boolean | NOT NULL DEFAULT true |
| `created_at`, `updated_at` | timestamp UTC | |

- Satu user maksimal satu baris platform admin.
- Tidak ada `school_id`: platform admin bukan data tenant.
- Menonaktifkan akses memakai `is_active = false`, bukan menghapus baris.

### 6.2 Model

`platform/models.PlatformAdmin`:

```go
type PlatformRole string

const (
	PlatformRoleAdmin   PlatformRole = "admin"
	PlatformRoleSupport PlatformRole = "support"
)

type PlatformAdmin struct {
	ID        int64
	UserID    int64
	Role      PlatformRole
	IsActive  bool
	CreatedAt time.Time
	UpdatedAt time.Time

	User *appmodels.User `model:"belongs_to"`
}
```

Catatan: model platform mengimpor `app/models.User`. Arah import ini sudah dipakai `identity` dan tidak membentuk cycle karena `models` tidak mengimpor modul.

## 7. Context dan middleware

File: `modules/platform/platform_admin.go`.

```go
type platformAdminKey struct{}

func WithPlatformAdmin(ctx context.Context, admin *models.PlatformAdmin) context.Context
func PlatformAdminFrom(ctx context.Context) (*models.PlatformAdmin, bool)
func IsPlatformAdmin(ctx context.Context) bool
func HasPlatformRole(ctx context.Context, role models.PlatformRole) bool
```

Middleware:

```go
type RequirePlatformAdmin struct {
	Roles []models.PlatformRole // empty allows any active platform admin
}

func (m RequirePlatformAdmin) Handle(r *web.Request, next web.Next) *web.Response
```

Aturan:

1. Wajib user terautentikasi; guest → `401` JSON / redirect login.
2. Baris `platform_admins` untuk user harus ada dan `is_active = true`; selain itu `403`.
3. Bila `Roles` diisi, role harus salah satu; selain itu `403`.
4. Baris admin dimasukkan ke context.
5. Middleware tidak memuat tenant dan tidak memberi `school` context.
6. `platform_admin` tidak melewati `identity.RequireMembership` pada route tenant.

## 8. Command CLI

File: `commands/platform_admin.go`.

```shell
laravel platform:admin --email=admin@example.com --role=admin
laravel platform:admin --email=support@example.com --role=support
laravel platform:admin --email=admin@example.com --revoke
```

Aturan:

- User dicari berdasarkan email global; tidak ditemukan → error.
- `--role` wajib kecuali `--revoke`.
- Grant membuat baris atau mengaktifkan/mengubah role.
- `--revoke` menetapkan `is_active = false`.
- Command mencetak ringkasan tanpa data sensitif.
- Command adalah trust boundary server; approval/dual control **`Belum ditetapkan`**.

## 9. Pemisahan akses

- Platform admin tanpa membership tetap `403` pada probe tenant.
- Member sekolah tanpa baris platform admin tetap `403` pada route platform.
- Platform admin tidak dapat memilih tenant dari input.
- Tidak ada impersonation, break-glass, atau read-only tenant view.
- Support hanya mengakses tiket; fitur tiket belum dibangun.

## 10. Keamanan

- Least privilege lewat role minimal.
- Default deny pada middleware.
- Tidak ada bypass `platform_admin` pada tenant gate.
- Grant/revoke hanya via CLI server pada fase ini.
- Audit grant/revoke menunggu `audit_logs`.
- Data tenant tidak pernah dimuat oleh middleware platform.

## 11. Risiko dan mitigasi

| Risiko | Dampak | Mitigasi |
| --- | --- | --- |
| Platform admin mendapat akses tenant | Data bocor | Tanpa school context; test probe tetap 403 |
| Role escalation | Akses berlebih | Role enum + gate `Roles` + default deny |
| Akun nonaktif tetap masuk | Akses berlanjut | Cek `is_active` + test |
| Grant tanpa jejak | Tidak terlacak | Audit menyusul; CLI trust boundary |
| Support melihat data tenant | Pelanggaran privacy | Tidak ada fungsi; test tidak ada bypass |
| Duplikasi baris | Ambigu | UNIQUE(user_id) |

## 12. Kriteria selesai AKSAR-40

- [ ] Migration `platform_admins` berjalan dengan UNIQUE(user_id) dan CHECK role.
- [ ] Model, factory, dan context helper berfungsi.
- [ ] Middleware allow untuk admin aktif; deny guest, non-admin, admin nonaktif, dan role yang tidak diminta.
- [ ] Platform admin tanpa membership tetap ditolak pada route tenant.
- [ ] Command grant/update/revoke berjalan.
- [ ] Tidak ada fungsi impersonation/break-glass.
- [ ] Semua check proyek lulus.

## 13. Rencana test

### 13.1 Package `platform`

File: `modules/platform/platform_admin_test.go`, package `platform_test`.

| Test | Isi |
| --- | --- |
| `TestPlatformAdminContext` | With/From/Is/HasRole |
| `TestRequirePlatformAdminAllowsActiveAdmin` | `204` |
| `TestRequirePlatformAdminDeniesGuest` | `401`/redirect |
| `TestRequirePlatformAdminDeniesSchoolMember` | `403` |
| `TestRequirePlatformAdminDeniesInactiveAdmin` | `403` |
| `TestRequirePlatformAdminChecksRole` | support ditolak gate admin, diterima gate support |
| `TestPlatformAdminHasNoTenantAccess` | Probe tenant tetap `403` tanpa membership |
| `TestPlatformAdminRowIsUniquePerUser` | Unique violation |

### 13.2 Command test

File: `tests/feature/platform_admin_test.go`.

| Test | Isi |
| --- | --- |
| `TestGrantPlatformAdmin` | Command membuat baris |
| `TestRevokePlatformAdmin` | `is_active = false` |
| `TestGrantUnknownUserFails` | Command gagal |

### 13.3 Test yang tidak dijalankan

- Portal, lifecycle tenant, billing, announcement, incident, support inbox, metrics, audit, approval, break-glass (tidak akan dibangun).

## 14. Rencana implementasi file

- `modules/platform/database/migrations/2026_12_12_000310_platform_create_platform_admins_table.go`
- `modules/platform/database/migrations/migrations.go`
- `modules/platform/models/platform_admin.go`
- `modules/platform/database/factories/platform_admin.go`
- `modules/platform/platform_admin.go`
- `modules/platform/platform_admin_test.go`
- `commands/platform_admin.go`
- `commands/commands.go`
- `tests/feature/platform_admin_test.go`

## 15. Keputusan terbuka

| Item | Status | Pemilik berikutnya |
| --- | --- | --- |
| Daftar role platform final | **`Belum ditetapkan`** | `platform_administration` v2 |
| Permission per aksi platform | **`Belum ditetapkan`** | `platform_administration` v2 |
| Dual approval dan reason workflow | **`Belum ditetapkan`** | `platform_administration` v2 |
| Portal admin platform | **`Belum ditetapkan`** | `platform_admin_portal` |
| Tenant lifecycle management | **`Belum ditetapkan`** | `platform_administration` v2 + `tenant_provisioning` v2 |
| Billing/contract/invoice | **`Belum ditetapkan`** | `subscription_billing` |
| Announcement/incident/maintenance/support | **`Belum ditetapkan`** | `platform_administration` v2 |
| Metrics/reports | **`Belum ditetapkan`** | `reporting_analytics` |
| Audit dan security events | **`Belum ditetapkan`** | `audit_logs` |
