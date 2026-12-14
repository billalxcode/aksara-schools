---
title: "Data Migration Implementation"
feature: "data_migration"
slug: "data_migration"
version: "v1"
status: "draft"
created_at: "2026-12-15T12:00:00Z"
updated_at: "2026-12-15T12:00:00Z"
document_type: "implementation_specification"
project: "aksara-schools"
product: "SaaS School Management System"
tenant_model: "school"
architecture: "shared_database_multi_tenant"
scope: "full_feature"
language: "id"
audience: [school_admin, registrar, platform_admin, it, finance, teacher, developer, support]
priority: "high"
owner: "user"
requested_by: "user"
source: "user_brainstorming_request"
related_features: [data_import_export, backup_restore, tenant_provisioning, testing_quality_assurance]
dependencies: [data_import_export, backup_restore]
tags: [migration, onboarding, legacy-systems, data-cleansing]
supersedes: null
superseded_by: null
change_summary: "Spesifikasi implementasi pertama data_migration: ledger data_migration_runs per sekolah dengan sumber, file sumber opsional, mapping kolom, status running/completed/failed, hitungan, waktu, error, API mulai/selesai/gagal/daftar, permission view/manage, kriteria, dan rencana test backend untuk AKSAR-434 sampai AKSAR-437. Eksekusi impor nyata ditunda ke data_import_export."
versioning_policy: "Do not overwrite; create v2/v3 for changes."
---

# Data Migration Implementation Specification v1

## 1. Ringkasan

Fase ini membangun ledger migrasi data per sekolah:

1. Tabel `data_migration_runs` di modul `automation`.
2. Sumber sistem, file sumber opsional (modul dokumen), mapping kolom, status, hitungan, waktu, dan error.
3. API `StartDataMigration`, `CompleteDataMigration`, `FailDataMigration`, `DataMigrationRuns`.
4. Mapping dan hitungan dinormalkan serta dibatasi ukurannya.
5. Permission `automation.data_migration.view`/`manage` + policy.
6. Test validasi, isolasi file/sekolah, penyelesaian, kegagalan, dan policy.

Tidak dibangun: eksekusi impor nyata (parser CSV/XLSX ke domain), cleansing/transformasi otomatis, validasi baris, rollback, dry run, checklist onboarding, laporan, audit, UI.

Semua yang belum diputuskan ditandai **`Belum ditetapkan`**.

## 2. Sumber keputusan

| Sumber | Dipakai untuk |
| --- | --- |
| `.caches/brainstromings/data_migration/v1.md` | Source systems, domain wajib/opsional, format, mapping, cleansing, validation, rollback, per-tenant, checklist, support |
| `.caches/brainstromings/data_import_export/implementation-v1.md` | Mesin CSV dan pola impor |
| `.caches/brainstromings/file_documents/implementation-v1.md` | File sumber |
| `go.laravel.com v0.3.0` docs | `models.md`, `schema.md`, `testing.md` |

`v1.md` belum memuat keputusan final; slice mengikuti tabel `data_migration_runs` di `database_schema` dan default teknis berlabel.

## 3. Fase

| Fase | Cakupan | Status |
| --- | --- | --- |
| AKSAR-434 | Spesifikasi ini | Dikerjakan |
| AKSAR-435 | Tabel, model, API, permission, policy, test dasar | Menunggu AKSAR-434 |
| AKSAR-436 | Test matrix validasi/status/isolasi, check proyek | Menunggu AKSAR-435 |
| AKSAR-437 | Review kesiapan, risiko, readback | Menunggu AKSAR-436 |
| Lanjutan | Eksekusi impor, cleansing, dry run, rollback, checklist, laporan, audit, UI | `Belum ditetapkan` |

## 4. Fungsi

| ID | Fungsi | Komponen | Modul |
| --- | --- | --- | --- |
| F1 | Ledger migrasi | `data_migration_runs` | `automation` |
| F2 | Mulai | `StartDataMigration` | `automation` |
| F3 | Selesai/gagal | `CompleteDataMigration`, `FailDataMigration` | `automation` |
| F4 | Daftar | `DataMigrationRuns` | `automation` |
| F5 | Permission + policy | `ViewDataMigration`/`ManageDataMigration` | `automation` |

## 5. Pengguna dan permission

| Pengguna | Dampak |
| --- | --- |
| `school_admin` | Memulai/menyelesaikan migrasi bila role memiliki permission. |
| IT/support | Sesuai permission; matrix **`Belum ditetapkan`**. |
| Platform admin | Melihat lintas tenant `Belum ditetapkan`. |
| Finance/registrar | Menyediakan sumber data; akses ledger sesuai permission. |

Permission `automation.data_migration.view`/`manage` dideklarasikan; seeding **`Belum ditetapkan`**; matrix **`Belum ditetapkan`**.

## 6. Data dan model

### 6.1 `data_migration_runs`

| Kolom | Tipe | Constraint |
| --- | --- | --- |
| `id` | bigint identity | PK |
| `school_id` | bigint | FK cascade |
| `source_system` | varchar(100) | NOT NULL |
| `source_file_id` | bigint | NULLABLE FK `files(id)` null on delete |
| `mapping` | jsonb | NULLABLE (map kolom sumber → target) |
| `status` | varchar(20) | CHECK (`pending`, `running`, `completed`, `failed`), DEFAULT `pending` |
| `counts` | jsonb | NULLABLE (mis. imported/failed/skipped) |
| `started_at` | timestamp UTC | NULLABLE |
| `finished_at` | timestamp UTC | NULLABLE |
| `error` | text | NULLABLE |
| `created_by` | bigint | NULLABLE FK `users(id)` null on delete |
| `created_at`, `updated_at` | timestamp UTC | |

