---
title: "Performance & Scalability Implementation"
feature: "performance_scalability"
slug: "performance_scalability"
version: "v1"
status: "draft"
created_at: "2026-12-15T10:00:00Z"
updated_at: "2026-12-15T10:00:00Z"
document_type: "implementation_specification"
project: "aksara-schools"
product: "SaaS School Management System"
tenant_model: "school"
architecture: "shared_database_multi_tenant"
scope: "full_feature"
language: "id"
audience: [platform_admin, developer, sre, school_admin, qa]
priority: "high"
owner: "user"
requested_by: "user"
source: "user_brainstorming_request"
related_features: [multi_tenancy, observability_monitoring, testing_quality_assurance, reporting_analytics]
dependencies: [multi_tenancy]
tags: [performance, scalability, shared-database, indexing, caching]
supersedes: null
superseded_by: null
change_summary: "Spesifikasi implementasi pertama performance_scalability: helper cache sadar-tenant platform.Cached/ForgetCached yang menamai key per sekolah (atau platform), plus test isolasi namespace, memoization, invalidasi, dan error. Target performa, indexing, queue, dan load testing ditunda."
versioning_policy: "Do not overwrite; create v2/v3 for changes."
---

# Performance & Scalability Implementation Specification v1

## 1. Ringkasan

Fase ini membangun satu primitif performa backend yang aman multi-tenant:

1. `platform.Cached[T]`: memoize hasil per sekolah (atau namespace platform) dengan TTL.
2. `platform.ForgetCached`: invalidasi key yang sama.
3. Test memoization, isolasi antar sekolah, namespace platform, invalidasi, error tidak di-cache, dan validasi input.

Tidak dibangun: performance target, availability target, indexing plan, query optimization, queue tuning, storage/CDN, search scaling, rate limit, noisy neighbor, load test, profiling, partitioning/sharding, dashboard.

Semua yang belum diputuskan ditandai **`Belum ditetapkan`**.

## 2. Sumber keputusan

| Sumber | Dipakai untuk |
| --- | --- |
| `.caches/brainstromings/performance_scalability/v1.md` | Target performa/availability/scalability, indexing, cache, queue, storage, search, rate limit, noisy neighbor, load testing, partitioning |
| `.caches/brainstromings/multi_tenancy/implementation-v1.md` | `platform.CacheKey` dan isolasi tenant |
| `go.laravel.com v0.3.0` docs | `cache.md` (`Remember`, `Forget`) |

`v1.md` belum memuat keputusan final; slice hanya menambahkan helper cache yang tidak mengubah keputusan.

## 3. Fase

| Fase | Cakupan | Status |
| --- | --- | --- |
| AKSAR-424 | Spesifikasi ini | Dikerjakan |
| AKSAR-425 | Helper cache + test | Menunggu AKSAR-424 |
| AKSAR-426 | Test matrix isolasi/memoization/invalidasi, check proyek | Menunggu AKSAR-425 |
| AKSAR-427 | Review kesiapan, risiko, readback | Menunggu AKSAR-426 |
| Lanjutan | Target, indexing, queue, load test, rate limit, partitioning, observability, UI | `Belum ditetapkan` |

## 4. Fungsi

| ID | Fungsi | Komponen | Modul |
| --- | --- | --- | --- |
| F1 | Cache sadar-tenant | `platform.Cached` | `platform` |
| F2 | Invalidasi | `platform.ForgetCached` | `platform` |
| F3 | Namespace | `cachedKey` | `platform` |
| F4 | Validasi | key tidak kosong, TTL > 0 | `platform` |

## 5. Pengguna dan permission

| Pengguna | Dampak |
| --- | --- |
| `developer` | Memakai helper di service/action. |
| `sre` | Menentukan target dan store `Belum ditetapkan`. |
| `school_admin` | Tidak melihat cache secara langsung. |

Tidak ada permission baru: helper adalah kode internal. Nilai yang di-cache tetap harus melewati permission pada saat dibaca/ditampilkan.

## 6. Data dan model

Tidak ada tabel baru. Cache disimpan di cache store aplikasi (memory/database/redis sesuai konfigurasi).

**DEFAULT TEKNIS:** key sekolah `school:{id}:{key}`; key platform `platform:{key}`.

