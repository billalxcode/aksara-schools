---
title: "Workflows & Automation Implementation"
feature: "workflows_automation"
slug: "workflows_automation"
version: "v1"
status: "draft"
created_at: "2026-12-13T09:30:00Z"
updated_at: "2026-12-13T09:30:00Z"
document_type: "implementation_specification"
project: "aksara-schools"
product: "SaaS School Management System"
tenant_model: "school"
architecture: "shared_database_multi_tenant"
scope: "full_feature"
language: "id"
audience:
  - school_admin
  - teacher
  - staff
  - platform_admin
  - developer
  - qa
priority: "high"
owner: "user"
requested_by: "user"
source: "user_brainstorming_request"
related_features:
  - multi_tenancy
  - roles_permissions
  - notifications
  - audit_logs
  - reporting_analytics
dependencies:
  - multi_tenancy
  - roles_permissions
  - notifications
  - audit_logs
tags:
  - workflow
  - automation
  - approvals
  - jobs
  - events
supersedes: null
superseded_by: null
change_summary: "Spesifikasi implementasi pertama workflows_automation: aturan otomasi per sekolah (event trigger, kondisi sederhana, aksi audit/notify), dispatcher dengan hitungan hasil, permission + policy, kriteria, dan rencana test backend untuk AKSAR-154 sampai AKSAR-157. Approval multi-step, SLA, delegation, dan scheduler ditunda."
versioning_policy: "Do not overwrite; create v2/v3 for changes."
---

# Workflows & Automation — Implementation Specification v1

Spesifikasi ini menerjemahkan keputusan user pada `.caches/brainstromings/workflows_automation/v1.md` menjadi rancangan implementasi backend untuk tugas AKSAR-154 sampai AKSAR-157. Slice pertama membatasi ke **rules engine** sederhana (trigger event, kondisi, aksi audit/notify). Approval multi-step, parallel/quorum, delegation, SLA, escalation, dan reminder tetap **`Belum ditetapkan`**.

## 1. Ringkasan

Tujuan fase ini (backend saja, tanpa halaman baru):

1. Tabel `automation_rules` per sekolah.
2. Tipe kondisi dan aksi tervalidasi (JSONB).
3. API `CreateRule`, `UpdateRule`, `DeleteRule`, `Rules`.
4. `DispatchEvent` mengevaluasi kondisi dan menjalankan aksi berurutan.
5. Aksi minimal: `audit` dan `notify`.
6. Hitungan hasil dispatch dan propagasi kegagalan aksi.
7. Permission `automation.rules.manage` + policy.

Fase ini sengaja **tidak** membangun:

- Approval workflow multi-step, parallel, quorum, revision loop, recall, cancel, delegation.
- SLA, timeout, escalation, reminder, digest.
- Approver resolution dinamis dari role/scope/department.
- Framework durable workflow untuk approval panjang.
- Scheduler per tenant timezone, job idempotency/retry/dead letter.
- Custom workflow builder per sekolah, versi, draft/test/publish/archive.
- Aksi create/update record, generate document, payment, webhook, print, PDF.
- Template, secret pada aksi, dan webhook signature.
- Audit run otomasi, riwayat keputusan, dan UI.

Semua yang belum diputuskan ditandai **`Belum ditetapkan`**.

## 2. Sumber keputusan dan aturan kepatuhan

| Sumber | Dipakai untuk |
| --- | --- |
| `.caches/brainstromings/workflows_automation/v1.md` | Workflow wajib, model, konfigurasi, trigger, condition, action, ordering, approver, multi-step, parallel, delegation, SLA, escalation, reminder |
| `.caches/brainstromings/notifications/implementation-v1.md` | Aksi notify |
| `.caches/brainstromings/audit_logs/implementation-v1.md` | Aksi audit |
| `.caches/brainstromings/multi_tenancy/implementation-v1.md` | Tenant context |
| `.caches/brainstromings/roles_permissions/implementation-v1.md` | Permission, policy |
| `go.laravel.com v0.3.0` docs | `events.md`, `workflows.md`, `models.md`, `testing.md` |

Aturan:

- Keputusan user pada `v1` tidak diubah.
- Setiap default teknis diberi label **DEFAULT TEKNIS**.
- Yang tidak diputuskan diberi label **`Belum ditetapkan`**.

## 3. Ruang lingkup dan fase

| Fase | Cakupan | Status |
| --- | --- | --- |
| AKSAR-154 | Spesifikasi ini | Dikerjakan |
| AKSAR-155 | Tabel, model, rule API, dispatcher, permission, policy, test dasar | Menunggu AKSAR-154 |
| AKSAR-156 | Test matrix kondisi/aksi/isolasi/validasi, check proyek | Menunggu AKSAR-155 |
| AKSAR-157 | Review kesiapan, risiko, readback | Menunggu AKSAR-156 |
| Fase lanjutan | Approval engine, SLA/escalation, delegation, scheduler, custom workflow, UI | `Belum ditetapkan` |

## 4. Pemetaan fungsi

