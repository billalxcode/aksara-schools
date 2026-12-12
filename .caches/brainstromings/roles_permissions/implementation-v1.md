---
title: "Roles & Permissions Implementation"
feature: "roles_permissions"
slug: "roles_permissions"
version: "v1"
status: "draft"
created_at: "2026-12-12T13:45:00Z"
updated_at: "2026-12-12T13:45:00Z"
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
  - security
  - qa
priority: "high"
owner: "user"
requested_by: "user"
source: "user_brainstorming_request"
related_features:
  - multi_tenancy
  - user_accounts_authentication
  - database_schema
  - module_architecture
  - audit_logs
  - security_compliance
dependencies:
  - multi_tenancy
  - user_accounts_authentication
tags:
  - rbac
  - authorization
  - roles
  - permissions
  - policies
supersedes: null
superseded_by: null
change_summary: "Spesifikasi implementasi pertama roles_permissions: katalog permission dari metadata modul, tabel roles/permissions/role_permissions, FK role membership, API otorisasi berbasis policy framework, custom role per sekolah, proteksi built-in role, pemisahan platform admin, kriteria selesai, dan rencana test untuk AKSAR-34 sampai AKSAR-37."
versioning_policy: "Do not overwrite; create v2/v3 for changes."
---

# Roles & Permissions — Implementation Specification v1

Spesifikasi ini menerjemahkan keputusan user pada `.caches/brainstromings/roles_permissions/v1.md` menjadi rancangan implementasi untuk tugas AKSAR-34 sampai AKSAR-37 pada project Aksara Schools.

## 1. Ringkasan

Tujuan fase ini:

1. Tabel `roles`, `permissions`, `role_permissions`, dan FK `school_memberships.role_id` milik modul `identity`.
2. Katalog permission yang dideklarasikan tiap modul melalui `moduleapi.Metadata.PermissionKeys` dan di-seed idempotent.
3. Built-in role yang dilindungi dan custom role per sekolah.
4. Pemeriksaan izin di backend yang selalu melalui tenant context, bukan dari input request.
5. Integrasi dengan policy `auth.Ability` milik framework: `auth.Authorize`, `auth.Can`, dan middleware route.
6. Shared prop Inertia berisi role + permission user agar UI dapat menyembunyikan aksi tanpa menjadi pengganti enforcement.
7. Test isolasi lintas sekolah, proteksi built-in, dan permission matrix dasar.

Fase ini sengaja **tidak** membangun:

- Role matrix built-in × permission × scope final.
- Scope data (class, subject, own, children, department) dan field-level permissions.
- Approval/dual control, delegation, temporary access, effective dating, dan role history.
- Permission cache antar request dan invalidasi terdistribusi.
- UI manajemen role/membership.
- Permission platform-level dan otorisasi platform admin.
- Permission export, bulk action, dan API token.

Semua yang belum diputuskan ditandai **`Belum ditetapkan`** dan tidak diisi dengan asumsi.

## 2. Sumber keputusan dan aturan kepatuhan

| Sumber | Dipakai untuk |
| --- | --- |
| `.caches/brainstromings/roles_permissions/v1.md` | Keputusan user: built-in role, custom role, area, scope, sensitive data, approval, platform support, tenant isolation |
| `.caches/brainstromings/multi_tenancy/v1.md` + `implementation-v1.md` | Tenant context, membership gate, scoping, host/header, pemisahan platform admin |
| `.caches/brainstromings/database_schema/v1.md` | Kolom `roles`, `permissions`, `role_permissions`, `school_memberships` |
| `.caches/brainstromings/module_architecture/v1.md` | Kepemilikan modul, dependency, gate backend, permission sebagai lapisan terpisah dari modul aktif |
| `.caches/brainstromings/user_accounts_authentication/v1.md` | User global dan sesi autentikasi |
| `go.laravel.com v0.3.0` docs | `authorization.md`, `authentication.md`, `models.md`, `schema.md`, `testing.md` |

Aturan kepatuhan:

- Keputusan user pada `v1` tidak diubah oleh spesifikasi ini.
- Technical default hanya dipakai jika `v1` menyebutnya atau framework memaksa pilihan; setiap default diberi label **DEFAULT TEKNIS**.
- Hal yang tidak diputuskan diberi label **`Belum ditetapkan`**.
- Route yang sudah ada (`identity.account.school`) tetap berfungsi dan hanya ditambah shared prop.

