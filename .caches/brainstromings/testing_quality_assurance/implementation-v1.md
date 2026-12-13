---
title: "Testing & Quality Assurance Implementation"
feature: "testing_quality_assurance"
slug: "testing_quality_assurance"
version: "v1"
status: "draft"
created_at: "2026-12-15T08:00:00Z"
updated_at: "2026-12-15T08:00:00Z"
document_type: "implementation_specification"
project: "aksara-schools"
product: "SaaS School Management System"
tenant_model: "school"
architecture: "shared_database_multi_tenant"
scope: "full_feature"
language: "id"
audience: [qa, developer, school_admin, platform_admin, security, product]
priority: "high"
owner: "user"
requested_by: "user"
source: "user_brainstorming_request"
related_features: [security_compliance, multi_tenancy, release_management, performance_scalability, accessibility_ux]
dependencies: []
tags: [testing, qa, quality, test-strategy]
supersedes: null
superseded_by: null
change_summary: "Spesifikasi implementasi pertama testing_quality_assurance: skrip quality gate proyek (scripts/check.sh) dan pipeline CI GitHub Actions dengan PostgreSQL service yang menjalankan seluruh check backend + frontend, kriteria, dan rencana verifikasi untuk AKSAR-414 sampai AKSAR-417. Matriks test formal, coverage target, E2E, performance, security, UAT, dan test data ditunda."
versioning_policy: "Do not overwrite; create v2/v3 for changes."
---

# Testing & Quality Assurance Implementation Specification v1

## 1. Ringkasan

Fase ini menetapkan **quality gate** yang dapat dijalankan lokal dan di CI:

1. `scripts/check.sh` menjalankan semua check proyek.
2. `.github/workflows/ci.yml` menjalankan quality gate pada GitHub Actions dengan PostgreSQL service.
3. Go 1.27 dari `go.mod`, Node 24 dari `engines`, `npm ci` dari `package-lock.json`.
4. Kriteria dan rencana verifikasi untuk AKSAR-414 sampai AKSAR-417.

Tidak dibangun: matriks test formal, coverage target, E2E browser, performance/load testing, security testing (SAST/DAST/dependency/secret scan), fuzzing, UAT, test data management, flaky test tracking, mutation testing, laporan kualitas, dan dashboard.

Semua yang belum diputuskan ditandai **`Belum ditetapkan`**.

## 2. Sumber keputusan

| Sumber | Dipakai untuk |
| --- | --- |
| `.caches/brainstromings/testing_quality_assurance/v1.md` | Quality bar, tipe test, cakupan, tenant isolation, permission, migration, performance, security, UAT, test data |
| `.caches/brainstromings/multi_tenancy/implementation-v1.md` | Pola test isolasi tenant |
| `AGENTS.md` | Perintah check proyek |
| `go.laravel.com v0.3.0` docs | `testing.md` |

Belum ada keputusan user final pada `v1`; skrip ini mengikuti perintah check proyek yang sudah dipakai (`AGENTS.md`).

## 3. Fase

| Fase | Cakupan | Status |
| --- | --- | --- |
| AKSAR-414 | Spesifikasi ini | Dikerjakan |
| AKSAR-415 | Skrip quality gate + workflow CI | Menunggu AKSAR-414 |
| AKSAR-416 | Verifikasi skrip end-to-end | Menunggu AKSAR-415 |
| AKSAR-417 | Review kesiapan, risiko, readback | Menunggu AKSAR-416 |
| Lanjutan | Matriks test, coverage, E2E, performance, security, UAT, test data | `Belum ditetapkan` |

## 4. Fungsi

| ID | Fungsi | Komponen |
| --- | --- | --- |
| F1 | Format gate | `gofmt -l` |
| F2 | Compile gate | `go build ./...` |
| F3 | Static analysis | `go vet ./...` |
| F4 | Backend tests | `go test ./...` (PostgreSQL) |
| F5 | Frontend lint/format | `npm run check` |
| F6 | Frontend types | `npm run types:check` |
| F7 | Frontend build | `npm run build`, `npm run build:ssr` |
| F8 | Compose config | `docker compose config -q` |
| F9 | Whitespace gate | `git diff --check` |

