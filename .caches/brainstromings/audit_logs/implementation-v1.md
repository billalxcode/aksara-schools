---
title: "Audit Logs Implementation"
feature: "audit_logs"
slug: "audit_logs"
version: "v1"
status: "draft"
created_at: "2026-12-13T01:30:00Z"
updated_at: "2026-12-13T01:30:00Z"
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
  - security
  - compliance
  - teacher
  - developer
priority: "high"
owner: "user"
requested_by: "user"
source: "user_brainstorming_request"
related_features:
  - multi_tenancy
  - roles_permissions
  - security_compliance
  - data_privacy
  - observability_monitoring
dependencies:
  - multi_tenancy
  - roles_permissions
tags:
  - audit
  - compliance
  - history
  - accountability
supersedes: null
superseded_by: null
change_summary: "Spesifikasi implementasi pertama audit_logs: tabel append-only, API pencatatan dengan redaksi field sensitif dan changed_fields, query baca tenant-scoped dengan filter, permission + policy, kriteria, dan rencana test backend untuk AKSAR-74 sampai AKSAR-77."
versioning_policy: "Do not overwrite; create v2/v3 for changes."
---

# Audit Logs — Implementation Specification v1

`.caches/brainstromings/audit_logs/v1.md` belum mencatat keputusan final. Spesifikasi ini membangun mekanik inti audit yang sudah tersirat oleh `database_schema` (append-only, tenant-scoped) dengan **DEFAULT TEKNIS** berlabel. Inventaris event final, retensi, tamper-evidence, dan export tetap **`Belum ditetapkan`**.

## 1. Ringkasan

Tujuan fase ini (backend saja, tanpa halaman baru):

1. Tabel `audit_logs` append-only per sekolah dengan payload JSONB.
2. API `platform.RecordAudit` yang menormalkan payload, meredaksi field sensitif, dan menghitung `changed_fields`.
3. API baca `platform.AuditLogs` tenant-scoped dengan filter dan limit.
4. Permission `platform.audit.view` + policy.
5. Test isolasi sekolah, redaksi, filter, validasi, dan policy.

Fase ini sengaja **tidak** membangun:

- Inventaris event final dan taxonomy resmi.
- Audit otomatis pada semua aksi domain (hanya API yang tersedia).
- Retensi, archival, backup/restore audit, export, dan legal hold.
- Tamper-evident storage, hash chain, signature, atau database trigger anti-update.
- Akses platform admin lintas tenant.
- Search penuh, pagination cursor, UI, dan laporan.
- Actor snapshot lengkap (nama/role saat kejadian) di luar kolom schema.

Semua yang belum diputuskan ditandai **`Belum ditetapkan`**.

## 2. Sumber keputusan dan aturan kepatuhan

| Sumber | Dipakai untuk |
| --- | --- |
| `.caches/brainstromings/audit_logs/v1.md` | Metadata event, redaksi, PII, immutable, retention, filter, export |
| `.caches/brainstromings/database_schema/v1.md` | Kolom `audit_logs`, append-only, polymorphic target tanpa FK |
| `.caches/brainstromings/roles_permissions/v1.md` + `implementation-v1.md` | Permission, policy, tenant isolation |
| `.caches/brainstromings/multi_tenancy/implementation-v1.md` | Tenant context |
| `go.laravel.com v0.3.0` docs | `models.md`, `queries.md`, `schema.md`, `authorization.md`, `testing.md` |

Aturan:

- Keputusan user pada `v1` tidak diubah; belum ada keputusan final yang bisa dilanggar.
- Setiap default teknis diberi label **DEFAULT TEKNIS**.
- Yang tidak diputuskan diberi label **`Belum ditetapkan`**.

## 3. Ruang lingkup dan fase

| Fase | Cakupan | Status |
| --- | --- | --- |
| AKSAR-74 | Spesifikasi ini | Dikerjakan |
| AKSAR-75 | Tabel, model, RecordAudit, AuditLogs, permission, policy, test dasar | Menunggu AKSAR-74 |
| AKSAR-76 | Test matrix redaksi, isolasi, filter, validasi, check proyek | Menunggu AKSAR-75 |
| AKSAR-77 | Review kesiapan, risiko, readback | Menunggu AKSAR-76 |
| Fase lanjutan | Event inventory, integrasi aksi, retensi, export, tamper-evidence, platform view, UI | `Belum ditetapkan` |

## 4. Pemetaan fungsi

| ID | Fungsi | Komponen | Modul |
| --- | --- | --- | --- |
| F1 | Penyimpanan audit append-only | `audit_logs` | `platform` |
| F2 | Pencatatan event | `platform.RecordAudit` | `platform` |
| F3 | Redaksi field sensitif | `platform.RecordAudit` | `platform` |
| F4 | Changed fields | `platform.RecordAudit` | `platform` |
| F5 | Query baca tenant-scoped | `platform.AuditLogs` | `platform` |
| F6 | Permission + policy baca | `platform.PermissionAuditView`, `policies.ViewAudit` | `platform` |
| F7 | Isolasi sekolah | `school_id` dari context + test | `platform` |

