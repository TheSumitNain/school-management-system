# Timetable Versioning — Detailed Schema and Migration Design

**Status:** V116 additive schema foundation and V117 published-content/mutex guards are implemented and backend-validated; version CRUD, publication resolution, legacy backfill and interval enforcement remain pending  
**Prepared:** 2026-12-08

## 1. Scope

This design translates the approved architecture into relational contracts and transaction rules. It does not add migrations or change runtime behavior.

In scope: immutable weekly schedule versions; school-default and complete section-override scopes; version-owned timing sets; explicit seven-day configuration; append-only publication lineage; persisted school IANA timezone; preservation of legacy period/entry IDs and substitution history.

Deferred: one-off date overrides, retroactive corrections, attendance rewrites, automatic schedule generation, destructive legacy cleanup.

## 2. Entity relationship

```mermaid
erDiagram
 SCHOOLS ||--o{ ACADEMIC_YEARS : owns
 SCHOOLS ||--o{ TIMETABLE_VERSIONS : owns
 ACADEMIC_YEARS ||--o{ TIMETABLE_VERSIONS : scopes
 SECTIONS o|--o{ TIMETABLE_VERSIONS : override_scope
 TIMETABLE_VERSIONS ||--o{ TIMETABLE_TIMING_SETS : contains
 TIMETABLE_VERSIONS ||--|{ TIMETABLE_VERSION_WEEKDAYS : defines
 TIMETABLE_TIMING_SETS ||--o{ TIMETABLE_PERIODS : contains
 TIMETABLE_VERSIONS ||--o{ TIMETABLE_ENTRIES : contains
 TIMETABLE_PERIODS ||--o{ TIMETABLE_ENTRIES : slot
 TIMETABLE_VERSIONS ||--o{ TIMETABLE_PUBLICATIONS : published_as
 TIMETABLE_PUBLICATIONS o|--o| TIMETABLE_PUBLICATIONS : supersedes
 TIMETABLE_ENTRIES ||--o{ STAFF_SUBSTITUTIONS : historical_reference
 TIMETABLE_PERIODS ||--o{ STAFF_SUBSTITUTIONS : historical_reference
```

## 3. Proposed table contracts

### `schools`
- Add `timezone VARCHAR(64) NOT NULL`, containing a validated IANA identifier.
- Backfill India-based tenants explicitly to `Asia/Kolkata`. First inventory tenant geography; unresolved/non-India tenants must be reported and resolved rather than silently assigned this value.
- Timezone changes require authorized settings permission and audit. Never rewrite DATE values, published content, substitution snapshots or UTC audit instants.

### `timetable_versions`
- Identity, `school_id`, `academic_year_id`, `scope_type` (`school_default` / `section_override`), nullable `section_id`, name, positive `revision_number`, `status` (`draft` / `published`), creator/updater IDs and timestamps.
- Composite FK `(academic_year_id, school_id)` → academic year; section override FK `(section_id, school_id, academic_year_id)` → section.
- Scope check: default iff section is NULL; override iff section is non-NULL.
- Unique scope/revision identity using a normalized scope key (or expression index with `COALESCE(section_id, 0)`).
- Stable composite unique key including ID, school, year and scope for publication FK validation.
- No authoritative effective dates on this table. Draft is editable; once published, all content and scope identity are immutable. Corrections clone into a new draft/revision.

### `timetable_timing_sets`
- Identity, school/year/version ownership, name, optional description/order and audit fields.
- Composite FK to owning version; unique normalized name within a version; composite unique key for same-version weekday/period references.
- Timing sets are not shared between versions. Cloning a version copies timing-set definitions and periods.

### `timetable_version_weekdays`
- One row per version/day; day number follows current API convention 1–7.
- `day_state`: `needs_review`, `working`, `non_working`; nullable `timing_set_id`.
- PK `(timetable_version_id, day_of_week)`; composite FK ensures timing set belongs to the same version.
- Working requires timing set. Non-working and needs_review require NULL timing set.
- Publish guard requires exactly seven rows, no needs_review states, and at least one teaching period for every working day.
- Empty legacy weekdays remain needs_review; absence of entries never implies a holiday. Legacy rows remain compatibility-only until an admin confirms all seven states.

### Existing `timetable_periods` — evolve in place if constraints permit
- Add nullable `timing_set_id` during expand; backfill without changing period IDs; make required only after reconciliation.
- Period number becomes unique within timing set, not across the entire year.
- Composite FK enforces school/year/version ownership through timing set.
- Keep positive number, non-empty name and `ends_at > starts_at`; reject overlap only within the same timing set using a timing-set-scoped transaction lock.
- Break periods remain explicit and cannot receive allocations.
- Replace the old year-wide overlap guard only during the reviewed switch stage, never during expand.

### Existing `timetable_entries` — evolve in place if constraints permit
- Add nullable `timetable_version_id` during expand, then require after backfill.
- Preserve entry IDs, assignment/section/subject/teacher/room/actor/timestamp data and period FK identity.
- Entry weekday must be working; its period must belong to the timing set mapped to that weekday; break periods are invalid.
- Retain tenant-safe assignment and ownership FKs.
- Change slot uniqueness only after consumers are migrated. Teacher/section/room conflicts compare actual half-open time intervals `[starts_at, ends_at)` across timing sets, not period IDs alone.

### `timetable_publications` — append-only ledger
- Identity, school/year, scope type, nullable section, version ID, inclusive school-local `effective_from DATE`, nullable `supersedes_publication_id`, publishing actor, UTC `published_at`, non-empty reason and optional integrity/request metadata.
- Composite FKs enforce tenant/year/section/version/scope consistency.
- Root publication has no predecessor; exactly one root per scope. A predecessor has at most one direct successor (unique partial index on non-NULL predecessor). At most one publication per scope/effective date.
- Root uniqueness with nullable section needs a normalized scope key or separate partial indexes; ordinary UNIQUE with NULL is insufficient.
- Rows are insert-only: DB trigger rejects UPDATE and DELETE.
- Successor effective date must be strictly later than predecessor. First rollout is forward-only; no same-day or retroactive insertion into an existing chain.
- Publish transaction locks exact school/year/scope, reads chain tail, validates complete version and inserts one successor. Concurrent publishes serialize; one conflicting attempt receives a domain conflict.
- A publication applies from its effective date until the next successor date (exclusive). Resolve latest chain publication with `effective_from <= requested_date`. Section override chain is resolved independently and wins when effective; otherwise fall back to school default. Never merge allocations.

### `staff_substitutions`
- Preserve existing period/entry FKs and all immutable snapshots. New substitutions reference the entry resolved for the substitution date. Historical reporting continues to use stored snapshots.

## 4. Publish and resolver transactions

Publish order:
1. Verify actor, school scope and publish permission.
2. Acquire deterministic school/year/scope lock.
3. Lock draft version; verify draft/unpublished.
4. Validate seven weekday states, timing sets, periods, allocations, assignments and actual interval conflicts.
5. Read scope chain tail; require effective date within academic year and strictly later than tail.
6. Insert publication with predecessor = tail (NULL only for root).
7. Mark version published and freeze version-owned rows in the same transaction.
8. Commit and return publication identity.

Resolver input is school, academic year, section and DATE. Validate ownership/date; resolve exact section override first; otherwise default; return explicit unconfigured if neither applies. Never cross year/section or combine versions. DATE/TIME are interpreted in persisted school timezone; audit instants remain UTC.

## 5. Conflict and lock rules

- Period overlap: same timing set only.
- Allocation conflicts: actual interval intersection for the date-resolved timetable.
- Reject teacher, section or normalized-room overlapping allocations; reject break/non-working-day allocations.
- Revalidate on write and publish; UI preview is not authority.
- Proposed publication path: publication scope → version → timing sets ordered by ID → affected legacy timetable-entry rows ordered by ID → compatible substitution resource locks → remaining period/entry mutations. This remains provisional because assignment-end begins with an assignment-row lock, while substitution creation begins with an entry-row lock. Do not acquire a resource lock and then wait for an entry row. For cross-timing-set conflicts, the resource key and validation predicate must represent actual overlapping time intervals, not just `period_id`.

## 6. Expand/backfill/reconcile

A. Expand: add timezone/version/timing/publication tables; nullable period/entry references and indexes. Keep old constraints, triggers, APIs and reads/writes operational.

B. Inventory/timezone: list every tenant and evidence for timezone. Backfill only confirmed India tenants to Asia/Kolkata; unresolved rows block NOT NULL. Validate against IANA tzdb.