## 5. Pengguna dan permission

| Pengguna | Dampak |
| --- | --- |
| `developer` | Menjalankan `scripts/check.sh` sebelum commit. |
| `qa` | Memakai quality gate sebagai baseline. |
| CI | Menjalankan gate yang sama pada push/PR. |

## 6. Quality gate

### 6.1 `scripts/check.sh`

Bash `set -euo pipefail`, berjalan dari root repo, urutan:

1. `gofmt -l .` (mengecualikan `node_modules`); gagal bila ada file tidak terformat.
2. `go build ./...`
3. `go vet ./...`
4. `go test ./...`
5. `npm run check`
6. `npm run types:check`
7. `npm run build`
8. `npm run build:ssr`
9. `docker compose config -q`
10. `git diff --check`

Skrip mencetak tahap dan berhenti pada kegagalan pertama.

### 6.2 CI

`.github/workflows/ci.yml`:

- Trigger: push ke `main` dan pull request.
- Runner `ubuntu-latest` dengan service `postgres:17-alpine` (`postgres/postgres/secret`, database `laravel`) dan health check.
- Env: `APP_ENV=testing`, `APP_KEY` khusus CI, `DATABASE_URL=postgres://postgres:secret@127.0.0.1:5432/laravel`, mail log, session/cache memory, queue sync.
- Langkah: checkout, `setup-go` dengan `go-version-file: go.mod` dan cache, `setup-node` Node 24 dengan cache npm, `npm ci`, lalu seluruh perintah quality gate.

**DEFAULT TEKNIS:** `APP_KEY` CI adalah nilai dummy 32 byte yang bukan key produksi/dev.

## 7. Kriteria selesai AKSAR-415

- [ ] `scripts/check.sh` ada, executable, dan menjalankan seluruh gate.
- [ ] Workflow CI ada, memakai Postgres service, Go dari `go.mod`, Node 24, `npm ci`.
- [ ] Skrip dijalankan sekali dan lulus penuh.
- [ ] Workflow tidak memuat secret nyata.

## 8. Rencana verifikasi

### 8.1 AKSAR-416

| Langkah | Bukti |
| --- | --- |
| Jalankan `scripts/check.sh` | Output semua tahap lulus |
| Periksa mode file | `test -x scripts/check.sh` |
| Periksa YAML workflow | Parse YAML valid |
| Periksa tidak ada secret | Tidak ada key dev/prod di workflow |

### 8.2 Tidak dijalankan

- CI jarak jauh (belum ada push yang memicu Actions pada fase ini), E2E browser, load/performance, security scanning, fuzzing, mutation, UAT.

## 9. Rencana implementasi file

- `scripts/check.sh`
- `.github/workflows/ci.yml`

## 10. Keputusan terbuka

| Item | Status | Pemilik berikutnya |
| --- | --- | --- |
| Quality bar dan matriks test final | **`Belum ditetapkan`** | `testing_quality_assurance` v2 |
| Coverage target | **`Belum ditetapkan`** | `testing_quality_assurance` v2 |
| E2E browser | **`Belum ditetapkan`** | `testing_quality_assurance` v2 |
| Performance/load test | **`Belum ditetapkan`** | `performance_scalability` |
| Security testing | **`Belum ditetapkan`** | `security_compliance` |
| Fuzzing/mutation | **`Belum ditetapkan`** | `testing_quality_assurance` v2 |
| UAT | **`Belum ditetapkan`** | `testing_quality_assurance` v2 |
| Test data dan factory policy | **`Belum ditetapkan`** | `testing_quality_assurance` v2 |
| Laporan kualitas | **`Belum ditetapkan`** | `reporting_analytics` |
