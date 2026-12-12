---
title: "Custom Domains Implementation"
feature: "custom_domains"
slug: "custom_domains"
version: "v1"
status: "draft"
created_at: "2026-12-13T00:30:00Z"
updated_at: "2026-12-13T00:30:00Z"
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
  - security
  - developer
priority: "high"
owner: "user"
requested_by: "user"
source: "user_brainstorming_request"
related_features:
  - multi_tenancy
  - branding_theming
  - security_compliance
dependencies:
  - multi_tenancy
  - tenant_provisioning
tags:
  - domains
  - dns
  - tls
  - routing
  - white-label
supersedes: null
superseded_by: null
change_summary: "Spesifikasi implementasi pertama custom_domains: lifecycle domain sekolah, token verifikasi DNS TXT, resolver interface yang dapat di-fake, verifikasi kepemilikan, penghapusan domain non-primary, daftar domain, kriteria, dan rencana test backend untuk AKSAR-64 sampai AKSAR-67."
versioning_policy: "Do not overwrite; create v2/v3 for changes."
---

# Custom Domains — Implementation Specification v1

`.caches/brainstromings/custom_domains/v1.md` belum mencatat keputusan final. Spesifikasi ini hanya membangun mekanik backend yang sudah tersirat oleh `multi_tenancy` dan schema `school_domains`, memakai **DEFAULT TEKNIS** yang diberi label. Keputusan produk/keamanan yang belum dijawab tetap **`Belum ditetapkan`**.

## 1. Ringkasan

Tujuan fase ini (backend saja, tanpa halaman baru):

1. Token verifikasi kepemilikan domain pada `school_domains`.
2. Aksi tenant: tambah custom domain, verifikasi DNS TXT, hapus domain non-primary, daftar domain sekolah.
3. Resolver TXT berupa interface agar test tidak membutuhkan jaringan.
4. Permission `platform.domains.manage` + policy.
5. Test kepemilikan, isolasi sekolah, konflik domain, dan lifecycle.

Fase ini sengaja **tidak** membangun:

- TLS certificate provisioning/renewal/revocation.
- Canonical domain, redirect subdomain ↔ custom, `www` vs apex.
- Cookie domain/session isolation, CSRF trusted origins, CORS, OAuth callback, webhook URL per domain.
- Batas jumlah domain per plan, tipe domain (apex/www/portal/admin/api/wildcard), atau wildcard.
- Polling otomatis, retry scheduler, notifikasi kegagalan.
- Audit perubahan domain.
- UI/form manajemen domain.

Semua yang belum diputuskan ditandai **`Belum ditetapkan`**.

## 2. Sumber keputusan dan aturan kepatuhan

| Sumber | Dipakai untuk |
| --- | --- |
| `.caches/brainstromings/custom_domains/v1.md` | Daftar pertanyaan dan risiko; belum ada keputusan final |
| `.caches/brainstromings/multi_tenancy/v1.md` + `implementation-v1.md` | Resolusi host, prioritas custom domain, penolakan host asing, `school_domains` |
| `.caches/brainstromings/database_schema/v1.md` | Kolom `school_domains` |
| `.caches/brainstromings/roles_permissions/v1.md` + `implementation-v1.md` | Permission, policy, default deny |
| `go.laravel.com v0.3.0` docs | `models.md`, `schema.md`, `validation.md`, `testing.md` |

Aturan:

- Keputusan user pada `v1` tidak diubah; belum ada keputusan final yang bisa dilanggar.
- Setiap default teknis diberi label **DEFAULT TEKNIS**.
- Yang tidak diputuskan diberi label **`Belum ditetapkan`**.

## 3. Ruang lingkup dan fase

| Fase | Cakupan | Status |
| --- | --- | --- |
| AKSAR-64 | Spesifikasi ini | Dikerjakan |
| AKSAR-65 | Token, aksi domain, resolver, permission, policy, test dasar | Menunggu AKSAR-64 |
| AKSAR-66 | Test matrix kepemilikan, isolasi, lifecycle, check proyek | Menunggu AKSAR-65 |
| AKSAR-67 | Review kesiapan, risiko, readback | Menunggu AKSAR-66 |
| Fase lanjutan | TLS, canonical, cookie/CORS/CSRF, plan limit, polling, audit, UI | `Belum ditetapkan` |

## 4. Pemetaan fungsi

