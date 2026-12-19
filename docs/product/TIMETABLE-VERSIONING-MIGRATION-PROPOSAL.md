# Timetable Versioning and Migration Proposal

**Status:** Product/architecture direction approved — implementation may proceed in reviewed batches  
**Prepared:** 2026-12-08  
**Compatibility baseline:** Existing year-wide periods, recurring entries and dated substitution history

## 1. Decision requested

Approve the direction and sequencing in this proposal before any migration or endpoint is implemented. This is a design artifact only; it does not authorize schema changes, backfills, endpoint changes or a setup wizard.

The target remains the locked product model:
- A date-resolved school-wide default version.
- A complete section override that takes precedence for that section.
- Inclusive, academic-year-bounded effective dates and automatic seasonal resolution.
- Version-scoped working days, timing sets, periods/breaks and allocations.
- Immutable published history; future corrections are new revisions/replacements.

## 2. Current compatibility baseline

The existing model has one period catalogue per school and academic year. Each recurring timetable entry references one period and one weekday. Period overlap is checked across the entire academic year, not within a weekday/timing set. The timetable workspace, staff workload panel, school-wide workload report, assignment-end workflow and substitution workspace all consume these records.

Dated substitutions reference the recurring timetable entry and period with restrictive foreign keys. They also retain immutable snapshots for class, section, subject, staff, period timing and room. Assignment-end/replacement flows lock and resolve linked recurring entries transactionally. Current/future active substitutions constrain changes; past/cancelled history must remain readable and unchanged.

Weekday-specific period rows cannot be introduced as a workaround. Existing IDs and constraints are part of the compatibility contract.

## 3. Proposed logical model

Names below are conceptual. Final SQL names, key types and index conventions must follow repository standards after review.

### 3.1 timetable_versions

One row represents a complete weekly schedule definition for one school, academic year and scope. It does **not** own authoritative effective-date boundaries; those belong exclusively to the append-only `timetable_publications` ledger.

Fields:
- id, school_id, academic_year_id
- name
- scope: school_default or section_override
- section_id: null for school default; required for section override
- status: draft or published
- revision_number and optional source/revision lineage metadata
- created/updated actor IDs and timestamps

Constraints:
- School, academic year and section ownership enforced with composite foreign keys or equivalent tenant-safe constraints.
- section_id is null exactly when scope is school_default.
- A version belongs to exactly one scope and academic year.
- Published versions and all version-owned schedule content are immutable. Corrections clone into a new draft/revision.
- Effective-date validity, forward-only succession and publication overlap/branch prevention are enforced by `timetable_publications`, not by mutable ranges on this table.
- Draft versions may coexist. Publication serializes on the exact school/year/scope (and section for overrides), validates the current lineage tail, then appends a publication.
### 3.2 timetable_timing_sets

A timing set belongs to exactly one timetable version. It stores a reusable day-clock pattern such as Regular or Saturday Half-Day.

Fields: id, school_id, timetable_version_id, name, optional description, ordering and audit fields.

A version can contain multiple timing sets. Timing sets are not shared across published versions; cloning a version copies the timing-set definitions into the new draft. This prevents edits to shared timing data from silently changing another published schedule.

### 3.3 timetable_version_weekdays

One row per weekday configured for a version:
- timetable_version_id, day_of_week
- is_working_day
- timing_set_id when working; null when non-working

A working day must reference a timing set owned by the same version. A non-working day must not reference a timing set and must not have allocations. Monday–Sunday are configurable; no dummy empty periods are needed.

### 3.4 Existing timetable_periods

Prefer evolving the existing period table: preserve period row IDs and FK identity, add a required timing_set_id after backfill, scope period order/number uniqueness to the timing set, and validate clock overlap within one timing set rather than across the whole academic year.

A period retains display name, number/order, start/end, teaching/break classification and optional note. Period intervals within a timing set must be valid and non-overlapping. Breaks remain first-class blocks and cannot receive teaching allocations.

If repository review proves the current table cannot safely be evolved in place, use a new versioned period table plus an explicit old-ID mapping. Never drop or repurpose IDs while substitution FKs exist.

### 3.5 Existing timetable_entries

Add a required timetable_version_id and preserve every existing entry primary key. Keep period_id referencing a period belonging to the version's timing set for that entry weekday. Existing section, subject, teacher, assignment and room references remain intact.

