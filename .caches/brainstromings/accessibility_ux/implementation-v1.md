---
title: "Accessibility & UX Implementation"
feature: "accessibility_ux"
slug: "accessibility_ux"
version: "v1"
status: "draft"
created_at: "2026-12-15T07:00:00Z"
updated_at: "2026-12-15T07:00:00Z"
document_type: "implementation_specification"
project: "aksara-schools"
product: "SaaS School Management System"
tenant_model: "school"
architecture: "shared_database_multi_tenant"
scope: "full_feature"
language: "id"
audience: [student, parent, teacher, school_admin, staff, accessibility_tester, developer, qa]
priority: "high"
owner: "user"
requested_by: "user"
source: "user_brainstorming_request"
related_features: [localization_internationalization, mobile_apps, templates_documents, file_documents, testing_quality_assurance]
dependencies: []
tags: [accessibility, ux, wcag, responsive, inclusion]
supersedes: null
superseded_by: null
change_summary: "Spesifikasi implementasi pertama accessibility_ux: preferensi aksesibilitas per user (reduced motion, high contrast, skala font, screen reader hints) yang disimpan server-side, API baca/ubah, validasi, isolasi per user, kriteria, dan rencana test backend untuk AKSAR-409 sampai AKSAR-412. Standar WCAG dan audit frontend ditunda."
versioning_policy: "Do not overwrite; create v2/v3 for changes."
---

# Accessibility & UX Implementation Specification v1

## 1. Ringkasan

Fase ini membangun backend preferensi aksesibilitas per user:

1. Tabel `user_preferences` dengan satu baris per user.
2. Field: reduced motion, high contrast, skala font 100–200, screen reader hints.
3. `Preferences` mengembalikan baris tersimpan atau default tanpa menulis.
4. `UpdatePreferences` melakukan upsert dan validasi.
5. Test default, upsert, validasi, isolasi antar user, dan guest.

Tidak dibangun: standar WCAG final, audit kontras, keyboard/focus, screen reader testing, responsive breakpoints, form/error/empty/loading patterns, per-tenant branding safety, template aksesibel, dokumen aksesibel, mobile app, laporan audit, UI komponen.

Semua yang belum diputuskan ditandai **`Belum ditetapkan`**.

## 2. Sumber keputusan

| Sumber | Dipakai untuk |
| --- | --- |
| `.caches/brainstromings/accessibility_ux/v1.md` | Target standar, perangkat, browser, assistive tech, bahasa, form, error, state, keyboard, dsb. |
| `.caches/brainstromings/localization_internationalization/implementation-v1.md` | Pola locale/timezone per sekolah |
| `go.laravel.com v0.3.0` docs | `models.md`, `schema.md`, `testing.md` |

Keputusan user tidak diubah; default teknis **DEFAULT TEKNIS**; yang belum diputuskan **`Belum ditetapkan`**.

## 3. Fase

| Fase | Cakupan | Status |
| --- | --- | --- |
| AKSAR-409 | Spesifikasi ini | Dikerjakan |
| AKSAR-410 | Tabel, model, API, test dasar | Menunggu AKSAR-409 |
| AKSAR-411 | Test matrix validasi/isolasi, check proyek | Menunggu AKSAR-410 |
| AKSAR-412 | Review kesiapan, risiko, readback | Menunggu AKSAR-411 |
| Lanjutan | Standar final, audit frontend, komponen, template, laporan, UI | `Belum ditetapkan` |

## 4. Fungsi

| ID | Fungsi | Komponen | Modul |
| --- | --- | --- | --- |
| F1 | Preferensi user | `user_preferences` | `identity` |
| F2 | Baca | `identity.Preferences` | `identity` |
| F3 | Ubah | `identity.UpdatePreferences` | `identity` |
| F4 | Validasi | API | `identity` |
| F5 | Isolasi per user | `user_id` | `identity` |

## 5. Pengguna dan permission

| Pengguna | Dampak |
| --- | --- |
| Semua user terautentikasi | Membaca/mengubah preferensinya sendiri. |
| Guest | `401`. |
| `school_admin` | Tidak dapat membaca preferensi user lain. |
| Platform admin | Tidak mendapat akses data tenant tanpa membership; preferensi pribadi tetap miliknya. |

- Tidak ada permission tambahan selain autentikasi: preferensi adalah data pribadi user.
- Akses admin lintas user `Belum ditetapkan`.

## 6. Data dan model

### 6.1 `user_preferences`

