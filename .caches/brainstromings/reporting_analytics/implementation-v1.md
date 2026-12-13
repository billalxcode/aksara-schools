---
title: "Reporting & Analytics Implementation"
feature: "reporting_analytics"
slug: "reporting_analytics"
version: "v1"
status: "draft"
created_at: "2026-12-13T08:15:00Z"
updated_at: "2026-12-13T08:15:00Z"
document_type: "implementation_specification"
project: "aksara-schools"
product: "SaaS School Management System"
tenant_model: "school"
architecture: "shared_database_multi_tenant"
scope: "full_feature"
language: "id"
audience:
  - school_admin
  - principal
  - teacher
  - staff
  - parent
  - student
  - platform_admin
  - developer
priority: "high"
owner: "user"
requested_by: "user"
source: "user_brainstorming_request"
related_features:
  - multi_tenancy
  - attendance_student
  - gradebook
  - student_fees_invoices
  - data_import_export
  - roles_permissions
dependencies:
  - multi_tenancy
  - roles_permissions
  - audit_logs
tags:
  - reports
  - analytics
  - dashboard
  - kpi
  - exports
supersedes: null
superseded_by: null
change_summary: "Spesifikasi implementasi pertama reporting_analytics: registry report di code, runner filter rentang waktu, export CSV aman, satu report kalender nyata, kriteria, dan rencana test backend untuk AKSAR-139 sampai AKSAR-142. Dashboard dan analytics lanjutan ditunda."
versioning_policy: "Do not overwrite; create v2/v3 for changes."
---

# Reporting & Analytics — Implementation Specification v1

`.caches/brainstromings/reporting_analytics/v1.md` belum mencatat keputusan final. Spesifikasi ini membangun **mekanik report registry + runner + export CSV** di modul `automation`, dengan satu report nyata (event kalender) untuk membuktikan alur end-to-end. Dashboard, KPI, dan report domain lain tetap **`Belum ditetapkan`**.

## 1. Ringkasan

Tujuan fase ini (backend saja, tanpa halaman baru):

1. Registry report di code: key, nama, deskripsi, kolom.
2. Runner `RunReport` dengan filter rentang waktu.
3. `ExportReport` CSV memakai mesin CSV aman yang sudah ada.
4. Report pertama: event kalender sekolah.
5. Test daftar report, isi, isolasi visibilitas/sekolah, export, dan validasi.

Fase ini sengaja **tidak** membangun:

- Dashboard per role, KPI, chart, pivot, drill-down.
- Report siswa, guru, kelas, akademik, kehadiran, finance, platform, komunikasi, library, fasilitas.
- Agregasi, cohort, trend, snapshot historis, atau materialized view.
- Filter selain rentang waktu, sorting, grouping, atau saved report.
- Report terjadwal, delivery email, branding, template PDF, print.
- Permission per report dan masking data sensitif.
- Cache dan optimasi query besar.
- Audit akses report.
- UI/form.

Semua yang belum diputuskan ditandai **`Belum ditetapkan`**.

## 2. Sumber keputusan dan aturan kepatuhan

| Sumber | Dipakai untuk |
| --- | --- |
| `.caches/brainstromings/reporting_analytics/v1.md` | Dashboard, report per domain, requirement per report, persona, metrik, permission, export |
| `.caches/brainstromings/data_import_export/implementation-v1.md` | Export CSV aman |
| `.caches/brainstromings/calendar/implementation-v1.md` | Report event pertama |
| `.caches/brainstromings/multi_tenancy/implementation-v1.md` | Tenant context dan isolasi |
| `.caches/brainstromings/roles_permissions/implementation-v1.md` | Permission dan policy |
| `go.laravel.com v0.3.0` docs | `models.md`, `queries.md`, `testing.md` |

Aturan:

- Keputusan user pada `v1` tidak diubah; belum ada keputusan final yang bisa dilanggar.
- Setiap default teknis diberi label **DEFAULT TEKNIS**.
- Yang tidak diputuskan diberi label **`Belum ditetapkan`**.

## 3. Ruang lingkup dan fase

| Fase | Cakupan | Status |
| --- | --- | --- |
| AKSAR-139 | Spesifikasi ini | Dikerjakan |
| AKSAR-140 | Registry, runner, export, report kalender, test dasar | Menunggu AKSAR-139 |
| AKSAR-141 | Test matrix daftar/isi/isolasi/export/validasi, check proyek | Menunggu AKSAR-140 |
| AKSAR-142 | Review kesiapan, risiko, readback | Menunggu AKSAR-141 |
| Fase lanjutan | Dashboard, report domain lain, agregasi, filter, scheduled report, template, permission, UI | `Belum ditetapkan` |

## 4. Pemetaan fungsi

| ID | Fungsi | Komponen | Modul |
| --- | --- | --- | --- |
| F1 | Registry report | `reportDefinitions` | `automation` |
| F2 | Daftar report | `automation.Reports` | `automation` |
| F3 | Jalankan report | `automation.RunReport` | `automation` |
| F4 | Export CSV | `automation.ExportReport` | `automation` |
| F5 | Report kalender | Def `calendar.events` | `automation` |
| F6 | Isolasi tenant/visibilitas | `academics.Events` | `academics` |

## 5. Pengguna dan permission

| Pengguna | Dampak |
| --- | --- |
| `school_admin` | Menjalankan report sesuai data yang terlihat. |
| Guru/staff | Report yang tersedia sesuai permission `Belum ditetapkan`. |
| Siswa/orang tua | Report personal `Belum ditetapkan`. |
| Platform admin | Tidak mendapat akses data tenant tanpa membership. |
| `developer` | Menambah definisi report. |
| `qa` | Menjalankan matriks test. |