| ID | Fungsi | Komponen | Modul |
| --- | --- | --- | --- |
| F1 | Token verifikasi domain | `school_domains.verification_token` | `platform` |
| F2 | Tambah custom domain | `platform.AddCustomDomain` | `platform` |
| F3 | Verifikasi DNS TXT | `platform.VerifyDomain` | `platform` |
| F4 | Hapus domain non-primary | `platform.RemoveDomain` | `platform` |
| F5 | Daftar domain sekolah | `platform.Domains` | `platform` |
| F6 | Resolver interface | `platform.TXTResolver`, `platform.NetResolver` | `platform` |
| F7 | Permission + policy | `platform.PermissionDomainsManage`, `policies.ManageDomains` | `platform` |

## 5. Pengguna dan permission

| Pengguna | Dampak |
| --- | --- |
| `school_admin` | Menambah, memverifikasi, menghapus domain sekolahnya bila role memiliki `platform.domains.manage`. |
| `platform_admin` | Tidak mendapat akses data tenant tanpa membership; pengelolaan domain lintas sekolah **`Belum ditetapkan`**. |
| IT sekolah | Membaca instruksi DNS; UI `Belum ditetapkan`. |
| `security` | Memeriksa proof of ownership, isolasi, dan primary domain. |
| `developer` | Memakai resolver interface di test. |

- Matrix role `platform.domains.manage` **`Belum ditetapkan`**.
- Seeding permission platform **`Belum ditetapkan`**; test membuat baris permission lewat factory.

## 6. Data

Tabel `school_domains` yang sudah ada ditambah satu kolom:

| Kolom | Tipe | Constraint |
| --- | --- | --- |
| `verification_token` | varchar(64) | NULLABLE |

Kolom existing yang dipakai:

- `domain` UNIQUE global lowercase.
- `type` (`subdomain`, `custom`).
- `is_primary`.
- `verified_at`.
- `dns_status` (`pending`, `verified`, `failed`).

**DEFAULT TEKNIS:** `dns_status` memakai nilai `pending` dan `verified`; `failed` disediakan untuk kegagalan permanen yang belum dibangun.

## 7. Verifikasi DNS

**DEFAULT TEKNIS:**

- Record: TXT pada `_aksara-verification.<domain>`.
- Nilai: `verification_token` milik baris domain.
- Token: 16 byte acak dari `crypto/rand`, hex 32 karakter.
- Metode TXT dipilih karena dapat membuktikan kepemilikan tanpa mengubah arah trafik; metode final **`Belum ditetapkan`**.

Interface:

```go
type TXTResolver interface {
	LookupTXT(ctx context.Context, name string) ([]string, error)
}

type NetResolver struct{}
```

`NetResolver` memakai `net.DefaultResolver.LookupTXT`. Test memakai fake.

Aturan verifikasi:

1. Domain dimuat school-scoped dari context; bukan milik sekolah context → `404`.
2. Subdomain platform sudah `verified_at` saat dibuat; verifikasi hanya untuk custom domain.
3. Sudah verified → no-op sukses.
4. Token kosong → `422` minta tambah ulang domain.
5. TXT record berisi token → `verified_at = now`, `dns_status = verified`.
6. Tidak ditemukan → `dns_status = pending`, `422` dengan pesan instruksi.
7. Error resolver → diteruskan sebagai error, status tidak diubah.
8. Perbandingan token exact match setelah trim.

## 8. Aksi domain

File: `modules/platform/domains.go`.

```go
func AddCustomDomain(ctx context.Context, domain string) (*models.SchoolDomain, error)
func VerifyDomain(ctx context.Context, domainID int64, resolver TXTResolver) (*models.SchoolDomain, error)
func RemoveDomain(ctx context.Context, domainID int64) error
func Domains(ctx context.Context) ([]models.SchoolDomain, error)
```

Aturan:

1. Sekolah selalu dari `SchoolID(ctx)`.
2. `AddCustomDomain` memakai validasi domain existing, lowercase, unik global; duplikat → `422`; menyimpan token + `dns_status = pending`, `verified_at = NULL`, `is_primary = false`.
3. Domain pertama tetap milik subdomain primary hasil provisioning.
4. `RemoveDomain` menolak domain primary (`422`) karena menghapusnya memutus host utama.
5. `RemoveDomain` pada domain sekolah lain → `404`.
6. `Domains` mengembalikan semua domain sekolah context, urut `is_primary DESC, id`.
7. Tidak ada redirect atau perubahan canonical.

## 9. Policy

File: `policies/school.go`.

```go
func ManageDomains(school *platformmodels.School) auth.Ability[appmodels.User]
```

- Wajib `platform.domains.manage`.
- Sekolah context harus sama.
- Default deny; tanpa bypass platform admin.

## 10. Tenant isolation dan keamanan