| Kolom | Tipe | Constraint |
| --- | --- | --- |
| `id` | bigint identity | PK |
| `user_id` | bigint | FK `users(id)` cascade, UNIQUE |
| `reduced_motion` | boolean | NOT NULL DEFAULT false |
| `high_contrast` | boolean | NOT NULL DEFAULT false |
| `font_scale` | integer | NOT NULL DEFAULT 100, CHECK 100–200 |
| `screen_reader_hints` | boolean | NOT NULL DEFAULT false |
| `created_at`, `updated_at` | timestamp UTC | |

Index: `UNIQUE(user_id)`.

**DEFAULT TEKNIS:** preferensi bersifat per user (bukan per sekolah) agar berlaku di semua konteks.

### 6.2 Model

`identity/models.UserPreference` dengan relasi `User`.

## 7. API

File: `modules/identity/preferences.go`.

```go
type PreferencesInput struct {
	ReducedMotion     bool
	HighContrast      bool
	FontScale         int
	ScreenReaderHints bool
}

func Preferences(ctx context.Context) (*models.UserPreference, error)
func UpdatePreferences(ctx context.Context, in PreferencesInput) (*models.UserPreference, error)
```

Aturan:

1. User dari `appmodels.CurrentUser(ctx)`; tidak ada → `401`.
2. `Preferences`: bila belum ada baris, kembalikan nilai default tanpa menyimpan (`FontScale` 100).
3. `UpdatePreferences`: `font_scale` 100–200 → `422`; upsert satu baris per user.
4. Tidak ada input `user_id`.
5. Nilai dikembalikan ke frontend untuk diterapkan ke shell (implementasi frontend `Belum ditetapkan`).

## 8. Policy

Tidak ada policy baru: endpoint hanya untuk user sendiri dan wajib `auth.Authenticate`.

## 9. Tenant isolation dan keamanan

- Preferensi terikat user, bukan sekolah; user lain tidak dapat membaca/menulis.
- Tidak ada data sensitif.
- Guest ditolak.

## 10. Risiko dan mitigasi

| Risiko | Dampak | Mitigasi |
| --- | --- | --- |
| User lain membaca preferensi | Privasi | Query user context + test |
| Skala font liar | UI rusak | CHECK + validasi |
| Baris ganda | Ambiguitas | UNIQUE + upsert |
| Default ditulis diam-diam | Data kotor | Default hanya di memori |

## 11. Kriteria selesai AKSAR-410

- [ ] Migration berjalan dengan UNIQUE user dan CHECK skala.
- [ ] `Preferences` mengembalikan default tanpa menulis.
- [ ] `UpdatePreferences` membuat lalu memperbarui baris yang sama.
- [ ] Skala < 100 atau > 200 `422`.
- [ ] Dua user memiliki baris terpisah dan tidak saling melihat.
- [ ] Guest `401`.
- [ ] Semua check proyek lulus.

## 12. Rencana test

### 12.1 Package `identity`

File: `modules/identity/preferences_test.go`, package `identity_test`.

| Test | Isi |
| --- | --- |
| `TestPreferencesDefault` | Default tanpa baris |
| `TestUpdatePreferences` | Tersimpan |
| `TestUpdatePreferencesUpserts` | Satu baris |
| `TestFontScaleValidates` | `422` |
| `TestPreferencesArePerUser` | Isolasi |
| `TestPreferencesRequiresUser` | `401` |

### 12.2 Test yang tidak dijalankan

- WCAG, audit kontras, keyboard/focus, screen reader, responsive, komponen, template, dokumen, mobile app, laporan, UI.

## 13. Rencana implementasi file

- `modules/identity/database/migrations/2026_12_15_006800_identity_create_user_preferences_table.go`
- `modules/identity/database/migrations/migrations.go`
- `modules/identity/models/user_preference.go`
- `modules/identity/preferences.go`
- `modules/identity/preferences_test.go`
- `modules/identity/module.go` (tabel)

## 14. Keputusan terbuka

| Item | Status | Pemilik berikutnya |
| --- | --- | --- |
| Standar aksesibilitas final | **`Belum ditetapkan`** | `accessibility_ux` v2 |
| Perangkat/browser/assistive tech target | **`Belum ditetapkan`** | `accessibility_ux` v2 |
| Pola form/error/empty/loading/success | **`Belum ditetapkan`** | `accessibility_ux` v2 |
| Keyboard/focus dan komponen | **`Belum ditetapkan`** | `accessibility_ux` v2 |
| Branding per tenant yang aman | **`Belum ditetapkan`** | `branding_theming` |
| Template/dokumen aksesibel | **`Belum ditetapkan`** | `templates_documents` |
| Audit dan laporan | **`Belum ditetapkan`** | `testing_quality_assurance` |
| UI/frontend | **`Belum ditetapkan`** | `school_admin_portal` |
