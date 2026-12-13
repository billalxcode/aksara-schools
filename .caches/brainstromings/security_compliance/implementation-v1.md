---
title: "Security & Compliance Implementation"
feature: "security_compliance"
slug: "security_compliance"
version: "v1"
status: "draft"
created_at: "2026-12-13T02:00:00Z"
updated_at: "2026-12-13T02:00:00Z"
document_type: "implementation_specification"
project: "aksara-schools"
product: "SaaS School Management System"
tenant_model: "school"
architecture: "shared_database_multi_tenant"
scope: "full_feature"
language: "id"
audience:
  - security
  - compliance
  - platform_admin
  - school_admin
  - legal
  - developer
  - qa
priority: "high"
owner: "user"
requested_by: "user"
source: "user_brainstorming_request"
related_features:
  - multi_tenancy
  - data_privacy
  - audit_logs
  - backup_restore
  - observability_monitoring
dependencies:
  - multi_tenancy
  - audit_logs
tags:
  - security
  - compliance
  - hardening
  - incident-response
supersedes: null
superseded_by: null
change_summary: "Spesifikasi implementasi pertama security_compliance: security headers baseline, tabel security_events append-only, API pencatatan event dengan redaksi, kriteria, dan rencana test backend untuk AKSAR-79 sampai AKSAR-82."
versioning_policy: "Do not overwrite; create v2/v3 for changes."
---

# Security & Compliance — Implementation Specification v1

`.caches/brainstromings/security_compliance/v1.md` belum mencatat keputusan final. Spesifikasi ini membangun kontrol mekanis yang tidak bergantung pada pilihan standar/regulasi: security headers baseline dan pencatatan security event. Semua keputusan kebijakan tetap **`Belum ditetapkan`**.

## 1. Ringkasan

Tujuan fase ini (backend saja, tanpa halaman baru):

1. Middleware security headers baseline untuk semua response.
2. Tabel `security_events` append-only dengan `school_id` opsional.
3. API `platform.RecordSecurityEvent` dengan validasi dan redaksi detail.
4. Test headers, pencatatan, redaksi, dan isolasi sekolah.

Fase ini sengaja **tidak** membangun:

- Pilihan standar keamanan (OWASP ASVS, ISO 27001, SOC 2, GDPR, FERPA, regulasi lokal) dan compliance mapping.
- Klasifikasi data, PII inventory, enkripsi field-level, key management, secrets management.
- Password policy, session policy, MFA, RBAC/ABAC tambahan.
- CSP, HSTS toggle, CORS, SSRF protection, upload scanning, rate limit, lockout.
- Incident response, breach notification, vulnerability disclosure, access review.
- SAST/DAST/dependency/secret scanning, penetration test, fuzzing.
- Data residency, backup security, disaster recovery, vendor risk, DPA.
- Pembacaan security event, alerting, UI, dan laporan.

Semua yang belum diputuskan ditandai **`Belum ditetapkan`**.

## 2. Sumber keputusan dan aturan kepatuhan

| Sumber | Dipakai untuk |
| --- | --- |
| `.caches/brainstromings/security_compliance/v1.md` | Daftar pertanyaan dan risiko; belum ada keputusan final |
| `.caches/brainstromings/audit_logs/implementation-v1.md` | Redaksi payload sensitif dan pola append-only |
| `.caches/brainstromings/multi_tenancy/implementation-v1.md` | Tenant context dan isolasi |
| `.caches/brainstromings/database_schema/v1.md` | Kolom `security_events` |
| `go.laravel.com v0.3.0` docs | `middleware.md`, `responses.md`, `models.md`, `schema.md`, `testing.md` |

Aturan:

- Keputusan user pada `v1` tidak diubah; belum ada keputusan final yang bisa dilanggar.
- Setiap default teknis diberi label **DEFAULT TEKNIS**.
- Yang tidak diputuskan diberi label **`Belum ditetapkan`**.

## 3. Ruang lingkup dan fase

| Fase | Cakupan | Status |
| --- | --- | --- |
| AKSAR-79 | Spesifikasi ini | Dikerjakan |
| AKSAR-80 | Headers, tabel event, API, test dasar | Menunggu AKSAR-79 |
| AKSAR-81 | Test matrix headers, redaksi, isolasi, check proyek | Menunggu AKSAR-80 |
| AKSAR-82 | Review kesiapan, risiko, readback | Menunggu AKSAR-81 |
| Fase lanjutan | Standar, klasifikasi data, CSP, MFA, incident response, scanning, privacy, UI | `Belum ditetapkan` |

