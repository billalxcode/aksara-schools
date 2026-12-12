---
title: "Multi-Tenancy — Spesifikasi Implementasi"
feature: "multi_tenancy"
slug: "multi_tenancy"
version: "implementation-v1"
status: "final"
created_at: "2026-12-12T12:50:28Z"
updated_at: "2026-12-12T12:50:28Z"
document_type: "implementation_spec"
project: "aksara-schools"
product: "SaaS School Management System"
tenant_model: "school"
architecture: "shared_database_multi_tenant"
scope: "foundation_multi_tenant"
language: "id"
audience:
  - platform_admin
  - school_admin
  - developer
  - security
  - qa
priority: "unassigned"
owner: "user"
requested_by: "user"
source: "brainstorming multi_tenancy/v1 + database_schema/v1 + module_architecture/v1"
derived_from:
  - ".caches/brainstromings/multi_tenancy/v1.md"
  - ".caches/brainstromings/database_schema/v1.md"
  - ".caches/brainstromings/module_architecture/v1.md"
related_features:
  - tenant_provisioning
  - roles_permissions
  - user_accounts_authentication
  - custom_domains
  - security_compliance
  - api_webhooks
  - backup_restore
dependencies:
  - module_architecture
  - database_schema
tags:
  - saas
  - multi-tenant
  - tenant-isolation
  - school-id
  - implementation
supersedes: null
superseded_by: null
change_summary: "Spesifikasi implementasi pertama multi_tenancy: tabel tenant, resolusi host/header, context API, middleware membership, scoping query, pemisahan platform admin, kriteria, dan rencana test untuk AKSAR-10 sampai AKSAR-12."
versioning_policy: "Jangan menimpa brainstorming v1. Spesifikasi turunan ini punya versi sendiri; perubahan keputusan dicatat sebagai implementation-v2."
---

# Multi-Tenancy — Spesifikasi Implementasi

## 1. Ringkasan

Spesifikasi ini menerjemahkan keputusan `.caches/brainstromings/multi_tenancy/v1.md` menjadi rancangan implementasi yang dapat dikerjakan pada AKSAR-10 dan diuji pada AKSAR-11.

Hasil yang dituju:

1. Tabel `schools`, `school_domains`, dan `school_memberships` dengan constraint isolasi yang benar.
2. Resolusi tenant dari host (subdomain/custom domain) dan header API `X-School-ID`.
3. Tenant context per request dan per pekerjaan latar dengan API `platform.SchoolFrom`.
4. Middleware yang menolak host tidak dikenal, sekolah tidak aktif, dan user yang bukan anggota sekolah.
5. Helper query yang selalu menambahkan `school_id` dari context, bukan dari body/query.
6. Pemisahan tegas platform admin dari data tenant: tidak ada bypass, impersonation, atau break-glass.
7. Probe vertical slice `GET /account/school` untuk membuktikan rantai tenant + membership berjalan.
8. Test isolasi lintas sekolah, resolusi tenant, dan propagasi context.

Fase ini sengaja **tidak** membangun:

- Permission/role engine lengkap (`roles_permissions`).
- DNS/TLS/verifikasi custom domain (`custom_domains`).
- API token dan webhook (`api_webhooks`).
- Entitlement, subscription quota, dan module gate aktif (`feature_flags_entitlements`, `module_architecture`).
- UI platform admin (`platform_admin_portal`).
- Penghapusan tenant, retensi, dan restore (`tenant_provisioning`, `backup_restore`).

Semua yang belum diputuskan ditandai **`Belum ditetapkan`** dan tidak boleh diisi dengan asumsi.

## 2. Sumber dan kepatuhan

| Sumber | Bagian yang dipakai |
| --- | --- |
| `.caches/brainstromings/multi_tenancy/v1.md` | Model tenant, resolution, membership, uniqueness, admin scope, keputusan teknis default, risiko |
| `.caches/brainstromings/database_schema/v1.md` | Kolom kunci `schools`, `school_domains`, `school_memberships`, uniqueness, migration phase |
| `.caches/brainstromings/module_architecture/v1.md` | Kepemilikan modul, tenant context, middleware order, gate, background propagation |
| `.caches/brainstromings/user_accounts_authentication/v1.md` | Akun global, session per sekolah, membership |
| `.caches/brainstromings/roles_permissions/v1.md` | Batas role/permission yang belum dibangun pada fase ini |
| `go.laravel.com v0.3.0` docs | Context, middleware, routing, models, migrations, schema, testing, packages |

Aturan kepatuhan:

- Keputusan user pada `v1` tidak diubah oleh spesifikasi ini.
- Technical default hanya dipakai jika `v1` menyebutnya atau jika framework memaksa pilihan; setiap default diberi label **DEFAULT TEKNIS**.
- Hal yang tidak diputuskan diberi label **`Belum ditetapkan`**.
- Dokumen ini tidak menambah fitur produk baru; probe route adalah scaffolding teknis yang akan diganti portal.

## 3. Ruang lingkup dan fase

| Fase | Cakupan | Status |
| --- | --- | --- |
| AKSAR-10 | Tabel tenant inti, context, resolusi host/header, membership gate, query scoping, helper namespace, probe route, test dasar | Dikerjakan setelah AKSAR-9 |
| AKSAR-11 | Test isolasi, resolusi, membership, context, dan check proyek | Menunggu AKSAR-10 |
| AKSAR-12 | Review kesiapan, risiko, dan readback | Menunggu AKSAR-11 |
| Fase lanjutan | Permission engine, entitlement/module gate, custom domain DNS/TLS, API token, cache/search/storage lintas modul, provisioning UI, deletion/retention | `Belum ditetapkan` |

Acceptance criteria pada Bagian 18 hanya mencakup fase AKSAR-10 dan pengujiannya.

## 4. Pemetaan fungsi

