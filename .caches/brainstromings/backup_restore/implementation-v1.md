---
title: "Backup & Restore Implementation"
feature: "backup_restore"
slug: "backup_restore"
version: "v1"
status: "draft"
created_at: "2026-12-13T03:00:00Z"
updated_at: "2026-12-13T03:00:00Z"
document_type: "implementation_specification"
project: "aksara-schools"
product: "SaaS School Management System"
tenant_model: "school"
architecture: "shared_database_multi_tenant"
scope: "full_feature"
language: "id"
audience:
  - platform_admin
  - school_admin
  - security
  - developer
  - support
priority: "high"
owner: "user"
requested_by: "user"
source: "user_brainstorming_request"
related_features:
  - multi_tenancy
  - data_privacy
  - disaster_recovery
  - audit_logs
  - data_import_export
dependencies:
  - multi_tenancy
  - file_documents
tags:
  - backup
  - restore
  - disaster-recovery
  - retention
supersedes: null
superseded_by: null
change_summary: "Spesifikasi implementasi pertama backup_restore: ledger backup_runs, driver interface yang dapat di-fake, pencatatan sukses/gagal, query tenant vs platform, permission + policy, kriteria, dan rencana test backend untuk AKSAR-89 sampai AKSAR-92."
versioning_policy: "Do not overwrite; create v2/v3 for changes."
---

# Backup & Restore — Implementation Specification v1

`.caches/brainstromings/backup_restore/v1.md` belum mencatat keputusan final. Spesifikasi ini membangun **ledger backup** yang tercantum di `database_schema` dan driver interface yang dapat diuji tanpa menyentuh database nyata. Eksekusi `pg_dump`/restore, enkripsi, retensi, dan DR tetap **`Belum ditetapkan`**.

## 1. Ringkasan

Tujuan fase ini (backend saja, tanpa halaman baru):

1. Tabel `backup_runs` untuk jejak backup platform dan tenant.
2. Driver interface `BackupDriver` dengan implementasi nyata ditunda.
3. `platform.StartBackup`: membuat run, memanggil driver, mencatat sukses/gagal.
4. `platform.BackupRuns`: daftar tenant-scoped atau platform-scoped.
5. Permission `platform.backups.manage` + policy.
6. Test sukses, gagal, isolasi, dan validasi.

Fase ini sengaja **tidak** membangun:

- Eksekusi backup database/file nyata, jadwal, retensi, enkripsi, key management, PITR, RPO/RTO, dan DR.
- Restore penuh, restore per tenant, restore ke staging/tenant baru, restore selektif, atau restore file/config/secrets.
- Verifikasi integritas backup dan restore drill.
- Konflik restore, sequence, audit log, notifikasi, job/webhook deduplication.
- Akses backup oleh school admin, permintaan backup tenant, atau export.
- Audit backup/restore.
- UI/form.

Semua yang belum diputuskan ditandai **`Belum ditetapkan`**.

## 2. Sumber keputusan dan aturan kepatuhan

| Sumber | Dipakai untuk |
| --- | --- |
| `.caches/brainstromings/backup_restore/v1.md` | Daftar pertanyaan dan risiko; belum ada keputusan final |
| `.caches/brainstromings/database_schema/v1.md` | Kolom `backup_runs` |
| `.caches/brainstromings/multi_tenancy/implementation-v1.md` | Tenant context |
| `.caches/brainstromings/security_compliance/implementation-v1.md` | Baseline keamanan dan event |
| `go.laravel.com v0.3.0` docs | `models.md`, `schema.md`, `queries.md`, `testing.md` |

Aturan:

- Keputusan user pada `v1` tidak diubah; belum ada keputusan final yang bisa dilanggar.
- Setiap default teknis diberi label **DEFAULT TEKNIS**.
- Yang tidak diputuskan diberi label **`Belum ditetapkan`**.

## 3. Ruang lingkup dan fase