## 4. Pemetaan fungsi

| ID | Fungsi | Komponen | Modul |
| --- | --- | --- | --- |
| F1 | Security headers baseline | `platform.SecurityHeaders` | `platform` |
| F2 | Penyimpanan security event | `security_events` | `platform` |
| F3 | Pencatatan event | `platform.RecordSecurityEvent` | `platform` |
| F4 | Redaksi detail | `platform.RecordSecurityEvent` | `platform` |
| F5 | Tenant opsional | `school_id` dari context atau eksplisit | `platform` |

## 5. Pengguna dan permission

| Pengguna | Dampak |
| --- | --- |
| Semua pengunjung | Menerima security headers. |
| `developer` | Memanggil `RecordSecurityEvent` dari handler/middleware. |
| `security` | Memeriksa event dan headers. |
| `platform_admin` | Akses baca event **`Belum ditetapkan`**. |
| `school_admin` | Akses baca event sekolah **`Belum ditetapkan`**. |

Tidak ada permission baru pada fase ini karena belum ada route baca/tulis event.

## 6. Security headers

File: `modules/platform/security.go`.

```go
type SecurityHeaders struct{}

func (SecurityHeaders) Handle(r *web.Request, next web.Next) *web.Response
```

Header **DEFAULT TEKNIS** (hanya bila belum diisi handler):

| Header | Nilai |
| --- | --- |
| `X-Content-Type-Options` | `nosniff` |
| `X-Frame-Options` | `DENY` |
| `Referrer-Policy` | `strict-origin-when-cross-origin` |
| `Permissions-Policy` | `camera=(), microphone=(), geolocation=()` |
| `Cross-Origin-Opener-Policy` | `same-origin` |
| `Strict-Transport-Security` | `max-age=31536000; includeSubDomains` hanya pada request HTTPS |

Aturan:

1. Middleware didaftarkan global di modul `platform`.
2. Handler dapat mengganti header sebelum response dikirim; middleware tidak menimpa nilai yang sudah ada.
3. CSP **`Belum ditetapkan`** (Inertia memakai inline page script; perlu kebijakan nonce).
4. HSTS tidak dikirim pada HTTP/local.
5. Header tidak menggantikan validasi input, otorisasi, atau CSRF.

## 7. Security events

### 7.1 `security_events`

| Kolom | Tipe | Constraint |
| --- | --- | --- |
| `id` | bigint identity | PK |
| `school_id` | bigint | NULLABLE FK `schools(id)` cascade |
| `user_id` | bigint | NULLABLE FK `users(id)` null on delete |
| `event_type` | varchar(100) | NOT NULL |
| `ip_address` | varchar(45) | NULLABLE |
| `detail` | jsonb | NULLABLE, sudah diredaksi |
| `created_at` | timestamp UTC | NOT NULL |

Index: `school_id, id`, `user_id`, `event_type`, `created_at`.

- Tidak ada `updated_at`: append-only.
- `school_id NULL` = event platform/global.

### 7.2 Model

`platform/models.SecurityEvent` dengan `CreatedAt` saja.

### 7.3 API

```go
type SecurityEventEntry struct {
	SchoolID  *int64
	UserID    *int64
	EventType string
	IPAddress string
	Detail    any
}

func RecordSecurityEvent(ctx context.Context, entry SecurityEventEntry) (*models.SecurityEvent, error)
```

Aturan:

1. `SchoolID` nil → diambil dari context bila ada; tetap NULL untuk event platform.
2. `EventType` wajib, pola `^[a-z][a-z0-9_]*(\.[a-z][a-z0-9_]*)+$`, maks 100. **DEFAULT TEKNIS:** contoh `auth.login_failed`, `access.denied`, `injection.attempted`.
3. `IPAddress` maks 45, divalidasi `net.ParseIP` bila terisi.
4. `Detail` dinormalkan melalui JSON lalu diredaksi dengan daftar key sensitif yang sama dengan audit log.
5. `CreatedAt` diisi `date.Now(ctx).UTC()`.
6. Tidak ada API baca pada fase ini.

