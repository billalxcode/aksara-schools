---
title: "Payroll Implementation"
feature: "payroll"
slug: "payroll"
version: "v1"
status: "draft"
created_at: "2026-12-15T04:00:00Z"
updated_at: "2026-12-15T04:00:00Z"
document_type: "implementation_specification"
project: "aksara-schools"
product: "SaaS School Management System"
tenant_model: "school"
architecture: "shared_database_multi_tenant"
scope: "full_feature"
language: "id"
audience: [school_admin, hr, finance, teacher, staff, platform_admin, developer]
priority: "high"
owner: "user"
requested_by: "user"
source: "user_brainstorming_request"
related_features: [teacher_management, staff_management, attendance_teacher_staff, leave_management, expenses_procurement, accounting]
dependencies: [teacher_management, staff_management, attendance_teacher_staff, leave_management]
tags: [payroll, salary, payslips, hr, finance]
supersedes: null
superseded_by: null
change_summary: "Spesifikasi implementasi pertama payroll: run gaji per periode dan item gaji per guru/staff dengan komponen dasar, tunjangan, potongan, net dihitung server, status draft/processed/paid, permission + policy, kriteria, dan rencana test backend untuk AKSAR-394 sampai AKSAR-397. Pajak, BPJS, payslip, disbursement, dan integrasi kehadiran/cuti ditunda."
versioning_policy: "Do not overwrite; create v2/v3 for changes."
---

# Payroll Implementation Specification v1

## 1. Ringkasan

Fase ini membangun backend penggajian per sekolah:

1. Tabel `payroll_runs` dan `payroll_items` di modul `finance`.
2. Run gaji per periode `YYYY-MM` (unik per sekolah) dengan status draft/processed/paid/cancelled.
3. Item gaji untuk tepat satu guru atau staff: gaji pokok, tunjangan, potongan, net dihitung server.
4. Pemrosesan dan pembayaran run dengan transisi status.
5. Detail run dengan item dan daftar run.
6. Permission `finance.payroll.view`/`manage` + policy.
7. Test validasi, perhitungan net, duplikasi, isolasi, transisi, dan policy.

Tidak dibangun: pajak, BPJS/asuransi, komponen rinci, kehadiran/cuti/overtime, approval berjenjang, slip gaji PDF, disbursement/bank transfer, laporan, akuntansi, audit, UI.

Semua yang belum diputuskan ditandai **`Belum ditetapkan`**.

## 2. Sumber keputusan

| Sumber | Dipakai untuk |
| --- | --- |
| `.caches/brainstromings/payroll/v1.md` | Scope, komponen gaji, potongan, kehadiran/cuti/overtime, jadwal, approval, disbursement, slip, laporan, permission, compliance, retensi |
| `.caches/brainstromings/teacher_management/implementation-v1.md` | Guru |
| `.caches/brainstromings/staff_management/implementation-v1.md` | Staff |
| `go.laravel.com v0.3.0` docs | `models.md`, `schema.md`, `queries.md`, `testing.md` |

Keputusan user tidak diubah; default teknis **DEFAULT TEKNIS**; yang belum diputuskan **`Belum ditetapkan`**.

## 3. Fase

| Fase | Cakupan | Status |
| --- | --- | --- |
| AKSAR-394 | Spesifikasi ini | Dikerjakan |
| AKSAR-395 | Tabel, model, API, permission, policy, test dasar | Menunggu AKSAR-394 |
| AKSAR-396 | Test matrix validasi/net/isolasi/transisi, check proyek | Menunggu AKSAR-395 |
| AKSAR-397 | Review kesiapan, risiko, readback | Menunggu AKSAR-396 |
| Lanjutan | Pajak, BPJS, komponen rinci, absensi/cuti/overtime, approval, slip PDF, disbursement, laporan, akuntansi, audit, UI | `Belum ditetapkan` |

## 4. Fungsi

| ID | Fungsi | Komponen | Modul |
| --- | --- | --- | --- |
| F1 | Run gaji | `payroll_runs` | `finance` |
| F2 | Item gaji | `payroll_items` | `finance` |
| F3 | Buat/daftar run | `CreatePayrollRun`, `PayrollRuns` | `finance` |
| F4 | Tambah item | `AddPayrollItem` | `finance` |
| F5 | Proses/bayar | `ProcessPayrollRun`, `PayPayrollRun` | `finance` |
| F6 | Detail | `PayrollRun` | `finance` |
| F7 | Permission + policy | `ViewPayroll`/`ManagePayroll` | `finance` |

## 5. Pengguna dan permission