## 3. Ruang lingkup dan fase

| Fase | Cakupan | Status |
| --- | --- | --- |
| AKSAR-34 | Spesifikasi ini | Dikerjakan |
| AKSAR-35 | Tabel, model, seeder, API otorisasi, custom role action, middleware, shared prop, test dasar | Menunggu AKSAR-34 |
| AKSAR-36 | Test matrix role + permission + tenant + middleware + check proyek | Menunggu AKSAR-35 |
| AKSAR-37 | Review kesiapan, risiko, dan readback | Menunggu AKSAR-36 |
| Fase lanjutan | Scope engine, field-level, approval/dual control, delegation, cache invalidasi, UI role, platform authorization, API token | `Belum ditetapkan` |

## 4. Pemetaan fungsi

| ID | Fungsi | Komponen | Modul |
| --- | --- | --- | --- |
| F1 | Katalog permission dari metadata modul | `moduleapi.Metadata.PermissionKeys`, `identity/permissions` | `identity` |
| F2 | Penyimpanan role, permission, dan pemetaannya | `roles`, `permissions`, `role_permissions` | `identity` |
| F3 | Penugasan role ke membership | `school_memberships.role_id` + `identity.AssignRole` | `identity` |
| F4 | Proteksi built-in role | `identity.CreateRole`, `UpdateRole`, `DeleteRole`, `SyncRolePermissions` | `identity` |
| F5 | Resolusi izin user | `identity.Permits`, `identity.Permissions` | `identity` |
| F6 | Integrasi policy framework | `identity.Authorize`, `identity.Ability` | `identity` |
| F7 | Enforcement route | `identity.Permission` middleware | `identity` |
| F8 | Shared prop Inertia | `identity.ShareAccess` | `identity` |
| F9 | Pemisahan platform admin | Tanpa membership = tanpa akses tenant; tanpa impersonation |
| F10 | Isolasi role lintas sekolah | Validasi role saat penugasan + test dua sekolah | `identity` |

## 5. Pengguna dan permission

### 5.1 Pengguna

| Pengguna | Dampak |
| --- | --- |
| `school_admin` | Mengelola custom role dan penugasan role sesuai permission yang diberikan. Built-in role tidak dapat diubah. |
| Guru, staff, siswa, orang tua | Mendapat izin dari role yang ditugaskan; scope data belum dibangun. |
| `platform_admin` | Tidak mendapat akses data tenant tanpa membership. Tidak ada impersonation/break-glass. |
| `developer` | Memakai katalog permission, helper otorisasi, dan policy pattern. |
| `security` | Memeriksa default deny, isolasi role, proteksi built-in, dan tidak adanya bypass. |
| `qa` | Menjalankan matriks test Bagian 19. |

### 5.2 Aturan permission

- Fase ini membangun **mesin** permission, bukan matrix final. Built-in role di-seed tanpa pemetaan permission.
- Matrix built-in role × permission × scope: **`Belum ditetapkan`**. Test membuat `role_permissions` lewat factory.
- Membership bukan permission. Role yang ditugaskan memberi permission; handler/policy tetap memeriksa izin.
- Semua pemeriksaan izin memakai membership dari context tenant, bukan `role_id` dari body/query/header.
- Tidak ada bypass untuk `platform_admin`, superuser, atau role global apa pun.

## 6. Model peran dan izin

### 6.1 Definisi

- **Permission** = satu kemampuan abstrak dengan key stabil, misalnya `identity.roles.manage`.
- **Role** = kumpulan permission. Built-in role dimiliki platform dan tidak dapat diubah sekolah. Custom role dimiliki satu sekolah.
- **Role assignment** = `school_memberships.role_id` untuk satu user di satu sekolah.
- **Ability check** = pemanggilan `auth.Authorize`/`auth.Can` pada policy yang memanggil `identity.Authorize`.

### 6.2 Built-in versus custom role

| Jenis | `school_id` | `type` | `is_locked` | Dapat diubah sekolah |
| --- | --- | --- | --- | --- |
| Built-in | NULL | `built_in` | true | Tidak |
| Custom | ID sekolah | `custom` | false | Ya, oleh sekolah pemilik |

