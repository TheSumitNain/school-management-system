# Timetable publication content snapshots — design and source audit

Date: 2026-12-24

## Purpose

Allow one timetable version record to move from Published to Draft, be edited, and be published again without changing the content that was previously published. Each publication episode must resolve to the exact immutable schedule content that was approved for that episode.

This is a prerequisite for removing V128's one-publication-per-version constraint and V129's duplicate-version publication check. Do not remove either constraint until the snapshot writer, reader, and all operational consumers are cut over.

## Source schema audit

The existing version-owned content is spread across these mutable relations:

| Relation | Content that must be preserved |
|---|---|
| `timetable_versions` | school/year, scope type, section, weekday scope/mask, priority, name, revision and configured metadata |
| `timetable_version_weekdays` | all seven ISO weekdays, day state, timing-set association |
| `timetable_timing_sets` | timing-set identity, name and order |
| `timetable_periods` | period number, name, start/end clock times, break flag, timing-set association |
| `timetable_entries` | section, subject, teacher, teacher-subject-assignment, period, weekday and room |
| `classes` (through `sections.class_id`) | class label required to render the historical class/section heading |

Schema evidence:
- V26 defines non-null allocation foreign keys to the same-school teacher, subject, section/year, period and exact teacher-subject-assignment tuple; these constraints make the related-row joins mandatory rather than optional. Sections in V17 carry a same-school class foreign key. The snapshot capture therefore retains the joins and additionally captures the referenced class row.
- V116 defines the version, timing-set, weekday, publication tables and adds `timetable_version_id` / `timing_set_id` ownership links.
- V26 defines the allocation tuple and the period clock-time/break fields.
- V118 requires each versioned allocation's period to belong to a timing set assigned to that weekday.
- V117 currently makes a Published version and its version-owned child content immutable.

A snapshot containing only entry IDs is insufficient: the period and timetable entry rows are mutable after the version returns to Draft. A snapshot containing only JSON display text is also insufficient: operational conflict checks and substitution resolution need stable section, subject, teacher, assignment and period identities.

## Required snapshot model

The publication episode ID is the root key. The intended normalized snapshot shape is:

1. **Publication header snapshot** — one row per `timetable_publications.id`; capture school/year, scope type, section ID, weekday scope/mask, priority, version ID, version name/revision, and configured start/end dates. The configured window remains consistent with V170's immutable window table; either reuse that source or enforce equality rather than creating competing date authorities.
2. **Weekday snapshot** — exactly seven rows per publication; capture ISO weekday, day state, and the source timing-set identity.
3. **Timing-set snapshot** — one row per timing set used by the published version; capture source timing-set ID, name, and sort order.
4. **Period snapshot** — one row per period in those timing sets; capture source period ID, timing-set identity, period number, name, starts_at, ends_at, and is_break.
5. **Allocation snapshot** — one row per versioned timetable entry; capture source entry ID, section ID, subject ID, teacher principal ID, teacher-subject-assignment ID, source period ID, timing-set snapshot identity, weekday, room, and stable display values needed by historical timetable views.

Keep source IDs for operational identity and traceability, but do not depend on mutable source-row values to render historical published content. Capture display values (such as teacher/subject/section labels) in the episode snapshot where those values are part of the published timetable presentation. Dynamic authorization and current staff/assignment eligibility remain live checks; immutable content does not freeze account status or grant permissions.

Use publication-scoped surrogate keys or composite keys so the same source version, timing set, period, or entry can appear in multiple publication episodes. Do not add uniqueness that assumes one publication per timetable version.

## Write boundary and immutability

- Snapshot creation must occur inside the same transaction as the signed publication append. A publication cannot commit without a complete content snapshot.
- The snapshot writer must lock the school schedule mutex and version consistently with the existing publisher lock order.
- Verify all seven weekday rows, all working-day timing sets, all periods, and all versioned allocations are copied. Abort publication on incomplete or cross-version references.
- Snapshot tables must be owned by `school_owner`, use same-school/publication composite foreign keys, and have append-only UPDATE/DELETE/TRUNCATE guards.
- Runtime and publisher roles must not receive direct snapshot table DML. Expose a validated SECURITY DEFINER reader with fixed search_path; use a single read boundary for one publication episode.
- Backfill existing publication episodes from the source version content while the current published-version immutability is still in force. Abort if any publication lacks a complete, internally consistent source version.
- Down migration must restore the prior reader/writer grants and remove new functions/triggers/tables in dependency order. Never delete signed publication or lifecycle evidence.