| Pengguna | Dampak |
| --- | --- |
| `school_admin` | Mengelola payroll bila role memiliki permission. |
| HR/finance | Sesuai permission; matrix **`Belum ditetapkan`**. |
| Guru/staff | Melihat slip sendiri `Belum ditetapkan`. |
| Platform admin | Tidak mendapat akses tenant tanpa membership. |

Permission `finance.payroll.view`/`manage` dideklarasikan; seeding **`Belum ditetapkan`**; matrix **`Belum ditetapkan`**.

## 6. Data dan model

### 6.1 `payroll_runs`

| Kolom | Tipe | Constraint |
| --- | --- | --- |
| `id` | bigint identity | PK |
| `school_id` | bigint | FK cascade |
| `period` | varchar(20) | NOT NULL |
| `status` | varchar(20) | CHECK (`draft`, `processed`, `paid`, `cancelled`), DEFAULT `draft` |
| `processed_at` | timestamp UTC | NULLABLE |
| `note` | varchar(255) | NULLABLE |
| `created_at`, `updated_at` | timestamp UTC | |

Index: `UNIQUE(school_id, period)`.

### 6.2 `payroll_items`

| Kolom | Tipe | Constraint |
| --- | --- | --- |
| `id` | bigint identity | PK |
| `school_id` | bigint | FK cascade |
| `payroll_run_id` | bigint | FK `payroll_runs(id)` cascade |
| `teacher_id` | bigint | NULLABLE FK `teachers(id)` cascade |
| `staff_id` | bigint | NULLABLE FK `staff(id)` cascade |
| `base_salary` | decimal(12,2) | NOT NULL |
| `allowances` | decimal(12,2) | NOT NULL DEFAULT 0 |
| `deductions` | decimal(12,2) | NOT NULL DEFAULT 0 |
| `net_salary` | decimal(12,2) | NOT NULL |
| `note` | varchar(255) | NULLABLE |
| `created_at`, `updated_at` | timestamp UTC | |

Index: CHECK tepat satu guru/staff, partial unique `(payroll_run_id, teacher_id)` dan `(payroll_run_id, staff_id)`.

### 6.3 Model

`finance/models.PayrollRun` dengan enum `PayrollStatus`, relasi `Items`.
`finance/models.PayrollItem` dengan relasi `Run`, `Teacher`, `Staff`.

## 7. API

File: `modules/finance/payroll.go`.

```go
type PayrollRunInput struct {
	Period string
	Note   string
}

type PayrollItemInput struct {
	TeacherID  *int64
	StaffID    *int64
	BaseSalary numeric.Decimal
	Allowances numeric.Decimal
	Deductions numeric.Decimal
	Note       string
}

func CreatePayrollRun(ctx context.Context, in PayrollRunInput) (*models.PayrollRun, error)
func PayrollRuns(ctx context.Context) ([]models.PayrollRun, error)
func AddPayrollItem(ctx context.Context, runID int64, in PayrollItemInput) (*models.PayrollItem, error)
func ProcessPayrollRun(ctx context.Context, id int64) (*models.PayrollRun, error)
func PayPayrollRun(ctx context.Context, id int64) (*models.PayrollRun, error)
func PayrollRun(ctx context.Context, id int64) (*models.PayrollRun, error)
```

Aturan:

1. Sekolah dari context; semua baris school-scoped.
2. Periode wajib pola `^[0-9]{4}-(0[1-9]|1[0-2])$` → `422`; unik per sekolah → `422`; catatan maks 255.
3. Item: run school-scoped → `404`; run harus `draft` → `422`; tepat satu guru/staff → `422`; pegawai school-scoped → `404`; gaji pokok > 0 → `422`; tunjangan/potongan ≥ 0 → `422`; net = pokok + tunjangan − potongan; net < 0 → `422`; catatan maks 255; pegawai yang sama dua kali dalam run → `422`.
4. `ProcessPayrollRun`: hanya draft → processed + `processed_at`; run tanpa item → `422`; kedua `422`.
5. `PayPayrollRun`: hanya processed → paid; kedua `422`.
6. `PayrollRun(id)` memuat item (`With("items")`) → `404` bila tidak ada.
7. Pajak/BPJS/kehadiran/cuti tidak dihitung pada fase ini.

## 8. Policy

File: `policies/school.go`.

```go
func ViewPayroll(school *platformmodels.School) auth.Ability[appmodels.User]
func ManagePayroll(school *platformmodels.School) auth.Ability[appmodels.User]
```