Rekonsiliasi dengan keputusan user "role di-scope school_id":

- Definisi built-in bersifat platform-global dan immutable agar tidak ada sekolah yang dapat mengubah role bersama.
- Penugasan role, custom role, permission check, audit, dan session selalu melewati `school_id` milik membership.
- Custom role wajib memiliki `school_id` yang sama dengan membership yang memakainya.
- Platform admin tidak memakai tabel role sekolah; otorisasi platform adalah `Belum ditetapkan` (`platform_administration`).

**DEFAULT TEKNIS:** `roles.school_id` nullable mengikuti `database_schema/v1.md`, dengan partial unique index untuk built-in dan per-sekolah.

## 7. Model data

### 7.1 `roles`

| Kolom | Tipe | Constraint |
| --- | --- | --- |
| `id` | bigint identity | PK |
| `school_id` | bigint NULL | FK `schools(id)` `ON DELETE CASCADE` |
| `key` | varchar(64) | NOT NULL |
| `name` | varchar(100) | NOT NULL |
| `type` | varchar(20) | CHECK (`built_in`, `custom`) |
| `is_locked` | boolean | NOT NULL DEFAULT false |
| `created_at`, `updated_at` | timestamp UTC | |

Index:

- `UNIQUE (key) WHERE school_id IS NULL` (partial, raw SQL).
- `UNIQUE (school_id, key) WHERE school_id IS NOT NULL` (partial, raw SQL).
- Index `school_id`.

Catatan: schema builder framework belum menyediakan partial unique index, sehingga migration memakai `db.Exec` untuk dua index di atas. Target database adalah PostgreSQL; SQLite pada test mendukung partial index. MySQL/MariaDB di luar dukungan fase ini.

### 7.2 `permissions`

| Kolom | Tipe | Constraint |
| --- | --- | --- |
| `id` | bigint identity | PK |
| `key` | varchar(120) | NOT NULL UNIQUE |
| `area` | varchar(40) | NOT NULL |
| `description` | varchar(255) | NOT NULL |
| `created_at`, `updated_at` | timestamp UTC | |

### 7.3 `role_permissions`

| Kolom | Tipe | Constraint |
| --- | --- | --- |
| `id` | bigint identity | PK |
| `role_id` | bigint | FK `roles(id)` `ON DELETE CASCADE` |
| `permission_id` | bigint | FK `permissions(id)` `ON DELETE CASCADE` |
| `created_at`, `updated_at` | timestamp UTC | |

Index: `UNIQUE (role_id, permission_id)`, index `permission_id`.

### 7.4 Perubahan `school_memberships`

- FK baru `role_id REFERENCES roles(id) ON DELETE RESTRICT`.
- `role_id` tetap nullable; membership tanpa role tidak memiliki permission.
- Migration baru memakai `schema.Alter`.

### 7.5 Model

- `identity/models.Role`: `SchoolID *int64`, `Key`, `Name`, `Type`, `IsLocked`, timestamps, relasi `School *platformmodels.School`, `Permissions []Permission` (belongs_to_many via `role_permissions` bila didukung; jika tidak, query eksplisit).
- `identity/models.Permission`: `Key`, `Area`, `Description`, timestamps.
- `identity/models.RolePermission`: `RoleID`, `PermissionID`.
- `identity/models.SchoolMembership`: tambah relasi `Role *Role`.

## 8. Katalog permission

### 8.1 Konvensi key

**DEFAULT TEKNIS:** `<module>.<resource>.<action>` dengan huruf kecil, angka, dan underscore; minimal tiga segmen. Contoh: `identity.roles.view`, `identity.roles.manage`.

Konvensi final: **`Belum ditetapkan`** pada `v1`. Bila berubah, migration/rename harus didokumentasikan di versi berikutnya.

### 8.2 Permission fase ini

Katalog ada di `modules/identity/permissions/catalog.go`:

| Key | Area | Deskripsi |
| --- | --- | --- |
| `identity.memberships.view` | users | Melihat anggota sekolah |
| `identity.memberships.manage` | users | Mengelola anggota dan penugasan role |
| `identity.roles.view` | users | Melihat role |
| `identity.roles.manage` | users | Mengelola custom role dan pemetaan permission |
| `identity.permissions.view` | users | Melihat katalog permission |