C. Legacy backfill: one bounded, retry-safe transaction per school/year; create compatibility-only legacy version and timing set; preserve period/entry IDs; attach mappings; mark only proven weekday state, leave ambiguous days needs_review; do not create a synthetic publication while weekdays remain unresolved; never touch substitutions/snapshots.

D. Reconciliation: verify exact row counts/IDs/business fields, period/entry ownership, assignments, substitution FKs/snapshots, workload parity, tenant isolation and retry idempotence. Abort on any mismatch.

E. Shadow/switch: compare old reads and new resolver for timetable, workload, substitution candidate selection and assignment dependency preview. Report unresolved legacy weekdays separately. Switch reads only after parity; enable draft/publish writes independently behind flags; retain legacy adapters and rollback window.

F. Contract: separate reviewed release only. Make references required or replace old indexes/guards only after all consumers migrated. Never drop IDs still referenced by substitutions.

## 7. Index and query expectations

Validate with EXPLAIN on representative data:
- versions: school/year/scope/section/status.
- publications: school/year/scope/section/effective_from DESC; unique scope/effective date; unique non-null predecessor; root uniqueness.
- weekdays: version/day PK.
- timing sets: version/order/ID.
- periods: timing_set/period_number.
- entries: version/day/period plus teacher/day and section/day access paths.

Read selected version metadata, its seven weekdays and timing sets, then only requested periods/allocations. Avoid N+1 and all-version loads. Debounce/paginate server-backed search.

## 8. Five repository checks before exact DDL

1. Inspect exact substitution FK/snapshot columns and every query/report joining period IDs.
2. Inspect assignment-end/replacement and substitution lock order; reconcile with publication/resource lock order.
3. Verify migration runner transaction/timeout/rollback behavior and supported PostgreSQL features.
4. Inventory all tenant geography/timezone evidence before non-null backfill.
5. Prove in-place period/entry evolution can enforce composite ownership constraints without weakening existing FKs; otherwise design explicit ID mapping.

Then finalize exact SQL, migration up/down behavior, retry-safe backfill and PostgreSQL integration tests. No migration should be authored before these checks are documented.

## 9. Preliminary source-audit findings (2026-12-08)

The first read-only source pass confirms several important constraints:

### Substitution identity and snapshots

V60 `staff_substitutions` stores both `timetable_entry_id` and `period_id`, plus `academic_year_id`, cover date, teacher identities and snapshots for class, section, subject, both staff names, period number/name/start/end and room. It uses restrictive FKs to the recurring timetable entry, period, academic year and staff records. Its history guard rejects deletion and freezes identity/reason/snapshot fields; only active → cancelled is allowed. The repository list query reads the snapshot columns directly rather than rebuilding historical labels/times from current timetable joins.

**Consequence:** retain both existing FKs and all snapshot fields unchanged. New-version entries may have new IDs, but old substitution rows must never be repointed. Do not add a direct version FK to historical substitutions unless a separate compatibility design proves it is needed.

### Existing lock order — important correction

V60's substitution validator locks the recurring timetable-entry row first (`SELECT ... FOR UPDATE`), then validates the date/weekday and eligibility, locks staff/user/assignment rows, snapshots the current timetable values, and acquires the teacher/day/period advisory key. V61 adds a separate `BEFORE INSERT OR UPDATE` trigger named `trg_lock_v61_staff_substitution_slot`. PostgreSQL fires same-kind triggers alphabetically by name, so this V61 trigger runs before V60's `trg_validate_v60_staff_substitution`: it locks the referenced entry row, then acquires the same substitute-teacher/weekday/period advisory key before V60 performs its eligibility checks. V60 later reacquires that transaction-level advisory lock in the same transaction. V62 additionally locks the canonical `auth_principals` row to validate active staff-principal status.

V63 replaces the recurring-entry history guard. `DELETE` remains blocked whenever any substitution history references the entry. `UPDATE` is blocked only when a linked substitution is `active` and its cover date is on/after the current IST date. The same current/future-active predicate is used when checking whether a teacher can be reused in a weekly slot; past active coverage no longer blocks future recurring edits/reuse. The immutable substitution snapshots and restrictive entry/period FKs are not changed.

**Consequence:** for operations touching a legacy recurring entry, retain the entry-row-before-substitution-advisory-lock prefix. The global order is still not approved: assignment-end starts by locking the assignment row and then locks linked entries in ascending ID order, while substitution creation starts with the entry row. Forced-concurrency tests must establish whether these paths can deadlock and define bounded retry/conflict behavior. Never acquire a resource advisory lock and then wait for an entry row. The existing V61 resource key includes `period_id`; V63's conflict predicate also compares `period_id`. That is insufficient once separate timing sets can have distinct period IDs whose clock intervals overlap. Before versioned schedules can publish, replace/extend the legacy guard with a canonical interval-based resource key and overlap predicate across timing sets.

### Timezone migration implications

The current V60/V63 substitution guards and other V60 lifecycle guards contain hard-coded `Asia/Kolkata` date calculations; V67 changes one login-disable guard from session `CURRENT_DATE` to a hard-coded IST date, not to a tenant-specific timezone. The new `schools.timezone` setting must become authoritative for every school-local date comparison. Inventory and migrate all substitution, assignment, staff-profile and principal/login lifecycle guards together in a separately reviewed consumer migration. First prove every existing tenant's timezone; do not change historical substitution eligibility/cancellation semantics as a side effect of adding the column.

### Migration runner

`backend/cmd/migrate/main.go` uses `golang-migrate` and invokes `m.Up()` with the Postgres driver. The wrapper does not itself open an explicit transaction around the full migration chain. The exact transaction behavior of the selected golang-migrate Postgres driver/version must be verified before relying on multi-statement atomicity; each migration must be designed to fail safely and document whether it is transactional.

### Still open

- Prove assignment-end/replacement and substitution creation cannot deadlock under forced concurrency; exact code paths have been inspected, but no concurrency test has yet established the global order.
- Tenant geography inventory remains unverified; `Asia/Kolkata` cannot be backfilled to every tenant until confirmed.
- Confirm composite FKs can preserve existing entry/period identities while retaining both substitution references.
- Design the versioned replacement for V61/V63's `period_id`-based advisory key and predicate so overlapping clock intervals across timing sets cannot double-book a teacher.

**No schema or application code changed during this audit.** Lock-order and cross-timing-set conflict semantics remain implementation gates.

## 10. Deeper source audit — assignment transactions and migration semantics (2026-12-08)

### V26/V60 database lock facts confirmed from SQL

- V26 period-overlap trigger acquires a transaction advisory lock keyed by `school_id:academic_year_id`, then checks all periods in that school/year. This is a year-wide lock and validation, not a timing-set lock.
- V61 adds `trg_lock_v61_staff_substitution_slot`, which sorts before V60's `trg_validate_v60_staff_substitution` trigger. It locks the recurring entry row, then acquires the shared `school:substitute_teacher:weekday:period` advisory key. V60 validation then locks original staff, substitute staff + user and the substitute's matching teacher-subject assignment, snapshots entry/period data, and reacquires the same transaction advisory key. V62's later-named trigger locks the canonical `auth_principals` row to validate active staff-principal status.
- V60 recurring-entry trigger runs on INSERT/UPDATE/DELETE. For UPDATE/DELETE it rejects any row with substitution history; for INSERT/UPDATE it takes the teacher/weekday/period advisory lock and checks active substitution coverage. V63 replaces this guard: DELETE remains blocked for any history, while UPDATE and weekly-slot reuse are blocked only by active covers with `cover_date >=` the current hard-coded IST date. The reuse predicate still compares `period_id` equality.
- V71/V72 also protect approved leave against dated substitute coverage. V72 replaces V71's single principal advisory lock with a stable ordered set of the staff member's school period/day slot locks across the leave date range, then checks for active future/current cover. The V72 substitution-side leave validation remains part of the substitution trigger chain. A versioned timing-set model must evolve this leave guard together with the substitution lock key; changing only V61/V63 would leave a race or miss cross-timing-set interval overlaps.
- V60 substitution history trigger is append-only: identity, reason, snapshots, actor and creation timestamp cannot change; only active → cancelled is allowed. Both `timetable_entry_id` and `period_id` are restrictive FKs. Historical list reads use snapshot columns.

### Assignment transaction facts confirmed in current branch