| ID | Fungsi | Komponen | Modul |
| --- | --- | --- | --- |
| F1 | Resolusi sekolah dari host | `platform.ResolveTenant` global middleware | `platform` |
| F2 | Resolusi sekolah dari header API | `platform.ResolveAPITenant` | `platform` |
| F3 | Prioritas dan konflik sumber tenant | aturan host > header; konflik ditolak `409` | `platform` |
| F4 | Validasi status sekolah | hanya `schools.status = active` yang dilayani | `platform` |
| F5 | Context tenant per request/pekerjaan | `platform.WithSchool`, `SchoolFrom`, `SchoolID`, `RequireSchool` | `platform` |
| F6 | Verifikasi membership user | `identity.RequireMembership`, `identity.MembershipFrom` | `identity` |
| F7 | Query tenant selalu ter-scope | `platform.SchoolQuery[T]` | `platform` |
| F8 | Route model binding tenant | `platform.SchoolFromRoute[T]`, `SchoolFromRouteBy[T]` | `platform` |
| F9 | Penulisan data tenant | `SchoolID(ctx)` wajib mengisi `SchoolID` model | semua modul |
| F10 | Pencegahan IDOR lintas sekolah | scoped query + `404` untuk record sekolah lain | semua modul |
| F11 | Namespacing cache dan storage | `platform.CacheKey`, `platform.StoragePath` | `platform` |
| F12 | Propagasi context ke job/command | payload `school_id` + `platform.WithSchoolID` | semua modul |
| F13 | Pemisahan platform admin | tidak ada bypass membership; platform route di luar tenant context | `platform` |
| F14 | Shared prop sekolah untuk Inertia | `platform.ShareTenant` | `platform` |
| F15 | Penolakan host tidak dikenal | `platform.ResolveTenant` menggantikan peran `TrustHosts` dinamis | `platform` |
| F16 | Kontrak route group tenant | `RequireTenant` + `RequireMembership` + gate modul nanti | `platform`, `identity` |
| F17 | Provisioning baris sekolah + domain | `platform.CreateSchool`, `platform.AddDomain` | `platform` |
| F18 | Test isolasi lintas sekolah | package test + `tests/feature` | `platform`, `identity`, QA |
| F19 | Probe vertical slice | route `GET /account/school` + halaman `Identity/Account/School` | `identity` |

## 5. Pengguna dan permission

### 5.1 Pengguna

| Pengguna | Dampak |
| --- | --- |
| `platform_admin` | Membuat sekolah/domain lewat aksi platform (UI belum dibangun). Tidak mendapat akses data tenant tanpa membership. |
| `school_admin` | Mengakses tenant sesuai host dan membership. Edit profil sekolah belum dibangun pada fase ini. |
| Guru, staff, siswa, orang tua | Belum memiliki route tenant pada fase ini; akan memakai kontrak yang sama. |
| `developer` | Memakai context API, helper scoping, dan test package. |
| `security` | Memeriksa host allowlist, membership gate, tidak ada impersonation, dan isolasi query. |
| `qa` | Menjalankan matriks test Bagian 19. |

### 5.2 Permission

Role/permission engine **belum dibangun** pada fase ini. Karena itu:

| Aksi | Gate fase ini | Permission final |
| --- | --- | --- |
| Resolusi tenant | host/header valid | bukan permission user |
| Masuk halaman tenant | authenticated + membership `active` | permission halaman ditambahkan saat `roles_permissions` dibangun |
| Melihat profil sekolah sendiri | membership `active` | `Belum ditetapkan` (kemungkinan `platform.school.view`) |
| Mengubah profil sekolah | belum ada route | `Belum ditetapkan` (`platform.school.update`) |
| Membuat sekolah/domain | aksi internal, belum ada route | `Belum ditetapkan` (`platform.schools.create`) |
| Platform support | tidak ada akses data tenant | `Belum ditetapkan` (support ticket only) |

Aturan wajib:

- Membership bukan permission. Route yang mengubah data harus tetap memeriksa permission ketika engine tersedia.
- Tidak ada role global yang otomatis memberi akses tenant.
- Tidak ada impersonation, break-glass, atau “login as school”.
- `role_id` pada membership disiapkan sebagai kolom nullable; FK dan seed role menunggu `roles_permissions`. Ini **DEFAULT TEKNIS** agar AKSAR-10 tidak membangun scope fitur lain.

## 6. Tenant dan kepemilikan data

### 6.1 Definisi

- Tenant = satu `schools` row.
- `school_id` adalah satu-satunya kolom isolasi. `tenant_id` hanya nama konsep, bukan kolom kedua.
- Satu user hanya boleh memiliki satu membership sekolah.
- Data antar sekolah tidak dibagi. Template nasional hanya sumber clone, bukan data bersama.

### 6.2 Matriks kepemilikan awal

| Tabel | Jenis | Modul pemilik | Aturan akses |
| --- | --- | --- | --- |
| `users` | global | `identity` | Identitas login; tidak menyimpan `school_id` |
| `schools` | global | `platform` | Dibaca resolver; ditulis aksi platform |
| `school_domains` | global | `platform` | Dibaca resolver; ditulis aksi platform |
| `school_memberships` | tenant | `identity` | `school_id` + `user_id`; satu user satu sekolah |
| `jobs`, `cache`, `sessions` | framework | core | Key/namespace tidak boleh membocorkan tenant |

Tabel bisnis lain mengikuti `database_schema/v1.md` dan wajib memiliki `school_id` saat dibuat.

### 6.3 Aturan tabel tenant

1. Kolom `school_id` `NOT NULL` dan FK ke `schools.id`.
2. Query baca selalu memakai `school_id` dari context.
3. Insert selalu mengisi `school_id` dari context.
4. Update/delete memakai `WHERE id = ? AND school_id = ?`.
5. Record sekolah lain menghasilkan `404`, bukan `403`, agar keberadaan record tidak bocor.
6. Jika tabel menjadi target relasi, tambahkan `UNIQUE(school_id, id)` dan gunakan composite FK `(school_id, child_id) REFERENCES parent(school_id, id)`.
7. Uniqueness bisnis memakai `UNIQUE(school_id, ...)`. Uniqueness global hanya untuk `users.email`, `schools.slug`, `school_domains.domain`, `plans.code`, dan `permissions.key`.

## 7. Skema data

Semua migration berada di modul pemilik dan didaftarkan melalui `app.Migrations(...)`.

### 7.1 Nama migration

| Nama | Modul | Isi |
| --- | --- | --- |
| `2026_12_12_000100_platform_create_schools_table` | `platform` | `schools` |
| `2026_12_12_000110_platform_create_school_domains_table` | `platform` | `school_domains` |
| `2026_12_12_000120_identity_create_school_memberships_table` | `identity` | `school_memberships` |

Urutan timestamp memastikan `schools` ada sebelum `school_domains` dan `school_memberships`. Nama migration tidak boleh diubah setelah dijalankan.

### 7.2 `schools`

| Kolom | Tipe | Constraint |
| --- | --- | --- |
| `id` | bigint identity | primary key |
| `name` | varchar | not null |
| `short_name` | varchar | nullable |
| `slug` | varchar | not null, `UNIQUE` global |
| `school_type` | varchar | not null, `CHECK in ('sd','smp','sma','smk')` |
| `legal_name` | varchar | nullable |
| `npsn` | varchar | nullable, index |
| `accreditation` | varchar | nullable |
| `address` | jsonb | nullable |
| `phone` | varchar | nullable |
| `email` | varchar | nullable |
| `status` | varchar | not null, default `active`; daftar lengkap `Belum ditetapkan` |
| `timezone` | varchar | not null, default `Asia/Jakarta` |
| `locale` | varchar | not null, default `id` |
| `started_at` | timestamp | nullable |
| `closed_at` | timestamp | nullable |
| `created_at`, `updated_at` | timestamp | nullable, framework |