`identity.Metadata().PermissionKeys` diisi dari katalog. Registry sudah memvalidasi key unik lintas modul.

### 8.3 Seeding permission

- Seeder `identity:permissions` melakukan upsert per key (cari by key; create atau update `area`/`description`).
- Seeder idempotent dan aman dijalankan ulang.
- Modul lain nantinya memiliki seeder permission sendiri untuk `PermissionKeys` miliknya; mereka tidak menulis katalog identity.

### 8.4 Seeding built-in role

- Seeder `identity:roles` melakukan upsert 11 built-in role sekolah dari `v1` dengan `school_id = NULL`, `type = built_in`, `is_locked = true`.
- `platform_admin` tidak di-seed sebagai role sekolah pada fase ini; otorisasi platform adalah `Belum ditetapkan`.
- Tidak ada `role_permissions` yang di-seed. Matrix adalah `Belum ditetapkan`.

## 9. Resolusi izin dan API otorisasi

File: `modules/identity/access.go`.

```go
// Permits reports whether the active member in ctx holds permission.
func Permits(ctx context.Context, permission string) (bool, error)

// Permissions returns the sorted permission keys of the member's role.
func Permissions(ctx context.Context) ([]string, error)

// Authorize returns nil when permitted, or an auth denial.
func Authorize(ctx context.Context, permission string) error

// Ability adapts a permission to the framework policy contract.
func Ability(permission string) auth.Ability[appmodels.User]

// HasRole reports whether the member holds the named built-in role.
func HasRole(ctx context.Context, key string) (bool, error)
```

Aturan:

1. `Permits` membaca `MembershipFrom(ctx)`.
2. Tanpa membership, status bukan `active`, atau `role_id` NULL → `false, nil` (default deny).
3. Permission tidak dikenal → `false, nil`.
4. Query role_permissions selalu memakai `role_id` dari membership, bukan input request.
5. Error database dikembalikan apa adanya; bukan dianggap deny.
6. Per-request memoization memakai `laravel.OnceFor` dengan key `{membershipID, permission}`. Cache tidak lintas request.
7. `Authorize` mengembalikan `auth.Deny("Anda tidak memiliki izin untuk tindakan ini.")` saat ditolak.
8. `Ability` menerima `*appmodels.User` tetapi keputusan sebenarnya memakai membership dari context; ini mengikuti kontrak framework.

### 9.1 Policy pattern

Policy tetap milik domain masing-masing:

```go
package policies

func ManageRoles() auth.Ability[appmodels.User] {
	return identity.Ability("identity.roles.manage")
}
```

Policy yang membutuhkan record menambahkan pemeriksaan atas record:

```go
func UpdateRole(role *identitymodels.Role) auth.Ability[appmodels.User] {
	return func(ctx context.Context, _ *appmodels.User) error {
		if err := identity.Authorize(ctx, "identity.roles.manage"); err != nil {
			return err
		}

		return auth.Allow(role.Type == identitymodels.RoleTypeCustom)
	}
}
```

Fase ini memakai ability tanpa record dan pola di atas; scope data per kelas/mapel belum diimplementasikan sampai scope engine dibangun.

## 10. Middleware dan route

```go
type Permission struct {
	Key string
}

func (m Permission) Handle(r *web.Request, next web.Next) *web.Response
```

- Urutan wajib: tenant resolve → authentication → `identity.RequireMembership` → `identity.Permission` → handler.
- Ditolak → `403 forbidden` dengan pesan Bahasa Indonesia, memakai `platform.AbortRequest` (JSON untuk `ExpectsJSON`, halaman error untuk web).
- Error database → `web.Fail`.
- Probe route yang ada tidak menambah permission gate pada fase ini; hanya menambah `identity.ShareAccess`.

```go
route.Name("identity.").Middleware(
	platform.RequireTenant{},
	RequireMembership{},
	identity.ShareAccess{},
	platform.ShareTenant{},
).Get("/account/school", ...)
```

`ShareAccess` menambahkan:

```json
{
  "access": {
    "role": { "id": 1, "key": "school_admin", "name": "Admin Sekolah" },
    "permissions": ["identity.roles.view"]
  }
}
```

