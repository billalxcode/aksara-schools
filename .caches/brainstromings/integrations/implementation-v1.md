---
title: "Integrations Implementation"
feature: "integrations"
slug: "integrations"
version: "v1"
status: "draft"
created_at: "2026-12-13T07:10:00Z"
updated_at: "2026-12-13T07:10:00Z"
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
  - it
  - developer
  - finance
  - teacher
priority: "high"
owner: "user"
requested_by: "user"
source: "user_brainstorming_request"
related_features:
  - api_webhooks
  - user_accounts_authentication
  - payments
  - notifications
  - data_import_export
dependencies:
  - api_webhooks
  - multi_tenancy
  - secrets
tags:
  - integrations
  - sso
  - payment
  - communication
  - sync
supersedes: null
superseded_by: null
change_summary: "Spesifikasi implementasi pertama integrations: konfigurasi integrasi per sekolah dengan credentials terenkripsi, registry provider di code, enable/disable, daftar tanpa secret, permission + policy, kriteria, dan rencana test backend untuk AKSAR-129 sampai AKSAR-132. Koneksi provider nyata ditunda."
versioning_policy: "Do not overwrite; create v2/v3 for changes."
---

# Integrations — Implementation Specification v1

`.caches/brainstromings/integrations/v1.md` belum mencatat keputusan final. Spesifikasi ini membangun **penyimpanan konfigurasi integrasi per sekolah yang aman** di modul `automation`, memakai enkripsi framework. Koneksi provider nyata, OAuth flow, sync, dan webhook tetap **`Belum ditetapkan`**.

## 1. Ringkasan

Tujuan fase ini (backend saja, tanpa halaman baru):

1. Tabel `school_integrations` per sekolah dan provider.
2. Konfigurasi credential disimpan terenkripsi (`crypt`).
3. API `SaveIntegration`, `IntegrationConfig`, `EnableIntegration`, `DisableIntegration`, `Integrations`.
4. Daftar integrasi tidak pernah memuat secret.
5. Permission `automation.integrations.manage` + policy.
6. Test roundtrip, ciphertext, isolasi, lifecycle, validasi, dan policy.

Fase ini sengaja **tidak** membangun:

- Daftar provider final dan katalog field per provider.
- OAuth connect/callback/refresh/revoke.
- Sinkronisasi data, webhook inbound/outbound, health check.
- Sandbox vs production per tenant.
- Plan gating, quota, rate limit.
- UI/form.
- Audit perubahan konfigurasi (menunggu `audit_logs`).

Semua yang belum diputuskan ditandai **`Belum ditetapkan`**.

## 2. Sumber keputusan dan aturan kepatuhan

| Sumber | Dipakai untuk |
| --- | --- |
| `.caches/brainstromings/integrations/v1.md` | Daftar provider dan pertanyaan konfigurasi/lifecycle |
| `.caches/brainstromings/api_webhooks/implementation-v1.md` | API token tenant dan pola secret |
| `.caches/brainstromings/multi_tenancy/implementation-v1.md` | Tenant context |
| `.caches/brainstromings/security_compliance/implementation-v1.md` | Baseline keamanan |
| `go.laravel.com v0.3.0` docs | `encryption.md`, `models.md`, `schema.md`, `authorization.md`, `testing.md` |

Aturan:

- Keputusan user pada `v1` tidak diubah; belum ada keputusan final yang bisa dilanggar.
- Setiap default teknis diberi label **DEFAULT TEKNIS**.
- Yang tidak diputuskan diberi label **`Belum ditetapkan`**.

## 3. Ruang lingkup dan fase

| Fase | Cakupan | Status |
| --- | --- | --- |
| AKSAR-129 | Spesifikasi ini | Dikerjakan |
| AKSAR-130 | Tabel, model, API, enkripsi, permission, policy, test dasar | Menunggu AKSAR-129 |
| AKSAR-131 | Test matrix enkripsi/isolasi/lifecycle/validasi, check proyek | Menunggu AKSAR-130 |
| AKSAR-132 | Review kesiapan, risiko, readback | Menunggu AKSAR-131 |
| Fase lanjutan | Provider final, OAuth, sync, webhook, health, plan gating, UI | `Belum ditetapkan` |

