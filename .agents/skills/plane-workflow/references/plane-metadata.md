# Metadata Plane

Isi metadata hanya jika nilainya benar + tersedia. Jangan mengarang. `Belum ditetapkan`, `null`, `[]`, atau `""` hanya pakai sesuai operasi Plane. UUID harus diambil dari Plane + matching name/identifier. Field yang tidak dikirim pada update tidak berubah. Field yang kosong pada create mengikuti default Plane. Nama field wajib persis sesuai schema.

## Metadata work item yang bisa dibuat + diupdate

| Field | Tipe | Required + aturan | Sumber / operasi |
| --- | --- | --- | --- |
| `project_id` | UUID string | Required untuk create, retrieve, update, delete, archive + operasi anak. Scope semua query + matching ke project ini. | `project list`, `project retrieve`. |
| `workitem_id` | UUID string | Required untuk retrieve + update + delete + archive. Beda dari `identifier` + `sequence_id`. | `workitem list`, `search`, `retrieve`. |
| `name` | string | Required saat create. Judul Bahasa Indonesia, singkat, unik, to the point. Update hanya bila perubahan diminta + context terbaru. | Input user + format `todolist-format.md`. |
| `description_html` | HTML string | Deskripsi lengkap + safe sanitized. `description_html` menang bila `description_stripped` juga dikirim. Retrieve sebelum replace penuh. | Canonical template `todolist-format.md`. |
| `description_stripped` | plain text | Alternative hanya bila `description_html` tidak dikirim. Plane wraps text into HTML on save. Update replace konten. | Jika HTML tidak perlu. |
| `parent` | UUID string null | Child work item. `parent` = work item id parent. Kosong/null untuk top-level. `parent=null` clear pada update. Parent wajib di project + workspace + permission + no cycle. | Large task breakdown. |
| `assignees` | UUID string[] null | Member ids project. `[]` clear pada update. `null` clear pada update. Jangan pakai name/email. Pilih hanya member active + permitted. | `member list_project`, `member list_workspace`, `workitem retrieve`. |
| `labels` | UUID string[] null | Label ids. `[]` clear pada update. `null` clear pada update. Pilih existing label; jangan create tanpa izin. | `label list`, `workitem retrieve`. `workitem manage_label` juga bisa add/remove. |
| `type_id` | UUID string | Type work item. Kosong pakai default project/workspace. Pilih resolved type. Jangan `resolve` create type tanpa izin. | `workitem_type list`, `workitem_type retrieve`, `workitem_type resolve`, `workitem retrieve`. |
| `point` | number | Estimasi point jika project memakai. Jangan pakai bila tidak pasti. Beda dari `estimate_point`. | `project_estimate`, `workitem retrieve`. |
| `estimate_point` | UUID string | ID estimate point jika project estimate aktif. Pilih id dari `project_estimate.list_points`. Kosong biarkan. | `project_estimate retrieve`, `project_estimate list_points`. |
| `priority` | enum `urgent`, `high`, `medium`, `low`, `none` | Default `none` bila tidak ada instruksi. Jangan pakai `P1` + `critical` + `medium-high`. | User + project policy + `workitem retrieve`. |
| `start_date` | `YYYY-MM-DD` null | Tanggal mulai jika pasti. Kosong biarkan. `start_date=null` clear pada update. Tanggal hari ini hanya bila benar. | Schedule + instruksi + kalender. |
| `target_date` | `YYYY-MM-DD` null | Tanggal target/due jika pasti. Kosong biarkan. `target_date=null` clear pada update. Jangan mengarang. | Instruksi + schedule + policy. |
| `state` | UUID string | State id, bukan name. Pilih `Todo`, `Backlog`, `In Progress`, `Done`, `Cancelled`, atau state project custom. Default state project bila kosong. Set `In Progress` saat mulai + `Done` saat selesai. | `state list`, `project retrieve`. |
| `sort_order` | number | Urutan. Kosong pakai default. Pilih berdasarkan dependency + order existing. Jangan mengacak. | `workitem retrieve`, list. |
| `is_draft` | boolean null | `true` untuk draft belum siap; `false` untuk ready. Kosong pakai default `false`. | User + readiness. |
| `external_source` | string | Sistem asal. Stabil + kecil. Contoh `brainstorming`, `github`, `user`, `migration`. Kosong biarkan. Jangan simpan secret. | Integration + matching. |
| `external_id` | string | ID stabil di sistem asal. Wajib matching duplicate bila `external_source` dipakai. Contoh `<feature>:<version>:<slug>`. Kosong biarkan. | `.caches/brainstromings`, source system. |
| `archive` | boolean | Hanya untuk `workitem archive`, bukan create. `archive=true` archive; `archive=false` restore. Archive `Done` + `Cancelled`. | Lifecycle + permission. |

`milestone_id`, `cycle_id`, `module`, `workitem_relation`, `workitem_attachment`, `workitem_link`, `workitem_comment`, `workitem_activity`, `workitem_subscriber`, + `work_log` adalah metadata Plane terpisah. Jangan menambahkannya ke `workitem create/update` jika operasi tersebut tidak menerima field itu. Baca current + pakai operasi khusus hanya jika relevan + permission + data pasti.