| ID | Fungsi | Komponen | Modul |
| --- | --- | --- | --- |
| F1 | Penyimpanan rule | `automation_rules` | `automation` |
| F2 | Buat rule | `automation.CreateRule` | `automation` |
| F3 | Ubah/hapus rule | `automation.UpdateRule`, `DeleteRule` | `automation` |
| F4 | Daftar rule | `automation.Rules` | `automation` |
| F5 | Evaluasi kondisi | `automation.DispatchEvent` | `automation` |
| F6 | Aksi audit | `platform.RecordAudit` | `platform` |
| F7 | Aksi notify | `automation.Notify` | `automation` |
| F8 | Permission + policy | `automation.rules.manage`, `policies.ManageAutomation` | `automation` |

## 5. Pengguna dan permission

| Pengguna | Dampak |
| --- | --- |
| `school_admin` | Mengelola rule bila role memiliki `automation.rules.manage`. |
| Guru/staff | Sesuai permission; matrix **`Belum ditetapkan`**. |
| Platform admin | Tidak mendapat akses tenant tanpa membership. |
| `developer` | Mendaftarkan pemanggilan `DispatchEvent` dari event domain. |
| `qa` | Menjalankan matriks test. |

- Permission `automation.rules.manage` masuk Metadata automation; seeding lintas modul **`Belum ditetapkan`** (test memakai factory).
- Matrix role **`Belum ditetapkan`**.

## 6. Data dan model

### 6.1 `automation_rules`

| Kolom | Tipe | Constraint |
| --- | --- | --- |
| `id` | bigint identity | PK |
| `school_id` | bigint | FK `schools(id)` cascade |
| `name` | varchar(100) | NOT NULL |
| `event_type` | varchar(100) | NOT NULL |
| `conditions` | jsonb | NOT NULL (array kondisi) |
| `actions` | jsonb | NOT NULL (array aksi) |
| `is_enabled` | boolean | NOT NULL DEFAULT true |
| `created_at`, `updated_at` | timestamp UTC | |

Index: `school_id, event_type`, `school_id, is_enabled`.

### 6.2 Bentuk JSON

```go
type RuleCondition struct {
	Field    string `json:"field"`
	Operator string `json:"operator"`
	Value    string `json:"value"`
}

type RuleAction struct {
	Type    string  `json:"type"`
	Action  string  `json:"action,omitempty"`
	UserIDs []int64 `json:"user_ids,omitempty"`
	Title   string  `json:"title,omitempty"`
	Body    string  `json:"body,omitempty"`
}
```

- Operator: `equals`, `not_equals`, `exists` (**DEFAULT TEKNIS**).
- Field: key top-level payload, pola `^[a-z][a-z0-9_]*$`.
- Aksi: `audit` (butuh `action`) dan `notify` (butuh `user_ids`, `title`, `body`).

### 6.3 Model

`automation/models.AutomationRule` dengan `Conditions db.JSON[[]RuleCondition]` dan `Actions db.JSON[[]RuleAction]`.

## 7. API rule

File: `modules/automation/rules.go`.

```go
type RuleInput struct {
	Name       string
	EventType  string
	Conditions []RuleCondition
	Actions    []RuleAction
	IsEnabled  bool
}

func CreateRule(ctx context.Context, in RuleInput) (*models.AutomationRule, error)
func UpdateRule(ctx context.Context, ruleID int64, in RuleInput) (*models.AutomationRule, error)
func DeleteRule(ctx context.Context, ruleID int64) error
func Rules(ctx context.Context) ([]models.AutomationRule, error)
```

Aturan:

1. Sekolah dari context.
2. Name wajib 1–100.
3. Event type pola `^[a-z][a-z0-9_]*(\.[a-z][a-z0-9_]*)+$`, maks 100.
4. Kondisi maks 10; aksi 1–10; total JSON maks 16 KiB.
5. Rule selalu school-scoped; update/delete rule sekolah lain → `404`.
6. `IsEnabled` default true saat create bila tidak diisi? **DEFAULT TEKNIS:** `RuleInput.IsEnabled` selalu ditulis (form menyediakan).

## 8. Dispatcher

```go
type AutomationEvent struct {
	Type    string
	Payload map[string]any
}

type DispatchResult struct {
	Matched  int
	Executed int
	Skipped  int
	Failed   int
}

func DispatchEvent(ctx context.Context, event AutomationEvent) (DispatchResult, error)
```

Aturan:

1. Sekolah dari context; event type divalidasi.
2. Rule enabled dengan `event_type` sama diambil school-scoped.
3. Kondisi dievaluasi berurutan (AND): nilai payload dikonversi ke string; `exists` = non-empty; `equals`/`not_equals` string compare.
4. Tidak cocok → `Skipped++`.
5. Cocok → aksi dijalankan berurutan:
   - `audit`: `platform.RecordAudit` dengan action rule, entity `automation_rule`, ID rule, after payload, source `system`.
   - `notify`: `automation.Notify` in-app ke user IDs dengan title/body dan data payload.