Catatan:

- `slug` disimpan lowercase dan sudah dinormalisasi aplikasi. Format final slug mengikuti `organizations_schools`; **DEFAULT TEKNIS** fase ini: 3–32 karakter, `[a-z0-9-]`, tidak diawali/diakhiri tanda hubung.
- `school_type` memakai `table.Enum(...)` atau `String` + `Check`; keduanya menghasilkan varchar + CHECK di PostgreSQL.
- `status` tidak diberi CHECK selama daftar nilai belum diputuskan. Middleware hanya menerima `active`.
- Soft delete sekolah tidak ditambahkan pada fase ini. Penghapusan/arsip `Belum ditetapkan` (`tenant_provisioning`).
- Tipe waktu memakai `schema.Timestamp` framework (UTC). Framework v0.3.0 tidak menyediakan builder `timestamptz`; konversi DDL literal `timestamptz` **`Belum ditetapkan`**.

### 7.3 `school_domains`

| Kolom | Tipe | Constraint |
| --- | --- | --- |
| `id` | bigint identity | primary key |
| `school_id` | bigint | not null, FK `schools.id`, cascade delete |
| `domain` | varchar | not null, `UNIQUE` global, lowercase |
| `type` | varchar | not null, `CHECK in ('subdomain','custom')` |
| `is_primary` | boolean | not null, default `false` |
| `verified_at` | timestamp | nullable |
| `dns_status` | varchar | nullable; nilai `Belum ditetapkan` (`custom_domains`) |
| `created_at`, `updated_at` | timestamp | nullable |

Index tambahan: `school_id`.

Aturan:

- `domain` adalah host tanpa skema, port, path, atau trailing dot.
- Satu sekolah boleh punya banyak domain. Invariant satu primary per sekolah dijaga aksi aplikasi; partial unique index belum didukung schema builder dan ditunda ke `custom_domains`.
- Domain `type=subdomain` dibuat dari `slug + "." + base_domain`; `verified_at` diisi saat dibuat karena DNS wildcard milik platform.
- Domain `type=custom` hanya dilayani jika `verified_at` tidak null. Verifikasi DNS/TLS `Belum ditetapkan` (`custom_domains`).
- Reserved subdomain **DEFAULT TEKNIS**: `www`, `api`, `admin`, `app`, `mail`, `status`. Daftar dapat bertambah.

### 7.4 `school_memberships`

| Kolom | Tipe | Constraint |
| --- | --- | --- |
| `id` | bigint identity | primary key |
| `school_id` | bigint | not null, FK `schools.id`, cascade delete |
| `user_id` | bigint | not null, FK `users.id`, cascade delete |
| `role_id` | bigint | nullable; FK ditunda sampai tabel `roles` ada |
| `status` | varchar | not null, default `active`; daftar lengkap `Belum ditetapkan` |
| `invited_by` | bigint | nullable, FK `users.id`, null on delete |
| `joined_at` | timestamp | nullable |
| `created_at`, `updated_at` | timestamp | nullable |

Constraint:

- `UNIQUE(user_id)` — menegakkan satu user satu sekolah.
- `UNIQUE(school_id, user_id)` — mempercepat lookup dan menjaga duplikat.
- Index `school_id`.
- Index `role_id` (tanpa FK).

Catatan:

- `role_id` sengaja nullable tanpa FK karena `roles` adalah scope `roles_permissions`. Migration identity berikutnya menambah tabel `roles`, FK, dan backfill. Ini dicatat sebagai risiko skema sementara.
- Membership `active` adalah satu-satunya status yang dilayani. Status `inactive`, `suspended`, dan nilai lain ditolak.
- User tanpa membership tidak mendapat akses tenant, termasuk jika nanti memiliki role global `platform_admin`.

### 7.5 Model

Model diletakkan di modul pemilik:

```go
// modules/platform/models/school.go
type School struct {
    ID       int64  `json:"id"`
    Name     string `json:"name"`
    // ...
    Status   SchoolStatus `json:"status" db:",default"`
    Timezone string       `json:"timezone" db:",default"`
    Locale   string       `json:"locale" db:",default"`
    // ...
    CreatedAt time.Time `json:"created_at"`
    UpdatedAt time.Time `json:"updated_at"`
}

// modules/platform/models/school_domain.go
type SchoolDomain struct {
    ID         int64      `json:"id"`
    SchoolID   int64      `json:"school_id"`
    Domain     string     `json:"domain"`
    Type       DomainType `json:"type"`
    IsPrimary  bool       `json:"is_primary" db:",default"`
    VerifiedAt *time.Time `json:"verified_at"`
    DNSStatus  *string    `json:"dns_status"`
    // ...
}

// modules/identity/models/school_membership.go
type SchoolMembership struct {
    ID        int64            `json:"id"`
    SchoolID  int64            `json:"school_id"`
    UserID    int64            `json:"user_id"`
    RoleID    *int64           `json:"role_id"`
    Status    MembershipStatus `json:"status" db:",default"`
    InvitedBy *int64           `json:"invited_by"`
    JoinedAt  *time.Time       `json:"joined_at"`
    // ...
}
```

`address` memakai `*db.JSON[SchoolAddress]`; bentuk detail alamat mengikuti `organizations_schools` dan tidak ditentukan di sini.

### 7.6 Factory

- `modules/platform/database/factories`: `School`, `SchoolDomain`.
- `modules/identity/database/factories`: `SchoolMembership`.

Factory wajib memakai nilai unik untuk `slug`, `domain`, dan `user_id`/`school_id` sesuai skenario. Tidak ada seeder demo tenant global.

## 8. Resolusi tenant

### 8.1 Sumber dan prioritas

| Source | Dipakai untuk | Aturan |
| --- | --- | --- |
| Custom domain | Web dan API | Exact match `school_domains.domain`, `type=custom`, `verified_at` terisi |
| Subdomain | Web dan API | Exact match `school_domains.domain`, `type=subdomain` |
| `X-School-ID` | API | Nilai harus ID sekolah aktif |
| Body/query `school_id` | Tidak pernah | Diabaikan; bukan sumber tenant |

Prioritas efektif:

1. Host yang cocok dengan `school_domains` menjadi tenant request.
2. Jika host adalah host platform (bukan tenant), API boleh memakai `X-School-ID`.
3. Jika host tenant dan header API berbeda, request ditolak `409`.
4. Web tidak memilih tenant dari header. Header yang berbeda dari host ditolak `409` untuk surfacing konfigurasi salah.

