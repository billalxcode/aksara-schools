---
title: "Organizations & Schools Implementation"
feature: "organizations_schools"
slug: "organizations_schools"
version: "v1"
status: "draft"
created_at: "2026-12-12T15:10:00Z"
updated_at: "2026-12-12T15:10:00Z"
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
  - developer
  - security
priority: "high"
owner: "user"
requested_by: "user"
source: "user_brainstorming_request"
related_features:
  - multi_tenancy
  - school_settings
  - school_structure
  - branding_theming
dependencies:
  - multi_tenancy
  - roles_permissions
tags:
  - school-profile
  - organization
  - tenant-settings
supersedes: null
superseded_by: null
change_summary: "Spesifikasi implementasi pertama organizations_schools: profil sekolah internal read/update, validasi field identitas, permission terpisah, tenant scoping, address ditunda, kriteria selesai, dan rencana test backend untuk AKSAR-19 sampai AKSAR-22."
versioning_policy: "Do not overwrite; create v2/v3 for changes."
---

# Organizations & Schools — Implementation Specification v1

Spesifikasi ini menerjemahkan keputusan user pada `.caches/brainstromings/organizations_schools/v1.md` menjadi rancangan implementasi backend untuk tugas AKSAR-19 sampai AKSAR-22.

## 1. Ringkasan

Tujuan fase ini (backend saja, tanpa halaman baru):

1. Aksi backend untuk membaca dan memperbarui profil identitas sekolah pada tenant context.
2. Validasi dan normalisasi field identitas yang sudah ada di tabel `schools`.
3. Permission terpisah `platform.schools.update` melalui policy `auth.Ability`.
4. Tenant scoping: sekolah yang diubah selalu berasal dari context host, bukan input.
5. Test package untuk aksi, validasi, isolasi tenant, dan policy.

Fase ini sengaja **tidak** membangun:

- Halaman, form, atau route HTTP profil sekolah.
- Perubahan slug, subdomain, domain, status, atau tipe sekolah.
- Address terstruktur, koordinat, kontak darurat, kepala sekolah, website, media sosial.
- Legal entity, NPWP, tax id, sumber dana, dan data billing/payroll.
- Branding, logo, favicon, seal, letterhead, warna, font.
- Multi-campus, kurikulum, tahun ajaran, school hours, attendance policy.
- Versioning profile, approval, dan audit (menunggu `audit_logs`).
- Export/import profil sekolah.

Semua yang belum diputuskan ditandai **`Belum ditetapkan`**.

## 2. Sumber keputusan dan aturan kepatuhan

| Sumber | Dipakai untuk |
| --- | --- |
| `.caches/brainstromings/organizations_schools/v1.md` | School per tenant, SD/SMP/SMA/SMK, single campus, Kurikulum Merdeka, Bahasa Indonesia, internal-only, edit oleh school admin + audit, sensitive permission terpisah |
| `.caches/brainstromings/multi_tenancy/v1.md` + `implementation-v1.md` | Tenant context dan host resolution |
| `.caches/brainstromings/roles_permissions/v1.md` + `implementation-v1.md` | Permission, policy, default deny |
| `.caches/brainstromings/database_schema/v1.md` | Kolom `schools` |
| `go.laravel.com v0.3.0` docs | `authorization.md`, `validation.md`, `models.md`, `testing.md` |

Aturan:

- Keputusan user pada `v1` tidak diubah.
- Setiap default teknis diberi label **DEFAULT TEKNIS**.
- Hal yang tidak diputuskan diberi label **`Belum ditetapkan`**.

## 3. Ruang lingkup dan fase

| Fase | Cakupan | Status |
| --- | --- | --- |
| AKSAR-19 | Spesifikasi ini | Dikerjakan |
| AKSAR-20 | Aksi profil, permission key, policy, test dasar | Menunggu AKSAR-19 |
| AKSAR-21 | Test matrix profil, tenant, policy, check proyek | Menunggu AKSAR-20 |
| AKSAR-22 | Review kesiapan, risiko, readback | Menunggu AKSAR-21 |
| Fase lanjutan | Route/UI, address, branding, legal, academic setup, multi-campus | `Belum ditetapkan` |

## 4. Pemetaan fungsi