- View wajib `finance.payroll.view`; manage wajib `finance.payroll.manage`.
- Sekolah context sama; default deny.

## 9. Tenant isolation dan keamanan

- Run dan item selalu sekolah context; guru/staff lintas sekolah ditolak.
- Data gaji sangat sensitif: akses school-scoped + permission; field-level `Belum ditetapkan`.
- Tidak ada slip PDF atau data bank pada fase ini.

## 10. Risiko dan mitigasi

| Risiko | Dampak | Mitigasi |
| --- | --- | --- |
| Lintas sekolah | Kebocoran gaji | Context + FK + test |
| Net negatif | Data salah | Validasi |
| Item ganda | Data ganda | Partial unique + test |
| Run dibayar sebelum diproses | Status salah | Status check |
| Tanpa pajak/BPJS | Gaji bersih tidak final | `Belum ditetapkan` |
| Tanpa approval | Penggajian tidak terkontrol | `Belum ditetapkan` |

## 11. Kriteria selesai AKSAR-395

- [ ] Migration dua tabel berjalan.
- [ ] Run dibuat; periode invalid/duplikat `422`.
- [ ] Item guru dan staff tersimpan dengan net benar.
- [ ] Pegawai ganda dan lintas sekolah ditolak.
- [ ] Net negatif dan nilai invalid `422`.
- [ ] Process hanya draft, wajib ada item, kedua `422`.
- [ ] Pay hanya processed, kedua `422`.
- [ ] Detail memuat item dan daftar ter-scope.
- [ ] Policy view/manage allow/deny benar.
- [ ] Semua check proyek lulus.

## 12. Rencana test

### 12.1 Package `finance`

File: `modules/finance/payroll_test.go`, package `finance_test`.

| Test | Isi |
| --- | --- |
| `TestCreatePayrollRun` | Tersimpan + daftar |
| `TestPayrollRunValidatesPeriod` | `422` |
| `TestPayrollRunDuplicatePeriod` | `422` |
| `TestAddPayrollItem` | Guru + staff, net benar |
| `TestPayrollItemValidates` | `422` |
| `TestPayrollItemDuplicateEmployee` | `422` |
| `TestPayrollItemIsSchoolScoped` | `404` |
| `TestPayrollItemRequiresDraftRun` | `422` |
| `TestProcessPayrollRun` | Processed + waktu; kedua `422` |
| `TestProcessEmptyRun` | `422` |
| `TestPayPayrollRun` | Paid; kedua `422`; draft `422` |
| `TestPayrollRunDetailLoadsItems` | Item dimuat |
| `TestPayrollRunsAreSchoolScoped` | A vs B |
| `TestViewPayrollPolicy` | Allow/deny |
| `TestManagePayrollPolicy` | Allow/deny |

### 12.2 Test yang tidak dijalankan

- Pajak, BPJS, komponen rinci, absensi/cuti/overtime, approval, slip PDF, disbursement, laporan, akuntansi, audit, retensi, UI.

## 13. Rencana implementasi file

- `modules/finance/database/migrations/2026_12_15_006500_finance_create_payroll_runs_table.go`
- `modules/finance/database/migrations/2026_12_15_006510_finance_create_payroll_items_table.go`
- `modules/finance/database/migrations/migrations.go`
- `modules/finance/models/payroll_run.go`
- `modules/finance/models/payroll_item.go`
- `modules/finance/payroll.go`
- `modules/finance/payroll_test.go`
- `modules/finance/module.go` (tabel + permission)
- `policies/school.go`

## 14. Keputusan terbuka

| Item | Status | Pemilik berikutnya |
| --- | --- | --- |
| Komponen gaji dan potongan final | **`Belum ditetapkan`** | `payroll` v2 |
| Pajak dan BPJS/asuransi | **`Belum ditetapkan`** | `payroll` v2 |
| Integrasi kehadiran, cuti, overtime | **`Belum ditetapkan`** | `attendance_teacher_staff` + `leave_management` |
| Approval berjenjang | **`Belum ditetapkan`** | `workflows_automation` |
| Slip gaji PDF dan notifikasi | **`Belum ditetapkan`** | `templates_documents` + `notifications` |
| Disbursement/bank transfer | **`Belum ditetapkan`** | `payments` |
| Akuntansi payroll | **`Belum ditetapkan`** | `accounting` |
| Laporan | **`Belum ditetapkan`** | `reporting_analytics` |
| Audit dan retensi | **`Belum ditetapkan`** | `audit_logs` + `data_privacy` |
| UI/form | **`Belum ditetapkan`** | portal terkait |