### 8.2 Normalisasi host

`platform.CanonicalHost(host string) string`:

1. Trim spasi.
2. Lowercase.
3. Trim trailing dot.
4. Port sudah dibuang oleh `r.Hostname()`.
5. IDN/punycode `Belum ditetapkan`; fase ini hanya host ASCII.

### 8.3 Host platform vs tenant

`baseHost` diambil dari `config.From(ctx).App.URL` (host `APP_URL`).

- `host == baseHost`, `www.baseHost`, `api.baseHost`, `admin.baseHost` → host platform.
- `host` berakhiran `.baseHost` → kandidat subdomain tenant; exact lookup wajib berhasil, jika tidak `404 tenant_not_found`.
- Host lain → kandidat custom domain; exact lookup wajib berhasil, jika tidak `400 untrusted_host`.
- Di environment `local`, `localhost`, `127.0.0.1`, dan `[::1]` diperlakukan sebagai host platform agar developer bisa membuka aplikasi. Di `testing`, aturan host platform tetap sama; test memakai domain sekolah eksplisit.

**DEFAULT TEKNIS**: base domain tidak memakai env baru; memakai host `APP_URL`. Perubahan base domain setelah produksi `Belum ditetapkan`.

### 8.4 Alur middleware `platform.ResolveTenant` (global)

Didaftarkan oleh `platform.Register` pada stack global, setelah `TrustHosts` diganti.

```
host := CanonicalHost(r.Hostname())

if IsPlatformHost(host):
    return next(r)                       // tanpa school context

domain, err := query school_domains exact host
if not found:
    if IsSubdomainOf(host, baseHost): 404 tenant_not_found
    else: 400 untrusted_host

school := find schools by domain.school_id
if domain.type == custom && domain.verified_at == nil:
    404 tenant_not_found
if school.status != active:
    403 school_unavailable
if header X-School-ID present && header != school.ID:
    409 tenant_conflict

ctx := platform.WithSchool(r.Context(), school)
return next(r.WithContext(ctx))
```

Log menambahkan `school_id` tanpa PII. Tidak ada membership check di middleware ini.

### 8.5 Alur `platform.ResolveAPITenant` (route group API)

```
school := platform.SchoolFrom(r.Context())

raw := strings.TrimSpace(r.Header.Get("X-School-ID"))
if raw == "":
    if school != nil: return next(r)
    400 tenant_required
id, err := parsePositiveInt64(raw)
if err: 400 invalid_tenant_header
headerSchool := find active school by id
if school != nil && school.ID != headerSchool.ID: 409 tenant_conflict
ctx := platform.WithSchool(r.Context(), headerSchool)
return next(r.WithContext(ctx))
```

`X-School-ID` bukan autentikasi. Route API wajib memasang guard autentikasi (`auth.Via` untuk token API) sebelum membership middleware. Fase ini tidak mendaftarkan route API tenant.

### 8.6 Error contract

| Kondisi | Status | Kode |
| --- | --- | --- |
| Host tidak dikenal | `400` | `untrusted_host` |
| Subdomain/base tidak punya sekolah | `404` | `tenant_not_found` |
| Custom domain belum verified | `404` | `tenant_not_found` |
| Sekolah tidak aktif | `403` | `school_unavailable` |
| Header API hilang pada route API tenant | `400` | `tenant_required` |
| Header API bukan angka positif | `400` | `invalid_tenant_header` |
| Host dan header berbeda | `409` | `tenant_conflict` |
| Guest pada route tenant | `401` | `unauthenticated` |
| User bukan member aktif | `403` | `forbidden` |

Helper `platform.AbortTenant(r, status, code, message)` mengembalikan JSON `{"error": code, "message": message}` ketika `r.ExpectsJSON()` bernilai true dan `web.Abortf(status, message)` untuk request web biasa.

### 8.7 TrustHosts

Default framework hanya memercayai `APP_URL` dan subdomainnya. Custom domain dinamis tidak bisa masuk daftar statis. Karena itu:

```go
app.Middleware(func(m *laravel.Middleware) {
    m.Replace(middleware.TrustHosts{Hosts: []string{"*"}})
})
```

`platform.ResolveTenant` menjadi allowlist sebenarnya dan berjalan global pada setiap request. Konsekuensi:

- Host asing ditolak oleh resolver, bukan oleh `TrustHosts`.
- Host platform tetap dilayani tanpa tenant context.
- Test wajib membuktikan host asing `400` dan host tenant valid berhasil.
- Cache query domain per request boleh memakai `laravel.OnceFor`; cache antar request `Belum ditetapkan`.

## 9. Context API

Context disimpan dengan key privat di package `platform`; tidak ada state global.

```go
// modules/platform/context.go
type schoolKey struct{}

func WithSchool(ctx context.Context, school *School) context.Context
func SchoolFrom(ctx context.Context) (*School, bool)
func SchoolID(ctx context.Context) (int64, error)
func RequireSchool(ctx context.Context) (*School, error)
func WithSchoolID(ctx context.Context, id int64) (context.Context, error)
```

Aturan:

- `WithSchool` menyalin referensi `*School` ke context dan menambahkan atribut log `school_id`.
- `WithSchoolID` memuat sekolah aktif dari database; sekolah tidak ditemukan atau tidak aktif menghasilkan error.
- `SchoolFrom` tidak pernah membaca body/query.
- `RequireSchool` dipakai handler yang tidak ingin menangani boolean.
- `School` tidak boleh diubah setelah dimasukkan ke context; jika butuh perubahan, muat ulang dan buat context baru.
- Context request bersifat immutable; tidak ada cleanup global yang bisa bocor ke request lain.

Membership context dimiliki `identity`:

```go
// modules/identity/context.go
type membershipKey struct{}

func WithMembership(ctx context.Context, membership *SchoolMembership) context.Context
func MembershipFrom(ctx context.Context) (*SchoolMembership, bool)
```

### 9.1 Propagasi

| Tempat | Cara |
| --- | --- |
| HTTP handler | `platform.ResolveTenant` / `ResolveAPITenant` |
| Job | payload `SchoolID int64`; `Handle` memanggil `platform.WithSchoolID(ctx, payload.SchoolID)` sebelum mutasi |
| Listener | memakai `school_id` pada event; memanggil `WithSchoolID` sebelum mutasi |
| Command | flag/argumen `school_id` atau iterasi sekolah aktif; setiap iterasi memakai context baru |
| Schedule | query sekolah aktif, lalu context baru per sekolah |
| Workflow | payload membawa `school_id`; step memvalidasi ulang |
| Test | `platform.WithSchool(ctx, school)` atau `client.Context()` |

Tidak boleh ada `context.Background()` untuk pekerjaan tenant. Tidak boleh menyimpan `*School` pada field service global.

