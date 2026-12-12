---
title: "Localization & Internationalization Implementation"
feature: "localization_internationalization"
slug: "localization_internationalization"
version: "v1"
status: "draft"
created_at: "2026-12-13T01:00:00Z"
updated_at: "2026-12-13T01:00:00Z"
document_type: "implementation_specification"
project: "aksara-schools"
product: "SaaS School Management System"
tenant_model: "school"
architecture: "shared_database_multi_tenant"
scope: "full_feature"
language: "id"
audience:
  - school_admin
  - student
  - parent
  - teacher
  - platform_admin
  - developer
  - qa
priority: "high"
owner: "user"
requested_by: "user"
source: "user_brainstorming_request"
related_features:
  - multi_tenancy
  - school_settings
  - templates_documents
  - accessibility_ux
dependencies:
  - school_settings
tags:
  - i18n
  - l10n
  - timezone
  - locale
supersedes: null
superseded_by: null
change_summary: "Spesifikasi implementasi pertama localization_internationalization: locale dan timezone per sekolah, format tanggal/waktu deterministik, validasi, aksi pembaruan, permission + policy, kriteria, dan rencana test backend untuk AKSAR-69 sampai AKSAR-72."
versioning_policy: "Do not overwrite; create v2/v3 for changes."
---

# Localization & Internationalization — Implementation Specification v1

`.caches/brainstromings/localization_internationalization/v1.md` belum mencatat keputusan final. Spesifikasi ini membangun mekanik backend dasar per sekolah dengan **DEFAULT TEKNIS** yang berlabel, sambil mempertahankan semua keputusan bahasa/format final sebagai **`Belum ditetapkan`**.

## 1. Ringkasan

Tujuan fase ini (backend saja, tanpa halaman baru):

1. Helper locale dan timezone per sekolah dengan fallback.
2. Konversi dan format tanggal/waktu deterministik di timezone sekolah.
3. Aksi `UpdateSchoolLocalization` dengan validasi locale dan timezone.
4. Permission `platform.localization.update` + policy.
5. Test fallback, batas hari, validasi, isolasi sekolah, dan policy.

Fase ini sengaja **tidak** membangun:

- Daftar bahasa yang didukung, bilingual UI, atau translation catalog.
- Override terminologi sekolah, konten multilingual, atau terjemahan admin.
- Preferensi locale/timezone per user, role, atau campus.
- Kalender Hijriah/lokal, format angka/mata uang/telepon/alamat, kolasi, atau nama format regional.
- Template dokumen/rapor/invoice/email/SMS/WhatsApp per bahasa.
- Aksesibilitas lokalisasi dan pesan validasi terjemahan.
- Cache, versioning terjemahan, atau workflow penerjemahan.
- UI/form.

Semua yang belum diputuskan ditandai **`Belum ditetapkan`**.

## 2. Sumber keputusan dan aturan kepatuhan

| Sumber | Dipakai untuk |
| --- | --- |
| `.caches/brainstromings/localization_internationalization/v1.md` | Daftar pertanyaan dan risiko; belum ada keputusan final |
| `.caches/brainstromings/organizations_schools/v1.md` | Bahasa Indonesia, profil internal |
| `.caches/brainstromings/school_settings/v1.md` | Locale `id-ID`, timezone `Asia/Jakarta`, currency `IDR` sebagai rekomendasi yang perlu konfirmasi |
| `.caches/brainstromings/multi_tenancy/implementation-v1.md` | Context sekolah dan kolom `timezone`/`locale` |
| `go.laravel.com v0.3.0` docs | `time.md`, `models.md`, `validation.md`, `testing.md` |

Aturan:

- Keputusan user pada `v1` tidak diubah; belum ada keputusan final yang bisa dilanggar.
- Setiap default teknis diberi label **DEFAULT TEKNIS**.
- Yang tidak diputuskan diberi label **`Belum ditetapkan`**.

## 3. Ruang lingkup dan fase

| Fase | Cakupan | Status |
| --- | --- | --- |
| AKSAR-69 | Spesifikasi ini | Dikerjakan |
| AKSAR-70 | Helper, aksi, permission, policy, test dasar | Menunggu AKSAR-69 |
| AKSAR-71 | Test matrix timezone/format/validasi/isolasi, check proyek | Menunggu AKSAR-70 |
| AKSAR-72 | Review kesiapan, risiko, readback | Menunggu AKSAR-71 |
| Fase lanjutan | Bahasa, catalog terjemahan, format angka/uang, kalender, template multilingual, UI | `Belum ditetapkan` |

