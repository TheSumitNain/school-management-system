# Timetable Versioning — Detailed Schema and Migration Design

**Status:** Engineering design review; next step is read-only repository verification before SQL authoring  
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
- Proposed lock order: publication scope → version → timing sets ordered by ID → resource lock keys ordered by type/ID → periods/entries ordered by ID. This is provisional until existing assignment/substitution locks are inspected. Reconcile globally before implementation to prevent deadlocks.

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

The V60 substitution validator locks the recurring timetable-entry row first (`SELECT ... FOR UPDATE`), then locks staff and assignment rows during eligibility checks, and acquires the substitute teacher/day/period advisory key before returning. The timetable-entry guard also uses the shared teacher/day/period advisory key to serialize recurring schedule writes against active dated coverage. The Staff Management roadmap records the V61 hardening explicitly: lock the timetable-entry row, then acquire the shared teacher/weekday/period advisory key before validation. V63 later narrows recurring schedule-change blocking to current/future active coverage while retaining completed history.

**Consequence:** the earlier proposed lock order in Section 5 must not put resource advisory locks before existing timetable-entry row locks. For any operation touching legacy recurring entries, use the compatible prefix: publication/scope lock (if needed) → affected existing timetable-entry rows in ascending ID order → shared teacher/day/period advisory keys in deterministic sorted order → remaining version/timing/period/entry mutations. This is a candidate global order, not yet approved for code: inspect the exact V61/V63 migration SQL and every assignment-end/replacement transaction before freezing it. Avoid holding a resource advisory key while waiting for an entry row.

### Timezone migration implications

The current V60 migration and substitution repository contain hard-coded `Asia/Kolkata` date calculations. The new `schools.timezone` setting must become the authoritative source for future local-date comparisons, but replacing those expressions must be a separate reviewed consumer migration. First prove every existing tenant's timezone; do not change historical substitution eligibility/cancellation semantics as a side effect of adding the column.

### Migration runner

`backend/cmd/migrate/main.go` uses `golang-migrate` and invokes `m.Up()` with the Postgres driver. The wrapper does not itself open an explicit transaction around the full migration chain. The exact transaction behavior of the selected golang-migrate Postgres driver/version must be verified before relying on multi-statement atomicity; each migration must be designed to fail safely and document whether it is transactional.

### Still open

- Exact V61/V63 migration filenames and SQL must be fetched from the branch before lock-order sign-off; the roadmap summary alone is not sufficient evidence.
- Inspect all assignment-end/replacement transactions for lock acquisition order.
- Tenant geography inventory remains unverified; `Asia/Kolkata` cannot be backfilled to every tenant until confirmed.
- Confirm composite FKs can preserve existing entry/period identities while retaining both substitution references.

**No schema or application code changed during this audit.** The global lock order remains a design gate until the exact migrations and assignment transactions are reviewed.