## 4. Pemetaan fungsi

| ID | Fungsi | Komponen | Modul |
| --- | --- | --- | --- |
| F1 | Penyimpanan integrasi | `school_integrations` | `automation` |
| F2 | Enkripsi credential | `crypt.Encrypt` / `crypt.Decrypt` | `automation` |
| F3 | Simpan/ubah | `automation.SaveIntegration` | `automation` |
| F4 | Baca credential | `automation.ReadIntegrationConfig` | `automation` |
| F5 | Enable/disable | `automation.EnableIntegration`, `DisableIntegration` | `automation` |
| F6 | Daftar tanpa secret | `automation.Integrations` | `automation` |
| F7 | Permission + policy | `automation.integrations.manage`, `policies.ManageIntegrations` | `automation` |

## 5. Pengguna dan permission

| Pengguna | Dampak |
| --- | --- |
| `school_admin` | Mengelola integrasi sekolah bila role memiliki permission. |
| `it` sekolah | Sesuai permission; matrix **`Belum ditetapkan`**. |
| `platform_admin` | Tidak mendapat akses tenant tanpa membership. |
| Finance/teacher | Hanya bila diberi permission; integrasi pembayaran/LMS `Belum ditetapkan`. |
| `developer` | Memakai API dan test. |

- Permission `automation.integrations.manage` dideklarasikan; seeding permission lintas modul **`Belum ditetapkan`** (test memakai factory).
- Matrix role **`Belum ditetapkan`**.

## 6. Data dan model

### 6.1 `school_integrations`

| Kolom | Tipe | Constraint |
| --- | --- | --- |
| `id` | bigint identity | PK |
| `school_id` | bigint | FK `schools(id)` cascade |
| `provider` | varchar(60) | NOT NULL |
| `category` | varchar(40) | NOT NULL |
| `config` | text | NOT NULL (ciphertext) |
| `status` | varchar(20) | CHECK (`enabled`, `disabled`), DEFAULT `disabled` |
| `created_at`, `updated_at` | timestamp UTC | |

Index: `UNIQUE(school_id, provider)`, `school_id`.

- `config` adalah ciphertext JSON map string; plaintext tidak pernah disimpan.
- `status` default disabled: konfigurasi tidak otomatis mengaktifkan integrasi.

### 6.2 Model

`automation/models.SchoolIntegration` dengan `Config string json:"-"` dan enum `IntegrationStatus`.

## 7. API integrasi

File: `modules/automation/integrations.go`.

```go
type IntegrationConfig map[string]string

func SaveIntegration(ctx context.Context, provider, category string, config IntegrationConfig) (*models.SchoolIntegration, error)
func ReadIntegrationConfig(ctx context.Context, provider string) (IntegrationConfig, error)
func EnableIntegration(ctx context.Context, provider string) (*models.SchoolIntegration, error)
func DisableIntegration(ctx context.Context, provider string) error
func Integrations(ctx context.Context) ([]models.SchoolIntegration, error)
```

Aturan:

1. Sekolah dari context.
2. `provider` dan `category` pola `^[a-z][a-z0-9_]*$`, maks 60/40.
3. `config` wajib tidak kosong; key pola sama maks 60; value maks 2000; total JSON maks 16 KiB (**DEFAULT TEKNIS**).
4. `SaveIntegration` mengenkripsi config dengan `crypt.Encrypt(ctx, config)` lalu upsert per sekolah+provider; status dipertahankan (create = disabled).
5. `ReadIntegrationConfig` mendekripsi; baris tidak ada → `404`; kegagalan dekripsi dikembalikan.
6. `EnableIntegration`/`DisableIntegration` hanya mengubah status; provider tidak ada → `404`.
7. `Integrations` mengembalikan baris sekolah context tanpa config (field `json:"-"`).
8. Tidak ada pemanggilan provider, OAuth, atau network pada fase ini.
9. Secret tidak dicetak ke log atau error.

## 8. Policy