| Fase | Cakupan | Status |
| --- | --- | --- |
| AKSAR-89 | Spesifikasi ini | Dikerjakan |
| AKSAR-90 | Tabel, model, driver, StartBackup, BackupRuns, permission, policy, test dasar | Menunggu AKSAR-89 |
| AKSAR-91 | Test matrix sukses/gagal/isolasi/validasi, check proyek | Menunggu AKSAR-90 |
| AKSAR-92 | Review kesiapan, risiko, readback | Menunggu AKSAR-91 |
| Fase lanjutan | Eksekusi nyata, restore, retensi, enkripsi, DR, verifikasi, audit, UI | `Belum ditetapkan` |

## 4. Pemetaan fungsi

| ID | Fungsi | Komponen | Modul |
| --- | --- | --- | --- |
| F1 | Ledger backup | `backup_runs` | `platform` |
| F2 | Driver abstraksi | `platform.BackupDriver` | `platform` |
| F3 | Mulai backup | `platform.StartBackup` | `platform` |
| F4 | Daftar backup | `platform.BackupRuns` | `platform` |
| F5 | Permission + policy | `platform.PermissionBackupsManage`, `policies.ManageBackups` | `platform` |
| F6 | Isolasi tenant | `school_id` scoped | `platform` |

## 5. Pengguna dan permission

| Pengguna | Dampak |
| --- | --- |
| `platform_admin` | Menjalankan backup penuh/tenant lewat aksi; gate `RequirePlatformAdmin` saat route dibuat. |
| `school_admin` | Melihat/menjalankan backup sekolahnya bila diberi permission; detail akses **`Belum ditetapkan`**. |
| `support` | Tidak mengakses backup tenant. |
| `security` | Memeriksa tidak ada kebocoran path/secret. |
| `developer` | Memakai driver interface di test. |

- Permission `platform.backups.manage` dideklarasikan; seeding **`Belum ditetapkan`**.
- Matrix role **`Belum ditetapkan`**.

## 6. Data dan model

### 6.1 `backup_runs`

| Kolom | Tipe | Constraint |
| --- | --- | --- |
| `id` | bigint identity | PK |
| `school_id` | bigint | NULLABLE FK `schools(id)` null on delete |
| `type` | varchar(20) | CHECK (`full`, `tenant`) |
| `storage_path` | varchar(255) | NULLABLE |
| `status` | varchar(20) | CHECK (`queued`, `processing`, `completed`, `failed`, `cancelled`), DEFAULT `queued` |
| `started_at` | timestamp UTC | NULLABLE |
| `finished_at` | timestamp UTC | NULLABLE |
| `size_bytes` | bigint | NULLABLE |
| `created_at`, `updated_at` | timestamp UTC | |

Index: `school_id, id`, `status`.

- `school_id NULL` = backup platform penuh.
- Status final fase ini: `processing`, `completed`, `failed`. `queued` dan `cancelled` disediakan untuk scheduler/cancel yang belum dibangun.

### 6.2 Model

`platform/models.BackupRun` dengan enum `BackupType` dan `BackupStatus`, relasi `School`.

## 7. Driver dan aksi

File: `modules/platform/backup.go`.

```go
type BackupDriver interface {
	Backup(ctx context.Context, run *models.BackupRun) (path string, size int64, err error)
}

type BackupInput struct {
	SchoolID *int64
	Type     models.BackupType
}

func StartBackup(ctx context.Context, in BackupInput, driver BackupDriver) (*models.BackupRun, error)
func BackupRuns(ctx context.Context) ([]models.BackupRun, error)
```

Aturan `StartBackup`:

1. Driver nil → `422`.
2. `SchoolID` nil → diambil dari context bila ada; jika tidak ada tetap NULL.
3. Sekolah eksplisit harus ada → `404`.
4. `Type` kosong → `tenant` bila ada sekolah, `full` bila tidak.
5. `full` wajib tanpa sekolah; `tenant` wajib dengan sekolah; selain itu `422`.
6. Run dibuat `processing` dengan `started_at`.
7. Driver dipanggil; sukses → `completed`, `finished_at`, path, size.
8. Driver gagal → `failed`, `finished_at`; run tetap tersimpan dan error dikembalikan.
9. Path dari driver tidak dicetak ke log.

Aturan `BackupRuns`:

1. Ada sekolah di context → hanya run sekolah itu.
2. Tanpa sekolah → hanya run platform (`school_id IS NULL`).
3. Urut terbaru, limit 50.