- Domain selalu school-scoped saat dibaca/diubah/dihapus.
- Domain unik global mencegah dua sekolah memakai host yang sama.
- Bukti kepemilikan DNS mencegah takeover domain.
- Domain unverified tidak dapat dipakai `ResolveTenant` (sudah ditolak `404`).
- `Host` tetap satu-satunya sumber tenant; tidak ada header override untuk web.
- Token bukan secret autentikasi; token hanya bukti kontrol DNS.
- Tidak ada perubahan cookie/CORS/CSRF pada fase ini.

## 11. Risiko dan mitigasi

| Risiko | Dampak | Mitigasi |
| --- | --- | --- |
| Domain takeover | Host dibajak | TXT proof + unique global |
| Cross-tenant domain access | Manipulasi domain sekolah lain | Scoped lookup + test |
| Hapus primary domain | Sekolah tidak dapat diakses | Ditolak `422` |
| DNS spoof | Verifikasi palsu | TXT hanya sementara; TLS/canonical menyusul |
| Resolver error dianggap sukses | Verifikasi palsu | Error diteruskan |
| Cookie/CORS lintas domain | Kebocoran session | `Belum ditetapkan`, tidak diubah |
| Tanpa audit | Tidak terlacak | Menunggu `audit_logs` |

## 12. Kriteria selesai AKSAR-65

- [ ] Kolom `verification_token` ada.
- [ ] `AddCustomDomain` menyimpan domain unverified + token + pending.
- [ ] Duplikat domain ditolak.
- [ ] `VerifyDomain` sukses dengan TXT yang cocok dan gagal `422` tanpa TXT.
- [ ] Resolver error diteruskan tanpa mengubah status.
- [ ] Domain sekolah lain `404`.
- [ ] `RemoveDomain` menolak primary dan mengizinkan non-primary.
- [ ] `Domains` hanya sekolah context.
- [ ] Policy allow hanya dengan permission dan sekolah sama.
- [ ] Semua check proyek lulus.

## 13. Rencana test

### 13.1 Package `platform`

File: `modules/platform/domains_test.go`, package `platform_test`.

| Test | Isi |
| --- | --- |
| `TestAddCustomDomain` | Lowercase, unverified, token, pending |
| `TestAddCustomDomainRejectsDuplicate` | Dua sekolah, `422` |
| `TestVerifyDomain` | TXT cocok → verified |
| `TestVerifyDomainRejectsMissingTXT` | `422`, tetap pending |
| `TestVerifyDomainPropagatesResolverError` | Error, status tidak berubah |
| `TestVerifyDomainIsSchoolScoped` | Domain sekolah lain `404` |
| `TestVerifyDomainIsIdempotent` | Sudah verified → sukses tanpa query baru |
| `TestRemoveDomain` | Non-primary terhapus |
| `TestRemovePrimaryDomainRejected` | `422` |
| `TestDomainsListsOnlyContextSchool` | Isolasi |
| `TestManageDomainsPolicy` | Allow/deny/other school |

### 13.2 Test yang tidak dijalankan

- DNS nyata, TLS, canonical redirect, `www`/apex, cookie/CORS/CSRF, OAuth callback, webhook, plan limit, polling, audit, UI.

## 14. Rencana implementasi file

- `modules/platform/database/migrations/2026_12_13_000700_platform_add_verification_token_to_school_domains.go`
- `modules/platform/database/migrations/migrations.go`
- `modules/platform/models/school_domain.go` (kolom token)
- `modules/platform/domains.go`
- `modules/platform/domains_test.go`
- `modules/platform/module.go` (permission key)
- `policies/school.go`

## 15. Keputusan terbuka

| Item | Status | Pemilik berikutnya |
| --- | --- | --- |
| Format subdomain dan reserved | **`Belum ditetapkan`** | `custom_domains` v2 |
| Custom domain per plan dan jumlahnya | **`Belum ditetapkan`** | `custom_domains` v2 + `subscription_billing` |
| Tipe domain (apex/www/portal/admin/api/wildcard) | **`Belum ditetapkan`** | `custom_domains` v2 |
| Metode verifikasi DNS final | **`Belum ditetapkan`** | `custom_domains` v2 |
| Polling/retry dan notifikasi | **`Belum ditetapkan`** | `custom_domains` v2 |
| TLS provisioning/renewal | **`Belum ditetapkan`** | `custom_domains` v2 + deployment |
| Canonical domain dan redirect | **`Belum ditetapkan`** | `custom_domains` v2 |
| Cookie/session, CSRF, CORS, OAuth, webhook per domain | **`Belum ditetapkan`** | `security_compliance` |
| Audit domain | **`Belum ditetapkan`** | `audit_logs` |
| UI/form domain | **`Belum ditetapkan`** | `school_admin_portal` |