An entry's weekday must be working in its version. Its period must belong to the timing set mapped to that weekday. Assignment eligibility and teaching-period rules remain enforced. Section/teacher/room conflict checks must compare actual clock intervals, not only equal period IDs, because different timing sets can have different boundaries.

A copied/replacement version creates new entry IDs. It never repoints an old entry to a new period/version.

### 3.6 Historical substitution records

Keep existing staff_substitutions references to the original recurring entry and period. Preserve all snapshot columns as the source of historical display/export. Do not rebuild old substitution views from the current timetable or newly resolved version.

New substitutions reference the recurring entry belonging to the version effective on the substitution date. A direct version FK on substitution rows is optional redundancy and should only be considered if it can be validated without weakening existing FK/history protection.

## 4. Effective schedule resolver

For school, academic year, section and school-local date:

1. Validate section ownership and that the date belongs to the academic year.
2. Find the single published section override whose inclusive range contains the date.
3. If found, return that complete version.
4. Otherwise find the single published school-default version for the date.
5. If neither exists, return an explicit unconfigured result.
6. Never combine allocations/periods from default and override.
7. Never fall back to another academic year, section or unpublished draft.

Use one shared backend resolver for class, teacher, room, workload and date-specific views. Date-only values must not shift through UTC conversion.

## 5. API proposal

Exact route names follow existing handler conventions. Keep version-aware operations separate from legacy endpoints during rollout.

### Read
- GET /school/timetable/versions?academic_year_id=...&scope=...&section_id=... — filtered version metadata.
- GET /school/timetable/versions/:versionID — one version and its working-day/timing-set metadata.
- GET /school/timetable/resolved?academic_year_id=...&section_id=...&date=YYYY-MM-DD — resolved published version and schedule.
- GET /school/timetable/versions/:versionID/allocations — allocations for the selected version/view, with server-side filters/pagination where needed.
- Workload reads accept date/version context and aggregate only applicable published allocations, never drafts or multiple seasons together.

### Draft writes
- Create draft; clone a source version into a new draft; update draft metadata.
- Replace working-day/timing-set configuration within a draft.
- Create/update/delete draft periods and allocations.
- Validate draft and return structured conflicts/warnings.
- Publish with complete impact/overlap validation and a reason when replacing future published dates.
- Archive/replace only through an audited operation; published history remains queryable.

Every write verifies school scope, academic-year scope, section ownership, permissions and draft status on the server. Published versions reject direct mutation. Any server-backed search is debounced by the client and scoped to the selected version/section/assignment context.

## 6. Migration and rollout plan

Use expand–backfill–verify–switch–contract. Do not combine destructive cleanup with the first migration.

### Stage A — Expand schema
- Add version, timing-set and weekday tables.
- Add nullable version/timing-set columns and indexes to existing period/entry tables.
- Keep existing columns, primary keys, foreign keys, triggers and API behavior operational.
- Validate new constraints after backfill.

### Stage B — Deterministic legacy backfill
For each school/year with existing timetable data:
1. Inventory the existing period catalogue, recurring entries and historical operational references. Do not publish or rewrite legacy rows during an unattended schema migration.
2. Create one unpublished `legacy_compatibility=true`, school-default compatibility draft with a clear system-generated name, one timing set and seven explicit weekday rows initialized to `needs_review`.
3. Require an authorized school administrator to review all seven weekdays as working or non-working. Every working day must select the compatibility timing set; no weekday may remain `needs_review`. Do not infer non-working status from an empty legacy weekday.
4. Attach every existing period to the compatibility timing set without changing its ID, number, name or time. Validate that every weekday used by an existing entry is explicitly working.
5. Prepare a read-only reconciliation proving every existing entry can be represented without changing its ID, weekday, period, assignment, room or audit identity. Preserve all substitution/uncovered references and snapshots.
6. In one bounded, retry-safe cutover transaction, acquire the established timezone-row-lock → school schedule mutex prefix, revalidate the reconciliation and all operational dependencies, attach existing entries to the compatibility version in place, append its initial publication with the approved school-local effective date, transition the version to published, and write the audit event. If any check fails, roll back the entire cutover so legacy rows remain operational and NULL-versioned.
7. Leave substitution rows and their period/entry references untouched. Switch substitution/uncovered consumers and the V127 guard to date-effective publication resolution in the same coordinated release; do not create a mixed state where linked version entries are operationally invisible.