`school_id` bukan field work item Plane. Jangan menambahkannya sebagai field palsu. Bila project Aksara memerlukan tenant scope, pakai `project`, `external_source`, `external_id`, custom property `school_id`, atau naming convention project hanya jika sudah ada. Jangan membuat custom property tanpa izin.

## Metadata read-only + history

| Field | Arti + aturan |
| --- | --- |
| `id` | UUID work item. Beda dari `identifier`. |
| `identifier` | Human-readable ID seperti `AKSAR-12`. Beda dari `sequence_id`. |
| `sequence_id` | Nomor urutan work item di project. Jangan diubah. |
| `sequence` / `sort_order` | Order + sorting. `sort_order` bisa diupdate; read-only sequence jangan diedit. |
| `created_at` | Waktu dibuat UTC. Jangan diupdate. |
| `updated_at` | Waktu terakhir diupdate UTC. Jangan diupdate. |
| `created_by` | UUID pembuat. Jangan diupdate. |
| `updated_by` | UUID pengupdate terakhir. Jangan diupdate. |
| `created_via` | Source pembuatan jika ada. Jangan diupdate. |
| `updated_via` | Source update terakhir jika ada. Jangan diupdate. |
| `last_activity_at` | Waktu aktivitas terakhir. Jangan diupdate. |
| `completed_at` | Waktu `Done`. Jangan diupdate. |
| `archived_at` | Waktu archive. Jangan diupdate. |
| `deleted_at` | Waktu deleted. Jangan diupdate. |
| `deleted_by` | UUID penghapus. Jangan diupdate. |
| `description_binary` | Internal description binary. Jangan diupdate. |
| `workspace` | UUID workspace. Jangan diupdate. |
| `project` | UUID project. Jangan diupdate pada work item. |
| `state_group` | Group state read-only: `backlog`, `unstarted`, `started`, `completed`, `cancelled`, `triage`. Untuk transisi update `state`. |
| `type` | Type object read-only. Gunakann `type_id` saat update. |
| `min_assignee_first_name` | Data minimized read-only. Jangan diupdate. |
| `min_label_name` | Data minimized read-only. Jangan diupdate. |
| `min_module_name` | Module name read-only. Gunakann `module`. |
| `priority_rank` | Rank read-only. Gunakann `priority`. |
| `cycle_id` | Cycle membership read-only di retrieve. Gunakann `cycle` + project `cycle_view` + permission. |
| `milestone_id` | Milestone membership read-only di retrieve. Gunakann `milestone`. |
| `module` / `modules` | Module membership. Gunakann `module list_workitems`, `module manage_workitems`, `module retrieve`. |
| `relations` / `relation` | Relations + dependencies. Gunakann `workitem_relation`. |
| `attachments` | Files. Gunakann `workitem_attachment`. |
| `links` | External links. Gunakan `workitem_link`. |
| `comments` | Comments. Gunakan `workitem_comment`. |
| `activity` | History. Gunakan `workitem_activity`. |
| `subscribers` | People notified. Gunakan `workitem_subscriber`. |
| `work_logs` | Time logs. Gunakan `work_log`. Catatan durasi dalam menit. |

## State

1. `state list` memberi `id`, `name`, `color`, `description`, `sequence`, `group`, `is_triage`, `default`, `external_source`, `external_id`, `project`, `workspace`, `created_at`, `updated_at`, `created_by`, `updated_by`, `deleted_at`, `deleted_by`.
2. State built-in default project: `Backlog`, `Todo`, `In Progress`, `Done`, `Cancelled`. Nama bisa berbeda per project; pakai `name` + `group` actual.
3. State `group`: `backlog`, `unstarted`, `started`, `completed`, `cancelled`. `triage` bisa muncul read-only + biasanya Plane owns.
4. Untuk status kerja user wajib:
   - started: `In Progress`, group `started`, update saat mulai.
   - done: `Done`, group `completed`, update saat selesai + verified.
   - not started: `Todo` group `unstarted` atau `Backlog` group `backlog`.
   - cancelled: `Cancelled` group `cancelled` hanya cancel eksplisit.
5. Jangan set `Done` bila `Cancelled`, blocked, failed, partial, incomplete, test failed, verification not run, atau checklist open.
6. Retrieve + verify `state`, `state_group`, `completed_at`, checklist + child states setelah update.

## Labels + assignees + type + estimates