`role` bernilai `null` bila membership belum memiliki role; `permissions` selalu array kosong bila tidak ada.

## 11. Custom role

File: `modules/identity/actions.go`.

```go
type RoleInput struct {
	Name        string
	Permissions []string
}

func CreateRole(ctx context.Context, in RoleInput) (*models.Role, error)
func UpdateRole(ctx context.Context, role *models.Role, in RoleInput) error
func DeleteRole(ctx context.Context, role *models.Role) error
func SyncRolePermissions(ctx context.Context, role *models.Role, keys []string) error
func AssignRole(ctx context.Context, membership *models.SchoolMembership, roleID int64) error
```

Aturan:

1. Semua fungsi memakai tenant dari context (`platform.SchoolID`).
2. Custom role selalu dibuat dengan `school_id` dari context, `type = custom`, `is_locked = false`.
3. `UpdateRole`, `DeleteRole`, dan `SyncRolePermissions` menolak built-in role atau role sekolah lain dengan `403`/`404` scoped lookup.
4. `DeleteRole` menolak role yang masih dipakai membership (`422`).
5. `SyncRolePermissions` memvalidasi semua key ada; transaksi delete + insert.
6. `AssignRole` menerima built-in role (`school_id NULL`) atau custom role dengan `school_id` sama; selain itu `404`.
7. `key` role dibuat dari slug `Name`; bentrok unique per sekolah → `422`.
8. Perubahan role/permission belum diaudit pada fase ini; audit menunggu `audit_logs`.

## 12. Pemisahan platform admin

- Tidak ada fungsi impersonation, break-glass, atau "login as school".
- Platform admin tanpa membership ditolak middleware membership (`403`) seperti user lain.
- Role platform tidak masuk katalog role sekolah pada fase ini.
- Support hanya melalui tiket; tidak ada akses data tenant.

## 13. Scope, data sensitif, dan approval

| Konsep | Status fase ini |
| --- | --- |
| Scope data (class, subject, own, children) | **`Belum ditetapkan`** — hanya permission-level check |
| Field-level permission/masking | **`Belum ditetapkan`** |
| Sensitive permission terpisah (medical, counseling, finance) | Katalog key ditambahkan saat modulnya dibangun |
| Approval/dual control | **`Belum ditetapkan`** |
| Delegation/temporary permission | **`Belum ditetapkan`** |
| Effective dating/role history | **`Belum ditetapkan`** |

Batas yang tetap berlaku: permission tidak menggantikan scoping tenant, dan scoping tenant tidak menggantikan permission.

## 14. Cache dan invalidasi

- Fase ini hanya memoization per request (`laravel.OnceFor`).
- Cache antar request dan invalidasinya: **`Belum ditetapkan`**.
- Setelah perubahan role_permission atau role assignment, request berikutnya membaca data terbaru karena tidak ada cache lintas request.

## 15. Inertia shared props

- `identity.ShareAccess` hanya berjalan pada route tenant yang terautentikasi + membership.
- Prop `access` berisi role publik (`id`, `key`, `name`) dan daftar permission key (sorted).
- Prop tidak boleh berisi permission milik role sekolah lain.
- UI hanya menyembunyikan aksi; handler tetap wajib `auth.Authorize`.
- Halaman `Identity/Account/School` menampilkan role dan jumlah/daftar permission.

## 16. Keamanan

- Default deny: tanpa membership/role/permission → ditolak.
- Tidak mempercayai `role_id`, `school_id`, atau permission dari body/query/header.
- Custom role sekolah lain tidak dapat ditugaskan atau diperiksa lintas tenant.
- Built-in role immutable dari sisi sekolah.
- Tidak ada bypass platform admin.
- Permission key yang tidak dikenal tidak pernah memberi izin.
- Pesan error tidak membocorkan detail role sekolah lain; scoped lookup menghasilkan `404`.
- Semua test memakai dua sekolah bila skenario menyangkut isolasi.

## 17. Risiko dan mitigasi