If no timetable data exists, do not fabricate a published version. If academic-year dates, school timezone, weekday review, teacher/assignment references or reconciliation are missing/invalid, stop for that school/year and report it rather than guessing. Backfill must be idempotent or safely resumable; no partially linked rows may be committed.

### Stage C — Verify before switching
Run read-only reconciliation per school/year:
- Old period count equals legacy timing-set period count; entry counts and IDs match.
- Every old period/entry has exactly one intended legacy mapping.
- No substitution FK or snapshot changes.
- Every entry references a period in the timing set mapped to its weekday.
- Assignment eligibility, section/teacher uniqueness and break guards still hold.
- Legacy workload totals match pre-migration results.
- Historical substitution list/detail/export fields remain equivalent.
- No cross-school references or effective-date overlaps exist.

Any mismatch aborts the switch. Keep the old read/write path available for rollback.

### Stage D — Dual-read comparison, then switch
- Run the new resolver in shadow/read-only mode against the legacy response; log mismatches without changing visible results.
- Compare timetable grid, staff workload panel, school-wide workload report, substitution candidate selection and assignment dependency preview.
- Switch reads only after all supported consumers agree.
- Enable draft/version writes behind a controlled feature flag after reads are stable.
- Keep old endpoints as compatibility adapters over the legacy version for at least one release window.

### Stage E — Contract only with evidence
Only after all callers are migrated, rollback window passes and history checks are green may obsolete constraints/columns be considered for removal. This requires a separate reviewed migration. Retaining compatibility columns longer is safer than premature cleanup.

## 7. Consumer-by-consumer compatibility

| Consumer | Required change |
|---|---|
| Timetable management | Select version/date context; display its weekdays/timing sets; edits target drafts only. |
| Staff substitution workspace | Resolve the published version for the substitution date; create coverage against its recurring entry; preserve historical references/snapshots. |
| Staff workload profile panel | Resolve a selected date/version and render only its timing sets and allocations; a blank/non-working day is not staff availability. |
| School-wide/teacher workload report | Aggregate only applicable published allocations; preserve School Admin school-wide and Teacher self-only permission scope. |
| Teacher-subject assignment end/replacement | Preview future allocations across affected published versions; preserve transactionality, explicit remove/replace resolution and entry-first lock ordering. Published versions are revised through replacement, never mutated. |
| Period/timing edits | Draft-only. Published timing changes create a new version/revision; active dated substitution guards remain effective. |
| Attendance (future consumer) | Resolve the version effective on the attendance date for context only; attendance remains its own source of truth and is never rewritten. |

## 8. Conflict and concurrency rules

- Compare actual time intervals for teacher, section and room conflicts across timing sets.
- Validate allocation containment inside its teaching period.
- Reject allocations on non-working days and into break blocks.
- Re-run all checks server-side on save and publish.
- Use transaction-scoped locks for publish overlap checks and timing-set/period mutations. Lock keys are tenant- and scope-specific.
- Preserve assignment/substitution lock ordering; document one global lock order before implementation to avoid deadlocks.
- Publish validates the complete version, not only changed rows.
- Concurrent overlapping publishes produce one success and one clear conflict, never two published overlaps.

## 9. Required tests before the setup wizard

### Repository/PostgreSQL integration
- Legacy backfill preserves period IDs, entry IDs, assignment links and substitution FKs/snapshots.
- Backfill is idempotent/resumable and retry-safe.
- Same timing set can be reused across weekdays.
- Saturday half-day uses a distinct timing set with fewer/shorter periods.
- Different weekday timing sets can have different times without false global overlap rejection.
- Teacher/section/room overlaps are detected by actual time intersection across different period definitions.
- Non-working day and break allocation are rejected at database/service boundary.
- Default/same-section override overlap is rejected; different-section overrides and default/override overlap are allowed.
- Draft overlap is allowed but concurrent publish overlap is blocked.
- Effective date boundaries are inclusive; gaps return unconfigured.
- Invalid/missing academic-year dates stop migration safely.
- Substitution history remains readable after a new version is published; active future substitution guards remain effective.
- Assignment-end preview/resolution sees future allocations across version boundaries.
- Tenant isolation covers versions, timing sets, periods, weekdays and allocations.

