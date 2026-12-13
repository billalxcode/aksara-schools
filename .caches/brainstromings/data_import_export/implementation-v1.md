---
title: "Data Import & Export Implementation"
feature: "data_import_export"
slug: "data_import_export"
version: "v1"
status: "draft"
created_at: "2026-12-13T07:45:00Z"
updated_at: "2026-12-13T07:45:00Z"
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
  - registrar
  - teacher
  - finance
  - it
  - developer
priority: "high"
owner: "user"
requested_by: "user"
source: "user_brainstorming_request"
related_features:
  - multi_tenancy
  - file_documents
  - data_migration
  - reporting_analytics
  - data_privacy
dependencies:
  - file_documents
  - roles_permissions
  - jobs
tags:
  - import
  - export
  - csv
  - xlsx
  - migration
supersedes: null
superseded_by: null
change_summary: "Spesifikasi implementasi pertama data_import_export: mesin CSV aman (header tervalidasi, formula injection dicegah, error per baris) dan penerapannya pada ekspor/impor kalender sekolah dengan dry run dan all-or-nothing, kriteria, dan rencana test backend untuk AKSAR-134 sampai AKSAR-137. XLSX dan entity lain ditunda."
versioning_policy: "Do not overwrite; create v2/v3 for changes."
---

# Data Import & Export — Implementation Specification v1

Spesifikasi ini menerjemahkan keputusan user pada `.caches/brainstromings/data_import_export/v1.md` menjadi rancangan implementasi backend untuk tugas AKSAR-134 sampai AKSAR-137. Slice pertama membatasi ke **CSV** dan satu entity nyata (**calendar events**); XLSX, entity lain, job async, dan mapping tersimpan tetap **`Belum ditetapkan`**.

## 1. Ringkasan

Tujuan fase ini (backend saja, tanpa halaman baru):

1. Mesin CSV aman: parse dengan header schema, error per baris, dan export yang mencegah formula injection.
2. Ekspor event kalender sekolah ke CSV.
3. Impor event kalender dari CSV dengan dry run dan all-or-nothing.
4. Laporan error per baris (row, field, message).
5. Test mesin CSV dan alur impor/ekspor.

Fase ini sengaja **tidak** membangun:

- XLSX, XLS, JSON, XML, PDF, atau print.
- Template generator per entity, saved mapping, preview UI, file download.
- Entity selain calendar events.
- Duplicate detection/matching/merge/update policy.
- Relasi antar entity dan auto-create.
- Async job, progress, cancellation, chunking, retry failed rows.
- File scanning, zip bomb protection, dan batas upload HTTP.
- Permission per entity, export terjadwal, secure link, retention.
- Audit import/export.
- UI/form.

Semua yang belum diputuskan ditandai **`Belum ditetapkan`**.

## 2. Sumber keputusan dan aturan kepatuhan

| Sumber | Dipakai untuk |
| --- | --- |
| `.caches/brainstromings/data_import_export/v1.md` | Entity, format, template, mapping, validasi, duplikat, transaksi, rollback, preview, job, safety, injection, privacy, permission, export, retensi, isolasi, audit |
| `.caches/brainstromings/calendar/implementation-v1.md` | Validasi event dan tenant scoping |
| `.caches/brainstromings/file_documents/implementation-v1.md` | File storage |
| `.caches/brainstromings/multi_tenancy/implementation-v1.md` | Tenant context |
| `go.laravel.com v0.3.0` docs | `validation.md`, `testing.md`, `models.md` |

Aturan:

- Keputusan user pada `v1` tidak diubah.
- Setiap default teknis diberi label **DEFAULT TEKNIS**.
- Yang tidak diputuskan diberi label **`Belum ditetapkan`**.

## 3. Ruang lingkup dan fase

| Fase | Cakupan | Status |
| --- | --- | --- |
| AKSAR-134 | Spesifikasi ini | Dikerjakan |
| AKSAR-135 | Mesin CSV + impor/ekspor kalender, test dasar | Menunggu AKSAR-134 |
| AKSAR-136 | Test matrix CSV/tenant/validasi/injection, check proyek | Menunggu AKSAR-135 |
| AKSAR-137 | Review kesiapan, risiko, readback | Menunggu AKSAR-136 |
| Fase lanjutan | XLSX, entity lain, mapping, job async, file, UI | `Belum ditetapkan` |

## 4. Pemetaan fungsi