## 10. Middleware dan route group

### 10.1 Urutan global

```text
SecurityHeaders
TrustHosts{Hosts: {"*"}}          // diganti platform
platform.ResolveTenant            // allowlist + context
HandleCORS
SpoofMethods
TrimStrings
ConvertEmptyStrings
```

`ResolveTenant` global dipilih agar host asing ditolak sebelum routing dan sebelum handler menyentuh data.

### 10.2 Web tenant group

```go
tenant := route.Name("identity.").Middleware(
    platform.RequireTenant{},
    identity.RequireMembership{},
    platform.ShareTenant{},
)

tenant.Get("/account/school", account.ShowSchool).Name("account.school") // identity.account.school
```

- `platform.RequireTenant` hanya memastikan context ada; host resolution sudah global.
- `identity.RequireMembership` mengembalikan `401` untuk guest dan `403` untuk non-member/inactive.
- `auth.Authenticate` ditambahkan pada route yang membutuhkan redirect login. Fase ini belum ada route login, jadi probe tidak memakainya.
- Gate modul (`moduleapi.Required("...")`) dipasang setelah membership ketika `school_modules` dibangun.
- Permission handler/policy tetap wajib setelah gate.

### 10.3 API tenant group

```go
tenantAPI := route.Middleware(
    platform.ResolveAPITenant{},
    platform.RequireTenant{},
    identity.RequireMembership{}, // setelah auth.Via tersedia
)
```

Fase ini belum mendaftarkan route API tenant. Middleware API diuji melalui package test.

### 10.4 Bare route

Webhook provider tidak memakai session/CSRF. Handler wajib:

1. Verifikasi signature.
2. Memetakan provider reference ke satu `school_id`.
3. Memanggil `platform.WithSchoolID`.
4. Memeriksa modul aktif dan idempotency.

Detail signature dan provider `Belum ditetapkan` (`api_webhooks`).

### 10.5 Route naming dan path

- Route web tenant tidak memakai `{school}` pada path.
- Nama route diawali module key, misalnya `identity.account.school`.
- `school_id` pada path/query/body tidak pernah menentukan tenant.
- Route platform admin berada di group terpisah tanpa tenant context.

### 10.6 `platform.RequireTenant`

Jika tidak ada school context:

- Request web → `404 tenant_not_found`.
- Request JSON → `404 tenant_not_found`.

Ini menangkap route tenant yang salah dipasang pada host platform.

### 10.7 `identity.RequireMembership`

```
if auth.Authenticated(r) != nil: 401
school, ok := platform.SchoolFrom(r)
if !ok: 404 tenant_not_found
user := models.CurrentUser(r)
membership := query school_memberships
    where school_id = school.ID
      and user_id = user.ID
      and status = 'active'
    first
if not found: 403 forbidden
ctx := identity.WithMembership(r.Context(), &membership)
next(r.WithContext(ctx))
```

Middleware ini membutuhkan guard autentikasi yang sudah terpasang (`auth.Session` pada web atau `auth.Via` pada API). Tidak boleh dipasang pada route tanpa guard.

## 11. Query, write, dan IDOR

### 11.1 Helper wajib

```go
// modules/platform/query.go
func SchoolQuery[T any](ctx context.Context) (*model.Builder[T], error)

func SchoolFromRoute[T any](r *web.Request, param string) (T, error)
func SchoolFromRouteBy[T any](r *web.Request, param, column string) (T, error)
```

Perilaku:

- `SchoolQuery` membaca `SchoolFrom(ctx)`; jika tidak ada, return `ErrNoTenant`.
- Builder yang dikembalikan sudah memiliki `WHERE school_id = ?`.
- `SchoolFromRoute` memanggil `SchoolQuery` lalu `FromRoute(r, param)`.
- `SchoolFromRouteBy` memanggil `SchoolQuery` lalu `FromRouteBy(r, param, column)`.
- Record sekolah lain menjadi `db.NotFoundError` → `404`.
- Helper tidak dipakai untuk tabel global (`schools`, `school_domains`, `users`).

Contoh handler:

```go
func Show(r *web.Request) *web.Response {
    student, err := platform.SchoolFromRoute[peoplemodels.Student](r, "student")
    if err != nil {
        return web.Fail(err)
    }

    return inertia.Render("People/Students/Show", inertia.Props{"student": student})
}
```

### 11.2 Insert/update/delete

```go
schoolID, err := platform.SchoolID(r)
if err != nil {
    return web.Fail(err)
}

student := peoplemodels.Student{SchoolID: schoolID, Name: input.Name}
if err := model.Create(r, &student); err != nil {
    return web.Fail(err)
}
```

Update dan delete selalu menyertakan `school_id`:

```go
result, err := model.Query[peoplemodels.Student]().
    WhereEq("id", id).
    WhereEq("school_id", schoolID).
    Update(r, db.Values{"name": input.Name})
```

Jika `RowsAffected == 0`, return `404`.

### 11.3 Larangan

- `db.Table("...")` mentah untuk data tenant tanpa `WHERE school_id = ?`.
- Query yang hanya memakai `id` dari route/body.
- `school_id` dari input validasi.
- Join lintas tenant tanpa predikat `school_id` pada kedua sisi.
- Aggregate/report/export tanpa scoping.
- `SELECT *` yang kemudian difilter di Go.
- Menyimpan tenant pada `sync.Map`, global variable, atau field service.

### 11.4 Raw SQL

Hanya untuk migration, reporting yang disetujui, atau operasi yang tidak bisa memakai builder. Wajib:

- Parameter binding, bukan interpolasi string.
- `school_id` sebagai parameter eksplisit.
- Test dengan dua sekolah.
- Review security.

### 11.5 Composite FK

Saat tabel tenant menjadi target relasi:

```go
table.ID()
table.ForeignID("school_id").Constrained().CascadeOnDelete()
table.Unique("school_id", "id")
```

Tabel anak:

```go
table.Foreign("school_id", "student_id").
    References("students", "school_id", "id").
    CascadeOnDelete()
```

Ini mencegah relasi lintas sekolah di level database, selain pengecekan aplikasi.

## 12. Otorisasi dan pemisahan platform admin

1. Tenant selalu berasal dari context, bukan input.
2. Membership `active` adalah syarat minimum; bukan pengganti permission.
3. `platform_admin` tidak mendapat akses tenant hanya karena role global. Untuk masuk route tenant, ia tetap butuh membership. Keputusan v1: platform support hanya mengakses support ticket.
4. Tidak ada impersonation, “view as”, break-glass, atau token lintas tenant.
5. Aksi platform (buat sekolah/domain) berjalan di luar tenant context dan tidak boleh membaca tabel bisnis tenant.
6. Jika nanti platform admin perlu melihat metadata tenant, endpoint dibatasi pada kolom platform dan tidak memakai `SchoolQuery`.
7. `school_admin` hanya dapat mengelola sekolah pada context. Tidak ada parameter `school_id` pada route sekolah.
8. Permission engine, custom role, dan scope kelas/mapel `Belum ditetapkan` sampai `roles_permissions` diimplementasikan.