### Handler/service
- Invalid scope/section combinations, cross-school IDs, invalid dates, missing timing sets, duplicate weekdays and published-mutation boundaries.
- Read/manage/publish permission checks.
- Structured conflict payload identifies resource, weekday, period and time.
- Resolver never falls back across section or academic year.

### Playwright
- Guided setup for working days and same/different weekday patterns.
- Saturday half-day preview and non-working-day presentation.
- Version/date context remains visible.
- Draft validation and publish impact confirmation.
- Section override precedence and default fallback.
- Seasonal boundaries and unconfigured gaps.
- Responsive keyboard-accessible editor, no horizontal overflow, shared design tokens and consistent forms/modals.
- Search is debounced; local filtering does not refetch.

## 10. Performance and query policy

- Fetch version metadata first; timing sets/periods only for the selected version.
- Fetch allocations only for the selected section/day/view; teacher/room views use server-side filters.
- Never load every version's allocations to render one timetable.
- Avoid N+1 lookups; batch resolver/allocations with tenant/version indexes.
- Cache only immutable published data with explicit version identity; drafts must not leak into published reads.
- Debounce and paginate server-backed search.
- Impact previews reuse complete loaded data or request only the affected version/resource slice.

## 11. Rollback and operational safeguards

- Keep old tables/columns/FKs and endpoints during expand/backfill/switch.
- Backfill in bounded school/year batches with per-tenant reconciliation.
- Record progress/failures without exposing partial versions.
- Do not expose a generated legacy version until its backfill/reconciliation transaction completes.
- Feature-flag resolver and version writes independently.
- Rollback switches reads/writes to the legacy path while retaining additive data for diagnosis; never delete substitution history.
- Destructive constraint/table cleanup requires a separate release and explicit review.

## 12. Product decisions — resolved

The four product/architecture decisions are closed in Section 15 after comparison with official Untis, PowerSchool SIS and WebUntis documentation:

1. Unknown legacy weekdays use explicit `needs_review` state and require authorized administrator confirmation before first new-version publication.
2. School-local dates/times use a persisted school-level IANA timezone. Backfill `Asia/Kolkata` only for tenants confirmed as India-based by authoritative school records; unresolved tenants block the NOT NULL cutover until explicitly resolved.
3. Published schedule content is immutable. Effective-date assignment and replacement history live in an append-only publication ledger, not mutable effective-date fields on the version.
4. One-off closures and exceptional/special schedules are a separate later date-override feature, excluded from the initial weekly versioning rollout.

See Section 15 for the binding invariants and implementation sequence.

## 13. Implementation authorization and safety boundary

The product/architecture direction is approved. Engineering may proceed with the detailed schema/constraint design and then small, reviewed additive implementation batches. This is not permission to perform a broad or destructive migration in one step.

Every batch must preserve existing period/entry identities and substitution history, include repository/service/handler/frontend tests appropriate to its scope, update this proposal and roadmap, and pass the relevant validation before the next migration stage. Expand/backfill/verify/shadow-read/switch/contract remains mandatory. Destructive contract cleanup requires a separate review and release decision.

No application code or database migration was changed by the platform-comparison decision batch.



## 14. Technical review follow-up — recommended defaults (2026-12-08)

A follow-up source inspection checked the existing school, academic-year and timetable foundation migrations.

### Confirmed repository facts

- The current `schools` table stores name, code, status and timestamps; it has no timezone column.
- `academic_years` already stores authoritative school-scoped `starts_on` and `ends_on` DATE values, with a valid-range check. These should be the migration boundary source; do not derive year dates from the school calendar or server clock.
- V26 period and entry rows are school/year scoped. Period numbers are unique across the year, entries reference period IDs, and current DB guards enforce global year-wide period overlap plus weekday/period uniqueness.
- The current timetable model has no persisted working-day schedule. An empty weekday therefore does not prove that the school is closed that day.
- No authoritative school timezone field or persisted one-off timetable exception model was found in the inspected foundation schema.

### Recommended product/technical defaults for approval