## 7. API

File: `modules/platform/cache.go`.

```go
func Cached[T any](ctx context.Context, key string, ttl time.Duration, compute func(ctx context.Context) (T, error)) (T, error)
func ForgetCached(ctx context.Context, key string) error
```

Aturan:

1. Key di-trim; kosong → error `422`.
2. TTL harus > 0 → error `422`.
3. Key dinamespace per sekolah bila context punya sekolah, selain itu platform.
4. `compute` dipanggil hanya saat cache miss atau expired; error dari `compute` tidak di-cache.
5. `ForgetCached` menghapus key yang sama pada namespace yang sama.
6. Nilai disimpan sebagai JSON oleh cache store (batasan framework).
7. Tidak ada cache stampede protection tambahan (`Belum ditetapkan`); framework `Remember` menyediakan perilaku dasar.

## 8. Policy

Tidak ada policy baru. Pemanggil wajib memastikan data yang di-cache sudah melalui otorisasi tenant/permission yang tepat.

## 9. Tenant isolation dan keamanan

- Namespace memuat `school_id`, sehingga sekolah berbeda tidak berbagi nilai meskipun key sama.
- Context platform memakai namespace terpisah.
- Jangan menyimpan secret atau catatan medis/konseling di cache tanpa keputusan retensi.

## 10. Risiko dan mitigasi

| Risiko | Dampak | Mitigasi |
| --- | --- | --- |
| Key tanpa tenant | Kebocoran antar sekolah | Helper memaksa namespace + test |
| Data basi | Salah tampil | TTL + `ForgetCached` |
| Error di-cache | Gagal terus | Framework tidak menyimpan error + test |
| Secret di cache | Kebocoran | Keputusan pemanggil; catatan keamanan |
| Stampede | Lonjakan query | `Belum ditetapkan` |

## 11. Kriteria selesai AKSAR-425

- [ ] `Cached` menghitung sekali untuk key yang sama dalam TTL.
- [ ] Sekolah berbeda tidak berbagi nilai.
- [ ] Platform context terpisah.
- [ ] `ForgetCached` memaksa perhitungan ulang.
- [ ] Error tidak di-cache.
- [ ] Key kosong/TTL tidak valid ditolak.
- [ ] Semua check proyek lulus.

## 12. Rencana test

### 12.1 Package `platform`

File: `modules/platform/cache_test.go`, package `platform_test`.

| Test | Isi |
| --- | --- |
| `TestCachedComputesOnce` | Counter satu kali untuk dua panggilan |
| `TestCachedIsSchoolScoped` | A dan B nilai berbeda; A tetap |
| `TestCachedPlatformNamespace` | Context tanpa sekolah terpisah |
| `TestForgetCached` | Hitung ulang setelah forget |
| `TestCachedDoesNotCacheErrors` | Error lalu sukses dihitung ulang |
| `TestCachedValidates` | Key kosong/TTL nol |

### 12.2 Test yang tidak dijalankan

- Performance/availability target, indexing, queue, storage, search, rate limit, noisy neighbor, load test, profiling, partitioning, dashboard, UI.

## 13. Rencana implementasi file

- `modules/platform/cache.go`
- `modules/platform/cache_test.go`

## 14. Keputusan terbuka

| Item | Status | Pemilik berikutnya |
| --- | --- | --- |
| Performance target | **`Belum ditetapkan`** | `performance_scalability` v2 |
| Availability target | **`Belum ditetapkan`** | `performance_scalability` v2 |
| Scalability target | **`Belum ditetapkan`** | `performance_scalability` v2 |
| Indexing plan | **`Belum ditetapkan`** | `performance_scalability` v2 |
| Cache store dan policy | **`Belum ditetapkan`** | `performance_scalability` v2 |
| Queue/worker tuning | **`Belum ditetapkan`** | `performance_scalability` v2 |
| Rate limit | **`Belum ditetapkan`** | `security_compliance` |
| Load/stress test | **`Belum ditetapkan`** | `performance_scalability` v2 |
| Partitioning/sharding | **`Belum ditetapkan`** | `performance_scalability` v2 |
| Dashboard | **`Belum ditetapkan`** | `observability_monitoring` v2 |