Implementasi nyata driver (pg_dump, storage, enkripsi) **`Belum ditetapkan`**.

## 8. Policy

File: `policies/school.go`.

```go
func ManageBackups(school *platformmodels.School) auth.Ability[appmodels.User]
```

- Wajib `platform.backups.manage`.
- Sekolah context harus sama.
- Default deny; tanpa bypass platform admin.

## 9. Tenant isolation dan keamanan

- Tenant hanya melihat run sekolahnya; run platform tidak terlihat.
- Platform (tanpa tenant) hanya melihat run platform.
- Path backup tidak dibagikan ke tenant lain.
- Secrets dan isi backup tidak disimpan di tabel ini.
- Enkripsi backup `Belum ditetapkan`.

## 10. Risiko dan mitigasi

| Risiko | Dampak | Mitigasi |
| --- | --- | --- |
| Backup tidak pernah diverifikasi | Tidak dapat restore | Restore drill `Belum ditetapkan` |
| Cross-tenant restore | Kebocoran | Belum ada restore; ledger ter-scope |
| Path bocor | Akses file | Path hanya pada baris sekolah sendiri |
| Secret di path/log | Kebocoran | Driver tidak mencetak; enkripsi nanti |
| Backup gagal diam-diam | Kehilangan data | Status `failed` tersimpan + error |
| Tanpa retensi | Biaya/privasi | `Belum ditetapkan` |

## 11. Kriteria selesai AKSAR-90

- [ ] Migration `backup_runs` berjalan.
- [ ] `StartBackup` sukses mencatat `completed`, path, size, waktu.
- [ ] Driver gagal mencatat `failed` dan mengembalikan error.
- [ ] Tenant/full default dan validasi tipe benar.
- [ ] Sekolah tidak dikenal `404`; driver nil `422`.
- [ ] `BackupRuns` ter-scope tenant atau platform.
- [ ] Policy allow hanya dengan permission dan sekolah sama.
- [ ] Semua check proyek lulus.

## 12. Rencana test

### 12.1 Package `platform`

File: `modules/platform/backup_test.go`, package `platform_test`.

| Test | Isi |
| --- | --- |
| `TestStartBackup` | Sukses, status completed, path/size/waktu |
| `TestStartBackupFailure` | Status failed tersimpan + error |
| `TestStartBackupFullWithoutTenant` | `school_id` NULL |
| `TestStartBackupDefaultsType` | tenant vs full |
| `TestStartBackupRejectsTypeMismatch` | `422` |
| `TestStartBackupRejectsUnknownSchool` | `404` |
| `TestStartBackupRequiresDriver` | `422` |
| `TestBackupRunsTenantScoped` | A vs B |
| `TestBackupRunsPlatformScoped` | Hanya NULL |
| `TestManageBackupsPolicy` | Allow/deny/other school |

### 12.2 Test yang tidak dijalankan

- Backup/restore nyata, PITR, enkripsi, retensi, DR, verifikasi, notifikasi, audit, UI.

## 13. Rencana implementasi file

- `modules/platform/database/migrations/2026_12_13_001100_platform_create_backup_runs_table.go`
- `modules/platform/database/migrations/migrations.go`
- `modules/platform/models/backup_run.go`
- `modules/platform/database/factories/backup_run.go`
- `modules/platform/backup.go`
- `modules/platform/backup_test.go`
- `modules/platform/module.go` (tabel + permission)
- `policies/school.go`

## 14. Keputusan terbuka

| Item | Status | Pemilik berikutnya |
| --- | --- | --- |
| Scope, jadwal, retensi, RPO/RTO, DR | **`Belum ditetapkan`** | `backup_restore` v2 |
| Enkripsi, key management, akses backup | **`Belum ditetapkan`** | `security_compliance` |
| Restore penuh/per tenant/seleptif/staging | **`Belum ditetapkan`** | `backup_restore` v2 |
| Verifikasi integritas dan restore drill | **`Belum ditetapkan`** | `backup_restore` v2 |
| Konflik restore, sequence, job/webhook dedup | **`Belum ditetapkan`** | `backup_restore` v2 |
| Audit backup/restore | **`Belum ditetapkan`** | `audit_logs` |
| UI/form | **`Belum ditetapkan`** | portal terkait |