1. **Legacy weekdays:** introduce an explicit `needs_review` migration state. Do not infer working/non-working from whether entries happen to exist. Keep the legacy timetable's current read/write behavior during compatibility rollout; before a school publishes its first newly configured version, require an administrator to confirm all seven weekday states. Once confirmed, working-day eligibility is enforced server-side. This avoids silently treating an empty weekday as a holiday or silently making every weekday a working day.
2. **Timezone:** add a school-level IANA timezone setting, backfill `Asia/Kolkata` only for schools confirmed as India-based by authoritative records during the additive migration; unresolved tenants block the NOT NULL cutover, and allow authorized school settings management to change it. Validate against the runtime's supported IANA timezone database. All timetable effective dates remain DATE values interpreted in this school timezone; never derive the date from UTC midnight. The default should be explicit and persisted, not an implicit server setting.
3. **Published replacement:** keep the published timetable definition immutable. Represent effective-date assignment/supersession as a separate append-only publication record: a new publication names the replacement version, the superseded publication and the first effective school-local date. The resolver selects the latest valid publication in that explicit supersession chain for the requested date. This preserves original publication/audit evidence without editing the contents or silently rewriting historical allocations. A replacement must not retroactively alter dates before its effective-from date.
4. **One-off days:** keep one-off closures/special schedules out of the weekly version model. In a later, separately scoped phase, add explicit date overrides (closed day, exceptional working day or special-day schedule) with school/section scope, reason, audit trail and precedence rules. Do not infer exceptions from holidays or silently mutate the weekly pattern. The initial versioning rollout should not ship a partial exception feature.

### Consequence for the logical schema

If these defaults are approved, refine the draft schema before implementation:
- Add `schools.timezone` as an IANA timezone identifier. Inventory tenant timezone evidence first; backfill `Asia/Kolkata` only for confirmed India-based tenants and explicitly resolve all others before enforcing NOT NULL.
- Give each legacy version/day a migration review state; only fully reviewed versions can be published as newly configured versions.
- Separate immutable version content from append-only publication/effective-date assignment records. Effective-date replacement is an audited publication operation, not an in-place edit to a published version.
- Keep date overrides out of the first migration and track them as a later product phase.

These are recommendations, not approved requirements. No migration or application code has been changed.


## 15. Platform comparison and final architecture decision (2026-12-08)

**Decision:** The product/architecture direction is approved for implementation planning. This section is authoritative where earlier proposal sections describe the four questions as open or describe publication ranges as fields on the version itself. No schema or application code is authorized by this document alone beyond the staged implementation work described below; each migration batch must still be reviewed, tested and documented.

### External platform patterns reviewed

- **Untis** supports timetable time ranges/terms so a new timetable can take effect during a school year while the earlier timetable remains applicable to its earlier range. Its multi-week module also supports irregular weekly patterns and term-based timetable changes. This validates date-effective schedule versions rather than editing one year-wide timetable in place. References: https://help.untis.at/hc/en-150/articles/360009294459-Time-range-of-timetable and https://www.untis.at/en/products/untis-basic-software/multi-week-timetable-1
- **PowerSchool SIS** separates periods/bell schedules from the school calendar and lets calendar dates select a bell schedule, including special shortened schedules. This supports keeping one-off date exceptions separate from the recurring weekly pattern. References: https://ps.powerschool-docs.com/pssis-admin/latest/calendar and https://ps-compliance.powerschool-docs.com/pssis-ca/latest/create-bell-schedules
- **WebUntis API** supports date-range timetable reads and incremental change detection; its documentation distinguishes local-time timetable values from UTC modification timestamps. This reinforces school-local interpretation for schedule dates/times and UTC for audit instants. Reference: https://developer.untis.com/api-reference/webuntis-apis/timetable-data/

These references establish useful product patterns, not a claim that our schema should copy any vendor's internal implementation.

### Final decisions