- `EndTeacherSubjectAssignmentWithResolutions` starts a transaction, locks the assignment row `FOR UPDATE`, then locks every linked timetable entry in ascending ID order `FOR UPDATE`. It compares the complete live dependency set against the submitted preview, then removes or updates each entry; entry triggers execute within that same transaction. It finally sets the assignment end date and writes audit events.
- The replacement teacher assignment row is selected `FOR UPDATE` before the timetable entry is updated. The assignment-end workflow is atomic with its audit events.
- `ReplaceClassInchargeAssignment` locks the previous class-in-charge row `FOR UPDATE`, then closes it and inserts the successor in one transaction. This workflow does not directly rewrite timetable entries.
- Legacy direct revoke/end methods update assignment rows and rely on database guards; the resolution-aware method is the path that explicitly locks linked timetable entries and applies timetable changes.

### Lock-order implication — do not freeze a single global order yet

The current source shows multiple lock families: assignment row, recurring entry rows (ascending ID), staff/user/assignment eligibility rows, canonical principal row, school/year period-overlap advisory key, and teacher/day/period advisory key. V61's trigger order is now source-confirmed: its `trg_lock_v61_staff_substitution_slot` runs before V60 validation by alphabetical trigger name, locks the recurring entry row and then the shared substitute-slot advisory key; V60 validation subsequently performs eligibility row locks and reacquires the same transaction advisory key. V63's exact predicate is also confirmed: deletion remains blocked for any history; recurring-entry update and substitute weekly-slot reuse are blocked only by active covers dated today or later in hard-coded IST. Assignment-end still locks the assignment row before linked entries, so the assignment-first versus entry-first concurrency interaction must be proven with forced tests.

Existing relevant integration coverage already present in the branch:
- `TestStaffSubstitutionV61SerializesConcurrentSubstituteSlotAssignmentsPostgresIntegration`: two simultaneous covers for the same substitute/weekday/period, exactly one wins.
- `TestStaffLeaveApprovalAndSubstitutionAssignmentShareSlotLockPostgresIntegration`: approved leave versus substitution creation share slot locks, exactly one commits.
- `TestStaffSubstitutionV61SerializesSlotValidationPostgresIntegration`: asserts the V61 trigger locks the timetable entry before the advisory key.

These tests do not establish assignment-end versus substitution deadlock freedom, nor do they cover versioned interval overlap across distinct timing-set period IDs. Required additional concurrency tests before final lock-order approval:
1. Substitute creation vs teacher assignment end with timetable replacement (force both lock prefixes; bounded lock timeout; no partial commit).
2. Substitute creation vs timetable entry removal.
3. Substitute creation vs timetable entry teacher/period update.
4. Two simultaneous publications/replacements for the same scope.
5. Publication vs substitution creation on an entry in the affected version.
6. Period edits in two timing sets in the same academic year (prove no false serialization and no missed interval overlap).
7. Approved leave spanning multiple weekdays vs substitution creation on each covered day under the new interval-aware slot locks.

Use bounded statement/lock timeouts in tests and assert one transaction succeeds or returns a documented conflict; neither may hang or partially commit.

### Migration runner transaction semantics confirmed

- The backend pins `github.com/golang-migrate/migrate/v4 v4.20.1`; the migration URL sets only `sslmode`, not `x-multi-statement` or a transaction toggle. The wrapper calls `m.Up()`.
- The v4.20.1 PostgreSQL driver sends the migration file as one query by default. PostgreSQL executes a multi-statement simple-query string in an implicit transaction unless the migration itself explicitly commits/rolls back or uses statements that cannot run in a transaction. Therefore a normal multi-statement migration file is atomic as one migration under this configured path; the entire migration chain is not one transaction.
- Do not add explicit `BEGIN/COMMIT` casually. Review any `CREATE INDEX CONCURRENTLY` or other non-transactional operation as a separate migration file/operational step. Verify exact behavior against the pinned driver in a disposable PostgreSQL integration test before depending on it for a critical migration.

References: golang-migrate v4.20.1 PostgreSQL driver documentation and migration transaction discussion:
- https://pkg.go.dev/github.com/golang-migrate/migrate/v4/database/postgres
- https://github.com/golang-migrate/migrate/issues/581
- https://github.com/golang-migrate/migrate/issues/641

### Tenant timezone inventory — hard blocker remains

The current `schools` schema has no timezone column and no reliable country/region attribute. Existing code contains hard-coded Asia/Kolkata date calculations, but that is evidence of current product assumptions, not proof that every tenant is physically in India. Do not infer tenant geography from usernames, school names or locale. Before timezone backfill, prepare an explicit per-school timezone inventory from an authoritative operator-provided mapping. Existing schools can be proposed as `Asia/Kolkata` only after the operator confirms that mapping; unresolved tenants must remain unresolved and block the NOT NULL contract.

**Current status:** V61/V63 and V71/V72 SQL plus existing concurrency tests are source-confirmed. The main remaining gates are forced concurrency tests for assignment-first versus entry-first transactions, interval-based locking/conflict checks across timing sets (including leave approval), per-tenant timezone inventory, and composite-FK feasibility. No migration or runtime change has been made.


## 11. V61/V63 source-confirmed compatibility details (2026-12-08)

### V61 — substitution slot serialization

- Exact migration: `000061_serialize_staff_substitution_slot_writes.up.sql`.
- Adds `trg_lock_v61_staff_substitution_slot` on substitution INSERT and selected identity updates.
- The trigger reads the referenced recurring entry `FOR UPDATE`, obtains its weekday and period ID, then takes the advisory key `school:substitute_teacher:weekday:period`.
- Trigger names determine execution order for same-kind PostgreSQL triggers. `trg_lock_v61...` sorts before `trg_validate_v60...`; therefore the entry row and advisory key are acquired before V60's staff/user/assignment eligibility locks. V60 validation later takes the same transaction-level advisory key again. V62's `trg_validate_v62_substitute_principal` runs after V60 and locks the canonical `auth_principals` row.
- The migration does not change substitution snapshots or FKs. V61's down migration removes only its trigger and function.

### V63 — completed substitution history

- Exact migration: `000063_allow_timetable_edits_after_completed_substitutions.up.sql`.
- Timetable-entry DELETE remains prohibited if any substitution history references the entry.
- Timetable-entry UPDATE is prohibited only if a linked substitution is active and `cover_date >= (CURRENT_TIMESTAMP AT TIME ZONE 'Asia/Kolkata')::date`.
- The teacher weekly-slot reuse check likewise considers only active substitutions on/after the current IST date and still matches by period ID.
- Past active and cancelled substitutions remain immutable history; stored snapshots continue to supply historical display/export values.
- V63 down restores the stricter V60 rule where any active substitution blocks timetable-entry UPDATE.

### Consequences for versioned timing sets

The existing V61/V63 resource identity is period-ID-based. With version-owned timing sets, two periods in different timing sets may have different IDs but overlapping clock intervals. Reusing the legacy lock key and equality predicate would miss that conflict. The versioned write path must lock a canonical resource key derived from school, teacher, weekday and the normalized time interval (or a rigorously equivalent slot identity), then check half-open interval overlap across all applicable timing sets. Preserve the legacy path until the new resolver and conflict guard are active; do not weaken the current trigger during expand/backfill.

### V71/V72 — approved leave versus substitute coverage

- V71 initially serialized leave approval and substitution assignment through a per-principal advisory key.
- V72 replaces the leave-approval guard with deterministic acquisition of every relevant `(school, staff, weekday, period_id)` advisory slot across the leave date range before checking active substitution coverage. The substitution trigger chain validates approved leave after its V61/V60/V62 checks.
- Existing `TestStaffLeaveApprovalAndSubstitutionAssignmentShareSlotLockPostgresIntegration` forces both operations to wait on the real slot key and asserts exactly one succeeds. Keep this invariant when moving to versioned timing sets.
- The V72 lock set currently expands across every school period and leave weekday. With timing sets, it must instead resolve the date-effective timetable and lock all intervals that could overlap the staff member's availability; do not keep using year-wide period IDs as the resource identity.

### Tenant-local date consumers

V63, V60 staff/assignment/principal lifecycle guards, V71/V72 leave checks and V67's login guard use hard-coded IST dates or slot expansion independent of a persisted school timezone. V67 only replaces session `CURRENT_DATE` with `Asia/Kolkata`; it does not provide per-school timezone behavior. The timezone migration must inventory and update all these consumers consistently after the authoritative school timezone mapping is confirmed.

**No application code, schema or migration was changed in this source-audit batch.**


## 12. V71/V72 leave-slot concurrency compatibility (2026-12-08)