| Risiko | Dampak | Mitigasi |
| --- | --- | --- |
| UI-only authorization | Aksi tetap dieksekusi | Middleware + policy + handler check; test backend |
| Cross-tenant role assignment | Akses sekolah lain | Validasi `school_id` role + scoped lookup + test |
| Over-permissioned admin | Escalation | Matrix final `Belum ditetapkan`; built-in locked; approval nanti |
| Bypass platform admin | Data bocor | Tidak ada impersonation; membership wajib |
| Permission tidak dikenal dianggap allow | Akses ilegal | Default deny; test |
| Built-in role diubah sekolah | Semua sekolah terpengaruh | `is_locked` + penolakan action + test |
| Cache basi | Izin lama tetap berlaku | Hanya cache per request pada fase ini |
| Field sensitif bocor | Pelanggaran privasi | Field-level `Belum ditetapkan`; model tetap tanpa field sensitif |

## 18. Kriteria selesai AKSAR-35

### 18.1 Skema

- [ ] Migration `roles`, `permissions`, `role_permissions`, dan FK `role_id` berjalan pada database kosong.
- [ ] Partial unique index built-in dan per-sekolah berfungsi.
- [ ] `permissions.key` unik global.
- [ ] `role_permissions` unik per pasangan dan FK cascade.
- [ ] `school_memberships.role_id` FK restrict.
- [ ] Model dan factory dapat create/read.

### 18.2 Seeding

- [ ] `identity:permissions` idempotent dan mengisi katalog.
- [ ] `identity:roles` idempotent dan mengisi 11 built-in role sekolah.
- [ ] Menjalankan seeder dua kali tidak menggandakan baris.

### 18.3 Otorisasi

- [ ] `Permits` allow hanya bila role memiliki permission.
- [ ] Tanpa membership/role/permission → deny.
- [ ] Permission sekolah lain tidak berlaku walau key sama.
- [ ] `Authorize` mengembalikan denial `403`.
- [ ] Middleware `Permission` allow/deny sesuai izin.
- [ ] `ShareAccess` mengisi prop `access` dan tidak membocorkan role sekolah lain.

### 18.4 Custom role

- [ ] Create/update/delete hanya untuk custom role sekolah context.
- [ ] Built-in role tidak dapat diubah/dihapus.
- [ ] Role yang dipakai membership tidak dapat dihapus.
- [ ] Assignment menolak role sekolah lain dan menerima built-in role.
- [ ] Sync permission memvalidasi key dan bersifat transaksional.

### 18.5 Kualitas

- [ ] `gofmt -w .` bersih.
- [ ] `go build ./...` lulus.
- [ ] `go vet ./...` lulus.
- [ ] `go test ./...` lulus.
- [ ] `npm run check` lulus.
- [ ] `npm run types:check` lulus.
- [ ] `npm run build` lulus.
- [ ] `npm run build:ssr` lulus.
- [ ] `docker compose config -q` lulus.
- [ ] `git diff --check` bersih.
- [ ] Dokumentasi dan Plane diperbarui.

## 19. Rencana test

### 19.1 Package `identity`

File: `modules/identity/access_test.go`, package `identity_test`.

| Test | Isi |
| --- | --- |
| `TestPermissionCatalogIsValid` | Key unik, format tiga segmen, area dan deskripsi terisi |
| `TestPermissionSeederIsIdempotent` | Seed dua kali, jumlah sama |
| `TestBuiltInRolesSeederIsIdempotent` | 12 role, seed dua kali tidak ganda |
| `TestPermitsAllowsAssignedPermission` | Role memiliki permission |
| `TestPermitsDeniesWithoutRole` | `role_id` NULL |
| `TestPermitsDeniesUnknownPermission` | Key tidak ada |
| `TestPermitsDeniesInactiveMembership` | Status bukan active |
| `TestPermitsIsolatesSchools` | Permission key sama, role sekolah lain |
| `TestAuthorizeDeniesWithoutPermission` | `auth.Deny` |
| `TestAbilityUsesPermission` | `auth.Can` melalui policy |
| `TestPermissionMiddlewareAllowsAndDenies` | `200` vs `403` |

### 19.2 Package `identity` (role)

File: `modules/identity/role_test.go`, package `identity_test`.