1. **Legacy weekdays — explicit administrator review.** Existing timetable rows do not prove whether an empty weekday is a working day. Migration records weekday state as `needs_review` where it cannot be safely determined. Existing legacy reads/writes remain on the compatibility path. Before the first newly configured version can be published, an authorized school administrator must confirm all seven weekdays as working/non-working and select a timing set for each working day. After publication, working-day and period eligibility is enforced by the server. No automatic inference from missing entries.
2. **Timezone — persisted school-level IANA timezone.** Add a school-level timezone identifier. Backfill `Asia/Kolkata` only for tenants whose India location is confirmed by authoritative school records. Inventory every tenant first; unresolved or non-India tenants must be reported and explicitly resolved rather than silently assigned an India timezone. Never infer timezone from server location. Validate IANA identifiers. Academic-year `DATE` boundaries remain authoritative; effective dates and wall-clock timetable times are interpreted in the school's timezone. Audit/event timestamps remain UTC instants. An authorized school settings workflow may change the timezone, with an audited change and no silent rewriting of historical dates.
3. **Publication and replacement — immutable content plus append-only publication ledger.** A timetable version stores schedule content and scope, not mutable effective-date boundaries. Draft content can be edited; once published, the version content is immutable. A separate append-only publication record assigns a version to a scope from an inclusive school-local effective date and records the publication actor/time, reason and the publication it supersedes. The record is never edited or deleted. The resolver follows the explicit supersession lineage and selects the publication effective on the requested date; the prior publication remains resolvable for dates before the replacement's effective date. New publications cannot silently rewrite dates before their effective-from date. Any exceptional retroactive correction requires a separate privileged, explicitly audited correction operation and is not part of the initial rollout. Publish is serialized per school/year/scope (section for overrides), and the transaction rejects invalid, overlapping or branched lineage.
4. **One-off dates — separate later feature.** Closures, exceptional working days and special-day schedules are not encoded as weekly versions or fake weekday patterns. A later date-override feature will define school/section scope, date, override type, optional schedule, reason, audit trail and explicit precedence. It is excluded from the first weekly versioning rollout.

### Logical schema consequence

- `timetable_versions`: immutable-after-publication schedule definition, academic year, school/section scope, name, revision metadata and draft/published lifecycle. Remove `effective_from`/`effective_to` as authoritative version fields; effective assignment belongs to publication records.
- `timetable_publications`: append-only ledger with publication ID, school/year/scope, section where applicable, timetable version ID, inclusive `effective_from` school-local DATE, optional `supersedes_publication_id`, published actor/time, reason and integrity metadata. Scope and tenant ownership are enforced. A publication's effective interval is resolved from the ordered supersession lineage; old publication rows are never updated to close their range.
- `timetable_version_weekdays`: distinguish `needs_review`, `working` and `non_working` states for migrated legacy data. A fully configured new version must have an explicit state for all seven days. Working days map to a timing set; non-working days do not.
- `schools.timezone`: persisted IANA timezone; `Asia/Kolkata` backfill applies only to tenants confirmed as India-based by authoritative records.
- One-off date overrides remain out of the first migration.

### Resolver and publication invariants

- Resolve scope first: a published section override wins for that section/date; otherwise use the school-default publication. Never merge allocations between versions.
- Within each scope, resolve one unambiguous publication lineage for the requested academic-year date. A date before the first publication or a gap with no valid publication returns an explicit unconfigured result.
- Publication dates are inclusive school-local DATEs and must be within the owning academic year. Validate that the replacement date does not cause an unapproved retroactive rewrite.
- Published version content and publication ledger rows are immutable. Corrections/replacements append new draft/version and publication records; no destructive update of prior history.
- Serialize publish operations using a tenant/year/scope lock; enforce one valid successor chain and deterministic resolution under concurrent attempts.
- Preserve existing period/entry primary keys and substitution references during legacy backfill; preserve substitution snapshots unchanged.

### Implementation gate and sequence

Proceed in small reviewed batches: (1) finalize ERD/constraints and migration invariants; (2) implement additive schema and timezone/weekday review metadata; (3) implement deterministic legacy backfill and reconciliation; (4) implement publication ledger and resolver behind shadow-read comparison; (5) migrate consumers one by one; (6) add draft editor/publish UI only after backend invariants are proven. Do not combine destructive contract cleanup with expand/backfill. One-off date overrides are a later phase.

**Product/architecture decision is closed.** The next engineering task is the detailed schema/constraint and migration design review, not an immediate broad migration.

## 16. Detailed schema design handoff (2026-12-08)

The approved architecture is translated into table contracts, an ERD, composite tenant/scope FK strategy, immutable published content, append-only publication lineage, strict forward-only effective dates, resolver/publish transactions, conflict/lock rules and expand/backfill/reconciliation gates in [TIMETABLE-VERSIONING-SCHEMA-DESIGN.md](TIMETABLE-VERSIONING-SCHEMA-DESIGN.md).

The first rollout requires each successor publication date to be strictly later than the current chain tail. Same-day and retroactive corrections are excluded. The design also records five repository checks required before exact SQL: substitution FKs/snapshots, existing lock order, migration runner behavior, tenant timezone evidence and in-place period/entry FK feasibility.