## 5. Pengguna dan permission

| Pengguna | Dampak |
| --- | --- |
| `school_admin` | Melihat audit sekolahnya bila role memiliki `platform.audit.view`. |
| Platform admin | Akses lintas tenant **`Belum ditetapkan`**; tanpa membership tetap tidak mendapat akses tenant. |
| Teacher/staff | Hanya bila diberi permission; default tidak. |
| `security` | Memeriksa kelengkapan payload dan redaksi. |
| `developer` | Memanggil `RecordAudit` dari aksi/handler. |
| `compliance` | Menunggu kebijakan retensi. |

- Matrix role `platform.audit.view` **`Belum ditetapkan`**.
- Seeding permission platform **`Belum ditetapkan`**; test membuat baris lewat factory.

## 6. Data dan model

### 6.1 `audit_logs`

| Kolom | Tipe | Constraint |
| --- | --- | --- |
| `id` | bigint identity | PK |
| `school_id` | bigint | NULLABLE FK `schools(id)` cascade |
| `actor_id` | bigint | NULLABLE FK `users(id)` null on delete |
| `actor_type` | varchar(20) | NOT NULL DEFAULT `user` |
| `action` | varchar(120) | NOT NULL |
| `entity_type` | varchar(100) | NULLABLE |
| `entity_id` | varchar(100) | NULLABLE |
| `before` | jsonb | NULLABLE, sudah diredaksi |
| `after` | jsonb | NULLABLE, sudah diredaksi |
| `changed_fields` | jsonb | NULLABLE, array nama field |
| `reason` | varchar(255) | NULLABLE |
| `ip_address` | varchar(45) | NULLABLE |
| `user_agent` | varchar(255) | NULLABLE |
| `correlation_id` | varchar(100) | NULLABLE |
| `source` | varchar(20) | CHECK (`web`, `api`, `cli`, `job`, `webhook`, `system`, `support`), DEFAULT `system` |
| `created_at` | timestamp UTC | NOT NULL |

Index: `school_id, id`, `action`, `actor_id`, `created_at`.

- Tidak ada `updated_at`: baris tidak diubah.
- `entity_type`/`entity_id` polymorphic tanpa FK (sesuai schema).
- `school_id NULL` = event platform/global.

### 6.2 Model

`platform/models.AuditLog` dengan `CreatedAt` saja, tanpa `UpdatedAt`.

## 7. API pencatatan

File: `modules/platform/audit.go`.

```go
type AuditSource string

const (
	AuditSourceWeb     AuditSource = "web"
	AuditSourceAPI     AuditSource = "api"
	AuditSourceCLI     AuditSource = "cli"
	AuditSourceJob     AuditSource = "job"
	AuditSourceWebhook AuditSource = "webhook"
	AuditSourceSystem  AuditSource = "system"
	AuditSourceSupport AuditSource = "support"
)

type AuditEntry struct {
	SchoolID      *int64
	ActorID       *int64
	ActorType     string
	Action        string
	EntityType    string
	EntityID      string
	Before        any
	After         any
	Reason        string
	IPAddress     string
	UserAgent     string
	CorrelationID string
	Source        AuditSource
}

func RecordAudit(ctx context.Context, entry AuditEntry) (*models.AuditLog, error)
```

Aturan:

1. `SchoolID` nil → diambil dari context bila ada; jika tidak ada tetap NULL (event platform).
2. `Action` wajib, pola `^[a-z][a-z0-9_]*(\.[a-z][a-z0-9_]*)+$`, maks 120. **DEFAULT TEKNIS:** nama event `<module>.<entity>.<verb>`.
3. `ActorType` default `user`, maks 20.
4. `Source` kosong → `system`; harus salah satu nilai.
5. `Before`/`After` dinormalkan melalui JSON lalu disimpan.
6. Redaksi rekursif untuk key sensitif (case-insensitive): `password`, `password_confirmation`, `token`, `secret`, `remember_token`, `mfa_secret`, `mfa_secret_encrypted`, `authorization`, `api_key` → `[REDACTED]`.
7. `changed_fields` dihitung dari nilai sebelum redaksi, untuk key top-level yang berbeda, diurutkan.
8. Field panjang dipotong? **`Belum ditetapkan`** untuk dokumen besar; fase ini menyimpan apa adanya.
9. `CreatedAt` diisi `date.Now(ctx).UTC()`.

## 8. API pembacaan

```go
type AuditFilter struct {
	Action     string
	EntityType string
	ActorID    *int64
	Limit      int
}

func AuditLogs(ctx context.Context, filter AuditFilter) ([]models.AuditLog, error)
```

Aturan:

1. Wajib tenant context; hanya baris `school_id` context.
2. Filter opsional exact match.
3. Limit default 50, maks 200, minimum 1.
4. Urut `id DESC`.
5. Pagination cursor **`Belum ditetapkan`**.

## 9. Policy

```go
func ViewAudit(school *platformmodels.School) auth.Ability[appmodels.User]
```

- Wajib `platform.audit.view`.
- Sekolah context harus sama.
- Default deny; tanpa bypass platform admin.

## 10. Immutability dan keamanan

- Tidak ada fungsi update/delete audit di aplikasi.
- Handler sekolah tidak boleh mengekspos mutasi tabel audit.
- Redaksi mencegah password/token tersimpan.
- `school_id` selalu dari context untuk pembacaan; input tidak dapat memilih tenant.
- Tamper-evident, trigger database, dan akses platform lintas tenant **`Belum ditetapkan`**.
- Audit log bukan operational log; tidak memuat secret.

## 11. Risiko dan mitigasi

| Risiko | Dampak | Mitigasi |
| --- | --- | --- |
| Secret tersimpan | Kebocoran | Redaksi + test |
| Event hilang | Compliance | API tersedia; integrasi semua aksi menyusul |
| Cross-tenant read | Data bocor | Context-scoped + test |
| Audit dimutasi | Tidak valid | Tanpa API mutasi; trigger `Belum ditetapkan` |
| Payload besar | Storage | Batas `Belum ditetapkan` |
| Tanpa retensi | Compliance | `Belum ditetapkan` |
| Actor hilang | Jejak lemah | FK null on delete; snapshot `Belum ditetapkan` |

## 12. Kriteria selesai AKSAR-75

- [ ] Migration `audit_logs` berjalan.
- [ ] `RecordAudit` menyimpan sekolah context, action, entity, source, dan payload.
- [ ] Field sensitif diredaksi rekursif.
- [ ] `changed_fields` benar dan terurut.
- [ ] Action/source invalid ditolak `422`.
- [ ] `AuditLogs` hanya sekolah context, filter dan limit bekerja.
- [ ] Tanpa tenant context pada pembacaan ditolak.
- [ ] Policy allow hanya dengan permission dan sekolah sama.
- [ ] Semua check proyek lulus.

## 13. Rencana test

### 13.1 Package `platform`

File: `modules/platform/audit_test.go`, package `platform_test`.

| Test | Isi |
| --- | --- |
| `TestRecordAudit` | Sekolah dari context, field tersimpan, created_at terisi |
| `TestRecordAuditWithoutTenant` | `school_id` NULL |
| `TestRecordAuditRedactsSensitive` | Nested password/token → `[REDACTED]` |
| `TestRecordAuditComputesChangedFields` | Field berbeda terurut; password tetap tercatat namanya |
| `TestRecordAuditRejectsInvalidAction` | `422` |
| `TestRecordAuditRejectsInvalidSource` | `422` |
| `TestRecordAuditDefaultsSource` | `system` |
| `TestAuditLogsAreSchoolScoped` | A tidak melihat B |
| `TestAuditLogsFilters` | Action/entity/actor |
| `TestAuditLogsLimit` | Default dan clamp 200 |
| `TestAuditLogsRequiresTenant` | `ErrNoTenant` |
| `TestViewAuditPolicy` | Allow/deny/other school |

### 13.2 Test yang tidak dijalankan

- Event inventory, retensi, export, tamper-evidence, backup/restore, platform view, UI.

## 14. Rencana implementasi file

- `modules/platform/database/migrations/2026_12_13_000800_platform_create_audit_logs_table.go`
- `modules/platform/database/migrations/migrations.go`
- `modules/platform/models/audit_log.go`
- `modules/platform/database/factories/audit_log.go`
- `modules/platform/audit.go`
- `modules/platform/audit_test.go`
- `modules/platform/module.go` (tabel + permission)
- `policies/school.go`

## 15. Keputusan terbuka

| Item | Status | Pemilik berikutnya |
| --- | --- | --- |
| Inventaris event final | **`Belum ditetapkan`** | `audit_logs` v2 |
| Actor snapshot (nama/role) | **`Belum ditetapkan`** | `audit_logs` v2 |
| Redaksi PII selain secret | **`Belum ditetapkan`** | `data_privacy` |
| Batas ukuran before/after | **`Belum ditetapkan`** | `audit_logs` v2 |
| Retensi, archival, legal hold | **`Belum ditetapkan`** | `audit_logs` v2 + `data_privacy` |
| Export, backup, restore | **`Belum ditetapkan`** | `backup_restore` |
| Tamper-evident, hash chain, trigger | **`Belum ditetapkan`** | `security_compliance` |
| Akses platform lintas tenant | **`Belum ditetapkan`** | `platform_administration` v2 |
| Pagination, search, UI | **`Belum ditetapkan`** | `audit_logs` v2 + portal |
