---
title: "Observability & Monitoring Implementation"
feature: "observability_monitoring"
slug: "observability_monitoring"
version: "v1"
status: "draft"
created_at: "2026-12-15T09:00:00Z"
updated_at: "2026-12-15T09:00:00Z"
document_type: "implementation_specification"
project: "aksara-schools"
product: "SaaS School Management System"
tenant_model: "school"
architecture: "shared_database_multi_tenant"
scope: "full_feature"
language: "id"
audience: [platform_admin, school_admin, developer, security, support, sre]
priority: "high"
owner: "user"
requested_by: "user"
source: "user_brainstorming_request"
related_features: [audit_logs, security_compliance, performance_scalability, testing_quality_assurance, release_management]
dependencies: []
tags: [observability, monitoring, logs, metrics, tracing]
supersedes: null
superseded_by: null
change_summary: "Spesifikasi implementasi pertama observability_monitoring: ledger job_runs per tenant atau platform dengan start/finish, status, error, filter dan limit, permission view + policy, kriteria, dan rencana test backend untuk AKSAR-419 sampai AKSAR-422. Metrics, tracing, alert, uptime, dan dashboard ditunda."
versioning_policy: "Do not overwrite; create v2/v3 for changes."
---

# Observability & Monitoring Implementation Specification v1

## 1. Ringkasan

Fase ini membangun backend jejak eksekusi job per sekolah/platform:

1. Tabel `job_runs` di modul `automation`.
2. `StartJobRun`, `FinishJobRun`, `JobRuns` dengan filter nama/status/limit.
3. Isolasi tenant: job sekolah hanya terlihat pada sekolah itu; job platform (`school_id NULL`) hanya pada context platform.
4. Permission `automation.job_runs.view` + policy `ViewJobRuns`.
5. Test start/finish sukses/gagal, isolasi, filter, limit, validasi, dan policy.

Tidak dibangun: structured/request logging policy, log redaction, metrics, tracing, error tracking, uptime check, alert, incident response, dashboard, retention, dan UI.

Semua yang belum diputuskan ditandai **`Belum ditetapkan`**.

## 2. Sumber keputusan

| Sumber | Dipakai untuk |
| --- | --- |
| `.caches/brainstromings/observability_monitoring/v1.md` | Logging, metrics, traces, errors, uptime, jobs, per-tenant health, alerts, incident, retention, privacy |
| `.caches/brainstromings/audit_logs/implementation-v1.md` | Pemisahan operational log vs audit |
| `.caches/brainstromings/database_schema/v1.md` | `job_runs` |
| `go.laravel.com v0.3.0` docs | `models.md`, `schema.md`, `testing.md` |

`v1.md` belum memuat keputusan final; slice mengikuti tabel `job_runs` di schema dan default teknis berlabel.

## 3. Fase

| Fase | Cakupan | Status |
| --- | --- | --- |
| AKSAR-419 | Spesifikasi ini | Dikerjakan |
| AKSAR-420 | Tabel, model, API, permission, policy, test dasar | Menunggu AKSAR-419 |
| AKSAR-421 | Test matrix isolasi/status/filter, check proyek | Menunggu AKSAR-420 |
| AKSAR-422 | Review kesiapan, risiko, readback | Menunggu AKSAR-421 |
| Lanjutan | Logging policy, metrics, tracing, error tracking, uptime, alert, incident, dashboard, retention, UI | `Belum ditetapkan` |

## 4. Fungsi

| ID | Fungsi | Komponen | Modul |
| --- | --- | --- | --- |
| F1 | Ledger job | `job_runs` | `automation` |
| F2 | Mulai | `StartJobRun` | `automation` |
| F3 | Selesai | `FinishJobRun` | `automation` |
| F4 | Daftar | `JobRuns` | `automation` |
| F5 | Permission + policy | `automation.job_runs.view`, `policies.ViewJobRuns` | `automation` |

## 5. Pengguna dan permission

| Pengguna | Dampak |
| --- | --- |
| Platform admin | Melihat job platform tanpa tenant context. |
| `school_admin` | Melihat job sekolahnya bila role memiliki permission. |
| Developer/support | Sesuai permission; matrix **`Belum ditetapkan`**. |
| SRE | Metrics/alert `Belum ditetapkan`. |

Writing job runs adalah kode server (tanpa permission). Reading memakai permission khusus.

## 6. Data dan model

### 6.1 `job_runs`

| Kolom | Tipe | Constraint |
| --- | --- | --- |
| `id` | bigint identity | PK |
| `school_id` | bigint | NULLABLE FK `schools(id)` null on delete |
| `job_name` | varchar(150) | NOT NULL |
| `status` | varchar(20) | CHECK (`started`, `succeeded`, `failed`, `skipped`), DEFAULT `started` |
| `started_at` | timestamp UTC | NOT NULL |
| `finished_at` | timestamp UTC | NULLABLE |
| `error` | text | NULLABLE |
| `created_at`, `updated_at` | timestamp UTC | |

Index: `school_id, job_name`, `status`, `started_at`.

**DEFAULT TEKNIS:** `school_id NULL` = job platform/global. Error dipotong 2000 karakter.