**Status:** design artifact only; no application code, schema, migration, API or UI changed. Next: complete those read-only repository checks, then finalize exact DDL and migration tests.


## 17. Timezone inventory evidence update (2026-12-08)

The detailed schema audit in `TIMETABLE-VERSIONING-SCHEMA-DESIGN.md`, section 15, confirms that the current `schools` table and onboarding flow do not store country, address, region or timezone. The platform school list likewise exposes no authoritative geographic field. Therefore the previously stated conditional India backfill rule is not executable from current repository data: there is presently no verified source to identify which tenant rows qualify.

**Implementation sequencing update:** first introduce explicit IANA timezone capture for new schools and an authorized, audited resolution workflow for existing schools. Keep existing tenant timezone nullable/unresolved during the expand phase; do not bulk-fill `Asia/Kolkata` or enforce `NOT NULL` until a tenant-by-tenant reconciliation proves all rows configured. The Go `schooltime` constant and all SQL guards with hard-coded `Asia/Kolkata` must move together to school-aware date calculation before enabling tenant-local lifecycle behavior. A timezone change must preserve historical DATE values, substitution snapshots, publication dates and UTC audit instants.

This evidence does not change the approved version/publication architecture. It adds a concrete rollout blocker and prevents an unsafe default. No code or migration is authorized by this documentation update.

## 18. School timezone ownership and onboarding/API source audit (2026-12-08)

Read-only inspection of the current onboarding and Platform Admin surfaces confirms the following:

- `schools` is created by migration V1 with only `name`, `code`, `status`, and timestamps. It has no country, address, region, locale, or timezone evidence.
- New schools are created through `POST /platform/schools`. The route requires both `platform.schools.create` and `platform.school_admins.create`; the handler/service input currently accepts name, code, School Admin username, and initial password only.
- `SchoolOnboardingRepository.CreateSchoolWithAdmin` inserts the school, creates the first School Admin, assigns the system role, and writes `platform.school.created` in one transaction. A timezone supplied during onboarding should be validated and persisted in this same transaction, and the creation audit metadata should record the IANA timezone.
- The Platform Admin directory is `GET /platform/schools`, gated by `platform.schools.read`. Its query and frontend type currently expose only ID, name, code, status, and creation time; it does not expose timezone or resolution state.
- Permission `platform.schools.update` already exists in the RBAC catalogue (description: update platform-level school metadata), but the inspected API router has no school metadata update route. This is the natural permission boundary to use for an explicit existing-school timezone resolution/change workflow; do not repurpose `school.settings.update` or allow ordinary School Admin edits to silently change the system's date semantics.
- Platform audit infrastructure already exists under `GET /platform/audit-events`, and onboarding writes an atomic creation event. The existing-school timezone workflow must write an atomic, append-only audit event containing old timezone (including unresolved/null), new timezone, actor, school, and an explicit resolution/change reason. Require a confirmation step when changing an already-resolved timezone; never rewrite historical DATE values, snapshots, or UTC audit instants.

### Contract to carry into implementation

1. Require a valid IANA timezone for every newly onboarded school; reject blank, invalid, or non-canonical identifiers. Do not infer a timezone from server location, browser locale, or a guessed country.
2. Add a platform-scoped, permission-gated metadata update endpoint using `platform.schools.update` for existing-school resolution. Require a reason and audit the before/after values in the same transaction as the update. Keep unresolved legacy rows nullable until explicitly reconciled.
3. Extend the Platform Admin school directory with timezone and a clear configured/unresolved state so reconciliation is actionable. Keep this list page-bounded and avoid a per-school detail/API call pattern.
4. Preserve onboarding atomicity: school row, timezone, first admin, role assignment, and audit event either all commit or all roll back.
5. Do not enable school-local lifecycle behavior until every affected Go and SQL consumer has been migrated consistently. In particular, the existing V60/V63/V67/V72 hard-coded IST guards remain an implementation blocker; a timezone column alone is not sufficient.

**Status:** API/data ownership contract clarified by source audit only. No application code, migration, route, or UI was changed in this section. Next implementation gate: review platform school metadata mutation/audit conventions and design the additive migration plus service/handler tests before coding.

## 19. Platform school metadata and audit visibility follow-up (2026-12-08)

A second read-only pass inspected the existing Platform Admin permission-delegation and audit implementations, plus the Platform Admin page.

### Reusable implementation conventions