## 13. Propagasi background

### 13.1 Job

```go
type RecalculateInvoice struct {
    SchoolID int64 `json:"school_id"`
    InvoiceID int64 `json:"invoice_id"`
}

func (j RecalculateInvoice) Handle(ctx context.Context) error {
    ctx, err := platform.WithSchoolID(ctx, j.SchoolID)
    if err != nil {
        return err // job gagal aman; tidak ada mutasi
    }

    invoice, err := platform.SchoolQuery[financemodels.Invoice](ctx).
        WhereEq("id", j.InvoiceID).
        First(ctx)
    if err != nil {
        return err
    }
    // ...
}
```

Aturan:

- Payload primitif/JSON-safe; `school_id` wajib.
- `Handle` memvalidasi ulang sekolah aktif dan module gate sebelum mutasi.
- Job lama yang dikirim sebelum sekolah dinonaktifkan tidak boleh mengeksekusi mutasi.
- Job lintas tenant (misalnya laporan platform) harus iterasi eksplisit dan memakai context baru per sekolah.

### 13.2 Command dan schedule

- Command yang membutuhkan tenant wajib menerima `school_id` eksplisit.
- Schedule yang memproses semua sekolah melakukan query `schools` aktif, lalu `WithSchool`/`WithSchoolID` per iterasi.
- Tidak ada command yang “menebak” sekolah dari user atau environment.

### 13.3 Event/listener

- Event membawa `school_id`.
- Listener memvalidasi sekolah dan module sebelum mutasi.
- Event tidak membawa `*web.Request`.

### 13.4 Long-running worker

- Tidak ada penyimpanan tenant di worker global.
- Setiap job/listener memakai context baru.
- `laravel.OnceFor` boleh untuk cache per unit kerja dengan key `school_id`, bukan cache lintas tenant.

## 14. Namespacing cache, storage, dan search

Fase ini menyediakan helper dan aturan; backend detail mengikuti modul masing-masing.

```go
func CacheKey(ctx context.Context, parts ...string) (string, error)
// contoh: school:42:academics:classes:list

func StoragePath(ctx context.Context, parts ...string) (string, error)
// contoh: schools/42/documents/invoice-001.pdf
```

Aturan:

- Cache key wajib memuat `school:{id}:`.
- File path wajib memuat `schools/{id}/`.
- Cache invalidation tidak boleh memakai wildcard lintas sekolah.
- Search index/tenant filter wajib memakai `school_id`; engine `Belum ditetapkan`.
- Export/report harus scoped sebelum query.
- Session cookie default framework bersifat host-only; berbagi session antar custom domain `Belum ditetapkan` (`custom_domains`).
- Rate limit per tenant `Belum ditetapkan` (`security_compliance`, `performance_scalability`).

## 15. Inertia shared props dan branding

`platform.ShareTenant` (route middleware web) menambahkan shared prop:

```json
{
  "school": {
    "id": 1,
    "name": "SMA Negeri 1",
    "short_name": "SMAN 1",
    "slug": "sman-1",
    "type": "sma",
    "timezone": "Asia/Jakarta",
    "locale": "id"
  }
}
```

Aturan:

- Hanya field identitas publik/internal yang aman; tidak ada domain, status internal, alamat lengkap, atau konfigurasi sensitif.
- Prop `school` hanya ada pada request tenant; halaman platform tidak mendapatkannya.
- Branding (logo, favicon, warna, font, dokumen) **`Belum ditetapkan`** (`branding_theming`); jangan menambah field branding pada fase ini.
- Nama aplikasi global tetap dari `bootstrap.share`.
- Page boleh mengganti prop `school` dengan versi yang lebih lengkap jika perlu; shared prop menjadi fallback.

### 15.1 Probe vertical slice

`identity` mendaftarkan route:

```go
app.Web(func(route *routing.Router, cfg *config.Config) {
    route.Name("identity.").Middleware(
        platform.RequireTenant{},
        identity.RequireMembership{},
        platform.ShareTenant{},
    ).Get("/account/school", account.ShowSchool).Name("account.school")
})
```

Handler mengembalikan `inertia.Render("Identity/Account/School", inertia.Props{"membership": membership})`.

Halaman: `resources/js/modules/identity/pages/Account/School.tsx`.

Tujuan probe: membuktikan resolusi host, membership, context, shared prop, dan frontend module resolver. Probe bukan fitur portal final dan diganti saat portal dibangun.

## 16. Provisioning

### 16.1 Aksi platform

```go
type CreateSchoolInput struct {
    Name      string
    ShortName string
    Slug      string
    Type      models.SchoolType
    Timezone  string
    Locale    string
}

func CreateSchool(ctx context.Context, in CreateSchoolInput) (*models.School, error)
func AddDomain(ctx context.Context, schoolID int64, domain string, typ models.DomainType) (*models.SchoolDomain, error)
```

Perilaku `CreateSchool`:

1. Validasi slug, tipe, timezone, locale.
2. Insert `schools` dengan status `active`.
3. Hitung subdomain `slug + "." + baseHost`.
4. Insert `school_domains` `type=subdomain`, `is_primary=true`, `verified_at=now`.
5. Dalam satu transaksi; unique violation dikembalikan sebagai error validasi.

Perilaku `AddDomain`:

1. Normalisasi domain.
2. Tolak reserved subdomain untuk tipe subdomain.
3. Insert; `type=custom` wajib `verified_at` null sampai verifikasi selesai.
4. `is_primary` hanya true jika belum ada primary.

### 16.2 Membership awal

`CreateSchool` tidak membuat user atau membership karena `platform` tidak boleh mengimpor `identity`. Provisioning orchestrator (fase `tenant_provisioning`) akan:

1. Membuat sekolah + domain.
2. Membuat/menghubungkan user admin.
3. Memanggil aksi identity untuk membership `school_admin`.
4. Menjalankan lifecycle hook modul.

Untuk fase ini, test dan factory membuat membership langsung.

### 16.3 Tidak ada route publik

Tidak ada route HTTP untuk membuat sekolah/domain pada fase ini. Aksi hanya dipanggil test, seeder pengembangan yang tidak didaftarkan, atau kode platform di masa depan. Permission/UI `Belum ditetapkan` (`platform_admin_portal`).

## 17. Risiko dan mitigasi

