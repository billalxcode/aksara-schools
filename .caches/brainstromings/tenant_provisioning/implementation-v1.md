---
title: "Tenant Provisioning Implementation"
feature: "tenant_provisioning"
slug: "tenant_provisioning"
version: "v1"
status: "draft"
created_at: "2026-12-12T14:40:00Z"
updated_at: "2026-12-12T14:40:00Z"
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
  - developer
  - support
priority: "high"
owner: "user"
requested_by: "user"
source: "user_brainstorming_request"
related_features:
  - multi_tenancy
  - organizations_schools
  - subscription_billing
  - user_accounts_authentication
  - roles_permissions
  - onboarding_help_support
dependencies:
  - multi_tenancy
  - roles_permissions
  - user_accounts_authentication
tags:
  - provisioning
  - onboarding
  - tenant-lifecycle
  - saas
supersedes: null
superseded_by: null
change_summary: "Spesifikasi implementasi pertama tenant_provisioning: aksi provisioning transaksional sekolah + admin pertama + membership + role bawaan, command CLI, rollback, isolasi tenant, kriteria selesai, dan rencana test untuk AKSAR-14 sampai AKSAR-17."
versioning_policy: "Do not overwrite; create v2/v3 for changes."
---

# Tenant Provisioning — Implementation Specification v1

Spesifikasi ini menerjemahkan keputusan user pada `.caches/brainstromings/tenant_provisioning/v1.md` menjadi rancangan implementasi untuk tugas AKSAR-14 sampai AKSAR-17.

## 1. Ringkasan

Tujuan fase ini:

1. Aksi provisioning transaksional: satu sekolah baru, domain utama, akun admin pertama, membership aktif, dan role `school_admin`.
2. Rollback penuh bila salah satu langkah gagal: tidak ada sekolah, user, domain, atau membership parsial.
3. Command CLI tipis `school:provision` agar platform admin dapat menjalankan provisioning tanpa UI.
4. Test isolasi tenant dan kegagalan parsial.

Fase ini sengaja **tidak** membangun:

- Approval platform admin dan portal admin platform.
- Plan, kontrak, invoice, pembayaran, dan billing.
- Invitation email, magic link, SSO, dan MFA admin.
- Seed setting, branding, academic year, kelas, mapel, template dokumen, dan sample data (modul pemiliknya belum ada).
- Idempotency key, async job, retry, dan `provisioning_jobs`.
- Onboarding checklist.
- Migrasi data awal dari spreadsheet/SIS lama.
- Suspension, cancellation, archive, export, deletion, dan retention tenant.

Semua yang belum diputuskan ditandai **`Belum ditetapkan`**.

## 2. Sumber keputusan dan aturan kepatuhan

| Sumber | Dipakai untuk |
| --- | --- |
| `.caches/brainstromings/tenant_provisioning/v1.md` | Actor platform admin, minimum setup, paid from start, onboarding, lifecycle, retention |
| `.caches/brainstromings/multi_tenancy/v1.md` + `implementation-v1.md` | Tenant model, host/domain, context, platform admin tanpa akses data tenant |
| `.caches/brainstromings/roles_permissions/v1.md` + `implementation-v1.md` | Built-in role, membership role, custom role |
| `.caches/brainstromings/user_accounts_authentication/v1.md` + `implementation-v1.md` | Admin account, verifikasi email, password, session |
| `.caches/brainstromings/database_schema/v1.md` | Kolom `schools`, `school_domains`, `school_memberships`, `users`, `provisioning_jobs` |
| `.caches/brainstromings/module_architecture/v1.md` | Kepemilikan modul, lifecycle hook, dependency satu arah |
| `go.laravel.com v0.3.0` docs | `console.md`, `database.md`, `models.md`, `hashing.md`, `testing.md` |

Aturan:

- Keputusan user pada `v1` tidak diubah spesifikasi ini.
- Setiap default teknis diberi label **DEFAULT TEKNIS**.
- Yang tidak diputuskan diberi label **`Belum ditetapkan`**.