- Exact migrations: `000071_guard_substitute_leave_overlap.up.sql` and `000072_serialize_leave_and_substitution_slot_locks.up.sql`.
- V71 initially serialized leave approval against substitution assignment with a per-principal advisory key.
- V72 replaces the leave-approval guard: for an approval/date/staff change it expands every calendar day in the leave range, crosses the school period catalogue, sorts by weekday and period ID, and takes the same teacher/day/period advisory keys used by substitution/timetable writes before checking current/future active covers.
- The substitution-side V71 trigger rejects a cover if the substitute has approved leave on that date. V61/V60/V62 trigger ordering and shared slot locks provide the write-side serialization.
- Existing tests: `TestStaffLeaveApprovalAndSubstitutionAssignmentShareSlotLockPostgresIntegration` proves a concurrent approval and cover cannot both commit; `TestStaffSubstitutionV61SerializesConcurrentSubstituteSlotAssignmentsPostgresIntegration` proves two same-slot covers cannot both win; `TestStaffSubstitutionV61SerializesSlotValidationPostgresIntegration` checks entry-row-before-slot-lock ordering.
- **Versioned-model consequence:** V72's lock expansion over all school periods and V61/V63's period-ID equality are not sufficient once a date resolves to a weekday-specific timing set or two timing sets contain overlapping intervals. Replace the resource identity and leave-range lock expansion with date-resolved, interval-aware slot locks. The leave check, substitution check, recurring timetable write guard and publication validation must share one conflict definition.
- **Uncovered test gate:** current integration coverage does not prove teacher-assignment end/replacement versus substitution creation is deadlock-free. Add a deterministic forced-interleaving test with bounded lock timeout, assert documented conflict/success outcomes, and verify assignment, timetable entry, substitution and audit rows are all-or-nothing.

**No runtime/schema/migration change was made in this audit.**


### Assignment-end/substitution concurrency test — passed once (2026-12-08)

- Added a PostgreSQL integration test that forces assignment-end to hold the assignment and linked timetable-entry rows while it waits on the replacement teacher's real V60/V63 slot advisory lock.
- The test then starts substitution creation for the same recurring entry and waits until V61 is blocked on that entry row. After the advisory barrier is released, assignment-end commits the replacement; substitution must reject the stale original-teacher identity.
- The test asserts the final timetable teacher/assignment, no substitution history row, and atomic assignment-end plus entry-replacement audit events.
- The fixture explicitly grants the School Admin role using the existing Platform Admin lifecycle test helper; it uses the dedicated integration database guard.
- **Validation:** passed once locally against PostgreSQL using the dedicated `school_management_test` database (0.69s). Repeat runs are still required for stability. This does not prove global deadlock freedom or cover unrelated-entry and multi-entry interleavings.


### Replacement-assignment eligibility serialization test added — execution pending (2026-12-08)

- Added a forced PostgreSQL interleaving where assignment-end queues first on the replacement teacher-assignment row after locking two linked recurring entries.
- A substitution on a separate weekday/entry then queues on the same eligibility row. Releasing the barrier must serialize both writes: assignment-end replaces both entries and commits; substitution then validates against the still-active replacement assignment and commits.
- Assertions cover both recurring-entry replacements, unchanged original identity of the separately covered entry, one active substitution, and assignment/entry/substitution audit atomicity.
- **First execution:** exposed a PostgreSQL deadlock (SQLSTATE 40P01) caused by substitution validation holding an exclusive lock on the substitute's `users` row while waiting for the replacement assignment; assignment-end held that assignment and needed the FK `KEY SHARE` lock on `users` to update the recurring teacher. Migration `000092_fix_substitution_eligibility_lock_order` changes the staff/user eligibility locks to `FOR SHARE`, retaining serialization against status changes while allowing FK `KEY SHARE`. **Validation pending:** apply migrations and rerun this test plus the linked-entry regression repeatedly. This targeted scenario does not establish global deadlock freedom.

### Assignment-end dependency on future substitution coverage

Migration 000093_guard_assignment_future_substitutions adds the reverse dependency guard missing from the earlier substitution effective-date check. A teacher-subject assignment cannot be ended before an active cover date that relies on that teacher as substitute, nor revoked while current/future active covers remain. The substitution validator and assignment-end operation serialize on the matching assignment row; V88 validates the cover if assignment-end wins, and V93 validates existing active covers if substitution wins.

Regression test `TestTeacherAssignmentEndRejectsFutureSubstitutionOnEndingTeacherPostgresIntegration` covers substitution-first ordering. PostgreSQL execution is pending. This legacy guard must be carried into the eventual shared date-resolved interval contract rather than treated as the final versioned lock model.

## 13. Verification update — legacy assignment/substitution concurrency (2026-12-08)

The assignment/substitution concurrency work documented in the companion lock audit has now been executed against the dedicated PostgreSQL integration database after applying migrations V92 and V93.

The restored integration tests passed **5/5 each (15/15 total executions)**:

- Linked-entry assignment end vs substitution creation.
- Assignment-end replacement vs substitution eligibility on the replacement assignment.
- Future active substitution vs ending/revoking its supporting teacher assignment (substitution-first interleaving).

This closes the earlier execution-pending statements in Sections 10–12 for these three specific scenarios. In particular, the V92 lock-mode correction has passed the previously deadlocking replacement-eligibility interleaving, and V93 has passed the substitution-first future-cover dependency interleaving.

This result is deliberately narrow. It does not prove a global lock order, does not prove all recurring-entry mutations are safe against substitution writes, and does not validate the proposed versioned publication model. The legacy paths still use period-ID slot identity and hard-coded `Asia/Kolkata` date calculations.

### Updated implementation gates

1. **Legacy mutation matrix:** forced tests are still required for substitution vs timetable-entry removal, substitution vs teacher/period update, and overlapping concurrent assignment-end/replacement dependency sets.
2. **Version publication:** no versioned publication implementation or DDL has been established by this audit. Publication concurrency, publication vs substitution, and version clone/freeze behavior remain design-only.
3. **Interval conflict contract:** period-ID equality is insufficient when different timing sets can contain overlapping clock intervals. Define one date-resolved half-open interval predicate and a compatible deterministic lock identity shared by recurring entries, substitutions, approved leave, assignment replacement and publication. Prove both no missed conflicts and bounded contention before switching writers.
4. **Tenant timezone:** the repository currently has no verified per-school timezone inventory. Do not backfill every tenant to `Asia/Kolkata` or make a timezone column NOT NULL until an authoritative school-to-IANA-timezone mapping is supplied and unresolved tenants are handled explicitly.
5. **Schema compatibility:** composite FK feasibility, legacy ID preservation, substitution snapshot/history compatibility and expand/backfill/switch/contract rollback behavior remain to be verified before migration authoring.

**Current decision:** continue read-only source/design verification. Do not author versioning DDL or weaken V61/V63/V72 legacy guards until the interval-aware replacement is implemented and tested across every writer. The three legacy concurrency scenarios are verified; the overall versioned timetable remains a design-stage effort.


## 9. Publication concurrency and historical-substitution test gates

The publication ledger and resolver are design-only. Do not implement publication writes until these forced PostgreSQL interleavings have deterministic lock identities, explicit expected outcomes, and persisted-state assertions.

### Shared serialization contract required

- A publication and every date-resolved substitution write that could observe or be affected by that publication must serialize on a compatible school/year/scope/date identity. Section overrides must be resolved before falling back to the school default; the lock protocol must cover both the selected scope and any default scope whose fallback decision can change.
- Lock keys must be acquired in a stable global order when more than one scope/resource is involved. A writer must not hold a resource lock and then wait for an entry row if another writer can hold that entry row while waiting for the same resource.
- Publication must validate the current chain tail after acquiring its scope lock, then append exactly one successor. A unique constraint is a final integrity guard, not the concurrency protocol.
- The effective date must not silently reinterpret already-created substitution history. Before publishing, validate whether any existing current/future substitution in the affected scope/date range would resolve to a different recurring entry/version. Either reject the publication with a domain conflict or require an explicit, separately audited migration/resolution workflow. Do not rewrite historical substitution snapshots or silently repoint their entry/period foreign keys.
- A publication's date must be strictly later than its predecessor's date and within the academic year. This alone is not sufficient to protect existing substitutions; the explicit dependency check above is also required.
- If a school-default publication can change the fallback selected for a section, publication must account for every affected section override gap. Do not lock only the default scope and assume section resolution is unaffected.

### Forced interleaving matrix