File: `policies/school.go`.

```go
func ManageIntegrations(school *platformmodels.School) auth.Ability[appmodels.User]
```

- Wajib `automation.integrations.manage`.
- Sekolah context harus sama.
- Default deny; tanpa bypass platform admin.

## 9. Tenant isolation dan keamanan

- Konfigurasi selalu per sekolah context.
- Sekolah lain tidak dapat membaca atau mengubah provider yang sama.
- Ciphertext tidak dapat dibaca tanpa key aplikasi.
- Daftar tidak membocorkan secret.
- Error dekripsi tidak memuat plaintext.

## 10. Risiko dan mitigasi

| Risiko | Dampak | Mitigasi |
| --- | --- | --- |
| Secret bocor | Akses provider pihak ketiga | Enkripsi + `json:"-"` + test |
| Lintas sekolah | Kebocoran konfigurasi | School-scoped + test |
| Key hilang | Konfigurasi tidak dapat dibaca | APP_KEY/rotation `Belum ditetapkan` |
| Provider salah | Integrasi gagal | Daftar provider final `Belum ditetapkan` |
| Tanpa audit | Tidak terlacak | `Belum ditetapkan` |
| OAuth token refresh | Integrasi mati | Fase berikutnya |

## 11. Kriteria selesai AKSAR-130

- [ ] Migration `school_integrations` berjalan dengan unique sekolah+provider.
- [ ] Config tersimpan sebagai ciphertext dan dapat didekripsi.
- [ ] Daftar tidak memuat secret.
- [ ] Upsert mempertahankan status.
- [ ] Enable/disable bekerja.
- [ ] Sekolah lain `404`/kosong.
- [ ] Validasi provider/category/config `422`.
- [ ] Policy allow hanya dengan permission dan sekolah sama.
- [ ] Semua check proyek lulus.

## 12. Rencana test

### 12.1 Package `automation`

File: `modules/automation/integrations_test.go`, package `automation_test`.

| Test | Isi |
| --- | --- |
| `TestSaveAndReadIntegration` | Roundtrip config |
| `TestIntegrationConfigIsEncrypted` | Kolom mentah bukan plaintext |
| `TestIntegrationsHideConfig` | JSON list tanpa secret |
| `TestSaveIntegrationUpdates` | Satu baris, status dipertahankan |
| `TestIntegrationIsSchoolScoped` | A vs B |
| `TestEnableAndDisableIntegration` | Status |
| `TestIntegrationActionsRequireExistingProvider` | `404` |
| `TestSaveIntegrationValidates` | Provider/category/config |
| `TestManageIntegrationsPolicy` | Allow/deny/other school |

### 12.2 Test yang tidak dijalankan

- Provider nyata, OAuth, sync, webhook, health, sandbox, plan gating, audit, UI.

## 13. Rencana implementasi file

- `modules/automation/database/migrations/2026_12_13_001900_automation_create_school_integrations_table.go`
- `modules/automation/database/migrations/migrations.go`
- `modules/automation/models/school_integration.go`
- `modules/automation/integrations.go`
- `modules/automation/integrations_test.go`
- `modules/automation/module.go` (tabel + permission)
- `policies/school.go`

## 14. Keputusan terbuka

| Item | Status | Pemilik berikutnya |
| --- | --- | --- |
| Daftar provider dan kategori final | **`Belum ditetapkan`** | `integrations` v2 |
| Katalog field per provider | **`Belum ditetapkan`** | `integrations` v2 |
| OAuth connect/refresh/revoke | **`Belum ditetapkan`** | `integrations` v2 |
| Sandbox vs production | **`Belum ditetapkan`** | `integrations` v2 |
| Sync, webhook, health check | **`Belum ditetapkan`** | `integrations` v2 |
| Plan gating dan quota | **`Belum ditetapkan`** | `subscription_billing` + `feature_flags_entitlements` |
| Key rotation | **`Belum ditetapkan`** | `security_compliance` |
| Audit integrasi | **`Belum ditetapkan`** | `audit_logs` |
| UI/form integrasi | **`Belum ditetapkan`** | portal terkait |