| ID | Fungsi | Komponen | Modul |
| --- | --- | --- | --- |
| F1 | Baca profil sekolah context | `platform.RequireSchool` | `platform` |
| F2 | Update identitas sekolah | `platform.UpdateSchoolProfile` | `platform` |
| F3 | Validasi + normalisasi field | `platform.UpdateSchoolProfile` | `platform` |
| F4 | Permission terpisah | `platform.PermissionSchoolUpdate` | `platform` |
| F5 | Policy update | `policies.UpdateSchool` | app `policies` |
| F6 | Tenant scoping | Context, bukan input | `platform` |
| F7 | Test isolasi + policy | Package test | `platform`, `policies` |

## 5. Pengguna dan permission

| Pengguna | Dampak |
| --- | --- |
| `school_admin` | Boleh mengubah profil identitas bila role memiliki `platform.schools.update`. |
| Principal / guru / staff | Hanya bila diberi permission; default tidak. |
| `platform_admin` | Tidak mendapat akses data tenant tanpa membership. |
| `developer` | Memakai aksi dan policy di handler mendatang. |
| `security` | Memeriksa tenant scoping, permission, dan field sensitif. |

- Permission `platform.schools.update` adalah permission mutasi profil identitas.
- Permission legal/billing/payroll terpisah **`Belum ditetapkan`**.
- Matrix role built-in untuk permission ini **`Belum ditetapkan`**.
- Seeding `platform.schools.update` ke tabel permission **`Belum ditetapkan`**; test membuat baris permission lewat factory. Sampai seeder katalog permission platform dibangun, permission tidak tersedia di production.

## 6. Data dan model

Kolom `schools` yang dipakai pada fase ini:

| Kolom | Dapat diubah |
| --- | --- |
| `name` | Ya, wajib |
| `short_name` | Ya, opsional |
| `legal_name` | Ya, opsional |
| `npsn` | Ya, opsional |
| `accreditation` | Ya, opsional |
| `phone` | Ya, opsional |
| `email` | Ya, opsional |
| `address` | Tidak (jsonb, detail **`Belum ditetapkan`**) |
| `slug` | Tidak |
| `school_type` | Tidak |
| `status` | Tidak |
| `timezone`, `locale` | Tidak |

Tidak ada migration baru. Model `School` tetap.

## 7. Aksi backend

File: `modules/platform/profile.go`.

```go
// SchoolProfileInput holds the editable identity fields.
type SchoolProfileInput struct {
	Name          string
	ShortName     string
	LegalName     string
	NPSN          string
	Accreditation string
	Phone         string
	Email         string
}

// UpdateSchoolProfile updates the school attached to ctx.
func UpdateSchoolProfile(ctx context.Context, in SchoolProfileInput) (*models.School, error)
```

Aturan:

1. Sekolah berasal dari `RequireSchool(ctx)`, lalu dimuat ulang dengan query `WhereEq("id", current.ID)`.
2. `Name` wajib, di-trim, maksimal 150 karakter.
3. Opsional di-trim; string kosong disimpan sebagai `NULL`.
4. `Email` dinormalisasi lowercase dan divalidasi dengan `net/mail`, maksimal 150 karakter.
5. `Phone` hanya boleh angka, spasi, `+`, `-`, `(`, `)`, maksimal 20 karakter.
6. `ShortName` maks 50, `LegalName` maks 150, `NPSN` maks 20, `Accreditation` maks 10.
7. `Slug`, `status`, `school_type`, `timezone`, dan `locale` tidak pernah berubah.
8. Tidak ada `school_id` dari input; ID selalu dari context.
9. Mengembalikan sekolah terbaru.
10. Audit perubahan **`Belum ditetapkan`** sampai `audit_logs`.

## 8. Policy

File: `policies/school.go`.

```go
func UpdateSchool(school *platformmodels.School) auth.Ability[appmodels.User]
```

Aturan:

1. Wajib permission `platform.schools.update` (`identity.Authorize`).
2. Sekolah pada context harus memiliki ID yang sama dengan `school`.
3. Tanpa tenant context atau beda sekolah → `auth.DenyAsNotFound()` setelah permission lolos.
4. Tanpa permission → denial biasa (`403`).
5. Policy tidak melakukan bypass untuk `platform_admin`.

## 9. Tenant context