## 3. Ruang lingkup dan fase

| Fase | Cakupan | Status |
| --- | --- | --- |
| AKSAR-14 | Spesifikasi ini | Dikerjakan |
| AKSAR-15 | Aksi provisioning, command, test dasar | Menunggu AKSAR-14 |
| AKSAR-16 | Test matrix provisioning, rollback, isolasi, check proyek | Menunggu AKSAR-15 |
| AKSAR-17 | Review kesiapan, risiko, readback | Menunggu AKSAR-16 |
| Fase lanjutan | Billing, invitation, seed modul, onboarding, migrasi data, lifecycle tenant | `Belum ditetapkan` |

## 4. Pemetaan fungsi

| ID | Fungsi | Komponen | Modul |
| --- | --- | --- | --- |
| F1 | Membuat baris sekolah + domain utama | `platform.CreateSchool` | `platform` |
| F2 | Membuat akun admin pertama | `identity.ProvisionSchool` | `identity` |
| F3 | Membuat membership admin | `identity.ProvisionSchool` | `identity` |
| F4 | Menugaskan role bawaan `school_admin` | `identity.AssignRole` / provisioning | `identity` |
| F5 | Rollback bila gagal | `db.Transaction` | `identity` |
| F6 | Menjalankan provisioning dari CLI | `school:provision` | core `commands` |
| F7 | Isolasi tenant baru | Context + membership + permission | `platform`, `identity` |
| F8 | Tolak duplikasi email/slug/domain | Unique constraint + error `422` | `identity`, `platform` |

## 5. Pengguna dan permission

| Pengguna | Dampak |
| --- | --- |
| `platform_admin` | Menjalankan command/aksi provisioning. Tidak otomatis mendapat akses data tenant baru. |
| `school_admin` baru | Login setelah email terverifikasi; mendapat role `school_admin`; hanya sekolahnya sendiri. |
| Admin sekolah lain | Tidak dapat melihat atau mengakses tenant baru. |
| `developer` | Memakai aksi `identity.ProvisionSchool` dan command di test. |
| `security` | Memeriksa rollback, tidak ada bypass, dan admin baru tidak lintas sekolah. |
| `qa` | Menjalankan matriks test Bagian 17. |

Provisioning adalah aksi istimewa platform. Pada fase ini belum ada otorisasi platform-level, sehingga aksi hanya dipanggil dari command internal/test; tidak ada route HTTP.

## 6. Model dan data

### 6.1 Baris yang dibuat

| Tabel | Isi |
| --- | --- |
| `schools` | `name`, `short_name`, `slug`, `school_type`, `timezone`, `locale`, `status = active` |
| `school_domains` | `<slug>.<base host>`, `type = subdomain`, `is_primary = true`, `verified_at = now` |
| `users` | `name`, `email` unik global, `password` hash, `email_verified_at = NULL` |
| `school_memberships` | `school_id`, `user_id`, `role_id = school_admin`, `status = active`, `joined_at = now` |

### 6.2 Tidak dibuat pada fase ini

- Baris `school_settings`, `school_branding`, `academic_years`, `terms`, `classes`, `subjects`, template, plan, subscription, invoice.
- `provisioning_jobs` dan jejak audit.
- Storage/cache/search namespace fisik (helper sudah ada, pembuatan resource `Belum ditetapkan`).

### 6.3 Role admin

- Role dicari dengan `key = school_admin` dan `school_id IS NULL`.
- Bila role belum di-seed, provisioning gagal `422` dengan pesan bahwa role bawaan belum tersedia dan seluruh transaksi rollback.
- Matrix permission `school_admin` tetap `Belum ditetapkan`; provisioning tidak menambah permission.

### 6.4 Verifikasi email admin

**DEFAULT TEKNIS:** akun admin dibuat dengan `email_verified_at = NULL`. Admin login, diarahkan ke halaman verifikasi, dan memakai tombol kirim ulang. Kebijakan verifikasi per role **`Belum ditetapkan`**.

## 7. Aksi provisioning

File: `modules/identity/provisioning.go`.