- Permission per report **`Belum ditetapkan`**; fase ini memakai akses data yang sudah dimiliki report sumber (membership + visibilitas event).
- Masking data sensitif **`Belum ditetapkan`**.

## 6. Model data

Tidak ada tabel baru. Registry adalah definisi Go.

**DEFAULT TEKNIS:** report tidak memiliki baris database sampai saved report/snapshot dibutuhkan.

## 7. API report

File: `modules/automation/reports.go`.

```go
type ReportColumn struct {
	Key   string `json:"key"`
	Label string `json:"label"`
}

type ReportFilters struct {
	From time.Time
	To   time.Time
}

type ReportSummary struct {
	Key         string
	Name        string
	Description string
	Columns     []ReportColumn
}

type ReportResult struct {
	Key     string
	Columns []ReportColumn
	Rows    [][]string
}

func Reports() []ReportSummary
func RunReport(ctx context.Context, key string, filters ReportFilters) (*ReportResult, error)
func ExportReport(ctx context.Context, key string, filters ReportFilters) ([]byte, error)
```

Aturan:

1. Key report stabil pola `^[a-z][a-z0-9_]*(\.[a-z][a-z0-9_]*)+$`.
2. Key tidak dikenal → `404`.
3. Setiap baris `Rows` sejajar dengan `Columns` dan berisi string yang sudah diformat server.
4. Filter rentang diteruskan ke report; validasi rentang milik report sumber.
5. `ExportReport` menulis header Label dan baris memakai `ExportCSV` (formula dinetralkan).
6. Report berjalan pada tenant context yang diminta report sumber; tidak ada `school_id` dari input.
7. Registry tidak dapat diubah runtime.

Report pertama `calendar.events`:

- Nama: Event Kalender.
- Kolom: Judul, Tipe, Mulai, Selesai, Visibilitas.
- Sumber: `academics.Events(ctx, from, to)`.
- Waktu RFC3339.

## 8. Tenant isolation dan keamanan

- Report hanya melihat data yang lolos aturan modul sumber (sekolah + visibilitas).
- Export tidak menambah data di luar hasil report.
- Formula injection dicegah saat export.
- Tidak ada data sensitif lintas sekolah.

## 9. Risiko dan mitigasi

| Risiko | Dampak | Mitigasi |
| --- | --- | --- |
| Cross-tenant report | Kebocoran | Modul sumber school-scoped + test |
| Export memuat data ekstra | Kebocoran | Export dari hasil yang sama |
| Formula injection | Eksekusi spreadsheet | `ExportCSV` + test |
| Report tanpa permission | Akses ilegal | Permission per report `Belum ditetapkan`; dokumentasi |
| Query besar | Performa | Fase performa |
| Tanpa audit | Tidak terlacak | `Belum ditetapkan` |

## 10. Kriteria selesai AKSAR-140

- [ ] `Reports` mengembalikan definisi `calendar.events` dengan kolom.
- [ ] `RunReport` mengembalikan baris event sekolah context.
- [ ] Event sekolah lain tidak muncul.
- [ ] Event private user lain tidak muncul.
- [ ] Key tidak dikenal `404`.
- [ ] `ExportReport` menghasilkan CSV header Label + baris yang aman dari formula.
- [ ] Semua check proyek lulus.

## 11. Rencana test

### 11.1 Package `automation`

File: `modules/automation/reports_test.go`, package `automation_test`.

| Test | Isi |
| --- | --- |
| `TestReportsListsDefinitions` | Key + kolom |
| `TestRunReport` | Baris event |
| `TestRunReportIsSchoolScoped` | A vs B |
| `TestRunReportHidesPrivateEvent` | User lain |
| `TestRunReportRejectsUnknownKey` | `404` |
| `TestExportReport` | Header label + netralisasi formula |

### 11.2 Test yang tidak dijalankan

- Dashboard, KPI, agregasi, filter, report domain lain, scheduled delivery, template PDF, permission per report, masking, audit, UI.

## 12. Rencana implementasi file

- `modules/automation/reports.go`
- `modules/automation/reports_test.go`

## 13. Keputusan terbuka

| Item | Status | Pemilik berikutnya |
| --- | --- | --- |
| Dashboard per role dan KPI | **`Belum ditetapkan`** | `reporting_analytics` v2 |
| Daftar report per domain dan requirement | **`Belum ditetapkan`** | `reporting_analytics` v2 |
| Agregasi, dimension, drill-down, visualisasi | **`Belum ditetapkan`** | `reporting_analytics` v2 |
| Realtime vs snapshot dan historical tracking | **`Belum ditetapkan`** | `reporting_analytics` v2 |
| Filter, grouping, sorting, saved report | **`Belum ditetapkan`** | `reporting_analytics` v2 |
| Permission per report dan masking | **`Belum ditetapkan`** | `roles_permissions` v2 + `data_privacy` |
| Export XLSX/PDF dan print | **`Belum ditetapkan`** | `data_import_export` + `templates_documents` |
| Scheduled delivery dan email | **`Belum ditetapkan`** | `notifications` v2 |
| Cache dan performa | **`Belum ditetapkan`** | `performance_scalability` |
| Audit | **`Belum ditetapkan`** | `audit_logs` |
| UI/dashboard | **`Belum ditetapkan`** | portal terkait |