- Request ke host sekolah A hanya dapat mengubah sekolah A.
- Input tidak dapat memilih sekolah lain.
- Dua request berurutan ke host berbeda tidak berbagi context.
- `platform_admin` tanpa membership tetap ditolak.

## 10. Keamanan

- Field yang dapat diubah dibatasi allowlist.
- `slug`/domain/status/tipe tidak berubah lewat aksi.
- Data legal/billing/payroll tidak masuk fase ini.
- Email/phone divalidasi untuk mencegah data rusak.
- Policy default deny.

## 11. Risiko dan mitigasi

| Risiko | Dampak | Mitigasi |
| --- | --- | --- |
| IDOR profil sekolah | Mengubah sekolah lain | ID dari context + reload scoped + test |
| Tanpa permission | Escalation | Policy + `auth.Authorize` |
| Field berlebih berubah | Data rusak | Allowlist `db.Values` + test |
| Slug berubah | Domain rusak | Slug tidak termasuk input |
| Permission belum di-seed | Tidak ada yang bisa edit di prod | Dicatat; UI/matrix belum ada |
| Audit belum ada | Perubahan tidak terlacak | Menunggu `audit_logs` |

## 12. Kriteria selesai AKSAR-20

- [ ] `platform.UpdateSchoolProfile` memperbarui field allowlist pada sekolah context.
- [ ] Nama kosong, email invalid, phone invalid, dan field terlalu panjang ditolak `422`.
- [ ] Email dinormalisasi lowercase; string kosong menjadi `NULL`.
- [ ] Slug, status, dan tipe sekolah tidak berubah.
- [ ] Sekolah lain tidak berubah.
- [ ] Tanpa tenant context → `ErrNoTenant`.
- [ ] Policy `policies.UpdateSchool` allow hanya dengan permission dan sekolah sama.
- [ ] Semua check proyek lulus.

## 13. Rencana test

### 13.1 Package `platform`

File: `modules/platform/profile_test.go`, package `platform_test`.

| Test | Isi |
| --- | --- |
| `TestUpdateSchoolProfile` | Field tersimpan, trim, email lowercase |
| `TestUpdateSchoolProfileClearsOptionalFields` | String kosong → `NULL` |
| `TestUpdateSchoolProfileValidation` | Nama kosong, email invalid, phone invalid, terlalu panjang |
| `TestUpdateSchoolProfileRequiresTenant` | `ErrNoTenant` |
| `TestUpdateSchoolProfileDoesNotTouchOtherSchools` | Sekolah lain tetap |
| `TestUpdateSchoolProfileKeepsIdentity` | Slug/status/type tetap |
| `TestUpdateSchoolPolicy` | Allow dengan permission + sekolah sama |
| `TestUpdateSchoolPolicyWithoutPermission` | Deny |
| `TestUpdateSchoolPolicyForOtherSchool` | Deny |

### 13.2 Test yang tidak dijalankan

- Route/UI, address, branding, legal, academic setup, multi-campus, audit, approval, versioning.

## 14. Rencana implementasi file

- `modules/platform/profile.go`
- `modules/platform/profile_test.go`
- `modules/platform/module.go` (permission key metadata)
- `policies/school.go`

## 15. Keputusan terbuka

| Item | Status | Pemilik berikutnya |
| --- | --- | --- |
| Required field final per tipe sekolah | **`Belum ditetapkan`** | `organizations_schools` v2 |
| Address, kontak darurat, website, sosial, principal | **`Belum ditetapkan`** | `organizations_schools` v2 |
| Legal/billing/payroll fields | **`Belum ditetapkan`** | `organizations_schools` v2 |
| Branding assets dan tema | **`Belum ditetapkan`** | `branding_theming` |
| Multi-campus | **`Belum ditetapkan`** | `organizations_schools` v2 |
| Timezone/locale/currency editable | **`Belum ditetapkan`** | `school_settings` |
| Route, UI, form | **`Belum ditetapkan`** | `school_admin_portal` |
| Seeding permission platform | **`Belum ditetapkan`** | `roles_permissions` v2 |
| Approval dan versioning profile | **`Belum ditetapkan`** | `organizations_schools` v2 |
| Audit profil | **`Belum ditetapkan`** | `audit_logs` |