1. **Substitution first, publication second:** pause substitution after it has acquired the date/scope serialization resource and resolved the currently published version. Start publication whose effective date includes that substitution date. The publication must wait, then detect the newly committed substitution dependency and reject or require explicit resolution. Assert no publication row, no version freeze, and no partial audit event.
2. **Publication first, substitution second:** pause publication while it owns the same serialization resource. Start substitution for a date covered by the new publication. After publication commits, substitution must resolve the new complete version and persist snapshots/foreign keys from that version only. Assert no mixed allocations from default and override.
3. **Concurrent publication attempts:** start two publish transactions for the same school/year/scope and effective-date chain tail. Exactly one successor may commit; the other must return a stable domain conflict after re-reading the chain. Assert one ledger row, one published version transition, and one audit event.
4. **Default publication versus section override resolution:** force a default publication to race with substitution for a section that has an active override on one date and falls back to default on another. Each date must resolve exactly one complete version; no cross-scope allocation merge or unprotected fallback race is allowed.
5. **Existing future cover dependency:** create a future substitution under the current publication, then attempt to publish a successor effective on or before that cover date. Publication must reject unless an explicit resolution workflow preserves the cover's original schedule identity and snapshots.

### Required assertions for every case

- Exact winning/losing transaction and documented domain error; no sleep-only race assumptions.
- Bounded lock observation and timeout; verify the intended PostgreSQL wait edge before releasing barriers.
- Ledger predecessor/successor chain remains linear and append-only.
- Published version content is immutable; failed publication leaves draft content editable.
- Substitution entry/period references and immutable snapshots remain consistent.
- Audit rows are atomic with their owning transaction.
- Tenant, academic-year and section scope cannot leak across lock keys or resolver results.

**Gate:** these tests and the shared lock/resolution contract must be reviewed before publication DDL or API implementation. The current legacy V60–V94 period-ID locks are not a substitute for this date-resolved protocol.


## 14. Composite-FK feasibility — legacy entry/substitution identity (2026-12-08)

Read-only inspection of `000026_create_timetable_foundation.up.sql` and `000060_create_staff_substitutions.up.sql` confirms:

- `timetable_entries` already has `UNIQUE (id, school_id)` and a period-scope FK `(period_id, school_id, academic_year_id)` to `timetable_periods`.
- V60 adds `UNIQUE (id, school_id, period_id)` on `timetable_entries` specifically to support substitution identity/period integrity.
- `staff_substitutions` currently has two separate FKs: `(timetable_entry_id, school_id)` → `timetable_entries(id, school_id)`, and `(period_id, school_id, academic_year_id)` → `timetable_periods(id, school_id, academic_year_id)`. Those independent FKs do not, by themselves, prove that the referenced period is the period of the referenced entry.
- The V60 INSERT trigger supplies the additional runtime guarantee: it locks the entry, copies its academic year, and rejects a supplied period that differs from the entry's period. The substitution-history trigger then makes entry ID, period ID and academic year immutable after creation. Existing snapshot columns are also immutable.

### Safe schema-evolution direction (not DDL approval)

A declarative composite relationship is feasible without replacing legacy entry or period IDs: after validating all existing substitution rows, add a unique key on `timetable_entries(id, school_id, academic_year_id, period_id)` and a composite FK from `staff_substitutions(timetable_entry_id, school_id, academic_year_id, period_id)` to that key. Keep the existing restrictive FKs during expand/validation; only remove redundant constraints in a separately reviewed contract migration, if ever needed. This would make the entry/period/year association enforceable by PostgreSQL in addition to the immutable trigger contract.

This finding does **not** yet prove the full versioned schema's composite-FK plan. The proposed `timetable_version_id` ownership path still needs exact unique keys and composite FKs for version, timing set, period and entry, plus a staged backfill that preserves all current IDs. Historical substitutions must retain their original entry/period references and snapshots; they must not be repointed to newly cloned version rows.

**Decision:** mark the narrow legacy substitution entry/period relationship as structurally supportable with an additive composite key/FK, subject to a data-integrity preflight. Keep the broader schema compatibility gate open. No migration or runtime code was changed in this audit.


## 15. School timezone evidence and tenant-inventory blocker (2026-12-08)

A read-only source audit checked the school table, onboarding write path, platform school listing, and current calendar-timezone implementation.

### Verified repository facts

- V1 `schools` stores only `id`, `name`, `code`, `status`, `created_at` and `updated_at`. It has no country, state, city, postal address, geographic coordinates, locale or timezone column.
- School onboarding (`SchoolOnboardingInput`, handler request and `CreateSchoolWithAdmin`) accepts only school name/code and initial School Admin credentials. The repository inserts only `(name, code, status)`.
- Platform school listing returns only school ID/name/code/status/created timestamp. It does not expose a reliable location field.
- The Go `schooltime` package currently defines one global `Asia/Kolkata` timezone. V49, V63 and V67 migration guards also embed `Asia/Kolkata` in database date calculations. These are global India-calendar assumptions, not evidence that every tenant is in India.
- The repository source therefore cannot produce a trustworthy tenant-to-IANA-timezone mapping. The fact that this product is India-oriented is not sufficient evidence to backfill every existing or future tenant to `Asia/Kolkata`.

### Migration and product consequences

1. **No automatic timezone backfill from current school data.** A migration must not assign `Asia/Kolkata` to all rows, infer timezone from database/server location, school code, language, or the operator's location, or make the new column `NOT NULL` before unresolved tenants have been explicitly configured.
2. **Add explicit school-local configuration.** School onboarding and an authorized school settings workflow must capture a validated IANA timezone (and, if product needs it, country/region as separate display metadata). The timezone is the authoritative operational field; country/region must not be used as a substitute for timezone.
3. **Existing tenants require affirmative resolution.** Add an explicit unresolved/review state. Require an authorized administrator to confirm the timezone for each existing school before enabling date-resolved timetable publication or tenant-local lifecycle guards. Record actor, timestamp and previous/new values in the audit trail.
4. **Expand before enforcing.** First add a nullable timezone plus explicit configuration state and validation path. Inventory existing tenant IDs without assigning values; produce a reconciliation report. Only after every tenant is resolved may a later migration enforce `NOT NULL`/configured state. Keep unresolved tenants on the legacy compatibility path; do not silently treat a missing timezone as India.
5. **Replace every hard-coded date assumption as one coordinated change.** The migration plan must inventory and migrate the Go `schooltime` package and all SQL guards that compare against `Asia/Kolkata`, including the inspected V49 attendance/birth/measurement checks, V63 current/future substitution guard and V67 login lifecycle guard, plus any remaining occurrences. A timezone column alone does not make those guards tenant-aware.
6. **Define timezone-change semantics.** A timezone change is an audited school-settings operation. It changes future local-date interpretation only under a documented policy; it must not rewrite stored `DATE` values, historical substitution snapshots, publication effective dates or UTC audit instants. Define whether a timezone change is blocked while active future substitutions/publications exist, or requires explicit resolution.

**Decision:** the timezone architecture remains school-level IANA timezone, but the required authoritative tenant mapping is absent from the current schema/onboarding data. The next implementation prerequisite is product-level capture and explicit existing-tenant reconciliation, not a bulk `Asia/Kolkata` backfill. No schema, migration, API or UI code was changed by this audit.

**Validation:** read-only source inspection only; no local tests claimed.


## 27. Current-branch implementation reconciliation (2026-12-15)

This section supersedes earlier statements in this design that described school-timezone capture and the Platform Admin resolution workflow as not yet implemented. It records a read-only source audit of branch `feature/academic-assignment-lifecycle` at exact head `99add3cc0c1d3140f39169b78e142e32ff86be1a`.

### Confirmed current implementation

- V95 adds nullable `schools.timezone`; legacy schools can remain unresolved. The column is intentionally not globally NOT NULL.
- New-school onboarding now accepts a timezone, validates the identifier in the Go and PostgreSQL timezone databases, stores it with the school, and includes it in the atomic school/admin/role/audit transaction (`school_onboarding_handler.go`, `school_onboarding.go`, `school_onboarding_repository.go`).
- Existing-school resolution/change is implemented through the Platform Admin timezone workflow. The UI exposes unresolved/invalid/validated states, requires a reason, and asks for confirmation when changing an already configured value (`SchoolTimezoneManagement.tsx`). The repository checks `platform.schools.update`, locks the school row, compares the expected previous timezone, writes the new value and audit metadata in one transaction.
- V111 replaces the substitution staff/principal lifecycle and approved-leave date guards with `lock_school_timezone_row` + `school_local_date`; V112 does the same for the substitute-login disable guard. These definitions no longer use fixed `Asia/Kolkata` comparisons.
- Date-sensitive Go write paths obtain a school calendar and call `lockAndVerifySchoolTimezone`; this locks and validates the configured school timezone before the remaining transaction work.
- Current migration inventory ends at V112. V26 remains the active timetable schema: one academic-year period catalogue and recurring weekly entries. No `timetable_versions`, `timetable_timing_sets`, `timetable_version_weekdays` or `timetable_publications` tables/migrations are present at this head.