| Test | Isi |
| --- | --- |
| `TestCustomRoleIsSchoolScoped` | Role A tidak terlihat dari context B |
| `TestBuiltInRoleIsLocked` | Update/delete/sync ditolak |
| `TestRoleWithMembershipCannotBeDeleted` | `422` |
| `TestAssignRejectsRoleFromAnotherSchool` | `404` |
| `TestAssignAcceptsBuiltInRole` | FK terisi |
| `TestSyncRolePermissionsReplacesSet` | Set lama hilang, set baru tersimpan |
| `TestSyncRolePermissionsRejectsUnknownKey` | `422` |

### 19.3 Feature test

File: `tests/feature/tenant_access_test.go`.

| Test | Skenario |
| --- | --- |
| `TestProbeSharesRoleAndPermissions` | Role + permission tampil pada prop `access` |
| `TestProbeSharesNullRole` | Membership tanpa role |
| `TestProbeDoesNotShareAnotherSchoolsRole` | Role sekolah lain tidak bocor walau `role_id` ditulis langsung |
| `TestPlatformAdminHasNoTenantAccess` | Ditutup oleh `TestNonMemberForbidden` dan `TestGuestUnauthorized` |

Middleware `Permission` diuji pada package test `identity` (`TestPermissionMiddlewareAllowsAndDenies`) karena belum ada route produk yang memerlukan permission. Route test khusus adalah `Belum ditetapkan`.

### 19.4 Test yang tidak dijalankan pada fase ini

- Scope data per kelas/mapel.
- Field-level masking.
- Approval/dual control.
- Delegation dan effective dating.
- Permission cache lintas request.
- UI role management.
- Platform authorization.

## 20. Rencana implementasi file

### 20.1 `identity`

- `modules/identity/models/role.go`, `permission.go`, `role_permission.go`
- `modules/identity/models/school_membership.go` (relasi `Role`)
- `modules/identity/database/migrations/2026_12_12_000200_identity_create_roles_table.go`
- `modules/identity/database/migrations/2026_12_12_000210_identity_create_permissions_table.go`
- `modules/identity/database/migrations/2026_12_12_000220_identity_create_role_permissions_table.go`
- `modules/identity/database/migrations/2026_12_12_000230_identity_add_role_foreign_key_to_school_memberships.go`
- `modules/identity/database/seeders/roles.go`, `permissions.go`, `seeders.go`
- `modules/identity/database/factories/role.go`, `permission.go`, `role_permission.go`
- `modules/identity/permissions/catalog.go`
- `modules/identity/access.go`
- `modules/identity/actions.go`
- `modules/identity/middleware.go` (`Permission`, `ShareAccess`)
- `modules/identity/policies/role.go`
- `modules/identity/module.go` (metadata permission keys)
- `modules/identity/handlers/account/school.go`
- `resources/js/modules/identity/pages/Account/School.tsx`

### 20.2 Test

- `modules/identity/access_test.go`
- `modules/identity/role_test.go`
- `tests/feature/tenant_access_test.go`

## 21. Referensi

- `.caches/brainstromings/roles_permissions/v1.md`
- `.caches/brainstromings/multi_tenancy/implementation-v1.md`
- `.caches/brainstromings/database_schema/v1.md`
- `.caches/brainstromings/module_architecture/v1.md`
- `go.laravel.com v0.3.0` `docs/authorization.md`, `docs/authentication.md`, `docs/schema.md`, `docs/models.md`, `docs/testing.md`

## 22. Keputusan terbuka yang sengaja tidak diisi

| Item | Status | Pemilik berikutnya |
| --- | --- | --- |
| Konvensi permission final | **`Belum ditetapkan`** | `roles_permissions` v2 |
| Matrix built-in role × permission | **`Belum ditetapkan`** | `roles_permissions` v2 |
| Representasi scope | **`Belum ditetapkan`** | `roles_permissions` v2 |
| Field-level permission | **`Belum ditetapkan`** | `roles_permissions` v2 |
| Approval/dual control | **`Belum ditetapkan`** | `roles_permissions` v2 |
| Delegation/temporary access | **`Belum ditetapkan`** | `roles_permissions` v2 |
| Role history/effective dating | **`Belum ditetapkan`** | `roles_permissions` v2 |
| Cache antar request | **`Belum ditetapkan`** | `performance_scalability` |
| UI role management | **`Belum ditetapkan`** | `school_admin_portal` |
| Platform-level authorization | **`Belum ditetapkan`** | `platform_administration` |