| Risiko | Dampak | Mitigasi | Deteksi |
| --- | --- | --- | --- |
| Query lupa `school_id` | Kebocoran lintas sekolah | `SchoolQuery`/`SchoolFromRoute` wajib; review; test dua sekolah | Test isolasi, code review |
| Host spoofing karena `TrustHosts{"*"}` | URL poisoning, tenant salah | `ResolveTenant` global menjadi allowlist; tolak host asing | Test host asing/tenant |
| `X-School-ID` dipalsukan | Akses tenant lain | Header bukan autentikasi; guard + membership wajib; konflik host ditolak | Test API header |
| Platform admin dianggap punya akses | Pelanggaran keputusan v1 | Tidak ada bypass; membership wajib; route platform terpisah | Test user tanpa membership |
| `school_id` dari body/query | IDOR | Validasi tidak menerima `SchoolID`; context satu-satunya sumber | Test query/body |
| `role_id` tanpa FK | Data role tidak konsisten | Nullable + index; FK ditambahkan bersama `roles` | Migration review |
| Membership user ganda | User masuk dua sekolah | `UNIQUE(user_id)` | Migration test |
| Domain duplikat/IDN | Tenant salah | Normalisasi lowercase; unique global; IDN ditunda | Unique test |
| Custom domain belum verified | Pengambilalihan domain | Hanya layani `verified_at != nil` | Resolver test |
| Session host-only | Login tidak sama antar domain | Canonical redirect/SSO `Belum ditetapkan`; catat di `custom_domains` | Manual/QA |
| Background job tanpa tenant | Mutasi salah sekolah | `school_id` wajib di payload; `WithSchoolID` | Job test |
| Cache/storage tanpa prefix | Kebocoran file/cache | Helper namespace + review | Unit test helper |
| Status sekolah belum lengkap | Akses saat suspended | Hanya `active`; status lain ditolak | Resolver test |
| Migration mengubah tabel modul lain | Konflik kepemilikan | Migration hanya di modul pemilik | Review registry/migration |

## 18. Kriteria selesai AKSAR-10

### 18.1 Skema

- [ ] Migration `schools`, `school_domains`, `school_memberships` berjalan pada database kosong dan `migrate:fresh` lulus.
- [ ] `schools.slug` unik global.
- [ ] `school_domains.domain` unik global dan lowercase.
- [ ] `school_memberships` memiliki `UNIQUE(user_id)` dan `UNIQUE(school_id, user_id)`.
- [ ] `school_domains.school_id` dan `school_memberships.school_id` FK ke `schools`.
- [ ] `school_memberships.user_id` FK ke `users`.
- [ ] `school_type` dan `type` domain memiliki CHECK.
- [ ] Model `School`, `SchoolDomain`, `SchoolMembership` dapat create/read.
- [ ] Factory test membuat data unik.

### 18.2 Resolusi

- [ ] Host tenant valid mengisi context dan shared prop.
- [ ] Host platform tidak mengisi context.
- [ ] Host asing `400 untrusted_host`.
- [ ] Subdomain tidak dikenal `404 tenant_not_found`.
- [ ] Custom domain belum verified `404`.
- [ ] Sekolah non-active `403 school_unavailable`.
- [ ] `X-School-ID` valid pada API mengisi context.
- [ ] `X-School-ID` hilang pada API tenant `400 tenant_required`.
- [ ] `X-School-ID` invalid `400`.
- [ ] Host dan header berbeda `409`.
- [ ] Web tidak memilih tenant dari header.

### 18.3 Membership

- [ ] Guest `401`.
- [ ] User tanpa membership `403`.
- [ ] Membership non-active `403`.
- [ ] Membership sekolah lain `403`.
- [ ] Member aktif `200` pada probe.
- [ ] Tidak ada bypass untuk user dengan role global apa pun.

### 18.4 Isolasi dan context

- [ ] `platform.SchoolQuery` menambahkan `school_id`.
- [ ] `SchoolFromRoute` mengembalikan `404` untuk record sekolah lain.
- [ ] Insert/update/delete memakai `school_id` dari context.
- [ ] `school_id` pada query/body diabaikan.
- [ ] Dua request berurutan ke host berbeda tidak membocorkan context.
- [ ] `WithSchoolID` memuat sekolah aktif dan menolak non-active.
- [ ] `CacheKey` dan `StoragePath` memuat ID sekolah.
- [ ] Semua test lulus.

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

### 19.1 Package test `platform`

File: `modules/platform/tenant_test.go`, package `platform_test`.

| Test | Isi |
| --- | --- |
| `TestCanonicalHost` | Lowercase, trailing dot, port sudah hilang |
| `TestWithSchoolContext` | `WithSchool`, `SchoolFrom`, `SchoolID`, `RequireSchool` |
| `TestWithSchoolIDRejectsInactive` | Sekolah suspended ditolak |
| `TestCreateSchoolCreatesSubdomain` | Sekolah + domain primary |
| `TestAddDomainRejectsDuplicate` | Unique global |
| `TestScopeSchoolAddsPredicate` | Query hanya row sekolah context |
| `TestCacheKeyAndStoragePath` | Prefix `school:{id}:` dan `schools/{id}/` |
| `TestResolveAPITenant` | Header valid, hilang, invalid, konflik |
| `TestUnknownHost` | `400` dan `404` sesuai aturan |

### 19.2 Package test `identity`

File: `modules/identity/membership_test.go`, package `identity_test`.

| Test | Isi |
| --- | --- |
| `TestMemberReachesProbe` | Membership aktif |
| `TestNonMemberForbidden` | Tanpa membership |
| `TestInactiveMembershipForbidden` | Status bukan active |
| `TestOtherSchoolMembershipForbidden` | Membership sekolah lain |
| `TestGuestUnauthorized` | Tanpa user |

### 19.3 Feature test

File: `tests/feature/tenant_resolution_test.go`.

| Test | Skenario |
| --- | --- |
| `TestTenantHostResolvesSchool` | `https://demo.localhost/account/school` |
| `TestPlatformHostHasNoTenant` | Host `localhost` |
| `TestUnknownHostRejected` | `https://evil.test` |
| `TestUnknownSubdomainNotFound` | `https://missing.localhost` |
| `TestSuspendedSchoolUnavailable` | Status `suspended` |
| `TestCustomDomainRequiresVerification` | `verified_at` null |
| `TestAPIHeaderConflictRejected` | Host sekolah A + header B |
| `TestHeaderCannotOverrideWebTenant` | Web host A + header B |

File: `tests/feature/tenant_isolation_test.go`.