### Remaining implementation blockers — unchanged

1. Existing V61/V63/V72/V94 substitution, leave and recurring-entry serialization is still based on period IDs / weekday slots. It does not represent half-open clock intervals across separate timing sets. V111 makes the leave guard timezone-aware but retains the legacy period-ID lock set. A versioned timetable must not introduce a second incompatible lock protocol.
2. Before publication/resolver DDL, define a canonical date-resolved interval resource identity and stable acquisition order that includes every affected writer: timetable entry/period mutation, substitution create/replace/cancel, leave approval, assignment end/replacement and publication. Preserve the verified entry-first and assignment-first prefixes or migrate them together under forced PostgreSQL interleavings.
3. Keep the existing V26 period and entry IDs, both substitution FKs, immutable substitution snapshots and audit history. Any expand/backfill must be retry-safe and reconcile IDs/counts before read/write cutover.
4. Keep legacy timezone values nullable until each tenant is explicitly resolved. The current Platform Admin workflow is the approved resolution path; do not add a blanket `Asia/Kolkata` backfill or infer timezone from browser/server location.

### Decision and next batch

The timezone-capture prerequisite is now implemented; the previous design note that treated it as an unbuilt prerequisite is historical and must not be repeated as current status. The timetable versioning feature itself remains design/source-audit stage. Next batch is to finish the cross-writer interval-resource/lock protocol and its forced-test matrix. Do not author timetable versioning DDL or change the legacy trigger guards until that protocol is reviewed and both transaction orders are testable.