```go
type ProvisionSchoolInput struct {
	School platform.CreateSchoolInput
	Admin  ProvisionAdminInput
}

type ProvisionAdminInput struct {
	Name     string
	Email    string
	Password string
}

type ProvisionedSchool struct {
	School     *platformmodels.School
	Admin      *appmodels.User
	Membership *models.SchoolMembership
}

func ProvisionSchool(ctx context.Context, in ProvisionSchoolInput) (*ProvisionedSchool, error)
```

Aturan:

1. Validasi admin: nama wajib, email valid dan lowercase, password minimal 8 karakter (**DEFAULT TEKNIS**).
2. Sekolah divalidasi oleh `platform.CreateSchool` (nama, slug, tipe, timezone, locale).
3. Seluruh langkah berjalan dalam satu `db.Transaction`.
4. `platform.CreateSchool` dipanggil di dalam transaksi; sekolah + domain ikut rollback.
5. Password di-hash dengan `hash.Make(ctx, password)`; plaintext tidak disimpan.
6. Duplikasi email/slug/domain mengembalikan `422` dan tidak menyisakan baris parsial.
7. Aksi mengembalikan sekolah, admin, dan membership yang sudah dibuat.
8. Aksi tidak membaca `school_id` dari input untuk menentukan tenant; sekolah baru adalah hasil provisioning.
9. Aksi tidak memberi platform admin membership atau akses tenant.

Lokasi aksi di `identity` karena `identity` sudah bergantung pada `platform` dan memiliki user, membership, serta role. Pemindahan ke lifecycle hook `platform` adalah `Belum ditetapkan` (`module_architecture`).

## 8. Command CLI

File: `commands/provision_school.go`.

```shell
laravel school:provision \
  --name="SMA Negeri 1" \
  --slug=sman-1 \
  --type=sma \
  --admin-name="Budi" \
  --admin-email=budi@example.com \
  --admin-password=rahasia-baru
```

Flags: `--name`, `--short-name`, `--slug`, `--type`, `--timezone`, `--locale`, `--admin-name`, `--admin-email`, `--admin-password`.

- Command hanya memanggil aksi dan mencetak hasil (ID sekolah, slug, domain, email admin).
- Password lewat flag adalah sementara dan tidak aman untuk histori shell; UI platform admin adalah `Belum ditetapkan`.
- Command tidak meminta konfirmasi interaktif pada fase ini.

## 9. Tenant context dan isolasi

- Setelah provisioning, request ke host sekolah baru menghasilkan context sekolah tersebut.
- Admin baru hanya dapat membuka probe sekolahnya sendiri.
- Admin sekolah lain mendapat `403`.
- Tidak ada impersonation atau akses platform admin ke data tenant.

## 10. Transaksi dan kegagalan

| Kegagalan | Hasil |
| --- | --- |
| Email admin sudah dipakai | `422`; tidak ada sekolah/domain/membership baru |
| Slug/domain sudah dipakai | `422`; tidak ada user/membership baru |
| Role bawaan belum di-seed | `422`; seluruh transaksi rollback |
| Hash password gagal | Error; seluruh transaksi rollback |
| Membership gagal (FK/unique) | Error; seluruh transaksi rollback |
| Validasi admin gagal | `422`; tidak ada baris dibuat |

Tidak ada retry otomatis, idempotency key, atau job async pada fase ini: **`Belum ditetapkan`**.

## 11. Keamanan

- Password hanya disimpan sebagai hash; command tidak mencetak password.
- Email admin dinormalisasi lowercase agar sesuai unique global.
- Slug sekolah divalidasi `platform.CreateSchool`.
- Tidak ada seluruh tenant dari input body/query.
- Tidak ada role platform pada membership sekolah.
- Admin baru tidak mewarisi session platform admin.
- Audit provisioning menunggu `audit_logs`.

## 12. Risiko dan mitigasi