| ID | Fungsi | Komponen | Modul |
| --- | --- | --- | --- |
| F1 | Parse CSV tervalidasi | `automation.ParseCSV` | `automation` |
| F2 | Export CSV aman | `automation.ExportCSV` | `automation` |
| F3 | Ekspor kalender | `automation.ExportCalendarEvents` | `automation` |
| F4 | Impor kalender | `automation.ImportCalendarEvents` | `automation` |
| F5 | Dry run + error per baris | `ImportResult` | `automation` |
| F6 | All-or-nothing | `db.Transaction` | `automation` |

## 5. Pengguna dan permission

| Pengguna | Dampak |
| --- | --- |
| `school_admin` | Impor/ekspor kalender bila role memiliki permission kalender. |
| Guru/staff | Sesuai permission; matrix **`Belum ditetapkan`**. |
| Platform admin | Tidak mendapat akses tenant tanpa membership. |
| `developer` | Memakai mesin CSV untuk entity berikutnya. |

- Impor memakai `academics.calendar.manage` yang sudah dideklarasikan.
- Ekspor mengikuti visibilitas event (school/private milik user).
- Permission per entity lain **`Belum ditetapkan`**.

## 6. Format CSV

**DEFAULT TEKNIS:**

- UTF-8, header baris pertama, delimiter koma, line ending LF/CRLF diterima.
- BOM UTF-8 dibuang dari header pertama.
- Nama kolom lowercase `snake_case`.
- Baris dengan jumlah kolom kurang dianggap nilai kosong; lebih diabaikan.
- File kosong atau header tidak valid → `422`.

## 7. Mesin CSV

File: `modules/automation/csv.go`.

```go
type CSVColumn struct {
	Name     string
	Required bool
}

type CSVError struct {
	Row     int
	Field   string
	Message string
}

func ParseCSV(data []byte, columns []CSVColumn) ([]map[string]string, []CSVError, error)
func ExportCSV(columns []string, rows [][]string) ([]byte, error)
```

Aturan `ParseCSV`:

1. Kolom tidak dikenal atau duplikat → error `422`.
2. Kolom wajib harus ada di header.
3. Nilai di-trim.
4. Kolom wajib kosong → `CSVError{Row, Field, "Wajib diisi."}`.
5. Baris dikembalikan semua (valid maupun tidak); pemanggil memutuskan.
6. CSV malformed → error parser.

Aturan `ExportCSV`:

1. Header ditulis apa adanya.
2. Nilai diawali `=`, `+`, `-`, `@`, tab, atau CR diberi prefix `'` agar spreadsheet tidak mengeksekusinya.
3. Nilai lain tidak diubah.
4. Error writer dikembalikan.

## 8. Impor/ekspor kalender

File: `modules/automation/calendar_import.go`.

Kolom CSV: `title` (wajib), `starts_at` (wajib, RFC3339), `ends_at` (wajib, RFC3339), `description`, `location`, `type`, `all_day`, `visibility`.

```go
type ImportResult struct {
	Imported int
	Errors   []CSVError
}

func ExportCalendarEvents(ctx context.Context, from, to time.Time) ([]byte, error)
func ImportCalendarEvents(ctx context.Context, data []byte, dryRun bool) (*ImportResult, error)
```

Aturan:

1. Tenant dari context; helper `Events` dan `calendarActor` dipakai.
2. Ekspor memakai event yang terlihat user, urut seperti `Events`.
3. Waktu ditulis RFC3339 UTC.
4. Impor memvalidasi setiap baris memakai `validateEvent`; error menjadi `CSVError` dengan nomor baris.
5. `all_day` kosong = false; nilai lain harus `strconv.ParseBool`.
6. `visibility` kosong = `school`; harus `school`/`private`.
7. `type` kosong = `event`.
8. Dry run tidak menulis apa pun dan mengembalikan `Imported` = jumlah baris valid.
9. Ada error → tidak ada baris ditulis (all-or-nothing) dan `Imported = 0`.
10. Commit menulis semua event dalam satu transaksi dengan creator user saat ini.
11. Impor membutuhkan membership aktif (lewat `calendarActor`).
12. Nomor baris = indeks data + 2 (header baris 1).

## 9. Keamanan

- Formula injection dicegah saat export.
- Data CSV diperlakukan sebagai data, bukan instruksi.
- Tenant scoping tetap pada impor/ekspor.
- Tidak ada file upload HTTP pada fase ini.
- PII di error report hanya field yang dikirim user; tidak ada secret sistem.