**Validation:** GitHub source inspection only for this documentation update. No application code, SQL migration, API, UI, persistent database or local test suite was changed or run. Exact-head automated CI already completed successfully on this source head: Backend run [49211264217](https://github.com/TheSumitNain/school-management-system/actions/runs/49211264217) and Frontend run [49211264235](https://github.com/TheSumitNain/school-management-system/actions/runs/49211264235).


## 28. V113 timetable guard correction (2026-12-15)

The earlier V63 fixed-IST gap has now been addressed on `feature/academic-assignment-lifecycle` by additive migration V113:

- `guard_v60_timetable_substitution_history()` resolves the date with the affected school's configured IANA timezone using `school_local_date` and the secured `lock_school_timezone_row` helper.
- V63 history semantics are retained: referenced history prevents DELETE; only active current/future covers block recurring-entry UPDATE; active substitute slot reuse remains guarded.
- The existing V61 teacher/weekday/period advisory key and trigger attachment are preserved. No timetable/substitution records or immutable snapshots are rewritten.
- An up/down migration pair and PostgreSQL integration test were added. The test checks the installed trigger/function and two distinct school-local dates for one UTC instant.

**Still open:** exact-head CI, behavior-level active-cover/slot-reuse assertions, and forced concurrent lock-wait tests. This narrow V113 correction does not implement timetable versions/timing sets/publications and does not settle the separate half-open clock-interval lock protocol. See [Timetable Concurrency Lock Audit](TIMETABLE-CONCURRENCY-LOCK-AUDIT.md), section 28.


## 29. V113 behavior validation and CI closure (2026-12-15)

V113's PostgreSQL integration test now checks the installed trigger/function, fixed-instant date resolution in two distinct IANA timezones, and real timetable write outcomes on both sides of the tenant-local date boundary:

- A cover current in the school but past by IST blocks recurring timetable edits and substitute slot reuse.
- A cover current by IST but past in the school allows those recurring timetable changes.

Exact code head `88ccd5f934c54fcc1ddc2bb3cf3cf4d244b62b92` passed Backend CI [49451332168](https://github.com/TheSumitNain/school-management-system/actions/runs/49451332168) (migration-owner migration chain, restricted-runtime ACL/ownership checks, full Go/PostgreSQL integration suite and `go vet`) and Frontend CI [49451332019](https://github.com/TheSumitNain/school-management-system/actions/runs/49451332019) (TypeScript, Vite build and all four Playwright shards).

The tenant-local V63 guard date gap is now closed and CI-verified. The separate forced direct-SQL-vs-repository lock-wait test and cross-timing-set half-open interval resource protocol remain open; timetable versioning DDL remains blocked until those are resolved. No local/persistent database was changed. See [Timetable Concurrency Lock Audit](TIMETABLE-CONCURRENCY-LOCK-AUDIT.md), section 29.


## 30. Canonical cross-timing-set conflict resource identity (2026-12-15)

This section resolves the **resource identity** question left open by the initial V61/V63 audit. It does not approve a global transaction lock order or authorize DDL.

### Why period/interval IDs are not a safe lock identity

- V26 period uniqueness and overlap are scoped to `school_id + academic_year_id`; its period-overlap trigger takes that year-wide advisory key.
- V61's substitute key is `school_id + substitute_teacher + weekday + period_id`; V63's slot-reuse predicate also compares `period_id` equality.
- Version-owned timing sets deliberately permit distinct period IDs and different clock boundaries. Two periods can overlap in wall-clock time while having different `period_id`, `timing_set_id`, `version_id` and academic-year context. Locking by those IDs would not make the overlapping writers contend.

### Proposed canonical resource key

Use a **resource/day lock**, deliberately coarser than a time interval:

`(school_id, resource_kind, canonical_resource_id, ISO_weekday)`

Resource kinds:
- `teacher`: `teacher_principal_id`;
- `section`: `section_id`;
- `room`: normalized room identity `lower(regexp_replace(btrim(room), '\\s+', ' ', 'g'))`; skip NULL/blank rooms.

Do **not** include `academic_year_id`, `version_id`, `timing_set_id`, `period_id`, `starts_at` or `ends_at` in the resource key. Omitting these is intentional: one resource/day key must serialize overlapping schedules even when the same teacher/section/room is represented by different periods, versions, timing sets or overlapping academic years. This may serialize edits on different calendar dates that share the same weekday/resource; that is a safe, bounded trade-off for the initial rollout. Different resources and different weekdays remain independent.

Acquire every key required by a transaction in deterministic tuple order: `school_id`, then `resource_kind`, then canonical resource ID (numeric IDs as fixed-width/sortable values; room as normalized UTF-8 under C collation), then weekday. Hash the complete canonical tuple into the existing transaction-scoped 64-bit advisory-lock mechanism. Never lock only the new resource: UPDATE/replacement must include both old and new teacher, section, room and weekday resources.

### Resource set by writer

| Writer | Resource keys to include |
|---|---|
| Timetable entry insert/update/delete | Section, teacher and room for the new row; on update/delete also the old row; old/new weekday when it changes. |
| Timing-set/period edit or reorder | Union of section, teacher and room keys for every linked entry affected by the timing change, across all affected weekdays. |
| Substitution create/replace/cancel | Original teacher, substitute teacher, section and room for the recurring lesson weekday; replacement includes both old and new substitute teachers. |
| Approved leave | Staff teacher key for every ISO weekday intersecting the approved date range; use the same key as substitution and recurring schedule writers. |
| Teacher-subject assignment end/replacement | Teacher and section keys for every linked recurring entry and future substitution dependency; include replacement teacher keys when reassigning entries. |
| Publication | Scope-chain key plus the union of teacher, section and room resources in the candidate version and every currently resolved published schedule that can overlap its effective date/weekday scope. |

Publication scope-chain key is separate from conflict resources: `(school_id, academic_year_id, scope_type, section_id-or-zero)`. It serializes append-only publication lineage for one exact scope. School-default and section-override chains remain independently publishable; their shared teacher/section/room resources serialize real conflicts across those scopes.

### Conflict predicate

After the relevant resource locks are held, compare the complete **date-resolved** schedule using half-open clock intervals:

`existing.starts_at < candidate.ends_at AND existing.ends_at > candidate.starts_at`

Apply it independently to same teacher across sections, same section across teachers/subjects, and same normalized room across sections. Adjacent blocks where one ends exactly when the next starts are allowed. A section may have multiple teachers for the same subject when their allocations occupy different non-overlapping periods; the section interval rule prevents simultaneous teaching in that section. Do not compare shadowed school-default allocations for a section/date when a complete section override is the resolved schedule. Breaks remain non-allocatable and working-day/timing-set containment is validated separately.

### Lock order remains a separate gate

The resource identity is now specified, but a global acquisition order is **not** approved. Existing writer prefixes differ: V61 substitution starts with the recurring entry row; assignment-end/replacement starts with the assignment row; period edits take a school/year period-set key and then linked entries; leave approval has staff-timeline and leave-row locks. The current timezone helper uses a compatible `FOR SHARE` school-row lock; repository write paths acquire it before their remaining locks. Do not add the new resource key ahead of an existing row lock in only one writer.

Before implementation, use forced PostgreSQL interleavings to determine a migration sequence in which every writer participates in the same resource protocol. Cover both transaction orders for substitution vs assignment end/replacement, entry update/delete, period/timing-set mutation, leave approval and publication. Use bounded `lock_timeout`/statement timeout, observe exact backend PIDs and wait edges, and assert no hang, no partial write and a stable domain conflict or successful commit. Migrate all legacy period-ID slot locks and V63 predicates together only after these tests pass.

**Decision:** resource identity = school + resource kind + canonical resource ID + weekday (plus a separate exact-scope publication-chain key). Actual conflicts = date-resolved half-open intervals. Global lock acquisition order, retry policy and migration sequence remain open. No schema or runtime code changed in this section.


## 31. Legacy concurrency coverage inventory (2026-12-15)

Before authoring any new lock test, the current branch was rechecked. The repository already has forced PostgreSQL tests for assignment-end/replacement vs substitution, entry update/delete vs substitution, both orders of entry update and period edit/reorder, leave approval vs substitution, and V94 non-overlapping academic-year lock scope. Exact test names and proven outcomes are recorded in [Timetable Concurrency Lock Audit](TIMETABLE-CONCURRENCY-LOCK-AUDIT.md), section 30.

This changes the next test plan: do not duplicate the legacy V61/V63/V72/V94 scenarios. The missing coverage is specifically the **new** resource/day lock identity across distinct timing-set period IDs and half-open interval overlaps for teacher/section/room, followed by publication-vs-substitution and concurrent publication-chain append tests when those tables exist.

V103's timezone helper takes `FOR SHARE`, so date-sensitive writers can hold it concurrently; it serializes against Platform Admin timezone updates, not against other shared-lock writers. The downstream entry/assignment/period/leave locks remain the resources whose order the existing forced-interleaving tests prove. No schema or runtime code changed in this audit.


## 32. Lock-order gate correction — assignment/entry cycle not yet proven safe (2026-12-15)

The legacy concurrency test inventory in section 31 of the lock audit is useful, but the assignment-end tests must not be interpreted as proof of deadlock freedom. Source inspection confirms an opposing pair: assignment-end takes the assignment row before linked entries; V61 substitution creation takes the entry row before the matching assignment row. Existing tests exercise each serial winner, but do not force both transactions to own the opposing first row simultaneously.

The school timezone helper's `FOR SHARE` lock is compatible between these writers and is not the source of the cycle. The missing shared serialization boundary is the assignment/entry resource itself. The proposed resource/day advisory lock must be acquired before either row prefix by every affected writer, including assignment end/replacement, substitution, timetable entry/period changes, approved leave and staff employment/login lifecycle. Writers must read the resource set, acquire the sorted locks, re-read/revalidate the full dependency set, then mutate. This is a candidate protocol, not an approved implementation order; it requires the forced crossed-lock PostgreSQL test and both transaction orders before migration.


## 33. Correction to assignment/substitution lock-order analysis (2026-12-15)

The supposed assignment-row/entry-row deadlock in the previous section is not a true cycle for the current V60/V93 data model. Assignment-end's linked entries are rows where the ending teacher is the timetable teacher; V60's locked assignment is the substitute teacher's assignment, and the covered entry is required to have a different original teacher. Thus the covered entry held by substitution cannot be an entry that assignment-end needs to lock for that same assignment. V93 explicitly serializes the two operations on the assignment row: substitution-first blocks an incompatible end; assignment-end-first must cause the later cover insert to fail revalidation.

Do not implement a global pre-row advisory lock solely to address this false-positive cycle, and do not add a test expecting SQLSTATE 40P01. The actual missing acceptance test is the reverse V93 order: assignment-end owns the substitute assignment first, substitution holds its independent covered entry and queues on the assignment, assignment-end completes, and substitution then fails without partial history/audit. This must verify the V88/V60 effective-date revalidation path. See [Timetable Concurrency Lock Audit](TIMETABLE-CONCURRENCY-LOCK-AUDIT.md), section 32.


## 34. Reverse assignment-end-first acceptance test (2026-12-15)

The lock audit correction's missing reverse-order acceptance case is now implemented as `TestTeacherAssignmentEndFirstRejectsQueuedSubstitutionPostgresIntegration`. It forces assignment-end to own the substitute assignment first while waiting on a separately locked linked entry; substitution then owns its independent covered entry and waits on that assignment. Once assignment-end commits its effective date and timetable replacements, V88 must reject the queued substitution without writing coverage history or an assignment audit. The test also verifies the two timetable replacement audits and the single assignment-end audit.

Backend CI run [49454272969](https://github.com/TheSumitNain/school-management-system/actions/runs/49454272969) is pending at code head `4a64aebaadbecdb74e8023dc646cae5078e84cb9`. This is a focused V93/V88 serialization test; it does not add a global advisory-lock protocol. See [Timetable Concurrency Lock Audit](TIMETABLE-CONCURRENCY-LOCK-AUDIT.md), section 33.


## 35. Assignment-end-first race: post-lock predicate correction

The first implementation of the reverse V93 test exposed a stale-snapshot gap. V60 locked the matching substitute assignment with `FOR UPDATE` but filtered only `revoked_at IS NULL`; V88's later trigger performed the effective-date check. When the V60 trigger waited behind assignment-end, the later trigger check could observe the outer INSERT statement snapshot rather than the updated assignment version.

V114 moves the dated eligibility predicate into the same V60 `SELECT ... FOR UPDATE`: `effective_from <= NEW.cover_date` and `effective_to IS NULL OR effective_to >= NEW.cover_date`. PostgreSQL rechecks the predicate against the updated row after lock wait. The V92 staff/user `FOR SHARE` lock behavior is retained. The integration test exercises both the queued operation and the absence of partial substitution history/audit. Backend CI must pass at the exact head before this gate is closed. See [Timetable Concurrency Lock Audit](TIMETABLE-CONCURRENCY-LOCK-AUDIT.md), section 34.


## 36. V114 trust-boundary preservation

The initial V114 CI caught a security regression before integration tests: replacing the V60 trigger function without restating its security attribute reset the V108 `SECURITY DEFINER` boundary. Both up and down migrations now explicitly retain `SECURITY DEFINER`, owner `school_owner`, and fixed `search_path=pg_catalog, public`. CI must pass the ownership audit and then the PostgreSQL reverse-order test before this correction is accepted. See [Timetable Concurrency Lock Audit](TIMETABLE-CONCURRENCY-LOCK-AUDIT.md), section 35.


## 37. Current writer-path findings for cross-timing-set conflicts

The repository audit confirms the present period mutation path uses an academic-year period-set advisory lock, then linked timetable entry locks in ID order, then period row locks. Timetable entry save uses the school timezone lock but no canonical resource/day lock; delete has no explicit resource/timezone lock prefix. V61 substitution and V72/V94 leave approval share a teacher/weekday/period-ID advisory key, not a canonical clock-interval identity. V26 teacher/section uniqueness is also period-ID based and has no room-overlap exclusion.

This is safe for the current one-period-set-per-academic-year schema but is insufficient for the approved multi-version/multi-timing-set design. Distinct period IDs with overlapping time ranges would not contend on existing unique indexes or advisory keys. The resource/day key proposal in section 30 remains the intended target, but it must be introduced atomically across every writer path; a partial migration is explicitly prohibited. Next gate: complete writer matrix and transaction lock-order proof, then cross-timing-set overlapping-interval PostgreSQL race tests. No versioning DDL is authorized yet.

## 37. Initial rollout lock strategy decision — school-wide schedule writer mutex

The two candidate strategies were compared against the actual writer paths in the current branch.

### Coarse school-wide mutex

Use one transaction-scoped advisory key per school, conceptually `school-schedule-write:{school_id}`. Every schedule-affecting transaction must acquire it after the secured school-timezone `FOR SHARE` lock and before taking any schedule root-row/advisory lock or issuing schedule-affecting DML. The mutex is held to commit/rollback.

Advantages for the first rollout:
- It removes the need to discover complete old/new teacher, section, room, weekday and leave-date resource sets before locking. This avoids a stale pre-read/dependency-expansion problem during the first migration.
- It serializes all schedule writers in one tenant, so existing row locks, period-set locks and legacy period-ID slot locks execute under one common outer prefix. Cross-timing-set interval checks can then be performed against a stable schedule state.
- It permits a staged migration without changing every legacy trigger's lock key in the same release. Legacy locks remain as inner defensive locks until a later removal is separately proven.

Costs:
- A single school cannot perform independent timetable/leave/substitution schedule writes concurrently. This is intentionally accepted as the safe initial trade-off; read paths remain concurrent.
- Long-running write transactions become tenant-wide scheduling bottlenecks. All transactions must remain short, use bounded lock/statement timeouts, and never perform network calls while holding the mutex.
- This is a first correctness rollout, not the target high-concurrency design. Fine-grained resource/day locks may replace it only after production-like wait/throughput evidence and a complete interleaving proof.

### Fine-grained resource/day keys

The existing proposal in section 30 remains the eventual scale-up design: sorted teacher/section/normalized-room + ISO-weekday keys plus a separate publication-chain key. It permits independent resources to proceed concurrently, but every update/replacement must pre-read and lock the complete old+new dependency set, expand leave date ranges, re-read and revalidate after locking, and abort/retry if any dependency changed. The current writers have incompatible root-row prefixes, so introducing only these keys into one repository or trigger would be unsafe.

### Decision and hard prerequisites

**Decision for the first implementation:** choose the coarse per-school transaction mutex. Do not implement the fine-grained keys in this first pass. This decision does not authorize partial adoption.

Required order for every relevant repository transaction:

1. Perform authorization/read-only validation.
2. Acquire the secured school timezone row `FOR SHARE` (and derive school-local date from that locked timezone).
3. Acquire the same per-school schedule writer mutex.
4. Only then acquire existing principal/staff/assignment/entry/leave/substitution/period rows and legacy advisory locks.
5. Revalidate the requested state and execute all writes/audit records in the same transaction.
6. Commit/rollback releases both locks.

The timezone lock precedes the mutex consistently. The mutex must precede the first root-row lock; acquiring it inside a row trigger is too late for UPDATE/DELETE because PostgreSQL may already hold the target tuple lock before row-level trigger execution.

### Writer coverage required before merge

At minimum, integrate the mutex into:
- timetable period save/reorder, entry create/update/delete;
- teacher-assignment end and replacement;
- leave request create/update/cancel/approve/reject where the leave timeline can affect schedule eligibility;
- substitution create/cancel/replace;
- staff profile/employment-date/status/type updates, account disable and account re-enable (not username/password-only changes or already-ineligible employment profiles). Re-enable is included because it restores login eligibility for an otherwise active teaching employee, which can restore substitution eligibility;
- future version publication and section-override publication.

The current branch's repository methods use one transaction per operation. Entry delete is a known exception to the common timezone prefix and must be corrected before adding the mutex. All write methods must acquire the mutex before any row lock; authorization queries must remain non-locking. The exact method inventory and ordering are in [Timetable Concurrency Lock Audit](TIMETABLE-CONCURRENCY-LOCK-AUDIT.md), section 40.

### Runtime trust boundary and proof

The mutex is an application transaction protocol, not a trigger-only guarantee. Before merge:
- enumerate every runtime DML grant and every repository/service writer for the covered relations;
- prove no uncoordinated runtime SQL path can mutate those relations outside the repository protocol (or route such writes through a trusted entry point that acquires the mutex before DML);
- add PostgreSQL integration tests that hold the mutex in one transaction and prove every writer waits before its first root-row lock;
- force both transaction orders for substitution vs assignment end/replacement, entry update/delete, period edit/reorder, leave approval/date update, profile inactivation, and cancellation/replacement;
- add distinct-period-ID overlapping interval tests for teacher, section and normalized room, including adjacent non-overlapping intervals;
- retain migration-owner/runtime-role separation, protected-object ownership, negative direct-DML tests, bounded timeouts and no-partial-write/audit assertions.

No helper, migration, repository change or database object is included in this design-only decision. Do not begin versioning DDL until the full writer coverage, runtime trust boundary and PostgreSQL interleavings pass.

## 38. Initial school mutex repository integration (2026-12-15)

The first implementation slice now exists in application code:

- Added `lockSchoolScheduleWrite(ctx, tx, schoolID)`, which acquires the transaction-scoped PostgreSQL advisory key `school-schedule-write:{school_id}`.
- Added the helper after the secured school-timezone row lock and before existing domain locks in timetable period save/reorder, timetable entry create/update/delete, teacher-subject assignment create/revoke/end/end-with-resolutions, substitution create/cancel/replace, leave request create/decision/cancel, staff profile update, staff account disable and staff account re-enable.
- DeleteTimetableEntry now obtains the authenticated school calendar and secured timezone row lock before acquiring the mutex; previously it had no explicit timezone prefix.
- Account re-enable is included because it changes an active staff principal's login eligibility and can make that principal eligible for future substitution. Username/password-only updates remain outside the scheduling mutex.
- Added `TestSchoolScheduleWriteMutexSerializesTransactionsPostgresIntegration`, which checks PostgreSQL's actual `pg_stat_activity` advisory-lock wait state and proves the second transaction acquires only after the first commits.

This is **not yet accepted as complete**. The code batch is awaiting exact-head Backend CI (migration/ACL/ownership checks, full PostgreSQL integration and `go vet`). Existing forced interleaving tests may need their wait assertions updated to observe the new common mutex prefix rather than legacy inner row/slot locks.

### Remaining acceptance gates

1. Verify every schedule-affecting repository writer is covered, including any less-obvious assignment or leave mutation route; read-only and catalogue-only methods remain excluded.
2. Prove the runtime role cannot perform an uncoordinated direct DML write around the repository mutex. The current helper is an application transaction protocol, not a database-enforced lock requirement.
3. Add representative writer-level PostgreSQL tests proving the mutex is acquired before the first root-row lock; the helper-only wait test does not prove every call site.
4. Retain/repair all existing reverse-order concurrency tests under the new common prefix.
5. Add distinct-period-ID interval conflict tests for teacher, section and normalized room, plus adjacent interval acceptance. Only after these pass may the mutex rollout be treated as complete and versioning DDL be reconsidered.

No migration or local/persistent database change was made. No versioning DDL is authorized by this partial repository integration.


## 9. V117 runtime relation-by-relation proof (2026-12-15)

The V117 migration adds the same assertion-only mutex trigger to six relations. A focused integration test originally proved the runtime guard on `timetable_versions` only. Commit `29c357c3` expands this proof to all six relations by temporarily granting INSERT to the disposable `school_runtime` role and asserting SQLSTATE `55000` on direct writes without the mutex. The positive version insert remains tested after the runtime transaction acquires the shared mutex.

Exact-head Backend CI [49483311253](https://github.com/TheSumitNain/school-management-system/actions/runs/49483311253) passed full PostgreSQL integration and `go vet`. Frontend CI [49483311194](https://github.com/TheSumitNain/school-management-system/actions/runs/49483311194) passed TypeScript/Vite production build and all four Playwright shards. This test does not establish production effective grants; deployment-owner evidence remains required.



## 10. V118 versioned allocation ownership validation

V116's independent composite foreign keys guaranteed that a timetable entry, its version and its period each belonged to the same school/academic year, but they did not guarantee that the period's timing set was the one assigned to the entry's weekday in that version. V118 closes this relational gap before version-aware write APIs are introduced.

For any entry with a non-NULL `timetable_version_id`, the database now requires:
- section override scope matches `section_id`;
- `day_of_week` is included in the version weekday mask;
- selected period belongs to a timing set owned by that same version;
- the weekday is explicitly `working` and maps to that exact timing set;
- the period is not a break;
- the entry cannot later be detached to the legacy NULL-version path.

Legacy NULL-version entries retain the existing V26 path. The V117 mutex assertion still runs before this V118 validation and remains the common transaction prefix. The initial V118 Backend run [49484390036](https://github.com/TheSumitNain/school-management-system/actions/runs/49484390036) exposed an aborted-transaction issue in the second negative test probe. Commit `5916ad6d` now isolates both expected constraint failures with nested savepoints. Corrected exact-head Backend CI [49484718569](https://github.com/TheSumitNain/school-management-system/actions/runs/49484718569) passed migration, PostgreSQL integration and `go vet`. Frontend CI [49484718595](https://github.com/TheSumitNain/school-management-system/actions/runs/49484718595) passed TypeScript/Vite production build and all four Playwright shards.

This is relational ownership validation, not the separate half-open interval conflict solution: teacher, section and normalized-room overlaps across distinct timing-set period IDs remain pending.