### 6.2 Model

`automation/models.JobRun` dengan enum `JobRunStatus`, relasi `School`.

## 7. API

File: `modules/automation/job_runs.go`.

```go
type JobRunFilter struct {
	JobName string
	Status  models.JobRunStatus
	Limit   int
}

func StartJobRun(ctx context.Context, name string) (*models.JobRun, error)
func FinishJobRun(ctx context.Context, id int64, runErr error) (*models.JobRun, error)
func JobRuns(ctx context.Context, filter JobRunFilter) ([]models.JobRun, error)
```

Aturan:

1. `StartJobRun`: nama trim 1–150; sekolah dari context bila ada, selain itu NULL; status `started`; `started_at` sekarang.
2. `FinishJobRun`: baris dicari dengan aturan tenant:
   - ada sekolah di context → baris harus milik sekolah itu;
   - tanpa sekolah → baris harus `school_id NULL`.
   Mismatch/tidak ada → `404`.
3. Hanya status `started` yang dapat diselesaikan → `422`.
4. `runErr` nil → `succeeded`; selain itu `failed` + pesan error (maks 2000, dipotong).
5. `finished_at` diisi.
6. `JobRuns`: scoped seperti di atas; filter nama exact, status valid, limit default 50 maks 200; urut terbaru.
7. Tidak ada endpoint HTTP pada fase ini.

## 8. Policy

File: `policies/school.go`.

```go
func ViewJobRuns(school *platformmodels.School) auth.Ability[appmodels.User]
```

- Wajib `automation.job_runs.view`.
- Sekolah context sama; default deny.

## 9. Tenant isolation dan keamanan

- Job sekolah hanya dapat dibaca/diselesaikan pada sekolah yang sama.
- Job platform tidak terlihat oleh tenant.
- Pesan error tidak boleh memuat secret; redaksi ditentukan pemanggil (`Belum ditetapkan`).

## 10. Risiko dan mitigasi

| Risiko | Dampak | Mitigasi |
| --- | --- | --- |
| Lintas sekolah | Kebocoran error job | Scoped lookup + test |
| Job platform terlihat tenant | Kebocoran platform | Aturan NULL + test |
| Error memuat secret | Kebocoran | Pemanggil wajib meredaksi; policy `Belum ditetapkan` |
| Baris menumpuk | Storage | Retention `Belum ditetapkan` |
| Finishing ganda | Status tidak konsisten | Status check |

## 11. Kriteria selesai AKSAR-420

- [ ] Migration `job_runs` berjalan.
- [ ] Start mengisi sekolah context atau NULL, status started, waktu.
- [ ] Finish sukses/gagal mengisi status, waktu, error.
- [ ] Finish kedua `422`.
- [ ] Cross-school dan tenant→platform `404`.
- [ ] Filter nama/status/limit bekerja dan ter-scope.
- [ ] Validasi nama `422`.
- [ ] Policy allow/deny benar.
- [ ] Semua check proyek lulus.

## 12. Rencana test

### 12.1 Package `automation`

File: `modules/automation/job_runs_test.go`, package `automation_test`.

| Test | Isi |
| --- | --- |
| `TestStartJobRun` | Sekolah context + started |
| `TestStartPlatformJob` | `school_id` NULL |
| `TestStartValidatesName` | `422` |
| `TestFinishSucceeded` | Status + waktu |
| `TestFinishFailed` | Status + error |
| `TestFinishTwice` | `422` |
| `TestFinishCrossSchool` | `404` |
| `TestTenantCannotFinishPlatformJob` | `404` |
| `TestJobRunsFilter` | Nama/status/limit |
| `TestJobRunsAreScoped` | Tenant vs platform |
| `TestViewJobRunsPolicy` | Allow/deny |

### 12.2 Test yang tidak dijalankan

- Logging policy/redaction, metrics, tracing, error tracking, uptime, alert, incident, dashboard, retention, UI.

## 13. Rencana implementasi file

- `modules/automation/database/migrations/2026_12_15_006900_automation_create_job_runs_table.go`
- `modules/automation/database/migrations/migrations.go`
- `modules/automation/models/job_run.go`
- `modules/automation/job_runs.go`
- `modules/automation/job_runs_test.go`
- `modules/automation/module.go` (tabel + permission)
- `policies/school.go`

## 14. Keputusan terbuka

| Item | Status | Pemilik berikutnya |
| --- | --- | --- |
| Logging dan redaction policy | **`Belum ditetapkan`** | `observability_monitoring` v2 |
| Metrics dan tracing | **`Belum ditetapkan`** | `observability_monitoring` v2 |
| Error tracking | **`Belum ditetapkan`** | `observability_monitoring` v2 |
| Uptime dan alert | **`Belum ditetapkan`** | `observability_monitoring` v2 |
| Incident response | **`Belum ditetapkan`** | `security_compliance` |
| Dashboard | **`Belum ditetapkan`** | portal terkait |
| Retention | **`Belum ditetapkan`** | `observability_monitoring` v2 |
| UI | **`Belum ditetapkan`** | portal terkait |