## 4. Pemetaan fungsi

| ID | Fungsi | Komponen | Modul |
| --- | --- | --- | --- |
| F1 | Locale efektif sekolah | `platform.Locale` | `platform` |
| F2 | Location timezone sekolah | `platform.Location` | `platform` |
| F3 | Konversi waktu | `platform.InTimezone` | `platform` |
| F4 | Format tanggal/waktu | `platform.FormatDate`, `FormatDateTime` | `platform` |
| F5 | Validasi locale/timezone | `platform.ValidLocale`, `ValidTimezone` | `platform` |
| F6 | Aksi pembaruan | `platform.UpdateSchoolLocalization` | `platform` |
| F7 | Permission + policy | `platform.PermissionLocalizationUpdate`, `policies.UpdateLocalization` | `platform` |

## 5. Pengguna dan permission

| Pengguna | Dampak |
| --- | --- |
| `school_admin` | Mengubah locale/timezone sekolah bila role memiliki `platform.localization.update`. |
| Platform admin | Tidak mendapat akses tenant tanpa membership. |
| Guru/staff/siswa/orang tua | Membaca format waktu sekolah; override per user **`Belum ditetapkan`**. |
| `developer` | Memakai helper untuk tanggal, laporan, job. |
| `qa` | Menjalankan matriks test. |

- Matrix role `platform.localization.update` **`Belum ditetapkan`**.
- Seeding permission platform **`Belum ditetapkan`**; test membuat baris lewat factory.

## 6. Data

Tidak ada migration baru. Kolom existing `schools.timezone` (default `Asia/Jakarta`) dan `schools.locale` (default `id`) dipakai.

**DEFAULT TEKNIS:**

- `DefaultLocale = "id"`.
- `DefaultTimezone = "Asia/Jakarta"`.
- Locale divalidasi `^[a-z]{2,3}(-[A-Z]{2})?$` (contoh `id`, `en`, `id-ID`).
- Timezone divalidasi dengan `time.LoadLocation`.
- Format tanggal `2006-01-02`; format tanggal-waktu `2006-01-02 15:04:05` (ISO-like, tanpa nama bulan terlokalisasi).
- Format tampilan final, nama bulan, 12/24 jam, dan first day of week **`Belum ditetapkan`**.

## 7. API helper

File: `modules/platform/localization.go`.

```go
const (
	DefaultLocale   = "id"
	DefaultTimezone = "Asia/Jakarta"
)

func Locale(ctx context.Context) string
func Location(ctx context.Context) (*time.Location, error)
func InTimezone(ctx context.Context, t time.Time) (time.Time, error)
func FormatDate(ctx context.Context, t time.Time) (string, error)
func FormatDateTime(ctx context.Context, t time.Time) (string, error)

func ValidLocale(locale string) bool
func ValidTimezone(timezone string) bool
```

Aturan:

1. Sekolah dari context; tanpa sekolah timezone memakai fallback dan locale memakai fallback? **DEFAULT TEKNIS:** helper tetap memakai fallback platform bila sekolah tidak ada, agar job global dapat memformat tanggal platform.
2. `Location`: timezone sekolah kosong → `Asia/Jakarta`; timezone tidak valid → error `500` (data rusak, bukan fallback diam-diam).
3. Semua waktu disimpan UTC; helper hanya mengubah tampilan/konversi.
4. Batas hari (attendance, kalender) mengikuti timezone sekolah.
5. Tidak ada cache.

## 8. Aksi pembaruan

```go
type LocalizationInput struct {
	Locale   string
	Timezone string
}

func UpdateSchoolLocalization(ctx context.Context, in LocalizationInput) (*models.School, error)
```

Aturan:

1. Sekolah dari context (`RequireSchool`), dimuat ulang by ID.
2. `Locale` di-trim; kosong → `id`; harus valid.
3. `Timezone` di-trim; kosong → `Asia/Jakarta`; harus loadable.
4. Hanya kolom `locale` dan `timezone` yang berubah.
5. Mengembalikan sekolah terbaru.
6. Audit **`Belum ditetapkan`**.

## 9. Policy

File: `policies/school.go`.