## Operational reader cutover

Every operational read that displays or reasons about a publication episode must use the snapshot:
- date-resolved timetable entries;
- recurring Weekly Timetable and operational week/workload;
- publication impact preview and predecessor summaries;
- substitution target/lesson resolution;
- teacher-assignment end-date dependency checks;
- any export/report that reads a published timetable.

Keep current assignment/account status checks dynamic where policy requires them, but use the snapshot's immutable allocation tuple and period times as the historical schedule facts. Audit all repository callsites before removing old mutable-version readers.

## Same-record Draft transition blocker discovered

V117's `guard_v117_published_timetable_content()` trigger rejects every UPDATE when `OLD.status = 'published'`, before considering the new status. V169's `withdraw_timetable_publication(...)` currently updates that same row from Published to Draft. Therefore, as presently authored, the withdrawal wrapper will be rejected by the V117 trigger.

The lifecycle cutover must replace this guard with an explicit state-transition policy:
- Published content cannot be edited while Published.
- A signed, authorized withdrawal may change only lifecycle-controlled metadata (status, Auto-publish state, updater and timestamp) from Published to Draft.
- No content or scope column may change in that transition.
- Once Draft, edits are permitted as normal.
- Publishing again snapshots the new content into a new publication episode; old episode snapshots remain unchanged.

Do not solve this by disabling triggers, granting broad owner bypass to runtime, or weakening child-row immutability. The transition must be authorized only through the publisher-owned signed withdrawal boundary and serialized by the school schedule mutex.

## Cutover order

1. Implement snapshot schema, safe existing-publication backfill, immutable guards, secure snapshot reader, and rollback.
2. Add atomic snapshot creation to the signed publish wrapper.
3. Wire every operational/impact/substitution/assignment consumer to publication snapshots; remove reliance on mutable version-owned children for historical episode content.
4. Replace V117's blanket Published-row update guard with the narrow signed Published-to-Draft transition boundary described above.
5. Add migration/Go/SQL integration coverage for old-content preservation after edit, same-version republish, date resolution, withdrawal gaps, overlap rejection, and Auto-publish worker races.
6. Only then replace V128/V129 duplicate-version and lineage restrictions with episode-aware active-window rules.
7. Expose Draft transition and delete/re-publish UI only after complete test and migration rehearsal approval.

## Safety status

This is a source audit and design note only. No migration, test, CI run, local database operation, timetable change, API/UI exposure, or deployment was performed. V169–V171 remain unapplied locally.


## V172 source implementation (2026-12-24)

- Added `000172_timetable_publication_content_snapshots.up.sql` and guarded down migration.
- Stores one immutable JSONB content snapshot per publication episode, with SHA-256 digest and weekday/timing-set/period/allocation counts. The payload captures publication metadata, V170 configured window, full timetable-version row, seven weekday rows, timing sets, periods, and allocation rows together with the related teacher, subject, section, and teacher-subject-assignment rows.
- V170's `trg_snapshot_timetable_publication_configured_window` runs before the V172 `trg_zz_capture_timetable_publication_content_snapshot` AFTER INSERT trigger by trigger-name ordering. The capture routine validates the immutable window, complete seven-day calendar, same-version working timing sets, and non-break same-version allocation periods before inserting the snapshot.
- Existing publications are backfilled through the same private capture routine. Backfill aborts on any missing/inconsistent source content or if the snapshot count differs from publication count.
- Snapshot table has owner-only access and append-only UPDATE/DELETE/TRUNCATE guards. No runtime reader is exposed yet; V171 operational consumers remain unchanged until a dedicated secure reader and Go cutover are implemented.
- The down migration refuses to discard any captured publication snapshot. This intentionally protects historical evidence; a populated V172 is not safely reversible by dropping the table.
- Source-only implementation; no tests, CI, migration rehearsal, or local database operations were run. V172 is not applied locally.