| Risiko | Dampak | Mitigasi |
| --- | --- | --- |
| Partial provisioning | Sekolah/user yatim | Satu transaksi + test rollback |
| Duplikasi slug/domain | Konflik host | Unique constraint platform |
| Duplikasi email | Dua akun | Unique global user + test |
| Role bawaan hilang | Admin tanpa role | Gagal eksplisit + rollback |
| Bypass platform admin | Data tenant bocor | Tanpa membership/impersonation |
| Password bocor | Akun diambil alih | Hash + tidak dicetak |
| Seed modul belum ada | Sekolah belum lengkap | Fase modul berikutnya; onboarding `Belum ditetapkan` |

## 13. Kriteria selesai AKSAR-15

- [ ] `identity.ProvisionSchool` membuat sekolah, domain, user, membership, dan role dalam satu transaksi.
- [ ] Email/slug/domain duplikat menghasilkan `422` tanpa data parsial.
- [ ] Role bawaan yang hilang menghasilkan error tanpa data parsial.
- [ ] Password tersimpan sebagai hash.
- [ ] Command `school:provision` terdaftar dan mencetak hasil.
- [ ] Admin baru dapat login (setelah verifikasi) dan membuka probe sekolahnya.
- [ ] Admin sekolah lain tidak dapat membuka probe sekolah baru.
- [ ] Semua check proyek lulus.

## 14. Rencana test

### 14.1 Feature test

File: `tests/feature/provisioning_test.go`.

| Test | Skenario |
| --- | --- |
| `TestProvisionSchoolCreatesTenantAndAdmin` | Sekolah, domain primary, user, membership, role `school_admin` |
| `TestProvisionedAdminReachesOwnProbe` | Login + verifikasi + probe sekolah sendiri |
| `TestProvisionedAdminCannotReachAnotherSchool` | Probe sekolah lain `403` |
| `TestProvisionRejectsDuplicateAdminEmail` | `422`, tidak ada sekolah baru |
| `TestProvisionRejectsDuplicateSlug` | `422`, tidak ada user baru |
| `TestProvisionRequiresBuiltInRole` | Seeder role tidak dijalankan, `422`, rollback |
| `TestProvisionHashesPassword` | Hash bukan plaintext dan dapat login |

### 14.2 Package test

File: `modules/identity/provisioning_test.go`.

| Test | Isi |
| --- | --- |
| `TestProvisionSchoolInputValidation` | Nama/email/password admin |
| `TestProvisionSchoolRollsBackOnFailure` | Jumlah baris sebelum dan sesudah |
| `TestProvisionSchoolDoesNotGrantPlatformAccess` | Tidak ada membership tambahan / bypass |

### 14.3 Test yang tidak dijalankan

- Billing/plan/contract, invitation email, MFA admin, onboarding seed, migrasi data, lifecycle tenant.

## 15. Rencana implementasi file

- `modules/identity/provisioning.go`
- `modules/identity/provisioning_test.go`
- `commands/provision_school.go`
- `commands/commands.go` (registrasi)
- `tests/feature/provisioning_test.go`

## 16. Keputusan terbuka

| Item | Status | Pemilik berikutnya |
| --- | --- | --- |
| Field wajib sekolah per tipe/curriculum | **`Belum ditetapkan`** | `organizations_schools` |
| Invitation/password setup/MFA admin | **`Belum ditetapkan`** | `user_accounts_authentication` v2 |
| Plan, contract, invoice, payment | **`Belum ditetapkan`** | `subscription_billing` |
| Seed setting/branding/academic/template | **`Belum ditetapkan`** | modul masing-masing |
| Idempotency, async job, retry, `provisioning_jobs` | **`Belum ditetapkan`** | `tenant_provisioning` v2 |
| Onboarding checklist dan sample data | **`Belum ditetapkan`** | `onboarding_help_support` |
| Suspension, cancellation, archive, export, deletion, retention | **`Belum ditetapkan`** | `tenant_provisioning` v2 + `data_privacy` |
| Status lifecycle tenant lengkap | **`Belum ditetapkan`** | `tenant_provisioning` v2 |
| UI platform admin | **`Belum ditetapkan`** | `platform_admin_portal` |