## 8. Tenant isolation dan keamanan

- Event dengan sekolah tersimpan pada sekolah terkait; event platform bernilai NULL.
- Detail tidak menyimpan password/token/secret.
- Tidak ada input yang dapat memilih sekolah untuk pembacaan karena belum ada pembacaan.
- Headers tidak membocorkan data.

## 9. Risiko dan mitigasi

| Risiko | Dampak | Mitigasi |
| --- | --- | --- |
| Secret di detail event | Kebocoran | Redaksi + test |
| Event tanpa tenant tercampur | Kebingungan | Kolom NULL eksplisit + index |
| CSP tidak ada | XSS | `Belum ditetapkan`; header lain tetap |
| HSTS salah kirim | Dev rusak | Hanya HTTPS |
| Tanpa retensi | Data menumpuk | `Belum ditetapkan` |
| Tanpa alert/read | Event tidak dipakai | Fase observability |

## 10. Kriteria selesai AKSAR-80

- [ ] Middleware headers terpasang global dan header muncul pada response.
- [ ] HSTS hanya pada HTTPS.
- [ ] Header existing tidak ditimpa.
- [ ] Tabel `security_events` berjalan.
- [ ] `RecordSecurityEvent` menyimpan sekolah context, user, IP, detail; event platform NULL.
- [ ] Detail sensitif diredaksi.
- [ ] Event type invalid dan IP invalid ditolak `422`.
- [ ] Semua check proyek lulus.

## 11. Rencana test

### 11.1 Package `platform`

File: `modules/platform/security_test.go`, package `platform_test`.

| Test | Isi |
| --- | --- |
| `TestSecurityHeaders` | Semua header baseline ada |
| `TestSecurityHeadersKeepsExisting` | Nilai handler tidak ditimpa |
| `TestSecurityHeadersHSTSOnlyOnHTTPS` | HTTP tanpa HSTS, HTTPS dengan HSTS |
| `TestRecordSecurityEvent` | Sekolah context + user + detail |
| `TestRecordSecurityEventWithoutTenant` | `school_id` NULL |
| `TestRecordSecurityEventRedactsDetail` | Token/password `[REDACTED]` |
| `TestRecordSecurityEventRejectsInvalidType` | `422` |
| `TestRecordSecurityEventRejectsInvalidIP` | `422` |
| `TestSecurityEventsAreSchoolScoped` | Baris sekolah A tidak di B |

### 11.2 Test yang tidak dijalankan

- Standar compliance, CSP, MFA, password/session policy, incident response, scanning, backup, privacy, UI.

## 12. Rencana implementasi file

- `modules/platform/security.go`
- `modules/platform/security_test.go`
- `modules/platform/database/migrations/2026_12_13_000900_platform_create_security_events_table.go`
- `modules/platform/database/migrations/migrations.go`
- `modules/platform/models/security_event.go`
- `modules/platform/database/factories/security_event.go`
- `modules/platform/module.go` (middleware + tabel)

## 13. Keputusan terbuka

| Item | Status | Pemilik berikutnya |
| --- | --- | --- |
| Standar keamanan dan compliance target | **`Belum ditetapkan`** | `security_compliance` v2 |
| Klasifikasi data dan PII inventory | **`Belum ditetapkan`** | `data_privacy` |
| Enkripsi at-rest/field-level, key dan secrets management | **`Belum ditetapkan`** | `security_compliance` v2 |
| Password/session/MFA policy | **`Belum ditetapkan`** | `security_compliance` v2 |
| CSP, CORS, SSRF, upload scanning, rate limit, lockout | **`Belum ditetapkan`** | `security_compliance` v2 |
| Incident response, breach notification, disclosure | **`Belum ditetapkan`** | `security_compliance` v2 |
| SAST/DAST/dependency/secret scanning, pentest | **`Belum ditetapkan`** | `testing_quality_assurance` |
| Data residency, backup security, DR | **`Belum ditetapkan`** | `backup_restore` |
| Vendor risk, DPA, consent, privacy notice | **`Belum ditetapkan`** | `data_privacy` |
| Pembacaan event, alerting, UI | **`Belum ditetapkan`** | `observability_monitoring` |