## 10. Risiko dan mitigasi

| Risiko | Dampak | Mitigasi |
| --- | --- | --- |
| Formula injection | Eksekusi saat buka spreadsheet | Prefix `'` + test |
| Cross-tenant export | Kebocoran | Events school-scoped |
| Cross-tenant import | Data masuk sekolah salah | calendarActor context |
| Partial import | Data setengah | All-or-nothing + test |
| Baris buruk lolos | Data rusak | Validasi per baris + error |
| File besar | Memori | Batas HTTP/job `Belum ditetapkan` |
| Tanpa audit | Tidak terlacak | `Belum ditetapkan` |

## 11. Kriteria selesai AKSAR-135

- [ ] `ParseCSV` memvalidasi header wajib/tidak dikenal/duplikat.
- [ ] Baris wajib kosong dilaporkan dengan nomor baris.
- [ ] `ExportCSV` menetralkan formula.
- [ ] Ekspor kalender memuat header dan event sekolah context.
- [ ] Dry run tidak menulis.
- [ ] Impor valid menulis semua event.
- [ ] Impor dengan satu baris invalid tidak menulis apa pun dan melaporkan baris.
- [ ] Impor/ekspor ter-scope sekolah.
- [ ] Semua check proyek lulus.

## 12. Rencana test

### 12.1 Package `automation`

File: `modules/automation/csv_test.go`, package `automation_test`.

| Test | Isi |
| --- | --- |
| `TestParseCSV` | Baris valid + trim + kolom opsional |
| `TestParseCSVReportsRequired` | Nomor baris + field |
| `TestParseCSVRejectsUnknownColumn` | `422` |
| `TestParseCSVRejectsDuplicateHeader` | `422` |
| `TestParseCSVRejectsEmpty` | `422` |
| `TestExportCSV` | Header + nilai normal |
| `TestExportCSVNeutralizesFormulas` | `=`, `+`, `-`, `@`, tab |

### 12.2 Package `automation` (kalender)

File: `modules/automation/calendar_import_test.go`, package `automation_test`.

| Test | Isi |
| --- | --- |
| `TestExportCalendarEvents` | Header, event, RFC3339 |
| `TestExportEscapesFormulaTitle` | Judul `=SUM(...)` menjadi `'=SUM(...)` |
| `TestImportDryRun` | Tidak menulis |
| `TestImportCalendarEvents` | Menulis semua + creator |
| `TestImportReportsRowErrors` | Waktu invalid, visibility invalid, end sebelum start |
| `TestImportAllOrNothing` | Satu invalid → nol baris |
| `TestImportRejectsUnknownColumn` | `422` |

### 12.3 Test yang tidak dijalankan

- XLSX, entity lain, mapping tersimpan, preview UI, job async, progress, cancel, chunking, retry, duplicate policy, relasi, file scanning, export terjadwal, secure link, retention, audit, UI.

## 13. Rencana implementasi file

- `modules/automation/csv.go`
- `modules/automation/csv_test.go`
- `modules/automation/calendar_import.go`
- `modules/automation/calendar_import_test.go`
- `modules/automation/module.go` (tidak ada tabel baru)

## 14. Keputusan terbuka

| Item | Status | Pemilik berikutnya |
| --- | --- | --- |
| Entity lengkap dan urutan prioritas | **`Belum ditetapkan`** | `data_import_export` v2 |
| Format XLSX/JSON/XML/PDF | **`Belum ditetapkan`** | `data_import_export` v2 |
| Template generator dan saved mapping | **`Belum ditetapkan`** | `data_import_export` v2 |
| Duplicate policy dan matching | **`Belum ditetapkan`** | `data_import_export` v2 |
| Relasi antar entity dan auto-create | **`Belum ditetapkan`** | `data_import_export` v2 |
| Job async, progress, cancel, chunk, retry | **`Belum ditetapkan`** | `data_import_export` v2 |
| Batas file dan scanning | **`Belum ditetapkan`** | `security_compliance` |
| Permission per entity | **`Belum ditetapkan`** | `roles_permissions` v2 |
| Export terjadwal, secure link, retensi | **`Belum ditetapkan`** | `data_import_export` v2 |
| Audit | **`Belum ditetapkan`** | `audit_logs` |
| UI/form | **`Belum ditetapkan`** | portal terkait |