- Platform metadata mutation should follow the transaction pattern used by `RoleRepository.GrantSchoolPermissionDelegation`: validate inputs, begin transaction, verify an active Platform Admin and the exact platform permission inside the repository, mutate the target row, insert the audit event, then commit. The route middleware should also require `platform.schools.update`; retain repository-level authorization as defense in depth.
- `audit_events` is append-only (mutation/truncate guards are installed in V4). Store the timezone resolution reason and before/after values in `metadata`; do not add mutable audit columns or update prior events.
- The existing Platform Audit repository deliberately returns a compact event shape and filters to `platform.%` actions by Platform Admin actors. It currently omits `audit_events.metadata` from both its SQL projection and JSON response. Therefore, simply writing a reason into metadata will make it auditable in storage but invisible in the current Platform Admin Audit History UI.
- The Platform Admin UI already has permission-driven tabs, shared modal/confirmation components, toast feedback, and a school directory query used by the permission-delegation tab. School onboarding is a dedicated tab/modal flow. Extend these existing surfaces rather than creating a parallel settings page.

### API and UI implications

1. Add a dedicated endpoint such as `PATCH /platform/schools/:schoolID/metadata/timezone`, guarded by `platform.schools.update`. Keep this endpoint narrowly scoped to timezone resolution/change rather than a generic unrestricted school patch.
2. Require `timezone` and `reason`. For an already configured school, require an explicit confirmation token/boolean in the request and show old → new timezone in the confirmation dialog. Reject no-op updates or define them as a no-op without creating misleading audit entries.
3. Validate the timezone against the server's IANA timezone database (Go `time.LoadLocation` and/or PostgreSQL `pg_timezone_names`); do not infer from IP, browser locale, server timezone, or school code. The accepted identifier and canonicalization/alias policy must be documented and tested consistently in Go and PostgreSQL.
4. Extend the school directory response with nullable timezone and a derived configured/unresolved state. The directory is currently loaded for permission delegations; do not make that existing consumer require the new permission. If a user can read schools but cannot update them, the UI must remain read-only.
5. Expose a safe, structured audit metadata projection for timezone events (at minimum old timezone, new timezone, reason) in Platform Audit History. Avoid exposing arbitrary metadata for every platform event without a deliberate data-classification review. Keep pagination at the existing 50-row UI default.
6. Add tests for unauthorized actor, missing/inactive school, invalid timezone, blank/oversized reason, unresolved → resolved, confirmed resolved → changed, missing confirmation, same-timezone no-op, transaction rollback when audit insert fails, and audit metadata visibility. Add onboarding tests that prove timezone + school + first admin + role + audit are atomic.

**Newly identified gap:** the current Platform Audit UI cannot display the reason for a timezone change unless the audit response is extended with a narrowly allowlisted metadata projection. This is a required part of the feature, not optional polish.

**Status:** still source/design audit only. No migration, endpoint, frontend code, or tests were changed in this section.


## 19. Canonical resource identity refinement (2026-12-15)

The detailed design now specifies the resource identity needed for conflicts across version-owned timing sets:

- Lock key: `school_id + resource_kind + canonical_resource_id + ISO_weekday` for teacher, section and normalized room resources.
- Exclude academic year, version, timing-set, period and interval boundaries from the resource key. Different IDs and overlapping intervals must still contend; omitting academic year also covers overlapping academic-year dates.
- Acquire a complete old+new resource set in deterministic tuple order. Include original and substitute teachers for substitution; all affected linked-entry resources for timing changes and assignment-end/replacement; each weekday in leave ranges; and all candidate/currently-resolved resources for publication.
- Use half-open interval overlap `existing.starts_at < candidate.ends_at AND existing.ends_at > candidate.starts_at` for teacher, section and normalized room checks. Same-section same-subject multi-teacher allocations remain allowed when their intervals do not overlap.
- Publication lineage has a separate exact-scope chain key `school + academic_year + scope_type + section`; cross-scope conflict serialization comes from shared teacher/section/room resources.

This closes the **resource identity** design question only. It does not authorize replacing the existing V61/V63 locks yet: assignment-first, entry-first, period-set-first and leave-row prefixes must be reconciled with forced two-order PostgreSQL tests before a global acquisition order or migration sequence is approved. See [Timetable Versioning Schema Design](TIMETABLE-VERSIONING-SCHEMA-DESIGN.md), section 30.