| Test | Skenario |
| --- | --- |
| `TestMemberSeesSchool` | Shared prop + membership |
| `TestUserCannotEnterOtherSchool` | Host B, membership A |
| `TestSameUserCannotJoinTwoSchools` | Unique violation |
| `TestQueryParameterCannotChangeTenant` | `?school_id=` diabaikan |
| `TestBodySchoolIDIgnored` | POST berisi `school_id` |
| `TestNoContextLeakBetweenRequests` | Request A lalu B |
| `TestScopedLookupReturnsNotFound` | Record sekolah lain |
| `TestBackgroundContext` | `WithSchoolID` dari `client.Context()` |
| `TestCacheAndStorageNamespace` | Helper |

### 19.4 Catatan test Inertia

`webtest.AssertInertia` memverifikasi file halaman di `resources/js/pages`, sehingga halaman modul di `resources/js/modules/...` tidak lolos assertion itu. Untuk halaman modul:

- Gunakan `AssertOK().AssertProp("school.name", ...)`.
- Gunakan `AssertInertiaMatches` untuk props.
- Jangan mengubah assertion framework atau menambah halaman core palsu hanya untuk test.
- Alternatif jangka panjang: helper test project khusus halaman modul; `Belum ditetapkan`.

### 19.5 Test yang tidak dijalankan pada fase ini

- DNS/TLS custom domain nyata.
- API token nyata.
- Entitlement/module gate.
- Load test banyak tenant.
- Backup/restore per tenant.
- Browser E2E penuh.

## 20. Rencana implementasi file

### 20.1 `platform`

- `modules/platform/context.go` — context API.
- `modules/platform/host.go` — canonical host, base host, platform host.
- `modules/platform/middleware.go` — `ResolveTenant`, `ResolveAPITenant`, `RequireTenant`, `ShareTenant`.
- `modules/platform/query.go` — `SchoolQuery`, `SchoolFromRoute`, `SchoolFromRouteBy`.
- `modules/platform/namespace.go` — cache/storage helper.
- `modules/platform/actions.go` — `CreateSchool`, `AddDomain`.
- `modules/platform/models/school.go`, `school_domain.go`.
- `modules/platform/database/migrations/2026_12_12_000100_platform_create_schools_table.go`.
- `modules/platform/database/migrations/2026_12_12_000110_platform_create_school_domains_table.go`.
- `modules/platform/database/factories/...`.
- `modules/platform/module.go` — register middleware, migrations, metadata `Tables`.
- `modules/platform/*_test.go`.

### 20.2 `identity`

- `modules/identity/context.go` — membership context.
- `modules/identity/middleware.go` — `RequireMembership`.
- `modules/identity/models/school_membership.go`.
- `modules/identity/database/migrations/2026_12_12_000120_identity_create_school_memberships_table.go`.
- `modules/identity/database/factories/...`.
- `modules/identity/handlers/account/school.go` — probe handler.
- `modules/identity/module.go` — register route, migration, metadata `Tables`.
- `modules/identity/*_test.go`.

### 20.3 Frontend

- `resources/js/modules/identity/pages/Account/School.tsx` — probe page.

### 20.4 Core

- `bootstrap/app.go` — tidak perlu perubahan struktur; middleware tenant didaftarkan package.
- `models/user.go` — tetap; membership di modul identity.
- `tests/feature/...` — test baru.
- `.caches/brainstromings/multi_tenancy/implementation-v1.md` — dokumen ini.

### 20.5 Registrasi modul

`platform.Register`:

```go
app.Middleware(func(m *laravel.Middleware) {
    m.Replace(middleware.TrustHosts{Hosts: []string{"*"}})
    m.Global.Append(ResolveTenant{})
})
app.Migrations(migrations.All...)
```

`identity.Register`:

```go
app.Web(func(route *routing.Router, cfg *config.Config) {
    route.Name("identity.").Middleware(
        platform.RequireTenant{},
        RequireMembership{},
        platform.ShareTenant{},
    ).Get("/account/school", account.ShowSchool).Name("account.school")
})
app.Migrations(migrations.All...)
```

Metadata `Tables`:

- `platform`: `[]string{"schools", "school_domains"}`
- `identity`: `[]string{"school_memberships"}`

## 21. `Belum ditetapkan`

Keputusan berikut tidak diisi oleh spesifikasi ini:

1. Daftar lengkap dan transisi `schools.status`.
2. Daftar lengkap dan transisi `school_memberships.status`.
3. Tabel `roles`, `permissions`, `role_permissions`, FK `role_id`, seed role, dan permission key.
4. Scope permission kelas/mapel dan policy per resource.
5. DNS, TLS, verifikasi, dan canonical redirect custom domain.
6. Cookie/session lintas domain.
7. Format dan verifikasi API token; apakah header menerima slug selain ID.
8. Entitlement, quota, dan module gate.
9. Cache/search backend per tenant dan invalidasi lintas request.
10. Rate limit per tenant.
11. Audit log akses tenant dan perubahan sensitif.
12. Retensi, arsip, penghapusan, dan restore sekolah.
13. Legal hold dan data privacy.
14. Platform admin portal, permission provisioning, dan UI.
15. Branding per sekolah dan field yang di-share.
16. Format detail `address` jsonb.
17. Dukungan IDN/punycode.
18. Tipe DDL literal `timestamptz` versus `schema.Timestamp` UTC.
19. Partial unique index untuk satu primary domain.
20. SLA/observability label tenant.

## 22. Verifikasi dokumen

Dokumen ini diverifikasi terhadap:

- `multi_tenancy/v1.md` — semua keputusan user dan technical default dipetakan; tidak ada keputusan baru yang diklaim sebagai keputusan user.
- `database_schema/v1.md` — nama tabel, kolom kunci, uniqueness global/per sekolah, dan phase migration sesuai.
- `module_architecture/v1.md` — kepemilikan modul, tenant context, middleware order, background propagation, dan gate module sesuai.
- Framework `go.laravel.com v0.3.0` — `r.Hostname()`, `r.WithContext()`, `auth.Authenticated`, `model.Query`/`FromRoute`, `schema.Timestamp`, `TrustHosts`, `inertia.Share`, dan `laraveltest` dicek dari source/docs.

Hasil yang belum dijalankan pada AKSAR-9:

- Implementasi kode dan test belum dijalankan; itu scope AKSAR-10/11.
- DNS/TLS dan API token tidak diuji.
- `go test`, `npm run build`, dan check proyek dijalankan pada AKSAR-10/11.

## 23. Checklist implementasi

- [ ] Tabel dan model tenant inti.
- [ ] Resolusi host dan header.
- [ ] Context API.
- [ ] Middleware membership.
- [ ] Query scoping dan route scoping.
- [ ] Namespace cache/storage.
- [ ] Probe route + halaman frontend.
- [ ] Factory.
- [ ] Test package dan feature.
- [ ] Check proyek.
- [ ] Update Plane AKSAR-10/11/12.