Index: `school_id, status`, `source_file_id`.

### 6.2 Model

`automation/models.DataMigrationRun` dengan enum `DataMigrationStatus`, relasi `School`, `SourceFile`, `Creator`.

## 7. API

File: `modules/automation/data_migration.go`.

```go
type DataMigrationInput struct {
	SourceSystem string
	SourceFileID *int64
	Mapping      map[string]string
	CreatedBy    *int64
}

func StartDataMigration(ctx context.Context, in DataMigrationInput) (*models.DataMigrationRun, error)
func CompleteDataMigration(ctx context.Context, id int64, counts map[string]int) (*models.DataMigrationRun, error)
func FailDataMigration(ctx context.Context, id int64, message string) (*models.DataMigrationRun, error)
func DataMigrationRuns(ctx context.Context) ([]models.DataMigrationRun, error)
```

Aturan:

1. Sekolah dari context; semua baris school-scoped.
2. `source_system` wajib 1–100; file sumber bila ada harus file sekolah context → `404`.
3. Mapping maks 200 entri; key/value di-trim, key 1–100, value maks 100; total JSON maks 16 KiB → `422`.
4. Mulai → status `running`, `started_at` sekarang.
5. Selesai/gagal hanya dari `running` → `422`; `counts` maks 50 entri, key pola `^[a-z][a-z0-9_]*$` maks 60, value 0–1.000.000.000 → `422`; mengisi `finished_at`; gagal mengisi error 1–2000.
6. Daftar urut terbaru, school-scoped.
7. Tidak ada eksekusi impor pada fase ini.

## 8. Policy

File: `policies/school.go`.

```go
func ViewDataMigration(school *platformmodels.School) auth.Ability[appmodels.User]
func ManageDataMigration(school *platformmodels.School) auth.Ability[appmodels.User]
```

- View wajib `automation.data_migration.view`; manage wajib `automation.data_migration.manage`.
- Sekolah context sama; default deny.

## 9. Tenant isolation dan keamanan

- Ledger dan file sumber selalu sekolah context.
- Mapping/hitungan tidak boleh memuat PII; nilai dibatasi.
- Error message tidak boleh memuat secret/PII (tanggung jawab pemanggil).

## 10. Risiko dan mitigasi

| Risiko | Dampak | Mitigasi |
| --- | --- | --- |
| Lintas sekolah | Kebocoran data migrasi | Context + FK + test |
| File sekolah lain | Kebocoran dokumen | Scoped lookup + test |
| Mapping besar | Penyalahgunaan storage | Batas ukuran + test |
| Status liar | Ledger tidak konsisten | Transisi terbatas |
| Tanpa eksekusi | Migrasi tidak nyata | Fase `data_import_export` |
| Tanpa audit | Tidak terlacak | `Belum ditetapkan` |

## 11. Kriteria selesai AKSAR-435

- [ ] Migration `data_migration_runs` berjalan.
- [ ] Start mengisi sumber, file, mapping, status running, waktu.
- [ ] File sekolah lain `404`; sumber kosong `422`; mapping terlalu besar `422`.
- [ ] Complete mengisi counts + status + waktu; kedua `422`.
- [ ] Fail mengisi error + status + waktu; kedua `422`.
- [ ] Counts invalid `422`.
- [ ] Daftar ter-scope.
- [ ] Policy view/manage allow/deny benar.
- [ ] Semua check proyek lulus.

## 12. Rencana test

### 12.1 Package `automation`

File: `modules/automation/data_migration_test.go`, package `automation_test`.

| Test | Isi |
| --- | --- |
| `TestStartDataMigration` | Tersimpan + mapping + running |
| `TestStartValidates` | Sumber kosong/panjang, mapping besar `422` |
| `TestSourceFileIsSchoolScoped` | `404` |
| `TestCompleteDataMigration` | Counts + status + waktu; kedua `422` |
| `TestFailDataMigration` | Error + status + waktu; kedua `422` |
| `TestCompleteValidatesCounts` | `422` |
| `TestMigrationIsSchoolScoped` | `404` |
| `TestDataMigrationRunsList` | Isolasi + urutan |
| `TestViewDataMigrationPolicy` | Allow/deny |
| `TestManageDataMigrationPolicy` | Allow/deny |

### 12.2 Test yang tidak dijalankan

- Eksekusi impor, cleansing, transformasi, validasi baris, dry run, rollback, checklist onboarding, laporan, audit, UI.

## 13. Rencana implementasi file

- `modules/automation/database/migrations/2026_12_15_007100_automation_create_data_migration_runs_table.go`
- `modules/automation/database/migrations/migrations.go`
- `modules/automation/models/data_migration_run.go`
- `modules/automation/data_migration.go`
- `modules/automation/data_migration_test.go`
- `modules/automation/module.go` (tabel + permission)
- `policies/school.go`

## 14. Keputusan terbuka

| Item | Status | Pemilik berikutnya |
| --- | --- | --- |
| Source systems dan domain migrasi | **`Belum ditetapkan`** | `data_migration` v2 |
| Format sumber resmi | **`Belum ditetapkan`** | `data_import_export` |
| Cleansing, transformasi, validasi baris | **`Belum ditetapkan`** | `data_import_export` |
| Dry run, rollback, idempotency | **`Belum ditetapkan`** | `data_migration` v2 |
| Mapping tersimpan/template | **`Belum ditetapkan`** | `data_import_export` |
| Checklist onboarding | **`Belum ditetapkan`** | `onboarding_help_support` |
| Laporan dan audit | **`Belum ditetapkan`** | `audit_logs` |
| UI/form | **`Belum ditetapkan`** | portal terkait |