6. Semua aksi sukses → `Executed++`; satu gagal → `Failed++` dan error pertama dikembalikan setelah semua rule diproses.
7. `Matched` = jumlah rule yang kondisinya cocok.
8. Idempotency dan deduplikasi event **`Belum ditetapkan`**.
9. Tidak ada cross-school rule/payload.

## 9. Policy

File: `policies/school.go`.

```go
func ManageAutomation(school *platformmodels.School) auth.Ability[appmodels.User]
```

- Wajib `automation.rules.manage`.
- Sekolah context harus sama.
- Default deny; tanpa bypass platform admin.

## 10. Tenant isolation dan keamanan

- Rule, event, aksi selalu sekolah context.
- Payload diredaksi saat masuk audit/notifikasi.
- Aksi notify tidak boleh mengirim ke luar sekolah: user ID tetap divalidasi keberadaannya; scope sekolah pada delivery.
- Tidak ada eksekusi kode dari rule; aksi adalah daftar tertutup.
- Rule tidak dapat memanggil webhook atau shell pada fase ini.

## 11. Risiko dan mitigasi

| Risiko | Dampak | Mitigasi |
| --- | --- | --- |
| Rule lintas sekolah | Eksekusi salah tenant | Context + test |
| Aksi berbahaya | Efek samping | Daftar aksi tertutup |
| Notify ke user salah | Spam/kebocoran | Validasi user + delivery tenant |
| Payload sensitif | Kebocoran | Redaksi audit/notifikasi |
| Loop event | Storm | Tidak ada event dari aksi pada fase ini |
| Kegagalan aksi hilang | Tidak terlacak | Failed + error + audit action |
| Tanpa idempotency | Duplikasi | `Belum ditetapkan` |

## 12. Kriteria selesai AKSAR-155

- [ ] Migration `automation_rules` berjalan.
- [ ] Rule dibuat dengan kondisi/aksi tervalidasi.
- [ ] Update/delete school-scoped.
- [ ] Dispatch mencocokkan event type + kondisi.
- [ ] Aksi audit membuat audit log; notify membuat notifikasi.
- [ ] Rule disabled / event type lain tidak dieksekusi.
- [ ] Kegagalan aksi dihitung dan error diteruskan.
- [ ] Isolasi sekolah terbukti.
- [ ] Policy allow hanya dengan permission dan sekolah sama.
- [ ] Semua check proyek lulus.

## 13. Rencana test

### 13.1 Package `automation`

File: `modules/automation/rules_test.go`, package `automation_test`.

| Test | Isi |
| --- | --- |
| `TestCreateRule` | JSON kondisi/aksi tersimpan |
| `TestCreateRuleValidates` | Nama, event, kondisi, aksi, batas |
| `TestUpdateAndDeleteRule` | Perubahan dan hapus |
| `TestRuleIsSchoolScoped` | A vs B `404` |
| `TestDispatchMatchesConditions` | equals/not_equals/exists |
| `TestDispatchSkipsUnmatched` | Hitungan skipped |
| `TestDispatchRunsAuditAction` | Baris audit |
| `TestDispatchRunsNotifyAction` | Notifikasi in-app |
| `TestDispatchSkipsDisabledRule` | Tidak dieksekusi |
| `TestDispatchReportsActionFailure` | Failed + error |
| `TestManageAutomationPolicy` | Allow/deny/other school |

### 13.2 Test yang tidak dijalankan

- Approval multi-step, parallel/quorum, delegation, SLA, escalation, reminder, scheduler, durable workflow, custom builder, versi, webhook, template, audit run, UI.

## 14. Rencana implementasi file

- `modules/automation/database/migrations/2026_12_13_002100_automation_create_automation_rules_table.go`
- `modules/automation/database/migrations/migrations.go`
- `modules/automation/models/automation_rule.go`
- `modules/automation/rules.go`
- `modules/automation/rules_test.go`
- `modules/automation/module.go` (tabel + permission)
- `policies/school.go`

## 15. Keputusan terbuka

| Item | Status | Pemilik berikutnya |
| --- | --- | --- |
| Workflow approval multi-step dan parallel/quorum | **`Belum ditetapkan`** | `workflows_automation` v2 |
| Approver resolution dan delegation | **`Belum ditetapkan`** | `workflows_automation` v2 |
| SLA, timeout, escalation, reminder | **`Belum ditetapkan`** | `workflows_automation` v2 |
| Scheduler per tenant timezone dan retry | **`Belum ditetapkan`** | `workflows_automation` v2 |
| Custom workflow builder, versi, publish | **`Belum ditetapkan`** | `workflows_automation` v2 |
| Aksi tambahan (record, dokumen, pembayaran, webhook) | **`Belum ditetapkan`** | `workflows_automation` v2 |
| Template dan secret aksi | **`Belum ditetapkan`** | `security_compliance` |
| Idempotency dan deduplikasi event | **`Belum ditetapkan`** | `workflows_automation` v2 |
| Audit run dan riwayat keputusan | **`Belum ditetapkan`** | `audit_logs` |
| UI workflow | **`Belum ditetapkan`** | portal terkait |