```go
func UpdateLocalization(school *platformmodels.School) auth.Ability[appmodels.User]
```

- Wajib `platform.localization.update`.
- Sekolah context harus sama.
- Default deny; tanpa bypass platform admin.

## 10. Tenant isolation dan keamanan

- Locale/timezone dibaca dari sekolah context, bukan input bebas.
- Aksi hanya mengubah sekolah context.
- Timezone invalid tidak pernah dipakai diam-diam untuk perhitungan.
- Input locale dibatasi pola, bukan string bebas.
- Tidak ada data sensitif pada fitur ini.

## 11. Risiko dan mitigasi

| Risiko | Dampak | Mitigasi |
| --- | --- | --- |
| Timezone salah | Tanggal absensi/nilai salah | Validasi + test batas hari |
| Fallback diam-diam | Data tampil salah | Invalid timezone → error |
| Locale bebas | Data kotor | Regex |
| Cross-school update | Data sekolah lain berubah | Context + test |
| Tanpa translation catalog | Teks tetap satu bahasa | Dicatat, fase berikutnya |
| Tanpa audit | Perubahan tidak terlacak | Menunggu `audit_logs` |

## 12. Kriteria selesai AKSAR-70

- [ ] Helper locale/timezone dengan fallback dan error timezone invalid.
- [ ] Konversi dan format tanggal memakai timezone sekolah.
- [ ] Batas hari terbukti lintas UTC.
- [ ] `UpdateSchoolLocalization` menyimpan locale/timezone dan menolak yang invalid.
- [ ] Sekolah lain tidak berubah.
- [ ] Policy allow hanya dengan permission dan sekolah sama.
- [ ] Semua check proyek lulus.

## 13. Rencana test

### 13.1 Package `platform`

File: `modules/platform/localization_test.go`, package `platform_test`.

| Test | Isi |
| --- | --- |
| `TestLocaleFallsBack` | Kosong → `id`; nilai sekolah dipakai |
| `TestLocationFallsBack` | Timezone kosong → `Asia/Jakarta` |
| `TestLocationRejectsInvalidTimezone` | Data rusak → error |
| `TestInTimezone` | `2026-01-01 17:00 UTC` → `2026-01-02 00:00` Jakarta |
| `TestFormatDate` | Tanggal lokal, bukan UTC |
| `TestFormatDateTime` | Format deterministik |
| `TestValidLocale` | `id`, `en`, `id-ID` valid; sampah invalid |
| `TestValidTimezone` | `Asia/Jakarta` valid; sampah invalid |
| `TestUpdateSchoolLocalization` | Tersimpan + trim |
| `TestUpdateSchoolLocalizationValidation` | Locale/timezone invalid `422` |
| `TestUpdateSchoolLocalizationIsSchoolScoped` | Sekolah lain tetap |
| `TestUpdateLocalizationPolicy` | Allow/deny/other school |

### 13.2 Test yang tidak dijalankan

- Catalog terjemahan, konten multilingual, format angka/uang, kalender non-Gregorian, template dokumen, preferensi user, cache, audit, UI.

## 14. Rencana implementasi file

- `modules/platform/localization.go`
- `modules/platform/localization_test.go`
- `modules/platform/module.go` (permission key)
- `policies/school.go`

## 15. Keputusan terbuka

| Item | Status | Pemilik berikutnya |
| --- | --- | --- |
| Bahasa MVP dan full feature | **`Belum ditetapkan`** | `localization_internationalization` v2 |
| Bahasa per sekolah/user/fallback | **`Belum ditetapkan`** | `localization_internationalization` v2 |
| Translation keys, workflow, versioning, override terminologi | **`Belum ditetapkan`** | `localization_internationalization` v2 |
| Timezone per tenant/user/campus | **`Belum ditetapkan`** | `localization_internationalization` v2 |
| Kalender, format tanggal/jam/angka/uang/telepon/alamat, kolasi | **`Belum ditetapkan`** | `localization_internationalization` v2 |
| Template dokumen/email/SMS/WhatsApp multilingual | **`Belum ditetapkan`** | `templates_documents` |
| Aksesibilitas lokalisasi | **`Belum ditetapkan`** | `accessibility_ux` |
| Audit lokalisasi | **`Belum ditetapkan`** | `audit_logs` |
| UI/form | **`Belum ditetapkan`** | `school_admin_portal` |