1. **Label:** `label list` memberi `id`, `name`, `color`, `description`, `parent`, `sort_order`, `external_source`, `external_id`, `project`, `workspace`, `created_at`, `updated_at`, `created_by`, `updated_by`, `deleted_at`, `deleted_by`. Pilih `id`, bukan name. Nested label `parent` jika project mendukung. `workitem manage_label` add/remove ids. Jangan remove label user tanpa instruksi.
2. **Member:** `member list_workspace` + `member list_project` memberi member id, name, display name, email, role, `role_slug`, `is_active`, `is_bot`, project access. Jangan mengirim email/name sebagai assignee. Jangan menyertakan email di Plane description. `member me` mengembalikan current user. Assignee baru wajib member project + able to see + permission.
3. **Type:** `workitem_type` memberi `id`, `name`, `description`, `project_ids`, `is_active`, `external_source`, `external_id`, `workspace`, `project`. Pilih `id`. `workitem create type_id`. Jangan `workitem_type resolve` create named type kecuali diminta + permission. `is_issue_type_enabled` project flag harus on.
4. **Estimate:** `point` + `estimate_point`. `project_estimate` type `categories`, `points`, `time`; points memberi `id`, `value`, `key`, `description`, `external_source`, `external_id`. `estimate_point` id points. Jangan pakai `point` bila `estimate_point` wajib project. Estimate tidak diset silently.
5. **Property custom:** `workitem_property list`, `retrieve`, `get_value`, `set_value`, `delete_value`. Types: `TEXT`, `DATETIME`, `DECIMAL`, `BOOLEAN`, `OPTION`, `RELATION`, `URL`, `EMAIL`, `FILE`, `FORMULA`, `CASCADING`. Types `RELATION` `relation_type`: `ISSUE`, `USER`, `RELEASE`, `RICH_TEXT`. `CASCADING` + `FORMULA` read/set sesuai support Plane. Jangan invent custom property.
   - `TEXT`, `URL`, `EMAIL`, `FILE`: string; `DATETIME`: `YYYY-MM-DD` atau `YYYY-MM-DD HH:MM:SS`; `DECIMAL`: number; `BOOLEAN`: boolean; `OPTION`, `RELATION`, + multi `OPTION`/`RELATION`: id string atau array id.
   - `RICH_TEXT` relation: `description_html`, storage id read in `value_detail.description_html`.
   - `set_value` multi replace semua nilai. `get_value` read current sebelum replace.
   - `default_value`, `options`, `is_required`, `is_multi`, `is_active`, `display_format`, `description`, `external_source`, `external_id`.
   - Required custom property + option id harus valid + permission.
6. **Milestone:** `milestone` memberi `id`, `title`, `target_date`, `project`, `workspace`, `external_source`, `external_id`, created + updated + deleted. `milestone manage_workitems`. Jangan create + assign tanpa instruksi.
7. **Cycle:** `cycle` memberi `id`, `name`, `description`, `start_date`, `end_date`, `owned_by`, `project`, `workspace`, `status`, `version`, timezone + external. `cycle manage_workitems`. Project `cycle_view`. Jangan create + assign tanpa instruksi.
8. **Module:** `module` memberi `id`, `name`, `description`, `description_html`, `start_date`, `target_date`, `status`, `lead`, `members`, `project`, `workspace`, `external_source`, `external_id`. `module manage_workitems`. Project `module_view`. Jangan create + assign tanpa instruksi.

## Metadata project

Project memberi `id`, `name`, `identifier`, `description`, `description_text`, `description_html`, `workspace`, `created_at`, `updated_at`, `deleted_at`, `archived_at`, `created_by`, `updated_by`, `deleted_by`, `default_assignee`, `project_lead`, `default_state`, `state`, `priority`, `start_date`, `target_date`, `timezone`, `network`, `external_source`, `external_id`, `emoji`, `icon_prop`, `logo_props`, `cover_image`, `cover_image_url`, `cover_image_asset`, `module_view`, `cycle_view`, `issue_views_view`, `page_view`, `intake_view`, `guest_view_all_features`, `is_time_tracking_enabled`, `is_issue_type_enabled`, `is_voting_enabled`, `auto_reminder_days`, `archive_in`, `close_in`, `total_members`, `total_cycles`, `total_modules`, `member_role`, `is_member`, `is_deployed`, `sort_order`. Hanya update field jika diminta + permission + value pasti. Todolist work item tidak boleh silently mengubah project setting.

## Safe rules

1. Retrieve current sebelum update.
2. Merge preserved fields di sisi caller; `workitem update` only sends changed fields.
3. Retrieve `description_html`, replace + send full sanitized body jika perlu checklist. Jangan replace description tanpa membaca.
4. Jangan update `created_at`, `updated_at`, `completed_at`, `created_by`, `updated_by`, `sequence_id`, `identifier`, `workspace`, `project`, + read-only.
5. Jangan update field user + field lain di luar scope.
6. Jangan hapus + rename + clear + replace + reassign + archive + delete tanpa permission.
7. Jangan menyimpan secret + token + private data + sensitive medical + discipline + contact + payment + PII + safeguarding kecuali project + permission + policy memerlukan + field aman.
8. Selalu set `project_id`. Semua matching + relationship + query + created + update + delete + comment + attachment + link + log + custom property harus school/project scoped + permission scoped.
9. Selalu verify after write. Jangan klaim berhasil jika response error + readback beda.
10. Untuk metadata yang tidak bisa diset via MCP work item, catat `Belum didukung`, jangan memalsukan.
