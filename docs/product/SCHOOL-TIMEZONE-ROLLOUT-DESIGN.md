# School Timezone Rollout — Implementation Design Handoff

**Historical design checkpoint — superseded 12 Dec 2026:** The staged V102-era status below is retained as design history, not current implementation status. Staff Substitution timezone guards subsequently advanced: V111 migrates the V70 principal-disable/profile-inactivation guards and V72 approved-leave overlap guard to the secured `lock_school_timezone_row()` + `school_local_date()` protocol while preserving V94's overlap-lock scope; V112 migrates the legacy `users.status` guard to the same school-local date protocol. The current backend evidence is recorded in [Staff Substitution current-status ledger](STAFF-SUBSTITUTION-CURRENT-STATUS.md) and backend contract. This does not imply the entire application timezone rollout is complete; unrelated consumers and rollout gates remain governed by their own inventory and validation records.  
**Branch:** `feature/academic-assignment-lifecycle`  
**Last reviewed head:** `da2cba187e849af2abaef07c512ef152bd0ef68f`  
**Date:** 2026-12-09

## Safety boundary

The target is an explicitly configured IANA timezone per school. Existing school rows contain no country, address, region, locale or timezone evidence. Do not bulk-assign Asia/Kolkata. Legacy rows remain unresolved until tenant-by-tenant verification. A timezone column alone must not enable school-local lifecycle behavior.

## Confirmed implementation surfaces

### Onboarding
- Handler: `backend/internal/handlers/school_onboarding_handler.go`
- Service: `backend/internal/services/school_onboarding.go`
- Repository: `backend/internal/repository/school_onboarding_repository.go`
- Frontend: `frontend/src/features/platform-admin/api.ts` and `pages/PlatformAdminPage.tsx`

The current request accepts name, code, School Admin username, initial password and required IANA timezone. The repository transaction inserts the school, creates the first staff principal, assigns the School Admin role, inserts `platform.school.created` audit, then commits. Timezone is validated against Go tzdata and PostgreSQL before opening the transaction, persisted in the school insert and included in creation audit metadata. It is returned in the API response and frontend types.

### School directory and permissions

`GET /platform/schools` returns ID/name/code/status/created_at and nullable timezone with configured/valid flags. Repository authorization checks active Platform Admin + `platform.schools.read`. `timezone_valid` is true only when the exact stored identifier is accepted by both Go's bundled tzdata and PostgreSQL `pg_timezone_names`. The frontend uses this shared directory in the School permissions and School timezones tabs. `platform.schools.update` gates the dedicated timezone mutation endpoint.

The directory includes nullable timezone, configured state and dual-runtime validity. Keep directory reads under `platform.schools.read`; do not require update permission for the existing delegation consumer. Show mutation controls only to callers with `platform.schools.update`. Avoid per-school detail requests.

### Audit history

Repository: `backend/internal/repository/platform_audit_repository.go`. Handler: `backend/internal/handlers/platform_audit_handler.go`. Frontend: `frontend/src/features/platform-admin/api.ts`.

The audit response omits `audit_events.metadata`. Do not expose arbitrary metadata globally. Add an allowlisted projection (old timezone, new timezone, reason) only for timezone action(s), then render it in the existing Audit history tab. Keep the existing 50-row default.

## Existing-school timezone mutation contract

Proposed narrow endpoint: `PATCH /platform/schools/:schoolID/metadata/timezone`.

Request: `timezone` (required), `reason` (required and bounded), `confirm_change` (required true when replacing an already-configured timezone).

- Route middleware requires `platform.schools.update`; repository repeats active Platform Admin + exact permission authorization inside the transaction.
- Lock the school row before reading old timezone and deciding confirmation requirements. This serializes concurrent updates and prevents stale old→new audit pairs.
- Reject missing/inactive school, invalid timezone, blank/oversized reason, missing confirmation for a configured timezone change, and same-timezone no-op.
- Update timezone and append audit in the same transaction. Metadata contains old timezone (JSON null when unresolved), new timezone and reason. Audit failure rolls back the update.
- Never rewrite historical DATE values, substitution snapshots, publication dates or UTC audit instants.
- Do not enable school-local date semantics until all relevant Go and SQL consumers have moved together.

### Identifier policy still needs a decision

Go `time.LoadLocation` validates availability in the Go timezone database but does not canonicalize aliases. PostgreSQL `pg_timezone_names` and Go's embedded `time/tzdata` may differ in tzdata version/alias set. Do not claim LoadLocation alone rejects aliases or proves canonical spelling.

Choose and test one policy before implementation: (a) accept supported IANA names and aliases exactly as supplied and persist unchanged, or (b) maintain a versioned canonical identifier allowlist shared by server validation and UI. Do not silently rewrite aliases without specifying the canonical source/version and audit behavior.

## Go date API migration

`backend/internal/schooltime/date.go` currently embeds `time/tzdata` and exposes a global Asia/Kolkata singleton used by `DateAt`, `Today` and `TodayDate`. This cannot represent multiple schools in one process.

Introduce explicit location-aware helpers (for example `DateAtIn(instant, location)`, `TodayIn(now, location)`, `TodayDateIn(now, location)`) or a validated timezone value object. Do not hide database lookups inside date helpers; callers should receive timezone through already-authorized school context to avoid N+1 queries. Keep UTC instants for storage/audit and convert only at school-local calendar boundaries. Retain an IST compatibility wrapper only during migration, then remove it when no callers remain. Tests should inject instants and cover multiple zones, midnight, DST and invalid identifiers.

## SQL consumer inventory and constraints

Confirmed hard-coded IST logic includes:
- V49 attendance future-date trigger and student DOB/physical-measurement future-date constraints.
- V67 substitution login lifecycle guard.
- V60/V63 substitution lifecycle guards.
- V71/V72 leave/substitution overlap and slot-lock logic (review exact date expansion).
- V92/V94 staff eligibility and academic-year-overlap lock logic must also be reviewed.

Inventory every SQL function, trigger, CHECK constraint, query and Go call site using Asia/Kolkata, `CURRENT_DATE` or schooltime helpers. For row-scoped triggers, derive timezone from `NEW/OLD.school_id` and `schools.timezone`, never DB session timezone.

Important PostgreSQL constraint: a CHECK constraint cannot safely use a cross-table lookup to obtain `schools.timezone`. Existing V49 future-date rules implemented as CHECK constraints may need to become trigger/write-path validations. Review each constraint's write semantics before designing DDL.

Keep V61/V72/V92/V94 lock ordering and resource identity intact unless a separate concurrency design approves a change. Timezone migration must not weaken existing serialization. Do not enable tenant-local enforcement while any writer still uses the global IST path.

## Additive migration and rollout gates

- Add nullable `schools.timezone` with no bulk default.
- Do not add NOT NULL until reconciliation proves every school has an explicitly verified timezone.
- New onboarding requires a valid timezone.
- Existing-school resolution is tenant-by-tenant, permission-gated and audited.
- Confirm golang-migrate/PostgreSQL transaction behavior for the exact migration; the current runner calls `m.Up()` without an explicit application transaction wrapper.
- Keep rollback possible while the nullable column and append-only audit history remain harmless.

## Acceptance tests

### Onboarding
- Missing/invalid timezone rejected before any rows are created.
- Valid timezone persisted and returned.
- Failure at admin creation, role assignment or audit insertion rolls back school + timezone + admin + role.
- Creation audit contains the persisted timezone.

### Existing-school resolution
- Unauthorized/inactive Platform Admin denied at route and repository layers.
- Missing/inactive school, invalid timezone, blank/oversized reason rejected.
- Unresolved→configured succeeds and audits old=null/new/reason.
- Configured→different timezone requires confirmation and audits old/new/reason.
- Missing confirmation rejected; no-op rejected without audit.
- Concurrent updates serialize and audit the actual old/new pair.
- Audit failure rolls back update.
- Directory exposes resolution state without per-school calls; read permission does not grant mutation.
- Audit History exposes only allowlisted timezone metadata.

### Calendar/lifecycle
- Go helpers tested with injected instants and multiple zones.
- SQL tests cover migrated guards around each school's local midnight.
- Existing attendance/leave/substitution/assignment concurrency tests remain green with real lock interleavings.
- Historical DATE values, substitution snapshots and UTC audit instants remain unchanged.
- Shadow-read comparison reviews differences before tenant-local activation.

## Work sequence

1. Finish exact Go call-site and SQL writer/reader inventory.
2. Decide IANA alias/canonical identifier policy.
3. Finalize nullable additive migration and rollback behavior.
4. Implement onboarding timezone persistence and atomicity tests.
5. Implement existing-school resolution, permission checks, row locking and atomic audit.
6. Extend directory and allowlisted audit UI.
7. Migrate Go and SQL consumers in reviewed batches while enforcement remains disabled.
8. Run shadow comparisons and tenant reconciliation; only then enable tenant-local date semantics.
9. Remove global IST compatibility path after all consumers are migrated.

**Current status:** V95, V96, onboarding timezone persistence, per-school timezone update, directory reconciliation visibility, authenticated calendar context, and initial Staff Attendance read/write context migration are implemented. Tenant-local date eligibility and SQL trigger enforcement remain disabled. This document is a rollout gate, not permission to bulk infer existing schools' timezones.


---

## Decisions finalized — timezone identifier and change semantics

These decisions close the identifier-policy question without enabling tenant-local date behavior prematurely.

### Accepted timezone identifier policy

Use the supplied IANA timezone identifier exactly as entered; do not silently canonicalize or rewrite aliases.

Validation is deliberately fail-closed and must pass both runtime databases before persistence:

1. Reject blank values, leading/trailing whitespace (do not silently trim and persist a different value), the special Go Local location, abbreviations such as EST/IST, and fixed numeric offsets.
2. Validate the exact identifier with Go time.LoadLocation using the application's bundled timezone database (time/tzdata).
3. Validate the same exact identifier against PostgreSQL's pg_timezone_names in the target deployment. Do not use pg_timezone_abbrevs as the allowlist.
4. Persist the exact accepted identifier. Aliases are accepted only when both Go and PostgreSQL recognize them; retain the alias as supplied. Do not claim that either runtime canonicalizes it.
5. If the two runtime timezone databases disagree, reject the value with a safe validation error and require deployment tzdata alignment; never fall back to UTC, IST, server-local time, or a fixed offset.
6. The validation must happen before opening the school onboarding/update transaction. It is one validation lookup per onboarding or explicit timezone change, never per request row or per date-picker.

This avoids maintaining a manually curated alias map that can become stale, while ensuring every persisted value is usable by both Go and PostgreSQL. Tests must cover canonical region identifiers, a recognized alias, an unknown identifier, whitespace, Local, abbreviations, and a Go/PostgreSQL disagreement case. Keep the test's expected alias behavior explicit so tzdata upgrades cannot silently change the contract.

### Timezone change effective-time semantics

- A timezone update takes effect atomically when the school metadata transaction commits.
- Each in-flight request uses the timezone/context snapshot resolved at its authorized request boundary; it does not switch timezone halfway through an operation.
- Requests beginning after commit resolve the new timezone. Do not cache timezone indefinitely in JWT claims, principal identity keys, process globals, or long-lived browser state.
- The timezone change does not rewrite DATE columns, historical attendance, leave, academic dates, substitution snapshots, audit timestamps, or any other stored history.
- Existing UTC event instants remain unchanged. Their school-facing rendered calendar/time may naturally differ under the new timezone.
- Any scheduled tenant-local action must re-resolve the school's timezone when calculating its next run. If external schedulers materialize future UTC run times, the update flow must invalidate/recompute those schedules or use a scheduler that evaluates the tenant-local schedule dynamically.
- Record old timezone, new timezone, actor and bounded reason in the same atomic audit event. Unresolved→configured and configured→configured changes remain distinct audited transitions.
- Do not support a silent fallback for unresolved schools. Tenant-local lifecycle operations must remain gated until the school has an explicitly verified timezone.

### Nullable migration and database contract

- Add schools.timezone TEXT NULL (or the repository's chosen bounded text type) with no default and no backfill.
- Null means unresolved, not UTC, not server timezone, and not Asia/Kolkata.
- A derived configured/unresolved field is sufficient; avoid storing a second boolean that can drift from the nullable value.
- New-school onboarding requires a valid timezone before any transactional writes.
- Existing-school updates are explicit, permission-gated, reasoned and audited. Do not infer timezone from country, address, IP, browser locale, school name, or the current India-focused user base.
- Database triggers that enforce tenant-local dates must fail closed for NULL timezone, with a stable actionable error. Do not allow NULL to fall through to the database session timezone.
- The additive nullable column is backward-compatible for existing readers. Do not add NOT NULL or activate tenant-local trigger behavior until every existing school is reconciled and every relevant writer is migrated.

### Request and frontend contract

- The trusted tenant context contains school_id, exact timezone, and a configured/unresolved state. The server derives it from the authenticated principal/selected authorized parent-school relationship; never trust a client-supplied timezone or arbitrary school ID.
- Staff principal identity and JWT claims remain unchanged; timezone is mutable school metadata, not identity.
- Parent users with multiple linked schools must explicitly select an authorized school context before tenant-local operations. Platform Admin has no school timezone and follows a separately defined platform timestamp display policy.
- The frontend receives timezone in the shared authenticated school context once, not through individual page or DatePicker requests. A timezone metadata update refreshes that context without changing principal identity.
- API DATE fields stay YYYY-MM-DD strings. Timestamp fields stay instants (RFC 3339/UTC). Client formatting must use the correct field type and the resolved school timezone only for instants and current-day calculations.

### Rollout gates refined

1. Finish remaining exact branch inventory and deployment-owner confirmation.
2. Add nullable timezone schema and dual Go/PostgreSQL validator; keep all legacy behavior active.
3. Wire timezone into onboarding and atomic existing-school metadata update; add audit and directory projection.
4. Add authenticated tenant context and timezone-aware Go date helpers; retain legacy wrappers temporarily.
5. Migrate application DATE boundaries and frontend date defaults/instant formatting.
6. Replace active SQL trigger/function definitions, including V49/V58/V60/V63/V67/V70/V71/V72/V93/V94 dependencies and DOB/physical CHECK redesign. Keep lock ordering and error contracts.
7. Shadow-compare old IST and tenant-local decisions without enforcing tenant-local behavior; reconcile each existing school.
8. Enable enforcement only for configured/reconciled schools after all writers and tests are ready. Unresolved schools must remain explicitly blocked from tenant-local date-sensitive operations, not silently treated as IST.
9. Migrate/verify external scheduled jobs and their timezone-change invalidation semantics.
10. Remove global IST compatibility wrappers only after repository-wide callers are zero and the full test suite passes.

**Policy status:** Identifier validation, alias persistence, update effective-time, unresolved-school, and client-context semantics are now specified. Consumer inventory and external scheduler ownership remain incomplete. This is documentation only; no schema, migration, API, UI or production code changed.

---

## Implementation progress — nullable timezone and onboarding foundation

**Branch:** `feature/academic-assignment-lifecycle`

The first implementation batch now adds:

- Migration V95 adds nullable `schools.timezone TEXT` with a nonblank/no-surrounding-space CHECK. There is no default, no backfill and no NOT NULL conversion; all existing schools remain unresolved.
- `schooltime.ValidateIdentifier` validates the exact supplied identifier against bundled Go tzdata, rejects whitespace changes, `Local`, `UTC`, common abbreviations and numeric fixed offsets, and does not canonicalize accepted aliases.
- School onboarding requires an explicit timezone. The service performs Go validation and then a single PostgreSQL `pg_timezone_names` existence check before password hashing and before the onboarding transaction.
- PostgreSQL mismatch is a client validation error. A PostgreSQL lookup failure remains an operational error and is not mislabeled as an invalid timezone.
- The onboarding transaction stores the exact identifier with the school row and includes it in the `platform.school.created` audit metadata atomically.
- The create-school response returns the persisted timezone. The Platform Admin onboarding form requires an explicit IANA timezone; it does not infer one from country, address, browser or current India-focused usage.
- The platform school directory now returns nullable timezone and a derived `timezone_configured` flag, without adding per-school lookup requests.
- Unit tests cover canonical region identifiers, a region alias, invalid/blank/whitespace identifiers, Local, UTC/IST/EST, numeric offsets, missing timezone, Go validation failure, PostgreSQL mismatch and database outage handling.

**Implemented in the existing-school timezone update batch:**

- `PATCH /platform/schools/:schoolID/metadata/timezone` is protected by `platform.schools.update` middleware and repeats active Platform Admin permission validation inside the repository transaction.
- The service validates the exact identifier with bundled Go tzdata and PostgreSQL `pg_timezone_names` before opening the update transaction.
- The repository locks the target school row with `SELECT ... FOR UPDATE`, compares the old value after acquiring the lock, and treats an identical value as an idempotent no-op.
- Changing an already configured timezone requires explicit `confirmed: true`; all actual changes require a trimmed 10–500 character reason.
- The timezone metadata update and `platform.school.timezone.updated` audit event (previous timezone, new timezone, actor, reason) commit atomically.
- Platform Admin school directory exposes configured/unresolved state and timezone management UI; changing an existing timezone requires a confirmation dialog.
- Tests cover service/handler validation and a PostgreSQL integration path for confirmation, audit metadata and staff denial.

**Implemented in the authenticated-context batch:** the existing principal-authentication query now selects `schools.timezone` alongside the live staff principal. Authentication middleware attaches the exact value and a separate configured flag to the trusted request context. `/auth/me` returns `school_timezone` and `school_timezone_configured` for staff, and the frontend `AuthUser` type carries those fields. No extra per-request timezone query is introduced. An unresolved NULL timezone remains an empty/unconfigured context value and does not block sign-in or authentication. Platform Admin and Parent identities do not receive an implicit school timezone; Parent multi-school context still requires an explicit authorized school-selection design.

The authenticated context step is implemented in backend and API contract. Frontend workspace now receives the trusted values through `AuthUser` and a `SchoolTimezoneProvider`/`useSchoolTimezone` context. Consumers have not been switched yet; legacy date helper remains IST until all call sites are migrated. The first frontend date/time consumer inventory is recorded in `docs/product/SCHOOL-TIMEZONE-CONSUMER-INVENTORY-SUPPLEMENT-6.md`; it documents the hardcoded IST helper, shared DatePicker and page-level calendar/timestamp consumers without changing their behavior.

**Still not implemented:** frontend shared date/time provider consumption, tenant-local date helpers, DATE/timestamp consumer migration, SQL trigger/function migration, scheduler migration, and enforcement for unresolved schools. Existing NULL timezone rows remain unresolved. No IST consumer or historical date was changed.

Operational follow-up: run migration V95 and backend/frontend validation on the integration environment before relying on the onboarding change. The repository tools did not execute those test commands.


---

## Concurrency contract for timezone changes and tenant-local writes — finalized

The existing-school timezone update already locks the target `schools` row with `SELECT ... FOR UPDATE`, then performs the metadata update and audit insert in the same transaction. That serializes competing timezone changes. It does **not**, by itself, serialize an attendance/leave write against a timezone change: the current attendance and leave repositories do not yet acquire a shared lock on the school row.

The tenant-calendar migration must close that race explicitly.

### Required date-sensitive write protocol

1. The authenticated boundary resolves the exact school timezone once from the live principal query and builds the immutable `schooltime.Calendar`. Capture one UTC instant for the operation and derive one school-local DATE from it where a current-day comparison is needed.
2. At the beginning of the write transaction, before staff-profile row locks, attendance row locks, or leave/substitution advisory locks, acquire `SELECT timezone FROM schools WHERE id=$1 FOR SHARE`.
3. Compare the locked database timezone with the timezone identifier carried by the authenticated calendar. If it differs (including NULL/unresolved), abort with a stable retry/configuration error; do not continue using a stale request snapshot.
4. Hold the shared school-row lock until commit. A concurrent Platform Admin timezone change (`FOR UPDATE`) waits for the write to finish. If the metadata update commits first, the date-sensitive write sees the new timezone and must retry/re-authenticate rather than using the stale context.
5. Only after the shared school-row lock is acquired may the operation acquire its existing staff, attendance, leave, or advisory locks. Preserve the relative order of all existing non-school locks exactly as currently implemented.

### Required SQL guard contract

- SQL triggers must independently derive the authoritative timezone from `NEW.school_id` and the `schools` row, and fail closed when timezone is NULL or invalid.
- Trigger evaluation must occur in the same transaction as the write. The application-level shared school-row lock keeps the timezone stable for the complete transaction.
- Never use the DB session timezone, `CURRENT_DATE`, an untrusted session setting, a client-supplied timezone, or an implicit IST fallback.
- For multi-row writes, the transaction must hold one school shared lock before processing any row. Do not acquire the school lock inside a per-row trigger after the writer has already locked staff rows; that reverses the required lock order.
- For triggers that are also invoked by non-application SQL writers, the trigger still validates the row's timezone and current-day boundary. Those writers must follow the same school-first lock protocol if they can overlap a timezone metadata update.

### Lock-order acceptance tests

Add PostgreSQL integration tests with real concurrent transactions:

- Attendance transaction obtains the school `FOR SHARE` lock first; a concurrent timezone update blocks until attendance commits. The attendance operation uses the old timezone consistently.
- Timezone update obtains `FOR UPDATE` first and commits; a request carrying the old authenticated timezone subsequently fails the locked-timezone comparison and does not write.
- Concurrent leave approval and substitution slot creation still acquire their existing advisory/row locks in the same order after the school lock; both serialization directions remain deadlock-free.
- Bulk attendance acquires the school lock once before staff locks and preserves current-page-only staff scope and duplicate suppression.
- NULL timezone produces a stable configuration error for date-sensitive writes, without breaking authentication, non-date-sensitive profile reads, or date-only historical reads that do not need a "today" boundary.

### Migration consequence

Do not ship a trigger-only timezone patch. The SQL trigger, authenticated handler boundary, service/repository transaction protocol, and tests are one coordinated rollout unit. Until that unit is complete, keep existing IST guards and legacy date consumers unchanged. The reusable school-row lock/compare helper has now been added in `backend/internal/repository/school_timezone_lock.go`, with PostgreSQL integration coverage for matching, stale, unresolved and missing-school states in `school_timezone_lock_integration_test.go`. It is not wired into attendance or leave transactions yet. The next implementation slice is to wire it into one complete Staff Attendance operation end-to-end, then migrate the remaining attendance write paths and SQL guard as one coordinated unit before expanding to leave, student attendance, or substitution paths.


## Existing-school reconciliation readiness — dual-runtime validation

- The Platform school directory reports a timezone as validated only when the exact stored identifier passes both Go `time.LoadLocation` (with bundled `time/tzdata`) and PostgreSQL `pg_timezone_names`.
- A configured-but-invalid value remains visible as **Invalid identifier**; a NULL value remains **Unresolved**. Neither state is silently repaired or defaulted.
- The Platform Admin timezone page supports individual school selection, a human-entered reason, optimistic old-value checking, explicit confirmation for changing an existing value, and atomic update + audit.
- This is an operator-assisted reconciliation surface, not an automated bulk migration. No timezone may be inferred from a school name, code, browser locale, server location, or presumed Indian market.
- Before trigger enforcement, operators must review every school, obtain the authoritative school timezone from the school, save it through the audited endpoint, and verify that every active school is dual-runtime validated. Inactive schools should also be reviewed before enabling global fail-closed constraints unless a documented lifecycle exception is designed.
- Reconciliation evidence and rollout approval are operational prerequisites; the code does not currently record an independently verified evidence artifact. A valid identifier alone proves runtime support, not that the selected timezone is factually correct for that school.


## Platform audit history — timezone metadata visibility

The Platform Audit History API exposes a deliberately narrow `timezone_change` projection only for `platform.school.timezone.updated` events:
- `previous_timezone` (nullable for first-time reconciliation)
- `new_timezone`
- `reason`

The raw JSONB metadata object is never serialized to the Platform Admin client. Other event types continue to return no metadata projection. The audit page displays the old → new timezone and recorded reason alongside actor, action, school and timestamp. Integration coverage includes an extra unapproved `secret` metadata key to guard against exposing arbitrary JSON fields.

This makes the saved reason reviewable, but it does not independently prove that the school supplied the evidence. The reason remains an operator-entered audit record; any future attachment or verification workflow must have its own access controls and retention policy.


---

## Consolidated SQL migration and enforcement blocker audit — V1–V96

This audit reviewed the migration definitions that establish the current tenant date semantics. It is a source-level inventory, not a claim that the migrations were executed against a production database. No runtime migration or trigger behavior was changed in this batch.

### Existing foundations and active definitions

| Migration | Current date-sensitive behavior | Required tenant-timezone action |
|---|---|---|
| V17 | `student_enrollments.enrolled_at DATE DEFAULT CURRENT_DATE` | Remove session-dependent default in a new migration; require an explicit validated school-local DATE for new enrollment writes. Preserve existing DATE rows. |
| V20 | Original student attendance trigger uses session `CURRENT_DATE` | Superseded by V49/V82; retain as historical migration only. |
| V36 | Student physical details schema and validation triggers | Schema/history invariants remain; V49 later adds fixed-IST future-date CHECK. |
| V46 | Admission DATE must not be after enrollment DATE | Pure DATE-to-DATE invariant; no timezone conversion needed. |
| V49 | Student attendance trigger changed to fixed IST; DOB and physical measurement future-date CHECKs use fixed IST | Replace active trigger and redesign the two CHECK constraints safely; do not edit historical migration. |
| V58 | Staff attendance trigger uses fixed IST | Replaced by later function definitions, but remains the origin of the active trigger/function contract. |
| V60 | Substitution validation and staff/assignment lifecycle guards; several fixed-IST current/future checks and one session `CURRENT_DATE` login guard | Replace every effective guard in a coordinated migration, preserving lock ordering and DATE comparisons. |
| V67 | Replaces V60 login guard's session `CURRENT_DATE` with fixed IST | New active definition must use school-local date. |
| V72 | Leave approval vs substitution current/future guard uses fixed IST | Tenant-local current date; preserve stable slot advisory locks. |
| V80 | Replaces staff attendance date function with fixed-IST version while allowing future approved-leave projections | Keep canonical approved-leave exception. |
| V82 | Effective student attendance trigger retains fixed-IST future-date check and allows attendance before admission inside the same academic year | Replace active function while preserving academic-year/enrollment semantics. |
| V86 | Effective staff attendance trigger retains fixed-IST future-date check; canonical leave and partial-cancellation projection logic | Replace date boundary only; preserve canonical projection and partial cancellation behavior. |
| V87 | Assignment DATE backfill from historical `assigned_at AT TIME ZONE 'Asia/Kolkata'`; compatibility default and validation use IST | Do not rewrite historical DATE backfill; replace runtime default/current-date validation. |
| V88 | Active assignment and timetable/substitution dependency checks use fixed IST | Tenant-local current date; keep assignment/cover DATE comparisons. |
| V89 | Class-in-charge effective dates backfilled from historical timestamp in IST; validation uses fixed IST | Preserve historical DATE backfill; replace runtime current-date validation. |
| V90–V91 | Assignment end dependency and history guards | Recheck against V93 effective future-substitution guard; preserve history and end-date behavior. |
| V93 | Assignment revoke/end dependency uses fixed-IST `v_today` | Tenant-local date; preserve future-substitution protection. |
| V95 | Adds nullable timezone, deliberately no default/backfill/NOT NULL | Existing schools remain unresolved until explicit reconciliation. |
| V96 | Adds `school_local_date(school_id, instant)`, validates school and PostgreSQL timezone catalog, raises PZ001–PZ004 | Foundation only; no current trigger or application consumer uses it yet. |

### Constraint-specific blockers

1. **Student DOB and physical measurement (V49):** both are fixed-IST CHECK constraints. A PostgreSQL CHECK must not query `schools` for a cross-row timezone. A later migration must remove/replace the fixed-IST constraints and establish tenant-aware enforcement through a row trigger and/or a transactionally enforced application guard. The strategy must cover every writer, including direct SQL writers, and preserve the DOB 130-year lower bound and physical measurement future-date rejection.
2. **Enrollment default (V17):** `enrolled_at DEFAULT CURRENT_DATE` depends on the DB session timezone. New application writes should supply an explicit validated school-local DATE. A migration should remove the implicit default after all create paths are confirmed to supply the date; do not rewrite existing enrollments.
3. **Attendance triggers:** V82 is the effective student attendance function and V86 is the effective staff attendance function. V20 and V58 are historical origins, not separate runtime triggers to patch in place. New migrations must replace the currently effective functions without losing the later amendments.
4. **Assignment/substitution triggers:** effective definitions are distributed across V60, V67, V72, V87, V88, V89, V90, V91 and V93. The replacement migration must preserve trigger names/order, advisory lock order, row lock modes, leave overlap rules, assignment history, and V92's `FOR SHARE` deadlock correction.
5. **Archive:** application repository currently uses `GREATEST(CURRENT_DATE, enrolled_at)`; this is not a schema constraint but remains a session-timezone consumer. Replace with an explicit captured tenant-local DATE while preserving the future-enrollment clamp.

### Required activation sequence

**Gate 0 — ownership and inventory**
- Confirm every deployed writer, migration runner, scheduler and direct SQL integration.
- Verify all current application paths and effective triggers are inventoried; historical migrations are not edited.
- Confirm the external job/scheduler owner and how timezone changes invalidate/recalculate future schedules.

**Gate 1 — school reconciliation**
- Explicitly reconcile every existing school, including inactive schools unless a documented exception is approved.
- Obtain the authoritative timezone from the school; an IANA-valid value alone is not evidence of factual correctness.
- Verify exact stored identifier in both Go tzdata and PostgreSQL `pg_timezone_names`.
- Record operator, reason and independently reviewable evidence through an approved process. Do not auto-assign `Asia/Kolkata`.

**Gate 2 — coordinated application consumers**
- Migrate handlers/services/repositories and frontend current-date consumers to authenticated Calendar.
- Pass one captured UTC instant and derived local DATE per operation.
- Add the school `FOR SHARE` timezone snapshot guard before domain row/advisory locks; preserve existing lock order.
- Remove session-dependent defaults and update all read predicates that decide active/current/future authorization.
- Keep DATE and local recurring TIME fields as calendar values; keep event timestamps as UTC instants.

**Gate 3 — SQL enforcement**
- Add a new migration after V96 that replaces the effective V82/V86 functions and every current-date-dependent assignment/substitution/leave lifecycle function.
- Resolve timezone only from the affected row's `school_id`; use the same explicit statement/operation instant where a multi-row operation requires one shared boundary.
- Fail closed with distinct SQLSTATEs for missing school, unresolved timezone, invalid timezone and invalid instant.
- Replace V49's fixed-IST DOB/measurement CHECKs only after safe row-level enforcement exists.
- Preserve V82's before-admission-within-academic-year behavior and V86's canonical approved-leave/partial-cancellation semantics.

**Gate 4 — shadow validation and enablement**
- Shadow-compare legacy IST and tenant-local decisions for a representative period without changing write behavior.
- Review disagreements by school and correct the stored timezone only through audited reconciliation.
- Run cross-zone boundary tests and real concurrency tests for school timezone update vs attendance/leave/assignment/substitution writes.
- Enable fail-closed tenant-local enforcement only after every in-scope school is reconciled and all writers use the school-first lock protocol.
- If phased activation is necessary, use an explicit per-school rollout state with a safe transition contract; do not infer readiness from non-NULL timezone alone.

**Gate 5 — cleanup**
- Migrate external scheduled jobs and verify timezone-change rescheduling semantics.
- Search repository-wide for remaining fixed IST and session-date consumers; remove legacy compatibility wrappers only when caller count is zero.
- Run full backend integration, vet, frontend typecheck/build and relevant Playwright suites before removing the Draft/rollout gates.

### Current rollout verdict

- V95 timezone storage and explicit onboarding/update flows exist.
- Authenticated timezone context and Go/SQL calendar foundations exist.
- V96 SQL resolver is not yet wired into active triggers.
- Existing school reconciliation is not complete/verified by the code; all legacy NULL rows remain unresolved unless an operator has explicitly updated them.
- Effective attendance, leave, assignment and substitution SQL still contains fixed-IST boundaries.
- DOB/physical measurement fixed-IST CHECKs and V17 session-dependent enrollment default remain.
- Student/staff frontend and backend date consumers are only partially migrated.
- External scheduler ownership/implementation is still unverified.

**Conclusion:** tenant-wise dynamic timezone is not complete and tenant-local enforcement must not be activated yet. Keep existing behavior unchanged until the coordinated gates above are satisfied.


---

## Scheduler and notification implementation boundary

The current repository has no in-process scheduler, durable background queue, notification worker or external delivery-provider configuration. API startup only launches the HTTP server and graceful shutdown; the frontend toast helper is an in-browser action-feedback mechanism. Parent OTP/SMS and staff expiry reminders remain explicitly deferred. External scheduler infrastructure, if any, is not discoverable from this repository and requires deployment-owner confirmation.

Timezone rollout therefore must not invent or introduce a scheduler/provider as a prerequisite. Before any future scheduled school event feature is approved, define persisted local schedule intent, UTC execution semantics, DST gap/fold policy, idempotent delivery, durable retries, tenant isolation and timezone-change behavior. A timezone metadata change must not silently move already scheduled jobs: each job needs an explicit pinned-instant or follow-new-school-wall-clock policy, with audited recalculation of eligible future jobs only.

The detailed inventory and future acceptance contract are in `SCHOOL-TIMEZONE-CONSUMER-INVENTORY-SUPPLEMENT-6.md` under “Background jobs, notifications and scheduler ownership — implementation audit.”

---

## Student Attendance — coordinated tenant-calendar cutover slice

**Review point:** PR #8 head `d36d502be4320498e832b8c45cb166d8146cd1ac` (2026-12-09).  
**Runtime status:** legacy IST behavior intentionally remains active. This section records the exact first coordinated cutover; it does not enable tenant-local enforcement.

### Current implementation facts

- `backend/internal/repository/attendance_repository.go` still calls `schooltime.TodayDate()` in `validateAttendanceAcademicYearDate` and in Mark/Update past-vs-current permission classification.
- `attendanceSectionAllowed` uses fixed `Asia/Kolkata` bounds for class-in-charge effective dates.
- `ListAttendance` repeats those fixed-IST bounds in its class-in-charge visibility predicate.
- `backend/internal/handlers/attendance_handler.go` currently forwards the raw request context. It does not attach `middleware.SchoolCalendarFromContext` to List/Mark/Update.
- `backend/internal/services/attendance_service.go` is a transparent context-forwarding layer; it does not resolve timezone or capture an operation instant.
- The effective student attendance trigger is `public.validate_v20_attendance_record()` as last replaced by V82. Its future-date guard is fixed IST. V82 also deliberately allows attendance before admission when the attendance date remains within the enrollment's academic year; that exception is a product invariant and must survive.
- `schooltime.Calendar`, `WithCalendar`, `CalendarFromContext`, `middleware.SchoolCalendarFromContext`, and the repository school-row `FOR SHARE` timezone verifier already exist as reusable foundations. The repository verifier is currently scoped to Staff Attendance call sites; student attendance has not wired it.

### Required implementation, in one atomic rollout unit

1. **Handler boundary:** For date-sensitive List/Mark/Update, obtain the authenticated calendar from middleware context. Attach it to the operation context; never accept timezone from query/body/header. For unresolved schools, return the established configuration conflict instead of silently using IST. Historical DATE-only display can remain available where it does not need a current-day decision.
2. **Single operation instant:** Capture one UTC instant at the service boundary for each operation that classifies a requested date as past/current/future. Derive the local `YYYY-MM-DD` once with the attached Calendar and pass that same value through service/repository calls; do not call `time.Now()` separately in multiple layers.
3. **Write transaction lock:** In Mark and Update, acquire the school row `FOR SHARE` and compare the database timezone with the authenticated Calendar before taking the existing student/attendance row lock. Keep the lock until commit. Preserve the current Mark student-row serialization and Update attendance-row serialization after this first lock.
4. **Read authorization date:** In List, use the attached Calendar for explicit date validation and class-in-charge effective-date visibility. Do not introduce a per-row or per-query timezone lookup. If the list operation needs a live timezone consistency guarantee, resolve and validate it once at the repository boundary without creating an N+1 query.
5. **Repository contract:** Remove every fixed-IST reference from the student attendance repository's current-day decisions only after the handler/service context and school-lock protocol are wired. Do not change the meaning of academic-year DATE bounds, enrollment end dates, or before-admission-within-AY attendance.
6. **SQL migration:** Add a new migration after V96 replacing the effective V82 function. Resolve the timezone exclusively from `NEW.school_id` and `schools.timezone`; never use session timezone, client settings or a fallback. Preserve immutable identity checks, academic-year bounds, enrollment end-date protection and the before-admission-within-AY rule. Use stable PZ SQLSTATEs for missing school, unresolved/invalid timezone and invalid instant.
7. **Cross-writer safety:** Confirm all direct SQL writers and bulk paths before enabling the new trigger. The application transaction must take the school shared lock before domain locks; trigger code must not acquire a late school lock after the writer has taken student/attendance locks.
8. **Frontend:** Switch Student Attendance initial/current-day/past-future calculations to the authenticated school timezone provider. Keep selected `YYYY-MM-DD` values as DATE strings; do not convert them through UTC midnight. If timezone is unresolved, do not invent a Today value or browser/IST fallback.
9. **Tests:** Add Go tests with injected instants for Kolkata, Dubai, London and Los Angeles around each local midnight; test unresolved/stale timezone context; add PostgreSQL integration tests for the effective trigger and SQLSTATEs; add a real concurrent test for attendance Mark vs Platform Admin timezone update; retain archive/promotion lock-order and V82 before-admission regression tests; add frontend tests for boundary-day defaults and no fallback.

### Activation blocker

Do **not** ship only steps 1–6 as a partial runtime conversion. The existing-school reconciliation gate remains open, and other student/staff date consumers plus effective SQL triggers still use IST. The safe order is: complete the coordinated consumer migration and test suite; reconcile every in-scope school with authoritative evidence; shadow-compare legacy and tenant-local decisions; then activate fail-closed tenant-local enforcement. Until those gates are approved, leave the active V82 trigger and current application behavior unchanged.

### Completion checklist for this slice

- [ ] Handler attaches only authenticated school Calendar.
- [ ] One captured instant/local DATE is used per operation.
- [ ] Mark/Update take school `FOR SHARE` before existing domain locks.
- [ ] Repository has no fixed-IST current-day predicate.
- [ ] Effective SQL trigger uses `school_local_date` / authoritative school timezone and preserves V82 invariants.
- [ ] List class-in-charge visibility uses the same tenant-local date semantics.
- [ ] Student Attendance frontend has no IST/browser fallback.
- [ ] Cross-zone, stale-context, trigger, concurrency and regression tests pass.
- [ ] Global reconciliation/shadow gates are independently approved before activation.

---

## Student lifecycle — DOB, physical measurement and archive cutover

**Source review:** PR #8 head `ae0a3509a764a4fed0f26e4774a0f5085ed1b035` (2026-12-09).  
**Runtime status:** no lifecycle runtime behavior changed in this review. Existing IST/session-date behavior remains active until the complete Go + SQL + handler + test unit is ready.

### Confirmed code paths

| Domain | Current implementation | Tenant-calendar requirement |
|---|---|---|
| Student DOB | `student_basic_details_repository.go::SaveStudentBasicDetails` formats DOB as DATE, then compares against `schooltime.Today()` and `Today().AddDate(-130,0,0)` before opening the transaction. | Use one authenticated school Calendar and one captured operation instant. Keep DOB as DATE. Enforce future-date and 130-year lower bound against the same school-local date in application and database. |
| Physical measurement | `student_health_repository.go::SaveStudentPhysicalDetails` compares `measured_on` against `schooltime.TodayDate()` before opening the transaction. | Use authenticated school Calendar; retain `measured_on` as DATE and reject dates after the same captured school-local date. |
| Student archive | `student_profile_repository.go::ArchiveStudent` updates the student row, then closes active enrollments with `ended_at = GREATEST(CURRENT_DATE, enrolled_at)`. | Derive one explicit school-local archive DATE from the operation instant and pass it as a SQL parameter. Preserve the future-enrollment clamp and historical DATE rows. |

### V49 database enforcement blocker

V49 added fixed-IST future-date CHECK constraints for student DOB and physical measurement. PostgreSQL CHECK constraints cannot safely look up `schools.timezone` from another table. Do not attempt to put a cross-table subquery into a CHECK constraint, and do not use the database session timezone as a replacement.

A new migration after V96 must:

1. Inspect the exact currently active constraint names and definitions in the target schema before dropping/replacing them.
2. Replace the fixed-IST CHECK enforcement with row-level trigger enforcement (or another design that covers every writer, including direct SQL), using the affected row's `school_id`.
3. Resolve the authoritative IANA timezone only from `schools.timezone`; fail closed for missing school, NULL/unresolved timezone, invalid identifier and invalid instant using stable PZ SQLSTATEs.
4. Preserve the DOB maximum-age lower bound (130 years) and future-date rejection. Define the boundary explicitly as school-local DATE arithmetic; do not convert DOB to a timestamp.
5. Preserve physical measurement future-date rejection and all existing numeric/text/history constraints.
6. Ensure trigger execution cannot race a timezone metadata update. Application writes must take the school `FOR SHARE` lock before the student row lock; trigger code must not acquire a late school lock after the student row has already been locked.
7. Add integration coverage for all direct table write paths and the new trigger behavior before activating tenant-local enforcement.

### Required transaction and lock order

For DOB save, physical measurement save and archive, the safe order is:

1. Begin transaction and perform the existing permission checks.
2. Obtain the immutable authenticated Calendar from trusted request context; capture one UTC operation instant at the authorized boundary.
3. Acquire the shared school timezone row lock and compare its timezone with the request snapshot. If NULL, invalid or stale, abort without changing data.
4. Derive one local DATE from the captured instant. Perform DOB/measurement/archive date validation using that value.
5. Only then acquire the existing student row lock and continue the current transaction.
6. Preserve all existing enrollment row update order, attendance history, audit writes and atomic commit behavior.

For archive, keep the existing student-before-enrollment lock order after adding the school lock first. Continue to set `ended_at = GREATEST(archive_local_date, enrolled_at)`; this is necessary for future-dated admissions archived before their first enrollment day. Do not replace it with a plain archive date.

### Read and write boundaries

- Sensitive profile reads that only return stored DOB or measurement DATE values do not need a current-day calculation; do not add unnecessary timezone queries to those read paths.
- Save operations are date-sensitive and must reject unresolved/stale timezone context before changing rows.
- Do not move only the Go comparison to tenant-local time while leaving V49 fixed-IST CHECKs active: a school-local valid date could be rejected by SQL, or a Go-accepted future date could be rejected differently at the database boundary.
- Do not change admission DATE, enrollment DATE, measurement DATE, DOB DATE or historical archive/enrollment DATE values during migration.
- Do not change timestamp storage/display rules as part of this DATE-only cutover.

### Acceptance tests

- DOB: future date rejected/valid today accepted according to tenant-local date in Kolkata, Dubai, London and Los Angeles; 130-year lower bound tested at leap-day and year-boundary cases; invalid/unresolved/stale timezone rejected.
- Physical measurement: future local date rejected, today and historical dates accepted, date-only values survive Go/PostgreSQL round trips unchanged.
- Archive: operation instant around local midnight yields correct local `ended_at`; future `enrolled_at` remains clamped; already archived retry remains idempotent; attendance history is untouched.
- Concurrency: timezone update waits behind each lifecycle write's school shared lock; a stale request after timezone update commits is rejected before student/enrollment locks.
- Database: V49 replacement trigger tests verify school-scoped timezone lookup, NULL/invalid timezone SQLSTATEs, 130-year DOB rule, future DOB/measurement rejection, and direct SQL writer coverage.
- Regression: preserve current student-before-enrollment lock order and run existing archive, promotion, admission, physical measurement, DOB and attendance lifecycle integration tests.

### Activation gate

Do not enable these three paths independently of Student Attendance and the remaining student lifecycle consumers. The V49 constraint replacement, application transaction guards, and all relevant writers must be deployed together. Existing-school timezone reconciliation and shadow comparison remain mandatory global rollout gates. Until then, retain legacy behavior and do not infer `Asia/Kolkata` for unresolved schools.

### Completion checklist

- [ ] DOB save validates from authenticated Calendar after school lock and before student row lock.
- [ ] Physical measurement save validates from the same operation-local DATE after school lock and before student row lock.
- [ ] Archive uses an explicit captured school-local DATE parameter, preserving `GREATEST` future-enrollment semantics.
- [ ] V49 fixed-IST DOB/measurement CHECKs are replaced with tenant-aware all-writer enforcement.
- [ ] No cross-table timezone lookup is placed inside a CHECK constraint.
- [ ] Existing DATE values, history, audit atomicity and student/enrollment lock ordering remain intact.
- [ ] Multi-timezone, unresolved/stale-context, direct SQL and concurrency tests pass.
- [ ] Global reconciliation and shadow gates are approved before tenant-local enforcement.

---

## Staff Attendance and Leave — remaining tenant-local date cutover

**Source review:** PR #8 head `d85f492af813fa863138dc5ac776c684d703de0b` (2026-12-09).  
**Runtime status:** Staff Attendance already carries authenticated Calendar context and checks the school timezone row in write transactions, but its date decisions still use fixed IST. Staff Leave has not yet been connected to that Calendar/lock protocol. No runtime behavior is changed by this audit.

### Staff Attendance — partial foundation, not yet tenant-local

The following existing foundations are present:

- `staff_attendance_handler.go` obtains `middleware.SchoolCalendarFromContext`, attaches it with `schooltime.WithCalendar`, and uses it to default omitted daily date/month query parameters.
- `lockStaffAttendanceSchoolTimezone` acquires the school row `FOR SHARE`, validates the database timezone and compares it to the authenticated Calendar.
- The guard is wired into all six attendance writes: Mark, MarkLeave, UpdateLeave, Update, MarkBulkMixed and MarkBulk.
- The school timezone lock is acquired before the staff timeline/profile/attendance/leave locks in those write paths.

**Remaining fixed-IST decisions in `staff_attendance_repository.go`:**

- Mark and MarkBulk: choose `staff.attendance.mark` vs `staff.attendance.correct_past` from `schooltime.TodayDate()` before transaction/authorization; future-date validation also compares to that value.
- MarkLeave: future-date validation uses `schooltime.TodayDate()`.
- UpdateLeave: both the initial observed-date authorization classification and the post-lock recheck use `schooltime.TodayDate()`.
- Update: post-lock past/current permission classification uses `schooltime.TodayDate()`.
- MarkBulkMixed: permission classification is derived from `schooltime.TodayDate()` before the transaction.
- The SQL V86 effective staff-attendance trigger still enforces future-date rules with fixed IST. It must be replaced in the same rollout unit; do not switch only repository comparisons.

**Required implementation:** use the Calendar from trusted operation context and a single captured UTC instant per request. Derive one local DATE and use it consistently for permission selection, future-date validation and post-lock rechecks. For Mark/MarkBulk/MarkBulkMixed, move date-dependent permission selection inside the transaction after the school timezone shared lock; preserve permission semantics and ensure authorization still occurs before domain locks. For Update/UpdateLeave, preserve current timeline advisory lock → profile/attendance row lock order, while taking the school lock first. Keep staff joining-date and employment-end-date checks as DATE comparisons; do not reinterpret their stored values as instants.

### Staff Leave — missing authenticated Calendar and school lock

**Confirmed current behavior in `staff_leave_repository.go`:**

- Leave request creation validates start date against `schooltime.TodayDate()` inside the transaction, but it does not obtain the authenticated Calendar or call `lockAndVerifySchoolTimezone`.
- Approved leave cancellation uses `schooltime.TodayDate()` to decide whether cancellation is allowed, to calculate `cancelled_start_date`, and to choose full vs partial cancellation.
- Leave decision and cancellation workflows use a per-staff advisory timeline lock before locking the leave request. Preserve this lock order.
- Employment profile checks use `FOR SHARE` and joining/employment DATE boundaries. Preserve these checks and their order after the new school lock.
- Leave request DATE ranges, partial-cancellation DATEs, holiday DATEs and academic-year bounds remain DATE-only.
- Leave audit timestamps such as `created_at`, `decided_at`, `cancelled_at` are instants; existing timestamp display uses the school timezone helper on the frontend and should remain separate from DATE formatting.

**Required implementation:**

1. Attach authenticated Calendar context at the staff-leave handler/service boundary for date-sensitive create/cancel operations. Never accept timezone from client input.
2. Add a leave-specific school timezone guard using the shared `lockAndVerifySchoolTimezone` helper. Acquire school `FOR SHARE` immediately after authorization and before the per-staff advisory lock, profile `FOR SHARE` or leave-request row lock.
3. Capture one operation instant after authorization and derive one local DATE. Use that exact DATE for backdating validation and cancellation classification/range calculations.
4. On cancellation, keep the original intent/state recheck and advisory timeline lock protocol. The school lock must be acquired before the timeline lock; after waiting, re-read and revalidate the leave request without reversing the established lock order.
5. Review every date-sensitive write path (create, approve/decline if date-dependent, cancel pending, cancel approved/partial) and direct SQL trigger path. Add school locking only where a current-day decision or timezone-sensitive trigger requires it; avoid unnecessary timezone lookups on read-only lists and static holiday DATE CRUD.
6. Keep holiday and leave ranges within the academic-year DATE boundaries; do not shift DATE values through UTC or timestamps.

### Coordinated SQL and tests

- Replace effective V86 staff-attendance trigger fixed-IST current-day logic with authoritative `schools.timezone` resolution keyed by affected row `school_id`, using the shared SQL local-date resolver and stable PZ SQLSTATEs.
- Audit all staff-leave SQL triggers/functions for `CURRENT_DATE`, `NOW() AT TIME ZONE 'Asia/Kolkata'` and fixed-IST predicates before enabling tenant-local enforcement. Preserve V72 leave approval/substitution constraints, V94 lock scope and timeline concurrency semantics.
- No trigger may rely on database session timezone or acquire a late school lock after the application has taken staff/attendance/leave locks.
- Add injected-instant tests for Kolkata, Dubai, London and Los Angeles around local midnight for all six attendance write paths and leave create/cancel paths.
- Add PostgreSQL integration tests for V86 replacement, direct SQL writes, unresolved/invalid school timezone SQLSTATEs, and concurrent Platform Admin timezone update vs attendance/leave mutations.
- Add regression tests proving bulk operations remain limited to their existing current-page payload (maximum 50) and leave cancellation still distinguishes future, same-day, past and partial ranges.
- Frontend defaults/current-day indicators must use authenticated tenant timezone. Selected attendance/leave dates remain `YYYY-MM-DD`; when timezone is unresolved, no IST or browser fallback is allowed.

### Activation gate

Do not enable Staff Attendance and Staff Leave tenant-local semantics until their Go paths, effective SQL triggers/functions, direct writers, frontend current-day consumers and concurrency tests are migrated together. Global school-timezone reconciliation and shadow comparison remain mandatory. Keep current IST behavior active until that gate is approved.

### Completion checklist

- [ ] Six Staff Attendance write paths derive permission/future-date decisions from one authenticated Calendar instant.
- [ ] V86 effective trigger uses authoritative school timezone.
- [ ] Staff Leave create and approved/partial cancellation use authenticated Calendar and school shared lock.
- [ ] Staff Leave school lock precedes advisory timeline/profile/request locks without changing their relative order.
- [ ] All current-day SQL in staff leave/attendance has been audited; no session-timezone fallback.
- [ ] DATE ranges, joining/employment eligibility, holiday AY bounds and partial cancellation behavior remain unchanged.
- [ ] Frontend has no fixed-IST current-day behavior for staff attendance/leave.
- [ ] Multi-zone midnight, direct SQL, stale context, concurrency and regression tests pass.
- [ ] Global reconciliation and shadow rollout gates are approved before activation.

---

## Staff attendance/leave frontend consumer audit

**Reviewed at PR #8 head `5f7fc8e6bdded9dc871774aa5b0eaa75c12d2c98`.** This is a source audit only; no frontend runtime changes in this commit.

### Staff Attendance Workspace

File: `frontend/src/features/school-admin/components/StaffAttendanceWorkspace.tsx`

- Imports and calls legacy `schoolDateValue()` for the initial `today`, selected attendance date, and month.
- Computes `past = date < today`; this directly chooses mark/correct-past and same-day update permissions.
- Uses `today` as the DatePicker maximum for daily and monthly views.
- Uses the same value to classify holiday ranges as past/upcoming.
- It does not read `useSchoolTimezone()` or the authenticated SchoolTimezone context.
- Calendar arithmetic for weekday/Sunday and month boundaries uses explicit UTC construction from DATE strings; that is calendar arithmetic, not a timezone instant conversion, and should remain date-only.

**Cutover requirement:** replace the legacy IST-derived current date with the authenticated school Calendar value, and make the workspace explicitly handle unresolved timezone. Do not initialize a permanent state value from a null/unresolved timezone and leave it stale when authentication context becomes available. Keep user-selected dates stable when the timezone context refreshes; only reset/clamp defaults under an explicit, tested policy. The DatePicker max, past/current permission state, holiday upcoming/past grouping and default month must all derive from the same tenant-local DATE.

### Staff Leave Workspace

File: `frontend/src/features/school-admin/components/StaffLeaveWorkspace.tsx`

- It already reads `useSchoolTimezone()` for timestamp formatting.
- Its `todayDate` still comes from legacy `schoolDateValue()` (fixed IST).
- Leave request minimum date, past-date validation, cancellation eligibility, partial-cancellation preview and approved-leave action visibility all depend on that `todayDate`.
- Joining date, employment end date, leave ranges, cancellation ranges and holiday/academic-year dates are DATE strings and should continue to be compared/formatted as DATE values.
- Audit/decision/creation/cancellation timestamps remain instants and should continue to use `formatSchoolTimestamp(value, timeZone)`; unresolved timezone must not silently fall back to browser/IST.

**Cutover requirement:** use a single authenticated tenant-local current DATE for every leave eligibility/cancellation UI decision. If timezone is unresolved, do not show an IST-derived min date or present an action as eligible based on a guessed current day; show an explicit unresolved state and rely on server rejection only as a secondary safeguard.

### Trigger identity clarification

The effective staff attendance future-date trigger is replaced in `000086_staff_leave_partial_cancellation.up.sql` (function `public.validate_staff_attendance_date()`), not in a standalone migration named for the trigger. V86 also updates canonical partial-leave cancellation behavior. The timezone migration must replace this effective function while preserving the V86 allowance for future approved-leave projections and its canonical leave-link validation. Do not treat the V86 migration filename as evidence that it is only a leave-cancellation migration.

### Coordinated UI acceptance tests

- Workspace initial day/month in at least Kolkata, Dubai, London and Los Angeles when the same UTC instant falls on different local dates.
- Midnight rollover updates current-day eligibility without changing an already selected historical date.
- Unresolved timezone does not produce an IST-derived date, past/current permission classification or misleading enabled action.
- Leave request minimum date and cancellation preview agree with backend local-date decisions.
- Holiday past/upcoming grouping uses tenant-local today but holiday DATE values remain unchanged.
- Timestamp columns remain school-timezone formatted while DATE-only columns never shift.

---

## Staff Attendance Go cutover — first repository slice implemented

**Implementation commits:** `cd54fce`, `0dfe935`, `a839cb6`, `000bc34`, `82d4543`, `d4db767`.

The six repository write paths now derive a single local `today` value from the authenticated Calendar context and one captured UTC instant per operation:

- `Mark`
- `MarkLeave`
- `UpdateLeave`
- `Update`
- `MarkBulkMixed`
- `MarkBulk`

The previous `schooltime.TodayDate()` fixed-IST calls have been removed from `staff_attendance_repository.go`. The four create/bulk paths pre-check both mark and past-correction permissions, acquire and verify the school timezone `FOR SHARE` lock, then select the required permission using the tenant-local date. This preserves authorization-before-school-lock ordering while preventing a date-specific permission decision from being made against a timezone snapshot that the transaction has not yet verified. Update and UpdateLeave continue checking both scopes before the school lock and reclassify the observed/relocked record date against the same captured tenant-local date.

Added deterministic unit coverage for Kolkata, Dubai, London and Los Angeles date boundaries, plus rejection when the authenticated Calendar is absent.

**Important incomplete gate:** V86's effective `validate_staff_attendance_date()` trigger still uses fixed IST. The frontend Staff Attendance Workspace still initializes `today` with legacy `schoolDateValue()`. Staff Leave repository paths remain fixed IST and do not yet carry the authenticated Calendar lock. Therefore this repository slice is not a complete tenant-local Staff Attendance activation and must not be treated as one. Keep the V86 trigger and frontend behavior unchanged until the coordinated SQL + frontend + leave cutover is complete.

**Validation status:** GitHub Actions is the authoritative CI signal for this branch; no local Go test execution is claimed by this change. CI status must be checked on the latest PR head before calling this slice validated.




V100 removes the `student_enrollments.enrolled_at DEFAULT CURRENT_DATE` session-dependent default. Repository admission, enrollment and promotion writers already pass an explicit DATE; the academic foundation integration fixture was updated to do the same and now asserts the column has no default. This prevents future direct SQL or newly added application writers from silently inheriting the database session calendar.



V102 updates the V87 Subject Teacher and V89 Class In-charge insert triggers. Legacy/direct SQL inserts that omit `effective_from` now clamp the affected school's local date to the selected Academic Year's boundaries. Each trigger locks the school row `FOR SHARE` before deriving the date. The historical V87/V89 backfills from `assigned_at` are preserved exactly; they are historical DATE values and are not reinterpreted.

The assignment repository now resolves the authenticated Calendar and locks/verifies the school timezone before date-sensitive writes. Legacy creation calls explicitly derive and pass a clamped school-local `effective_from`; revoke eligibility, the assignment-end-today rule, replacement-teacher effective-date eligibility, and future-substitution dependency previews use one tenant-local date snapshot. PostgreSQL integration assertions cover V87/V89 trigger definitions.

## Assignment, timetable and substitution guard cutover — V101

- The V88 weekly timetable assignment guard now obtains a `FOR SHARE` lock on the affected school and resolves today's date through `school_local_date(NEW.school_id, statement_timestamp())`. It still requires an ongoing teacher-subject assignment effective on the school-local date.
- The V93 assignment-end/revocation dependency guard now resolves the affected school's local date while retaining its existing assignment-row serialization and replacement-assignment exception.
- V101 preflights every existing school for an explicitly configured, valid IANA timezone before replacing either trigger function. It does not change DATE columns or historical substitution dates.
- Staff substitution create/cancel repository writes now resolve the authenticated Calendar and lock/verify the school's timezone before domain row locks. Cancellation eligibility and its conditional UPDATE use the same captured school-local date. Actual cancellation timestamps remain UTC instants.
- The substitution handler forwards middleware-authenticated Calendar context and returns HTTP 409 when timezone is unresolved or the authenticated timezone snapshot is stale.
- The substitution workspace derives its default month, completed/scheduled status and cancellation eligibility from the tenant timezone. When timezone is unresolved it does not infer today's date; users can still select a manual history range, while date-dependent status and cancellation actions are withheld.
- PostgreSQL integration fixtures now configure an explicit timezone, and repository tests attach a matching Calendar. Boundary tests cover Dubai, London and Los Angeles; V101 integration tests assert that both guards use `school_local_date` and a school-row lock.

The recurring timetable, assignment effective dates, substitution cover dates and audit timestamps retain their existing data types and history semantics. This cutover changes only the definition of "today" for tenant date eligibility.

## Student identity, enrollment, health and archive cutover — V99

The following student date consumers now use the authenticated school Calendar:

- Student admission/enrollment UI derives its initial date from the configured IANA timezone. If timezone is unresolved, it does not silently default to IST, browser date or academic-year start; admission/enrollment submissions are blocked with an explicit configuration message.
- Student DOB validation uses one school-local date snapshot and retains the 130-year lower boundary. It runs after authorization and after the school timezone `FOR SHARE` verification lock, before the student row lock.
- Physical measurement date validation uses the same tenant-local date and lock order. Medical details without date semantics do not acquire a timezone dependency.
- Enrollment directory/history class-in-charge visibility checks use the authenticated tenant-local date instead of fixed IST.
- Student archive computes the enrollment `ended_at` from one tenant-local date snapshot. It preserves the existing student-before-enrollment lock order, enrollment history, and the future-admission clamp; the school timezone lock is acquired before the student row lock.
- The academic handler bridges the middleware-authenticated Calendar into repository contexts. Missing timezone is never replaced with a browser or IST fallback.
- V99 replaces V49's fixed-IST DOB and physical-measurement CHECK constraints with row-level triggers. Each trigger resolves timezone using the affected row's `school_id` and takes a school `FOR SHARE` lock so direct SQL writers serialize against concurrent Platform Admin timezone changes. V99 has a preflight requiring all existing schools to be explicitly reconciled first.

PostgreSQL integration tests now assert tenant-local trigger definitions and attach the school Calendar for repository operations. Student DATE values remain DATE values and are never converted to instants.

**Scope note:** the student paths listed above are implemented and their migration/trigger behavior is exercised by the backend CI migration and PostgreSQL integration job. Other student-facing modules not listed here still require their own consumer audit.

## Student Attendance tenant-calendar cutover — V98

**Implementation commits:** `490db66`, `df4fddf`, `e84ad43`, `6a0972b`, `63f0b9c`, `9e3e933`, `38c75a2`.

The Student Attendance repository and HTTP handler now use the authenticated tenant Calendar:

- List, mark and update capture one UTC instant and derive the school's local date from the authenticated IANA timezone. Future-date validation and class-in-charge effective-date checks use that date rather than IST or the PostgreSQL session timezone.
- Mark and update check attendance permissions before resolving target records, then acquire the school's `FOR SHARE` timezone verification lock before student/enrollment/attendance domain locks. A stale authenticated timezone fails closed.
- The handler bridges the middleware-authenticated Calendar into the service/repository context. Missing timezone context is not replaced with IST or browser time; date-sensitive operations return a conflict.
- Attendance DATE values, academic-year boundaries, enrollment end-date checks, and the V82 rule allowing attendance before admission within the same academic year are preserved.
- V98 replaces the V82 database trigger function without changing its trigger binding. It keeps the academic-year and enrollment-end safeguards, uses `school_local_date(NEW.school_id, statement_timestamp())`, and serializes direct SQL attendance writes against concurrent school timezone updates with a school-row `FOR SHARE` lock.
- V98 has the same explicit unresolved-school preflight as V97. Its down migration restores the V82 fixed-IST trigger function. The V98 preflight is a deployment gate; do not run it until every existing school has an explicitly reconciled IANA timezone.

Unit coverage checks Kolkata, Dubai, London and Los Angeles calendar boundaries and missing-context fail-closed behavior. PostgreSQL integration coverage checks the installed trigger definition and academic-year/future-date boundaries.

The Student Attendance page now derives its default/current date and past/future decisions from `SchoolTimezoneContext` and `schoolDateValueForTimezone`. If the timezone is unresolved, it does not default to IST or browser date, does not request attendance records, blocks writes, and explains that Platform Admin configuration is required. Academic-year DATE bounds remain date-only.

**Validation update (2026-12-09):** V98 is applied as part of the full migration chain in the successful backend CI job, and PostgreSQL integration tests passed. Student identity, health-measurement and archive paths are documented separately above. This does not imply whole-project timezone completion.

## V97 staff-attendance SQL trigger cutover

Migration `000097_use_school_timezone_for_staff_attendance_date` now replaces the effective V86 `validate_staff_attendance_date()` trigger function with a call to `public.school_local_date(NEW.school_id, statement_timestamp())`.

- The trigger resolves timezone from the affected attendance row's tenant, not the PostgreSQL session timezone.
- V86's approved future-leave projection exception is retained exactly: only a canonical approved leave row within `start_date..effective_end_date` can be projected into the future.
- The trigger remains attached under its existing trigger name; no trigger recreation or lock-order changes are introduced.
- The migration has a preflight that aborts with SQLSTATE `PZ002` if any existing school has a missing, blank, whitespace-padded, or PostgreSQL-invalid timezone. This deliberately makes explicit Platform Admin reconciliation a deployment prerequisite rather than silently enabling fail-closed behavior for unresolved tenants.
- The down migration restores the V86 fixed-IST function body, including the effective-date projection exception.

Integration coverage checks the installed trigger function, exercises school-local date resolution for Kolkata, Dubai, London and Los Angeles at the same UTC instant, changes a tenant from UTC+14 to UTC-12 and confirms an existing attendance date is then rejected by the real UPDATE trigger, and verifies the unresolved-timezone preflight rejects an unresolved school.

**Cutover boundary:** V97 is only the SQL enforcement portion. Staff Attendance frontend defaults and Staff Leave service/repository date checks have since been migrated in the later sections below. The successful backend CI run on 2026-12-09 validates the current migration chain and backend integration suite; frontend Playwright remained in progress at the time of this update. This is still not whole-project timezone completion.

## Staff Leave request write cutover — authenticated tenant calendar

**Implementation commits:** `f40d3ec`, `5924fe7`, `5180826`, `5ff394e`, `79b7803`.

The Staff Leave request mutation paths now use the authenticated school Calendar instead of the legacy `schooltime.TodayDate()` fixed-IST helper:

- `CreateRequest`: backdating validation uses the tenant-local date.
- `Decide`: approval/rejection takes the verified school timezone lock before reading/locking the request or acquiring the per-staff advisory timeline lock. Approved attendance projections remain in the same transaction.
- `Cancel`: captures one tenant-local date and verifies the school timezone before reading the request or taking the per-staff timeline lock. Partial cancellation still preserves historical leave rows and removes only the cancellation range projections.
- The authenticated Calendar is passed from the Staff Leave HTTP handler; it is never selected from request payloads, query parameters, browser timezone, or DB session timezone.
- Each operation captures one UTC instant and carries the matching Calendar timezone identifier to `lockAndVerifySchoolTimezone`. The school row `FOR SHARE` lock is acquired before staff timeline/advisory/profile/request locks, so a concurrent Platform Admin timezone update either waits or causes a stale snapshot conflict.
- Handler maps unresolved, invalid, or changed timezone context to HTTP 409.
- Unit tests cover tenant-local date boundaries for Kolkata, Dubai, London and Los Angeles and reject a missing authenticated Calendar. Handler tests now supply authenticated timezone context. Existing leave workflow integration fixture already sets the school timezone and attaches its Calendar.

**Not yet complete:** This slice covers Staff Leave request create/decide/cancel. Holiday mutation/read date policies, attendance-to-leave correction paths, frontend current-day/backdating decisions, and all other project domains remain separate rollout work. Keep date-only columns as DATE and do not infer instants from them.

### Staff Leave frontend local-date cutover

The Staff Leave workspace now derives its current date from the authenticated school timezone via `schoolDateValueForTimezone`, not the deprecated fixed-IST wrapper. Request date-picker minimums and client-side backdating checks use that same tenant-local date. Approved-leave cancellation visibility, cancellation eligibility and confirmation preview also use it.

When timezone is unresolved, the workspace shows an explicit status message, does not infer IST/browser-local today, blocks new leave requests and date-sensitive approved-leave cancellation, but continues to permit pending-request cancellation because that path does not depend on calendar date. The backend remains authoritative and fail-closed. The holiday calendar's academic-year date policy is not changed by this slice.


---

## Implementation progress — academic assignments, substitutions and timetable

**Reviewed branch head:** `d7d2637f84b9ef6534132001de886c5912d1ef55`  
**Date:** 2026-12-09

The academic assignment lifecycle now has explicit school-calendar handling in its application write paths:

- Subject Teacher assignment creation, revoke/end and timetable-resolution operations resolve the authenticated school's calendar once, then verify/hold the school timezone row lock before assignment, timetable or dependency locks.
- Permanent Class In-charge assignment lifecycle operations use the same explicit school calendar snapshot.
- Staff substitution create/cancel operations use the school-local date snapshot and verify the timezone lock before slot/dependency locks.
- The substitution workspace derives its current date, default month window, status and cancellation eligibility from the authenticated school timezone. An unresolved timezone blocks date-sensitive actions; it does not fall back to IST or browser time.
- V101 replaces the V88 weekly timetable assignment guard and V93 future-substitution guard with school-local date logic. V102 makes omitted assignment effective-from dates tenant-local for both Subject Teacher and permanent Class In-charge records. Both migrations fail closed unless every existing school has an explicitly reconciled, PostgreSQL-valid timezone. Historical V87/V89 backfills are not rewritten.
- Timetable period edits and reorders now resolve the school calendar and lock/verify the timezone before acquiring the period-set advisory lock and timetable entry/period locks. Active substitution protection compares cover dates against the tenant-local today value rather than a fixed IST expression.

The date-only fields remain SQL DATE values; historical assignment and substitution dates are not shifted. The recurring weekly timetable has no occurrence date, so its existing dependency-resolution restrictions remain unchanged.

**Validation update (2026-12-09):** the backend CI run on head `33e68498584b91e87b90de678bac32946b61648f` passed. Frontend TypeScript/Vite build passed; Playwright acceptance was still running. The previous integration-test fixture issues were corrected in commits `40f7dca4d6010776055032300b15a437af704157` and `33e68498584b91e87b90de678bac32946b61648f`.


### Student Attendance and archive lifecycle verification

- Student Attendance handlers attach the authenticated `SchoolCalendar` to the operation context; repository list/mark/update paths fail closed when it is unavailable and classify current/past dates from one tenant-local snapshot.
- Attendance mark/update transactions verify and hold the school's timezone row lock before locking student or attendance rows. The SQL trigger introduced by V98 independently enforces the affected school's local current date for direct SQL writers.
- V98 preserves the approved V82 eligibility contract: the selected academic-year range and enrollment end date are enforced, but admission date is not used as an attendance start boundary. Attendance remains a DATE value.
- Student archive resolves the same authenticated calendar, locks/verifies the timezone before changing the student, and closes active enrollments with the captured tenant-local date. Existing enrollment and attendance history is retained; future-dated enrollment starts are protected by `GREATEST(local_today, enrolled_at)`.
- Integration coverage checks the tenant-local trigger definition, academic-year/future-date boundaries, and archive closure using `public.school_local_date(...)`.

These paths are covered by the successful backend CI run on 2026-12-09, including the full migration chain and PostgreSQL integration suite.


### Frontend staff date-consumer migration

**Reviewed:** 2026-12-09

- Staff Attendance Workspace now derives its initial day/month from the authenticated school's IANA timezone. Daily/monthly attendance, leave and holiday queries remain disabled until the timezone is configured; date controls are disabled and the page explains the prerequisite rather than silently using IST/browser time.
- Staff Operational Reports initializes the month from the tenant-local date. Attendance and leave report queries, and active assignment status queries, are gated on a configured timezone. The assignment report classifies active Subject Teacher/Class In-charge records against the same school-local current date.
- Teacher Assignments uses the tenant-local current date for status, create defaults, end-date restrictions, and replacement start-date calculations. Revocation timestamps are displayed in the school timezone. Date-sensitive create/end controls are unavailable while timezone configuration is unresolved.
- These are frontend display and interaction protections; backend transaction-level timezone validation remains authoritative.

**Validation update (2026-12-09):** backend CI passed. Frontend TypeScript/Vite build passed and Playwright acceptance was still running.

### Frontend student/staff profile date-consumer migration

**Implementation commits:** `d0dd312`, `2e052bd`, `15ae04f`, `dc8ae60`.

- Staff Academic Assignments profile cards classify Scheduled/Active/Expired records using the authenticated school's IANA timezone. If the timezone is unresolved, the status is explicitly unavailable rather than inferred from IST. Effective dates use DATE-only formatting; assigned/revoked timestamps use school-timezone timestamp formatting.
- Student Basic Details derives DOB picker bounds from the tenant-local current date and the 130-year lower bound. The DOB picker is unavailable until the school timezone is configured; other non-date profile fields remain editable.
- Student Health physical-measurement dates use the tenant-local current date for future-date validation. Date entry and saving physical measurements are unavailable while timezone configuration is unresolved; medical notes remain independent of this calendar requirement.
- Student Promotion initializes its date from the tenant-local current date and blocks the date-sensitive promotion until the school timezone is configured. Academic-year and source-enrollment DATE boundaries remain unchanged.
- These changes preserve DATE-only calendar values and do not convert them through browser timezone or UTC instants.

**Validation update (2026-12-09):** backend CI passed; frontend TypeScript/Vite build passed and Playwright acceptance was still running.

### Staff ID card date-consumer migration

**Implementation commit:** `79fb0bc`.

- Staff joining dates in printed ID cards are rendered as DATE-only values through the shared school date formatter; no fixed IST timestamp conversion is applied.
- Optional ID-card validity date uses the authenticated tenant-local current date as its minimum.
- If timezone configuration is unresolved, setting an expiry date is disabled with an explanation. Printing cards without an expiry date remains available because it does not require a calendar calculation.

**Validation update (2026-12-09):** backend CI passed; frontend TypeScript/Vite build passed and Playwright acceptance was still running.

### Dashboard and student-family timestamp consumers

**Implementation commits:** `4714a49`, `eee9efd`, `7e569f4`, `e6bdf27`.

- School dashboard greeting hour and displayed date now use the authenticated school's IANA timezone. When timezone is unresolved, the dashboard uses a neutral welcome and explicitly indicates that the school timezone is not configured; it does not display a browser-local date.
- Guardian relationship revocation timestamps are formatted as instants in the school timezone, preserving the original timestamp and avoiding browser-local display drift.
- Staff ID-card joining dates remain DATE-only; optional validity-date minimum uses tenant-local today. Printing without an expiry remains available if timezone is unresolved.
- Staff substitution date labels and monthly attendance date arithmetic inspected in this batch use explicit UTC only to format or calculate DATE-only calendar values; they are not instant-to-local conversions.

**Validation update (2026-12-09):** backend CI passed; frontend TypeScript/Vite build passed and Playwright acceptance was still running. No local test execution is claimed.

### Shared DatePicker calendar arithmetic migration

**Implementation commits:** `f2c37c1`, `8b4f669`.

- Date-only parsing, validation, month/day arithmetic, keyboard navigation, bounds comparisons, and calendar labels now use UTC calendar fields. These are neutral calendar primitives, not UTC instants; emitted values remain `YYYY-MM-DD`.
- Selected date and month labels explicitly format with `timeZone: UTC`, so browser timezone offsets cannot shift the selected calendar day in the trigger or accessibility labels.
- If the tenant timezone is unresolved, the browser's current date is used only to choose the initial visual month; it is not returned, marked as today, or used as a default date.
- The remaining browser-local date getters in DatePicker are isolated to that unresolved-timezone visual-month initialization.

**Validation:** source inspection confirms no browser-local date arithmetic remains in selected-date parsing, navigation, comparison, or display. Backend CI passed and frontend TypeScript/Vite build passed; Playwright acceptance was still running. No local test execution is claimed.

### Backend integration test helper alignment

**Implementation commit:** `369dbf9`.

- Corrected the remaining timetable-period/substitution concurrency integration test to call `integrationSchoolCalendarContextForSchool`, matching the current helper signature and return type.
- This was identified from the Backend CI compiler output on the previous PR merge ref; the failure was a stale test-helper call, not a runtime timezone logic failure.

### Staff attendance SQL trigger concurrency hardening

**Implementation commits:** `a35ec34`, `8ae2751`, `33e4194`.

- The V97 staff-attendance trigger now locks the affected `schools` row `FOR SHARE` before resolving `school_local_date(NEW.school_id, ...)`. Direct SQL attendance writers therefore serialize against Platform Admin timezone updates, matching the row-lock protection already used by the V98/V99/V101/V102 tenant-date triggers.
- The staff-attendance timezone migration integration test now asserts that the trigger function definition contains `FOR SHARE`, in addition to the tenant-local date resolver and approved-leave projection guard.
- Corrected a stale repository helper comment that incorrectly described the staff-attendance trigger as legacy IST after V97 had replaced it.

### Remaining active substitution lifecycle timezone guards

A follow-up migration-chain audit found six installed SQL trigger functions that still use fixed IST for current/future substitution decisions: assignment revoke (V60), timetable history edits (V63), login disable (V67), staff/principal inactivation (V70), and leave approval overlap (V94). V101/V102 do not replace these independent triggers. See [`SCHOOL-TIMEZONE-CONSUMER-INVENTORY-SUPPLEMENT-7.md`](./SCHOOL-TIMEZONE-CONSUMER-INVENTORY-SUPPLEMENT-7.md) for the exact function inventory and the lock-order warning. Do not add school-row locks mechanically to row-level triggers; first prove a compatible serialization order for application and direct-SQL writers.

## Residual lifecycle trigger lock protocol investigation

The six active fixed-IST trigger consumers and the proposed per-school advisory serialization protocol are documented in [`SCHOOL-TIMEZONE-CONSUMER-INVENTORY-SUPPLEMENT-7.md`](./SCHOOL-TIMEZONE-CONSUMER-INVENTORY-SUPPLEMENT-7.md) and [`SCHOOL-TIMEZONE-CONSUMER-INVENTORY-SUPPLEMENT-8.md`](./SCHOOL-TIMEZONE-CONSUMER-INVENTORY-SUPPLEMENT-8.md). The protocol is not approved for implementation yet: multi-school direct SQL statement ordering and V97's row-trigger school-row lock still require resolution and PostgreSQL concurrency coverage.

## Timetable API timezone context correction

The timetable handler now bridges the authenticated middleware Calendar into Save Period, Reorder Period, and Save Entry operations. `SaveTimetableEntry` now resolves the school Calendar and locks/verifies the tenant timezone before INSERT/UPDATE, matching V63's current/future substitution guard. Handler context propagation and unresolved-timezone behavior have unit tests. See [`SCHOOL-TIMEZONE-CONSUMER-INVENTORY-SUPPLEMENT-11.md`](./SCHOOL-TIMEZONE-CONSUMER-INVENTORY-SUPPLEMENT-11.md). The six residual fixed-IST lifecycle triggers remain unchanged and blocked on the broader serialization design.

## Lifecycle trigger serialization follow-up

Supplements 8–10 record the lock-protocol investigation. V97 staff attendance is a separate parent-row `FOR SHARE` contract and remains unchanged. A trigger-only global advisory lock is unsafe because assignment-end and timetable workflows pre-lock domain rows before their UPDATE statements. A coordinated gate could work only if every application writer acquires it before any guarded domain/advisory lock, direct SQL acquires it at statement start, and Platform Admin timezone updates acquire it after `schools FOR UPDATE`. This would serialize guarded writes across tenants and requires full caller audit plus measured contention testing. No six-trigger timezone migration is approved yet. See [`SUPPLEMENT-8`](./SCHOOL-TIMEZONE-CONSUMER-INVENTORY-SUPPLEMENT-8.md), [`SUPPLEMENT-9`](./SCHOOL-TIMEZONE-CONSUMER-INVENTORY-SUPPLEMENT-9.md), and [`SUPPLEMENT-10`](./SCHOOL-TIMEZONE-CONSUMER-INVENTORY-SUPPLEMENT-10.md).

## Legacy migration history review

- V49/V82 fixed-IST student-attendance guards are superseded by V98; V88/V93 fixed-IST assignment/substitution guards are superseded by V101; V17's session-dependent enrollment default is removed by V100. Historical migration files remain immutable history and are not rewritten.
- V81 employment end-date constraints are date-range checks only; they do not compare against the current date. Employment/attendance eligibility remains enforced in application transactions under the authenticated school Calendar.
- Authentication, OTP/MFA, login lockout, refresh-session and token expiry timestamps remain absolute instants and continue using UTC/database timestamps; they are intentionally outside school-local calendar conversion.


## Validation snapshot — 2026-12-09 (PR head `b48596533383e1dd8205e4b01b7edb03550dd3e9`)

- Backend CI: **PASS** — all migrations applied to ephemeral PostgreSQL, full Go/PostgreSQL integration suite passed, and `go vet` passed.
- Frontend CI: TypeScript/Vite production build **PASS**; Playwright browser acceptance is **in progress** at this snapshot.
- Local Windows validation and authenticated manual role/date acceptance remain pending. Do not apply migrations to the persistent `school_management` database during validation.
- Existing schools must have their timezones explicitly reconciled and dual-runtime validated before applying V97/V98/V99/V101/V102 in a real deployment. No timezone may be inferred or bulk-defaulted to IST.
- Timezone work remains incomplete for unimplemented/future modules such as exams/results, fees/payments, persistent notifications and external scheduled jobs. Confirm external scheduler ownership and DST/change semantics before adding infrastructure.


### Staff credential verification timestamp display — 2026-12-09

- Staff Qualifications and Certifications previously rendered `verified_at` with a browser-default `Intl.DateTimeFormat`, which could show a different wall-clock time from the school's configured timezone.
- Both verification metadata displays now use the shared `formatSchoolTimestamp(verified_at, schoolTimezone)` helper. The stored UTC instant is unchanged; only presentation uses the authenticated tenant timezone. If the school's timezone is unresolved, the shared formatter preserves the raw timestamp rather than silently using browser time.
- Commit: `f02d71a326be52709ad105c0cef8871aaf893856`. Frontend build and Playwright validation for this commit are pending CI.


### Student profile and Platform Admin date display audit — 2026-12-09

- `StudentProfileDetail` now formats `student.created_at` through `formatSchoolTimestamp(..., schoolTimezone)`. Academic admission, enrolled-on and ended-on fields remain date-only and use `formatSchoolDateOnly`, preserving their stored calendar day without browser timezone conversion. Enrollment ordering remains chronological and does not depend on viewer timezone.
- Platform Admin account creation is a platform-global timestamp, not a school-local event. Its date-only display now explicitly uses UTC, matching the platform audit table's explicit UTC convention rather than inheriting the browser timezone.
- Commits: `e5d72e1c2b516dd8742d878b901af729c47df3fc` and `ac50afa5653c1262cda399d17b77d092c025da6c`.


### Student health history timestamp display audit — 2026-12-09

- Student health history version `changed_at` is an actual timestamp and now uses `formatSchoolTimestamp(..., schoolTimezone)`, avoiding browser-local rendering. Physical measurement `measured_on` remains a calendar DATE and uses `formatSchoolDateOnly`; no timezone conversion is applied to the stored day.
- If the school timezone is unresolved, the timestamp helper preserves the original source value rather than silently using the browser timezone.
- Code commit: `43b2242b876754a5f715f279d111f0ad3f9d3734`.


### Student health history timezone UI acceptance — 2026-12-09

- Extended `frontend/e2e/student-management.spec.ts` with an end-to-end assertion for medical history `changed_at`: the browser runs in `America/Los_Angeles`, while the authenticated school timezone is `Asia/Kolkata`; the rendered previous-version timestamp must show 14 Nov 2026, not the browser-local 13 Nov 2026.
- This complements the shared timestamp-helper tests by exercising the Student Health history UI. Physical measurement `measured_on` remains a DATE-only display.
- Test commit: `4a8a4e1cfedeacc7d371b33eda206810cfca5205`.


### Student enrollment directory DATE-only rendering — 2026-12-09

- `StudentManagementPage` enrollment directory now renders `enrolled_at` with `formatSchoolDateOnly`; the removed page-local formatter had constructed a browser-local `Date` and formatted it with the browser timezone. The value is a PostgreSQL calendar DATE and must not shift by browser offset.
- Extended the enrollment-directory Playwright test (browser timezone `America/Los_Angeles`) to assert that `2026-04-01T00:00:00Z` remains 1 Apr 2026, not 31 Mar 2026.
- Code commit: `7233a03e9aa43e2ad5fa25a96fe27549d55c9130`; test commit: `83abb64208d83100764564e706809906dd51aa61`.


- V49/V82 fixed-IST student-attendance guards are superseded by V98; V88/V93 fixed-IST assignment/substitution guards are superseded by V101; V17's session-dependent enrollment default is removed by V100. Historical migration files remain immutable history and are not rewritten.
- V81 employment end-date constraints are date-range checks only; they do not compare against the current date. Employment/attendance eligibility remains enforced in application transactions under the authenticated school Calendar.
- Authentication, OTP/MFA, login lockout, refresh-session and token expiry timestamps remain absolute instants and continue using UTC/database timestamps; they are intentionally outside school-local calendar conversion.


## Validation snapshot — 2026-12-09 (PR head `b48596533383e1dd8205e4b01b7edb03550dd3e9`)

- Backend CI: **PASS** — all migrations applied to ephemeral PostgreSQL, full Go/PostgreSQL integration suite passed, and `go vet` passed.
- Frontend CI: TypeScript/Vite production build **PASS**; Playwright browser acceptance is **in progress** at this snapshot.
- Local Windows validation and authenticated manual role/date acceptance remain pending. Do not apply migrations to the persistent `school_management` database during validation.
- Existing schools must have their timezones explicitly reconciled and dual-runtime validated before applying V97/V98/V99/V101/V102 in a real deployment. No timezone may be inferred or bulk-defaulted to IST.
- Timezone work remains incomplete for unimplemented/future modules such as exams/results, fees/payments, persistent notifications and external scheduled jobs. Confirm external scheduler ownership and DST/change semantics before adding infrastructure.


### Staff credential verification timestamp display — 2026-12-09

- Staff Qualifications and Certifications previously rendered `verified_at` with a browser-default `Intl.DateTimeFormat`, which could show a different wall-clock time from the school's configured timezone.
- Both verification metadata displays now use the shared `formatSchoolTimestamp(verified_at, schoolTimezone)` helper. The stored UTC instant is unchanged; only presentation uses the authenticated tenant timezone. If the school's timezone is unresolved, the shared formatter preserves the raw timestamp rather than silently using browser time.
- Commit: `f02d71a326be52709ad105c0cef8871aaf893856`. Frontend build and Playwright validation for this commit are pending CI.


### Student profile and Platform Admin date display audit — 2026-12-09

- `StudentProfileDetail` now formats `student.created_at` through `formatSchoolTimestamp(..., schoolTimezone)`. Academic admission, enrolled-on and ended-on fields remain date-only and use `formatSchoolDateOnly`, preserving their stored calendar day without browser timezone conversion. Enrollment ordering remains chronological and does not depend on viewer timezone.
- Platform Admin account creation is a platform-global timestamp, not a school-local event. Its date-only display now explicitly uses UTC, matching the platform audit table's explicit UTC convention rather than inheriting the browser timezone.
- Commits: `e5d72e1c2b516dd8742d878b901af729c47df3fc` and `ac50afa5653c1262cda399d17b77d092c025da6c`.


### Student health history timestamp display audit — 2026-12-09

- Student health history version `changed_at` is an actual timestamp and now uses `formatSchoolTimestamp(..., schoolTimezone)`, avoiding browser-local rendering. Physical measurement `measured_on` remains a calendar DATE and uses `formatSchoolDateOnly`; no timezone conversion is applied to the stored day.
- If the school timezone is unresolved, the timestamp helper preserves the original source value rather than silently using the browser timezone.
- Code commit: `43b2242b876754a5f715f279d111f0ad3f9d3734`.


### Student health history timezone UI acceptance — 2026-12-09

- Extended `frontend/e2e/student-management.spec.ts` with an end-to-end assertion for medical history `changed_at`: the browser runs in `America/Los_Angeles`, while the authenticated school timezone is `Asia/Kolkata`; the rendered previous-version timestamp must show 14 Nov 2026, not the browser-local 13 Nov 2026.
- This complements the shared timestamp-helper tests by exercising the Student Health history UI. Physical measurement `measured_on` remains a DATE-only display.
- Test commit: `4a8a4e1cfedeacc7d371b33eda206810cfca5205`.


### Student enrollment directory DATE-only rendering — 2026-12-09

- `StudentManagementPage` enrollment directory now renders `enrolled_at` with `formatSchoolDateOnly`; the removed page-local formatter had constructed a browser-local `Date` and formatted it with the browser timezone. The value is a PostgreSQL calendar DATE and must not shift by browser offset.
- Extended the enrollment-directory Playwright test (browser timezone `America/Los_Angeles`) to assert that `2026-04-01T00:00:00Z` remains 1 Apr 2026, not 31 Mar 2026.
- Code commit: `7233a03e9aa43e2ad5fa25a96fe27549d55c9130`; test commit: `83abb64208d83100764564e706809906dd51aa61`.


- V49/V82 fixed-IST student-attendance guards are superseded by V98; V88/V93 fixed-IST assignment/substitution guards are superseded by V101; V17's session-dependent enrollment default is removed by V100. Historical migration files remain immutable history and are not rewritten.
- V81 employment end-date constraints are date-range checks only; they do not compare against the current date. Employment/attendance eligibility remains enforced in application transactions under the authenticated school Calendar.
- Authentication, OTP/MFA, login lockout, refresh-session and token expiry timestamps remain absolute instants and continue using UTC/database timestamps; they are intentionally outside school-local calendar conversion.


## Validation snapshot — 2026-12-09 (PR head `b48596533383e1dd8205e4b01b7edb03550dd3e9`)

- Backend CI: **PASS** — all migrations applied to ephemeral PostgreSQL, full Go/PostgreSQL integration suite passed, and `go vet` passed.
- Frontend CI: TypeScript/Vite production build **PASS**; Playwright browser acceptance is **in progress** at this snapshot.
- Local Windows validation and authenticated manual role/date acceptance remain pending. Do not apply migrations to the persistent `school_management` database during validation.
- Existing schools must have their timezones explicitly reconciled and dual-runtime validated before applying V97/V98/V99/V101/V102 in a real deployment. No timezone may be inferred or bulk-defaulted to IST.
- Timezone work remains incomplete for unimplemented/future modules such as exams/results, fees/payments, persistent notifications and external scheduled jobs. Confirm external scheduler ownership and DST/change semantics before adding infrastructure.


### Staff credential verification timestamp display — 2026-12-09

- Staff Qualifications and Certifications previously rendered `verified_at` with a browser-default `Intl.DateTimeFormat`, which could show a different wall-clock time from the school's configured timezone.
- Both verification metadata displays now use the shared `formatSchoolTimestamp(verified_at, schoolTimezone)` helper. The stored UTC instant is unchanged; only presentation uses the authenticated tenant timezone. If the school's timezone is unresolved, the shared formatter preserves the raw timestamp rather than silently using browser time.
- Commit: `f02d71a326be52709ad105c0cef8871aaf893856`. Frontend build and Playwright validation for this commit are pending CI.


### Student profile and Platform Admin date display audit — 2026-12-09

- `StudentProfileDetail` now formats `student.created_at` through `formatSchoolTimestamp(..., schoolTimezone)`. Academic admission, enrolled-on and ended-on fields remain date-only and use `formatSchoolDateOnly`, preserving their stored calendar day without browser timezone conversion. Enrollment ordering remains chronological and does not depend on viewer timezone.
- Platform Admin account creation is a platform-global timestamp, not a school-local event. Its date-only display now explicitly uses UTC, matching the platform audit table's explicit UTC convention rather than inheriting the browser timezone.
- Commits: `e5d72e1c2b516dd8742d878b901af729c47df3fc` and `ac50afa5653c1262cda399d17b77d092c025da6c`.


### Student health history timestamp display audit — 2026-12-09

- Student health history version `changed_at` is an actual timestamp and now uses `formatSchoolTimestamp(..., schoolTimezone)`, avoiding browser-local rendering. Physical measurement `measured_on` remains a calendar DATE and uses `formatSchoolDateOnly`; no timezone conversion is applied to the stored day.
- If the school timezone is unresolved, the timestamp helper preserves the original source value rather than silently using the browser timezone.
- Code commit: `43b2242b876754a5f715f279d111f0ad3f9d3734`.


### Student health history timezone UI acceptance — 2026-12-09

- Extended `frontend/e2e/student-management.spec.ts` with an end-to-end assertion for medical history `changed_at`: the browser runs in `America/Los_Angeles`, while the authenticated school timezone is `Asia/Kolkata`; the rendered previous-version timestamp must show 14 Nov 2026, not the browser-local 13 Nov 2026.
- This complements the shared timestamp-helper tests by exercising the Student Health history UI. Physical measurement `measured_on` remains a DATE-only display.
- Test commit: `4a8a4e1cfedeacc7d371b33eda206810cfca5205`.


### Student enrollment directory DATE-only rendering — 2026-12-09

- `StudentManagementPage` enrollment directory now renders `enrolled_at` with `formatSchoolDateOnly`; the removed page-local formatter had constructed a browser-local `Date` and formatted it with the browser timezone. The value is a PostgreSQL calendar DATE and must not shift by browser offset.
- Extended the enrollment-directory Playwright test (browser timezone `America/Los_Angeles`) to assert that `2026-04-01T00:00:00Z` remains 1 Apr 2026, not 31 Mar 2026.
- Code commit: `7233a03e9aa43e2ad5fa25a96fe27549d55c9130`; test commit: `83abb64208d83100764564e706809906dd51aa61`.


- V49/V82 fixed-IST student-attendance guards are superseded by V98; V88/V93 fixed-IST assignment/substitution guards are superseded by V101; V17's session-dependent enrollment default is removed by V100. Historical migration files remain immutable history and are not rewritten.
- V81 employment end-date constraints are date-range checks only; they do not compare against the current date. Employment/attendance eligibility remains enforced in application transactions under the authenticated school Calendar.
- Authentication, OTP/MFA, login lockout, refresh-session and token expiry timestamps remain absolute instants and continue using UTC/database timestamps; they are intentionally outside school-local calendar conversion.


## Validation snapshot — 2026-12-09 (PR head `b48596533383e1dd8205e4b01b7edb03550dd3e9`)

- Backend CI: **PASS** — all migrations applied to ephemeral PostgreSQL, full Go/PostgreSQL integration suite passed, and `go vet` passed.
- Frontend CI: TypeScript/Vite production build **PASS**; Playwright browser acceptance is **in progress** at this snapshot.
- Local Windows validation and authenticated manual role/date acceptance remain pending. Do not apply migrations to the persistent `school_management` database during validation.
- Existing schools must have their timezones explicitly reconciled and dual-runtime validated before applying V97/V98/V99/V101/V102 in a real deployment. No timezone may be inferred or bulk-defaulted to IST.
- Timezone work remains incomplete for unimplemented/future modules such as exams/results, fees/payments, persistent notifications and external scheduled jobs. Confirm external scheduler ownership and DST/change semantics before adding infrastructure.


### Staff credential verification timestamp display — 2026-12-09

- Staff Qualifications and Certifications previously rendered `verified_at` with a browser-default `Intl.DateTimeFormat`, which could show a different wall-clock time from the school's configured timezone.
- Both verification metadata displays now use the shared `formatSchoolTimestamp(verified_at, schoolTimezone)` helper. The stored UTC instant is unchanged; only presentation uses the authenticated tenant timezone. If the school's timezone is unresolved, the shared formatter preserves the raw timestamp rather than silently using browser time.
- Commit: `f02d71a326be52709ad105c0cef8871aaf893856`. Frontend build and Playwright validation for this commit are pending CI.


### Student profile and Platform Admin date display audit — 2026-12-09

- `StudentProfileDetail` now formats `student.created_at` through `formatSchoolTimestamp(..., schoolTimezone)`. Academic admission, enrolled-on and ended-on fields remain date-only and use `formatSchoolDateOnly`, preserving their stored calendar day without browser timezone conversion. Enrollment ordering remains chronological and does not depend on viewer timezone.
- Platform Admin account creation is a platform-global timestamp, not a school-local event. Its date-only display now explicitly uses UTC, matching the platform audit table's explicit UTC convention rather than inheriting the browser timezone.
- Commits: `e5d72e1c2b516dd8742d878b901af729c47df3fc` and `ac50afa5653c1262cda399d17b77d092c025da6c`.


### Student health history timestamp display audit — 2026-12-09

- Student health history version `changed_at` is an actual timestamp and now uses `formatSchoolTimestamp(..., schoolTimezone)`, avoiding browser-local rendering. Physical measurement `measured_on` remains a calendar DATE and uses `formatSchoolDateOnly`; no timezone conversion is applied to the stored day.
- If the school timezone is unresolved, the timestamp helper preserves the original source value rather than silently using the browser timezone.
- Code commit: `43b2242b876754a5f715f279d111f0ad3f9d3734`.


### Student health history timezone UI acceptance — 2026-12-09

- Extended `frontend/e2e/student-management.spec.ts` with an end-to-end assertion for medical history `changed_at`: the browser runs in `America/Los_Angeles`, while the authenticated school timezone is `Asia/Kolkata`; the rendered previous-version timestamp must show 14 Nov 2026, not the browser-local 13 Nov 2026.
- This complements the shared timestamp-helper tests by exercising the Student Health history UI. Physical measurement `measured_on` remains a DATE-only display.
- Test commit: `4a8a4e1cfedeacc7d371b33eda206810cfca5205`.


### Student enrollment directory DATE-only rendering — 2026-12-09

- `StudentManagementPage` enrollment directory now renders `enrolled_at` with `formatSchoolDateOnly`; the removed page-local formatter had constructed a browser-local `Date` and formatted it with the browser timezone. The value is a PostgreSQL calendar DATE and must not shift by browser offset.
- Extended the enrollment-directory Playwright test (browser timezone `America/Los_Angeles`) to assert that `2026-04-01T00:00:00Z` remains 1 Apr 2026, not 31 Mar 2026.
- Code commit: `7233a03e9aa43e2ad5fa25a96fe27549d55c9130`; test commit: `83abb64208d83100764564e706809906dd51aa61`.


- V49/V82 fixed-IST student-attendance guards are superseded by V98; V88/V93 fixed-IST assignment/substitution guards are superseded by V101; V17's session-dependent enrollment default is removed by V100. Historical migration files remain immutable history and are not rewritten.
- V81 employment end-date constraints are date-range checks only; they do not compare against the current date. Employment/attendance eligibility remains enforced in application transactions under the authenticated school Calendar.
- Authentication, OTP/MFA, login lockout, refresh-session and token expiry timestamps remain absolute instants and continue using UTC/database timestamps; they are intentionally outside school-local calendar conversion.


## Validation snapshot — 2026-12-09 (PR head `b48596533383e1dd8205e4b01b7edb03550dd3e9`)

- Backend CI: **PASS** — all migrations applied to ephemeral PostgreSQL, full Go/PostgreSQL integration suite passed, and `go vet` passed.
- Frontend CI: TypeScript/Vite production build **PASS**; Playwright browser acceptance is **in progress** at this snapshot.
- Local Windows validation and authenticated manual role/date acceptance remain pending. Do not apply migrations to the persistent `school_management` database during validation.
- Existing schools must have their timezones explicitly reconciled and dual-runtime validated before applying V97/V98/V99/V101/V102 in a real deployment. No timezone may be inferred or bulk-defaulted to IST.
- Timezone work remains incomplete for unimplemented/future modules such as exams/results, fees/payments, persistent notifications and external scheduled jobs. Confirm external scheduler ownership and DST/change semantics before adding infrastructure.


### Staff credential verification timestamp display — 2026-12-09

- Staff Qualifications and Certifications previously rendered `verified_at` with a browser-default `Intl.DateTimeFormat`, which could show a different wall-clock time from the school's configured timezone.
- Both verification metadata displays now use the shared `formatSchoolTimestamp(verified_at, schoolTimezone)` helper. The stored UTC instant is unchanged; only presentation uses the authenticated tenant timezone. If the school's timezone is unresolved, the shared formatter preserves the raw timestamp rather than silently using browser time.
- Commit: `f02d71a326be52709ad105c0cef8871aaf893856`. Frontend build and Playwright validation for this commit are pending CI.


### Student profile and Platform Admin date display audit — 2026-12-09

- `StudentProfileDetail` now formats `student.created_at` through `formatSchoolTimestamp(..., schoolTimezone)`. Academic admission, enrolled-on and ended-on fields remain date-only and use `formatSchoolDateOnly`, preserving their stored calendar day without browser timezone conversion. Enrollment ordering remains chronological and does not depend on viewer timezone.
- Platform Admin account creation is a platform-global timestamp, not a school-local event. Its date-only display now explicitly uses UTC, matching the platform audit table's explicit UTC convention rather than inheriting the browser timezone.
- Commits: `e5d72e1c2b516dd8742d878b901af729c47df3fc` and `ac50afa5653c1262cda399d17b77d092c025da6c`.


### Student health history timestamp display audit — 2026-12-09

- Student health history version `changed_at` is an actual timestamp and now uses `formatSchoolTimestamp(..., schoolTimezone)`, avoiding browser-local rendering. Physical measurement `measured_on` remains a calendar DATE and uses `formatSchoolDateOnly`; no timezone conversion is applied to the stored day.
- If the school timezone is unresolved, the timestamp helper preserves the original source value rather than silently using the browser timezone.
- Code commit: `43b2242b876754a5f715f279d111f0ad3f9d3734`.


### Student health history timezone UI acceptance — 2026-12-09

- Extended `frontend/e2e/student-management.spec.ts` with an end-to-end assertion for medical history `changed_at`: the browser runs in `America/Los_Angeles`, while the authenticated school timezone is `Asia/Kolkata`; the rendered previous-version timestamp must show 14 Nov 2026, not the browser-local 13 Nov 2026.
- This complements the shared timestamp-helper tests by exercising the Student Health history UI. Physical measurement `measured_on` remains a DATE-only display.
- Test commit: `4a8a4e1cfedeacc7d371b33eda206810cfca5205`.


### Student enrollment directory DATE-only rendering — 2026-12-09

- `StudentManagementPage` enrollment directory now renders `enrolled_at` with `formatSchoolDateOnly`; the removed page-local formatter had constructed a browser-local `Date` and formatted it with the browser timezone. The value is a PostgreSQL calendar DATE and must not shift by browser offset.
- Extended the enrollment-directory Playwright test (browser timezone `America/Los_Angeles`) to assert that `2026-04-01T00:00:00Z` remains 1 Apr 2026, not 31 Mar 2026.
- Code commit: `7233a03e9aa43e2ad5fa25a96fe27549d55c9130`; test commit: `83abb64208d83100764564e706809906dd51aa61`.


- V49/V82 fixed-IST student-attendance guards are superseded by V98; V88/V93 fixed-IST assignment/substitution guards are superseded by V101; V17's session-dependent enrollment default is removed by V100. Historical migration files remain immutable history and are not rewritten.
- V81 employment end-date constraints are date-range checks only; they do not compare against the current date. Employment/attendance eligibility remains enforced in application transactions under the authenticated school Calendar.
- Authentication, OTP/MFA, login lockout, refresh-session and token expiry timestamps remain absolute instants and continue using UTC/database timestamps; they are intentionally outside school-local calendar conversion.


## Validation snapshot — 2026-12-09 (PR head `b48596533383e1dd8205e4b01b7edb03550dd3e9`)

- Backend CI: **PASS** — all migrations applied to ephemeral PostgreSQL, full Go/PostgreSQL integration suite passed, and `go vet` passed.
- Frontend CI: TypeScript/Vite production build **PASS**; Playwright browser acceptance is **in progress** at this snapshot.
- Local Windows validation and authenticated manual role/date acceptance remain pending. Do not apply migrations to the persistent `school_management` database during validation.
- Existing schools must have their timezones explicitly reconciled and dual-runtime validated before applying V97/V98/V99/V101/V102 in a real deployment. No timezone may be inferred or bulk-defaulted to IST.
- Timezone work remains incomplete for unimplemented/future modules such as exams/results, fees/payments, persistent notifications and external scheduled jobs. Confirm external scheduler ownership and DST/change semantics before adding infrastructure.


### Staff credential verification timestamp display — 2026-12-09

- Staff Qualifications and Certifications previously rendered `verified_at` with a browser-default `Intl.DateTimeFormat`, which could show a different wall-clock time from the school's configured timezone.
- Both verification metadata displays now use the shared `formatSchoolTimestamp(verified_at, schoolTimezone)` helper. The stored UTC instant is unchanged; only presentation uses the authenticated tenant timezone. If the school's timezone is unresolved, the shared formatter preserves the raw timestamp rather than silently using browser time.
- Commit: `f02d71a326be52709ad105c0cef8871aaf893856`. Frontend build and Playwright validation for this commit are pending CI.


### Student profile and Platform Admin date display audit — 2026-12-09

- `StudentProfileDetail` now formats `student.created_at` through `formatSchoolTimestamp(..., schoolTimezone)`. Academic admission, enrolled-on and ended-on fields remain date-only and use `formatSchoolDateOnly`, preserving their stored calendar day without browser timezone conversion. Enrollment ordering remains chronological and does not depend on viewer timezone.
- Platform Admin account creation is a platform-global timestamp, not a school-local event. Its date-only display now explicitly uses UTC, matching the platform audit table's explicit UTC convention rather than inheriting the browser timezone.
- Commits: `e5d72e1c2b516dd8742d878b901af729c47df3fc` and `ac50afa5653c1262cda399d17b77d092c025da6c`.


### Student health history timestamp display audit — 2026-12-09

- Student health history version `changed_at` is an actual timestamp and now uses `formatSchoolTimestamp(..., schoolTimezone)`, avoiding browser-local rendering. Physical measurement `measured_on` remains a calendar DATE and uses `formatSchoolDateOnly`; no timezone conversion is applied to the stored day.
- If the school timezone is unresolved, the timestamp helper preserves the original source value rather than silently using the browser timezone.
- Code commit: `43b2242b876754a5f715f279d111f0ad3f9d3734`.


### Student health history timezone UI acceptance — 2026-12-09

- Extended `frontend/e2e/student-management.spec.ts` with an end-to-end assertion for medical history `changed_at`: the browser runs in `America/Los_Angeles`, while the authenticated school timezone is `Asia/Kolkata`; the rendered previous-version timestamp must show 14 Nov 2026, not the browser-local 13 Nov 2026.
- This complements the shared timestamp-helper tests by exercising the Student Health history UI. Physical measurement `measured_on` remains a DATE-only display.
- Test commit: `4a8a4e1cfedeacc7d371b33eda206810cfca5205`.


### Student enrollment directory DATE-only rendering — 2026-12-09

- `StudentManagementPage` enrollment directory now renders `enrolled_at` with `formatSchoolDateOnly`; the removed page-local formatter had constructed a browser-local `Date` and formatted it with the browser timezone. The value is a PostgreSQL calendar DATE and must not shift by browser offset.
- Extended the enrollment-directory Playwright test (browser timezone `America/Los_Angeles`) to assert that `2026-04-01T00:00:00Z` remains 1 Apr 2026, not 31 Mar 2026.
- Code commit: `7233a03e9aa43e2ad5fa25a96fe27549d55c9130`; test commit: `83abb64208d83100764564e706809906dd51aa61`.


- V49/V82 fixed-IST student-attendance guards are superseded by V98; V88/V93 fixed-IST assignment/substitution guards are superseded by V101; V17's session-dependent enrollment default is removed by V100. Historical migration files remain immutable history and are not rewritten.
- V81 employment end-date constraints are date-range checks only; they do not compare against the current date. Employment/attendance eligibility remains enforced in application transactions under the authenticated school Calendar.
- Authentication, OTP/MFA, login lockout, refresh-session and token expiry timestamps remain absolute instants and continue using UTC/database timestamps; they are intentionally outside school-local calendar conversion.


## Validation snapshot — 2026-12-09 (PR head `b48596533383e1dd8205e4b01b7edb03550dd3e9`)

- Backend CI: **PASS** — all migrations applied to ephemeral PostgreSQL, full Go/PostgreSQL integration suite passed, and `go vet` passed.
- Frontend CI: TypeScript/Vite production build **PASS**; Playwright browser acceptance is **in progress** at this snapshot.
- Local Windows validation and authenticated manual role/date acceptance remain pending. Do not apply migrations to the persistent `school_management` database during validation.
- Existing schools must have their timezones explicitly reconciled and dual-runtime validated before applying V97/V98/V99/V101/V102 in a real deployment. No timezone may be inferred or bulk-defaulted to IST.
- Timezone work remains incomplete for unimplemented/future modules such as exams/results, fees/payments, persistent notifications and external scheduled jobs. Confirm external scheduler ownership and DST/change semantics before adding infrastructure.


### Staff credential verification timestamp display — 2026-12-09

- Staff Qualifications and Certifications previously rendered `verified_at` with a browser-default `Intl.DateTimeFormat`, which could show a different wall-clock time from the school's configured timezone.
- Both verification metadata displays now use the shared `formatSchoolTimestamp(verified_at, schoolTimezone)` helper. The stored UTC instant is unchanged; only presentation uses the authenticated tenant timezone. If the school's timezone is unresolved, the shared formatter preserves the raw timestamp rather than silently using browser time.
- Commit: `f02d71a326be52709ad105c0cef8871aaf893856`. Frontend build and Playwright validation for this commit are pending CI.


### Student profile and Platform Admin date display audit — 2026-12-09

- `StudentProfileDetail` now formats `student.created_at` through `formatSchoolTimestamp(..., schoolTimezone)`. Academic admission, enrolled-on and ended-on fields remain date-only and use `formatSchoolDateOnly`, preserving their stored calendar day without browser timezone conversion. Enrollment ordering remains chronological and does not depend on viewer timezone.
- Platform Admin account creation is a platform-global timestamp, not a school-local event. Its date-only display now explicitly uses UTC, matching the platform audit table's explicit UTC convention rather than inheriting the browser timezone.
- Commits: `e5d72e1c2b516dd8742d878b901af729c47df3fc` and `ac50afa5653c1262cda399d17b77d092c025da6c`.


### Student health history timestamp display audit — 2026-12-09

- Student health history version `changed_at` is an actual timestamp and now uses `formatSchoolTimestamp(..., schoolTimezone)`, avoiding browser-local rendering. Physical measurement `measured_on` remains a calendar DATE and uses `formatSchoolDateOnly`; no timezone conversion is applied to the stored day.
- If the school timezone is unresolved, the timestamp helper preserves the original source value rather than silently using the browser timezone.
- Code commit: `43b2242b876754a5f715f279d111f0ad3f9d3734`.


### Student health history timezone UI acceptance — 2026-12-09

- Extended `frontend/e2e/student-management.spec.ts` with an end-to-end assertion for medical history `changed_at`: the browser runs in `America/Los_Angeles`, while the authenticated school timezone is `Asia/Kolkata`; the rendered previous-version timestamp must show 14 Nov 2026, not the browser-local 13 Nov 2026.
- This complements the shared timestamp-helper tests by exercising the Student Health history UI. Physical measurement `measured_on` remains a DATE-only display.
- Test commit: `4a8a4e1cfedeacc7d371b33eda206810cfca5205`.


### Student enrollment directory DATE-only rendering — 2026-12-09

- `StudentManagementPage` enrollment directory now renders `enrolled_at` with `formatSchoolDateOnly`; the removed page-local formatter had constructed a browser-local `Date` and formatted it with the browser timezone. The value is a PostgreSQL calendar DATE and must not shift by browser offset.
- Extended the enrollment-directory Playwright test (browser timezone `America/Los_Angeles`) to assert that `2026-04-01T00:00:00Z` remains 1 Apr 2026, not 31 Mar 2026.
- Code commit: `7233a03e9aa43e2ad5fa25a96fe27549d55c9130`; test commit: `83abb64208d83100764564e706809906dd51aa61`.


- V49/V82 fixed-IST student-attendance guards are superseded by V98; V88/V93 fixed-IST assignment/substitution guards are superseded by V101; V17's session-dependent enrollment default is removed by V100. Historical migration files remain immutable history and are not rewritten.
- V81 employment end-date constraints are date-range checks only; they do not compare against the current date. Employment/attendance eligibility remains enforced in application transactions under the authenticated school Calendar.
- Authentication, OTP/MFA, login lockout, refresh-session and token expiry timestamps remain absolute instants and continue using UTC/database timestamps; they are intentionally outside school-local calendar conversion.


## Validation snapshot — 2026-12-09 (PR head `b48596533383e1dd8205e4b01b7edb03550dd3e9`)

- Backend CI: **PASS** — all migrations applied to ephemeral PostgreSQL, full Go/PostgreSQL integration suite passed, and `go vet` passed.
- Frontend CI: TypeScript/Vite production build **PASS**; Playwright browser acceptance is **in progress** at this snapshot.
- Local Windows validation and authenticated manual role/date acceptance remain pending. Do not apply migrations to the persistent `school_management` database during validation.
- Existing schools must have their timezones explicitly reconciled and dual-runtime validated before applying V97/V98/V99/V101/V102 in a real deployment. No timezone may be inferred or bulk-defaulted to IST.
- Timezone work remains incomplete for unimplemented/future modules such as exams/results, fees/payments, persistent notifications and external scheduled jobs. Confirm external scheduler ownership and DST/change semantics before adding infrastructure.


### Staff credential verification timestamp display — 2026-12-09

- Staff Qualifications and Certifications previously rendered `verified_at` with a browser-default `Intl.DateTimeFormat`, which could show a different wall-clock time from the school's configured timezone.
- Both verification metadata displays now use the shared `formatSchoolTimestamp(verified_at, schoolTimezone)` helper. The stored UTC instant is unchanged; only presentation uses the authenticated tenant timezone. If the school's timezone is unresolved, the shared formatter preserves the raw timestamp rather than silently using browser time.
- Commit: `f02d71a326be52709ad105c0cef8871aaf893856`. Frontend build and Playwright validation for this commit are pending CI.


### Student profile and Platform Admin date display audit — 2026-12-09

- `StudentProfileDetail` now formats `student.created_at` through `formatSchoolTimestamp(..., schoolTimezone)`. Academic admission, enrolled-on and ended-on fields remain date-only and use `formatSchoolDateOnly`, preserving their stored calendar day without browser timezone conversion. Enrollment ordering remains chronological and does not depend on viewer timezone.
- Platform Admin account creation is a platform-global timestamp, not a school-local event. Its date-only display now explicitly uses UTC, matching the platform audit table's explicit UTC convention rather than inheriting the browser timezone.
- Commits: `e5d72e1c2b516dd8742d878b901af729c47df3fc` and `ac50afa5653c1262cda399d17b77d092c025da6c`.


### Student health history timestamp display audit — 2026-12-09

- Student health history version `changed_at` is an actual timestamp and now uses `formatSchoolTimestamp(..., schoolTimezone)`, avoiding browser-local rendering. Physical measurement `measured_on` remains a calendar DATE and uses `formatSchoolDateOnly`; no timezone conversion is applied to the stored day.
- If the school timezone is unresolved, the timestamp helper preserves the original source value rather than silently using the browser timezone.
- Code commit: `43b2242b876754a5f715f279d111f0ad3f9d3734`.


### Student health history timezone UI acceptance — 2026-12-09

- Extended `frontend/e2e/student-management.spec.ts` with an end-to-end assertion for medical history `changed_at`: the browser runs in `America/Los_Angeles`, while the authenticated school timezone is `Asia/Kolkata`; the rendered previous-version timestamp must show 14 Nov 2026, not the browser-local 13 Nov 2026.
- This complements the shared timestamp-helper tests by exercising the Student Health history UI. Physical measurement `measured_on` remains a DATE-only display.
- Test commit: `4a8a4e1cfedeacc7d371b33eda206810cfca5205`.


### Student enrollment directory DATE-only rendering — 2026-12-09

- `StudentManagementPage` enrollment directory now renders `enrolled_at` with `formatSchoolDateOnly`; the removed page-local formatter had constructed a browser-local `Date` and formatted it with the browser timezone. The value is a PostgreSQL calendar DATE and must not shift by browser offset.
- Extended the enrollment-directory Playwright test (browser timezone `America/Los_Angeles`) to assert that `2026-04-01T00:00:00Z` remains 1 Apr 2026, not 31 Mar 2026.
- Code commit: `7233a03e9aa43e2ad5fa25a96fe27549d55c9130`; test commit: `83abb64208d83100764564e706809906dd51aa61`.


Supplements 8–10 record the lock-protocol investigation. V97 staff attendance is a separate parent-row `FOR SHARE` contract and remains unchanged. A trigger-only global advisory lock is unsafe because assignment-end and timetable workflows pre-lock domain rows before their UPDATE statements. A coordinated gate could work only if every application writer acquires it before any guarded domain/advisory lock, direct SQL acquires it at statement start, and Platform Admin timezone updates acquire it after `schools FOR UPDATE`. This would serialize guarded writes across tenants and requires full caller audit plus measured contention testing. No six-trigger timezone migration is approved yet. See [`SUPPLEMENT-8`](./SCHOOL-TIMEZONE-CONSUMER-INVENTORY-SUPPLEMENT-8.md), [`SUPPLEMENT-9`](./SCHOOL-TIMEZONE-CONSUMER-INVENTORY-SUPPLEMENT-9.md), and [`SUPPLEMENT-10`](./SCHOOL-TIMEZONE-CONSUMER-INVENTORY-SUPPLEMENT-10.md).

## Legacy migration history review

- V49/V82 fixed-IST student-attendance guards are superseded by V98; V88/V93 fixed-IST assignment/substitution guards are superseded by V101; V17's session-dependent enrollment default is removed by V100. Historical migration files remain immutable history and are not rewritten.
- V81 employment end-date constraints are date-range checks only; they do not compare against the current date. Employment/attendance eligibility remains enforced in application transactions under the authenticated school Calendar.
- Authentication, OTP/MFA, login lockout, refresh-session and token expiry timestamps remain absolute instants and continue using UTC/database timestamps; they are intentionally outside school-local calendar conversion.


## Validation snapshot — 2026-12-09 (PR head `b48596533383e1dd8205e4b01b7edb03550dd3e9`)

- Backend CI: **PASS** — all migrations applied to ephemeral PostgreSQL, full Go/PostgreSQL integration suite passed, and `go vet` passed.
- Frontend CI: TypeScript/Vite production build **PASS**; Playwright browser acceptance is **in progress** at this snapshot.
- Local Windows validation and authenticated manual role/date acceptance remain pending. Do not apply migrations to the persistent `school_management` database during validation.
- Existing schools must have their timezones explicitly reconciled and dual-runtime validated before applying V97/V98/V99/V101/V102 in a real deployment. No timezone may be inferred or bulk-defaulted to IST.
- Timezone work remains incomplete for unimplemented/future modules such as exams/results, fees/payments, persistent notifications and external scheduled jobs. Confirm external scheduler ownership and DST/change semantics before adding infrastructure.


### Staff credential verification timestamp display — 2026-12-09

- Staff Qualifications and Certifications previously rendered `verified_at` with a browser-default `Intl.DateTimeFormat`, which could show a different wall-clock time from the school's configured timezone.
- Both verification metadata displays now use the shared `formatSchoolTimestamp(verified_at, schoolTimezone)` helper. The stored UTC instant is unchanged; only presentation uses the authenticated tenant timezone. If the school's timezone is unresolved, the shared formatter preserves the raw timestamp rather than silently using browser time.
- Commit: `f02d71a326be52709ad105c0cef8871aaf893856`. Frontend build and Playwright validation for this commit are pending CI.


### Student profile and Platform Admin date display audit — 2026-12-09

- `StudentProfileDetail` now formats `student.created_at` through `formatSchoolTimestamp(..., schoolTimezone)`. Academic admission, enrolled-on and ended-on fields remain date-only and use `formatSchoolDateOnly`, preserving their stored calendar day without browser timezone conversion. Enrollment ordering remains chronological and does not depend on viewer timezone.
- Platform Admin account creation is a platform-global timestamp, not a school-local event. Its date-only display now explicitly uses UTC, matching the platform audit table's explicit UTC convention rather than inheriting the browser timezone.
- Commits: `e5d72e1c2b516dd8742d878b901af729c47df3fc` and `ac50afa5653c1262cda399d17b77d092c025da6c`.


### Student health history timestamp display audit — 2026-12-09

- Student health history version `changed_at` is an actual timestamp and now uses `formatSchoolTimestamp(..., schoolTimezone)`, avoiding browser-local rendering. Physical measurement `measured_on` remains a calendar DATE and uses `formatSchoolDateOnly`; no timezone conversion is applied to the stored day.
- If the school timezone is unresolved, the timestamp helper preserves the original source value rather than silently using the browser timezone.
- Code commit: `43b2242b876754a5f715f279d111f0ad3f9d3734`.


### Student health history timezone UI acceptance — 2026-12-09

- Extended `frontend/e2e/student-management.spec.ts` with an end-to-end assertion for medical history `changed_at`: the browser runs in `America/Los_Angeles`, while the authenticated school timezone is `Asia/Kolkata`; the rendered previous-version timestamp must show 14 Nov 2026, not the browser-local 13 Nov 2026.
- This complements the shared timestamp-helper tests by exercising the Student Health history UI. Physical measurement `measured_on` remains a DATE-only display.
- Test commit: `4a8a4e1cfedeacc7d371b33eda206810cfca5205`.


### Student enrollment directory DATE-only rendering — 2026-12-09

- `StudentManagementPage` enrollment directory now renders `enrolled_at` with `formatSchoolDateOnly`; the removed page-local formatter had constructed a browser-local `Date` and formatted it with the browser timezone. The value is a PostgreSQL calendar DATE and must not shift by browser offset.
- Extended the enrollment-directory Playwright test (browser timezone `America/Los_Angeles`) to assert that `2026-04-01T00:00:00Z` remains 1 Apr 2026, not 31 Mar 2026.
- Code commit: `7233a03e9aa43e2ad5fa25a96fe27549d55c9130`; test commit: `83abb64208d83100764564e706809906dd51aa61`.


- V49/V82 fixed-IST student-attendance guards are superseded by V98; V88/V93 fixed-IST assignment/substitution guards are superseded by V101; V17's session-dependent enrollment default is removed by V100. Historical migration files remain immutable history and are not rewritten.
- V81 employment end-date constraints are date-range checks only; they do not compare against the current date. Employment/attendance eligibility remains enforced in application transactions under the authenticated school Calendar.
- Authentication, OTP/MFA, login lockout, refresh-session and token expiry timestamps remain absolute instants and continue using UTC/database timestamps; they are intentionally outside school-local calendar conversion.


## Validation snapshot — 2026-12-09 (PR head `b48596533383e1dd8205e4b01b7edb03550dd3e9`)

- Backend CI: **PASS** — all migrations applied to ephemeral PostgreSQL, full Go/PostgreSQL integration suite passed, and `go vet` passed.
- Frontend CI: TypeScript/Vite production build **PASS**; Playwright browser acceptance is **in progress** at this snapshot.
- Local Windows validation and authenticated manual role/date acceptance remain pending. Do not apply migrations to the persistent `school_management` database during validation.
- Existing schools must have their timezones explicitly reconciled and dual-runtime validated before applying V97/V98/V99/V101/V102 in a real deployment. No timezone may be inferred or bulk-defaulted to IST.
- Timezone work remains incomplete for unimplemented/future modules such as exams/results, fees/payments, persistent notifications and external scheduled jobs. Confirm external scheduler ownership and DST/change semantics before adding infrastructure.


### Staff credential verification timestamp display — 2026-12-09

- Staff Qualifications and Certifications previously rendered `verified_at` with a browser-default `Intl.DateTimeFormat`, which could show a different wall-clock time from the school's configured timezone.
- Both verification metadata displays now use the shared `formatSchoolTimestamp(verified_at, schoolTimezone)` helper. The stored UTC instant is unchanged; only presentation uses the authenticated tenant timezone. If the school's timezone is unresolved, the shared formatter preserves the raw timestamp rather than silently using browser time.
- Commit: `f02d71a326be52709ad105c0cef8871aaf893856`. Frontend build and Playwright validation for this commit are pending CI.


### Student profile and Platform Admin date display audit — 2026-12-09

- `StudentProfileDetail` now formats `student.created_at` through `formatSchoolTimestamp(..., schoolTimezone)`. Academic admission, enrolled-on and ended-on fields remain date-only and use `formatSchoolDateOnly`, preserving their stored calendar day without browser timezone conversion. Enrollment ordering remains chronological and does not depend on viewer timezone.
- Platform Admin account creation is a platform-global timestamp, not a school-local event. Its date-only display now explicitly uses UTC, matching the platform audit table's explicit UTC convention rather than inheriting the browser timezone.
- Commits: `e5d72e1c2b516dd8742d878b901af729c47df3fc` and `ac50afa5653c1262cda399d17b77d092c025da6c`.


### Student health history timestamp display audit — 2026-12-09

- Student health history version `changed_at` is an actual timestamp and now uses `formatSchoolTimestamp(..., schoolTimezone)`, avoiding browser-local rendering. Physical measurement `measured_on` remains a calendar DATE and uses `formatSchoolDateOnly`; no timezone conversion is applied to the stored day.
- If the school timezone is unresolved, the timestamp helper preserves the original source value rather than silently using the browser timezone.
- Code commit: `43b2242b876754a5f715f279d111f0ad3f9d3734`.


### Student health history timezone UI acceptance — 2026-12-09

- Extended `frontend/e2e/student-management.spec.ts` with an end-to-end assertion for medical history `changed_at`: the browser runs in `America/Los_Angeles`, while the authenticated school timezone is `Asia/Kolkata`; the rendered previous-version timestamp must show 14 Nov 2026, not the browser-local 13 Nov 2026.
- This complements the shared timestamp-helper tests by exercising the Student Health history UI. Physical measurement `measured_on` remains a DATE-only display.
- Test commit: `4a8a4e1cfedeacc7d371b33eda206810cfca5205`.


### Student enrollment directory DATE-only rendering — 2026-12-09

- `StudentManagementPage` enrollment directory now renders `enrolled_at` with `formatSchoolDateOnly`; the removed page-local formatter had constructed a browser-local `Date` and formatted it with the browser timezone. The value is a PostgreSQL calendar DATE and must not shift by browser offset.
- Extended the enrollment-directory Playwright test (browser timezone `America/Los_Angeles`) to assert that `2026-04-01T00:00:00Z` remains 1 Apr 2026, not 31 Mar 2026.
- Code commit: `7233a03e9aa43e2ad5fa25a96fe27549d55c9130`; test commit: `83abb64208d83100764564e706809906dd51aa61`.


- V49/V82 fixed-IST student-attendance guards are superseded by V98; V88/V93 fixed-IST assignment/substitution guards are superseded by V101; V17's session-dependent enrollment default is removed by V100. Historical migration files remain immutable history and are not rewritten.
- V81 employment end-date constraints are date-range checks only; they do not compare against the current date. Employment/attendance eligibility remains enforced in application transactions under the authenticated school Calendar.
- Authentication, OTP/MFA, login lockout, refresh-session and token expiry timestamps remain absolute instants and continue using UTC/database timestamps; they are intentionally outside school-local calendar conversion.


## Validation snapshot — 2026-12-09 (PR head `b48596533383e1dd8205e4b01b7edb03550dd3e9`)

- Backend CI: **PASS** — all migrations applied to ephemeral PostgreSQL, full Go/PostgreSQL integration suite passed, and `go vet` passed.
- Frontend CI: TypeScript/Vite production build **PASS**; Playwright browser acceptance is **in progress** at this snapshot.
- Local Windows validation and authenticated manual role/date acceptance remain pending. Do not apply migrations to the persistent `school_management` database during validation.
- Existing schools must have their timezones explicitly reconciled and dual-runtime validated before applying V97/V98/V99/V101/V102 in a real deployment. No timezone may be inferred or bulk-defaulted to IST.
- Timezone work remains incomplete for unimplemented/future modules such as exams/results, fees/payments, persistent notifications and external scheduled jobs. Confirm external scheduler ownership and DST/change semantics before adding infrastructure.


### Staff credential verification timestamp display — 2026-12-09

- Staff Qualifications and Certifications previously rendered `verified_at` with a browser-default `Intl.DateTimeFormat`, which could show a different wall-clock time from the school's configured timezone.
- Both verification metadata displays now use the shared `formatSchoolTimestamp(verified_at, schoolTimezone)` helper. The stored UTC instant is unchanged; only presentation uses the authenticated tenant timezone. If the school's timezone is unresolved, the shared formatter preserves the raw timestamp rather than silently using browser time.
- Commit: `f02d71a326be52709ad105c0cef8871aaf893856`. Frontend build and Playwright validation for this commit are pending CI.


### Student profile and Platform Admin date display audit — 2026-12-09

- `StudentProfileDetail` now formats `student.created_at` through `formatSchoolTimestamp(..., schoolTimezone)`. Academic admission, enrolled-on and ended-on fields remain date-only and use `formatSchoolDateOnly`, preserving their stored calendar day without browser timezone conversion. Enrollment ordering remains chronological and does not depend on viewer timezone.
- Platform Admin account creation is a platform-global timestamp, not a school-local event. Its date-only display now explicitly uses UTC, matching the platform audit table's explicit UTC convention rather than inheriting the browser timezone.
- Commits: `e5d72e1c2b516dd8742d878b901af729c47df3fc` and `ac50afa5653c1262cda399d17b77d092c025da6c`.


### Student health history timestamp display audit — 2026-12-09

- Student health history version `changed_at` is an actual timestamp and now uses `formatSchoolTimestamp(..., schoolTimezone)`, avoiding browser-local rendering. Physical measurement `measured_on` remains a calendar DATE and uses `formatSchoolDateOnly`; no timezone conversion is applied to the stored day.
- If the school timezone is unresolved, the timestamp helper preserves the original source value rather than silently using the browser timezone.
- Code commit: `43b2242b876754a5f715f279d111f0ad3f9d3734`.


### Student health history timezone UI acceptance — 2026-12-09

- Extended `frontend/e2e/student-management.spec.ts` with an end-to-end assertion for medical history `changed_at`: the browser runs in `America/Los_Angeles`, while the authenticated school timezone is `Asia/Kolkata`; the rendered previous-version timestamp must show 14 Nov 2026, not the browser-local 13 Nov 2026.
- This complements the shared timestamp-helper tests by exercising the Student Health history UI. Physical measurement `measured_on` remains a DATE-only display.
- Test commit: `4a8a4e1cfedeacc7d371b33eda206810cfca5205`.


### Student enrollment directory DATE-only rendering — 2026-12-09

- `StudentManagementPage` enrollment directory now renders `enrolled_at` with `formatSchoolDateOnly`; the removed page-local formatter had constructed a browser-local `Date` and formatted it with the browser timezone. The value is a PostgreSQL calendar DATE and must not shift by browser offset.
- Extended the enrollment-directory Playwright test (browser timezone `America/Los_Angeles`) to assert that `2026-04-01T00:00:00Z` remains 1 Apr 2026, not 31 Mar 2026.
- Code commit: `7233a03e9aa43e2ad5fa25a96fe27549d55c9130`; test commit: `83abb64208d83100764564e706809906dd51aa61`.


- V49/V82 fixed-IST student-attendance guards are superseded by V98; V88/V93 fixed-IST assignment/substitution guards are superseded by V101; V17's session-dependent enrollment default is removed by V100. Historical migration files remain immutable history and are not rewritten.
- V81 employment end-date constraints are date-range checks only; they do not compare against the current date. Employment/attendance eligibility remains enforced in application transactions under the authenticated school Calendar.
- Authentication, OTP/MFA, login lockout, refresh-session and token expiry timestamps remain absolute instants and continue using UTC/database timestamps; they are intentionally outside school-local calendar conversion.


## Validation snapshot — 2026-12-09 (PR head `b48596533383e1dd8205e4b01b7edb03550dd3e9`)

- Backend CI: **PASS** — all migrations applied to ephemeral PostgreSQL, full Go/PostgreSQL integration suite passed, and `go vet` passed.
- Frontend CI: TypeScript/Vite production build **PASS**; Playwright browser acceptance is **in progress** at this snapshot.
- Local Windows validation and authenticated manual role/date acceptance remain pending. Do not apply migrations to the persistent `school_management` database during validation.
- Existing schools must have their timezones explicitly reconciled and dual-runtime validated before applying V97/V98/V99/V101/V102 in a real deployment. No timezone may be inferred or bulk-defaulted to IST.
- Timezone work remains incomplete for unimplemented/future modules such as exams/results, fees/payments, persistent notifications and external scheduled jobs. Confirm external scheduler ownership and DST/change semantics before adding infrastructure.


### Staff credential verification timestamp display — 2026-12-09

- Staff Qualifications and Certifications previously rendered `verified_at` with a browser-default `Intl.DateTimeFormat`, which could show a different wall-clock time from the school's configured timezone.
- Both verification metadata displays now use the shared `formatSchoolTimestamp(verified_at, schoolTimezone)` helper. The stored UTC instant is unchanged; only presentation uses the authenticated tenant timezone. If the school's timezone is unresolved, the shared formatter preserves the raw timestamp rather than silently using browser time.
- Commit: `f02d71a326be52709ad105c0cef8871aaf893856`. Frontend build and Playwright validation for this commit are pending CI.


### Student profile and Platform Admin date display audit — 2026-12-09

- `StudentProfileDetail` now formats `student.created_at` through `formatSchoolTimestamp(..., schoolTimezone)`. Academic admission, enrolled-on and ended-on fields remain date-only and use `formatSchoolDateOnly`, preserving their stored calendar day without browser timezone conversion. Enrollment ordering remains chronological and does not depend on viewer timezone.
- Platform Admin account creation is a platform-global timestamp, not a school-local event. Its date-only display now explicitly uses UTC, matching the platform audit table's explicit UTC convention rather than inheriting the browser timezone.
- Commits: `e5d72e1c2b516dd8742d878b901af729c47df3fc` and `ac50afa5653c1262cda399d17b77d092c025da6c`.


### Student health history timestamp display audit — 2026-12-09

- Student health history version `changed_at` is an actual timestamp and now uses `formatSchoolTimestamp(..., schoolTimezone)`, avoiding browser-local rendering. Physical measurement `measured_on` remains a calendar DATE and uses `formatSchoolDateOnly`; no timezone conversion is applied to the stored day.
- If the school timezone is unresolved, the timestamp helper preserves the original source value rather than silently using the browser timezone.
- Code commit: `43b2242b876754a5f715f279d111f0ad3f9d3734`.


### Student health history timezone UI acceptance — 2026-12-09

- Extended `frontend/e2e/student-management.spec.ts` with an end-to-end assertion for medical history `changed_at`: the browser runs in `America/Los_Angeles`, while the authenticated school timezone is `Asia/Kolkata`; the rendered previous-version timestamp must show 14 Nov 2026, not the browser-local 13 Nov 2026.
- This complements the shared timestamp-helper tests by exercising the Student Health history UI. Physical measurement `measured_on` remains a DATE-only display.
- Test commit: `4a8a4e1cfedeacc7d371b33eda206810cfca5205`.


### Student enrollment directory DATE-only rendering — 2026-12-09

- `StudentManagementPage` enrollment directory now renders `enrolled_at` with `formatSchoolDateOnly`; the removed page-local formatter had constructed a browser-local `Date` and formatted it with the browser timezone. The value is a PostgreSQL calendar DATE and must not shift by browser offset.
- Extended the enrollment-directory Playwright test (browser timezone `America/Los_Angeles`) to assert that `2026-04-01T00:00:00Z` remains 1 Apr 2026, not 31 Mar 2026.
- Code commit: `7233a03e9aa43e2ad5fa25a96fe27549d55c9130`; test commit: `83abb64208d83100764564e706809906dd51aa61`.


- V49/V82 fixed-IST student-attendance guards are superseded by V98; V88/V93 fixed-IST assignment/substitution guards are superseded by V101; V17's session-dependent enrollment default is removed by V100. Historical migration files remain immutable history and are not rewritten.
- V81 employment end-date constraints are date-range checks only; they do not compare against the current date. Employment/attendance eligibility remains enforced in application transactions under the authenticated school Calendar.
- Authentication, OTP/MFA, login lockout, refresh-session and token expiry timestamps remain absolute instants and continue using UTC/database timestamps; they are intentionally outside school-local calendar conversion.


## Validation snapshot — 2026-12-09 (PR head `b48596533383e1dd8205e4b01b7edb03550dd3e9`)

- Backend CI: **PASS** — all migrations applied to ephemeral PostgreSQL, full Go/PostgreSQL integration suite passed, and `go vet` passed.
- Frontend CI: TypeScript/Vite production build **PASS**; Playwright browser acceptance is **in progress** at this snapshot.
- Local Windows validation and authenticated manual role/date acceptance remain pending. Do not apply migrations to the persistent `school_management` database during validation.
- Existing schools must have their timezones explicitly reconciled and dual-runtime validated before applying V97/V98/V99/V101/V102 in a real deployment. No timezone may be inferred or bulk-defaulted to IST.
- Timezone work remains incomplete for unimplemented/future modules such as exams/results, fees/payments, persistent notifications and external scheduled jobs. Confirm external scheduler ownership and DST/change semantics before adding infrastructure.


### Staff credential verification timestamp display — 2026-12-09

- Staff Qualifications and Certifications previously rendered `verified_at` with a browser-default `Intl.DateTimeFormat`, which could show a different wall-clock time from the school's configured timezone.
- Both verification metadata displays now use the shared `formatSchoolTimestamp(verified_at, schoolTimezone)` helper. The stored UTC instant is unchanged; only presentation uses the authenticated tenant timezone. If the school's timezone is unresolved, the shared formatter preserves the raw timestamp rather than silently using browser time.
- Commit: `f02d71a326be52709ad105c0cef8871aaf893856`. Frontend build and Playwright validation for this commit are pending CI.


### Student profile and Platform Admin date display audit — 2026-12-09

- `StudentProfileDetail` now formats `student.created_at` through `formatSchoolTimestamp(..., schoolTimezone)`. Academic admission, enrolled-on and ended-on fields remain date-only and use `formatSchoolDateOnly`, preserving their stored calendar day without browser timezone conversion. Enrollment ordering remains chronological and does not depend on viewer timezone.
- Platform Admin account creation is a platform-global timestamp, not a school-local event. Its date-only display now explicitly uses UTC, matching the platform audit table's explicit UTC convention rather than inheriting the browser timezone.
- Commits: `e5d72e1c2b516dd8742d878b901af729c47df3fc` and `ac50afa5653c1262cda399d17b77d092c025da6c`.


### Student health history timestamp display audit — 2026-12-09

- Student health history version `changed_at` is an actual timestamp and now uses `formatSchoolTimestamp(..., schoolTimezone)`, avoiding browser-local rendering. Physical measurement `measured_on` remains a calendar DATE and uses `formatSchoolDateOnly`; no timezone conversion is applied to the stored day.
- If the school timezone is unresolved, the timestamp helper preserves the original source value rather than silently using the browser timezone.
- Code commit: `43b2242b876754a5f715f279d111f0ad3f9d3734`.


### Student health history timezone UI acceptance — 2026-12-09

- Extended `frontend/e2e/student-management.spec.ts` with an end-to-end assertion for medical history `changed_at`: the browser runs in `America/Los_Angeles`, while the authenticated school timezone is `Asia/Kolkata`; the rendered previous-version timestamp must show 14 Nov 2026, not the browser-local 13 Nov 2026.
- This complements the shared timestamp-helper tests by exercising the Student Health history UI. Physical measurement `measured_on` remains a DATE-only display.
- Test commit: `4a8a4e1cfedeacc7d371b33eda206810cfca5205`.


### Student enrollment directory DATE-only rendering — 2026-12-09

- `StudentManagementPage` enrollment directory now renders `enrolled_at` with `formatSchoolDateOnly`; the removed page-local formatter had constructed a browser-local `Date` and formatted it with the browser timezone. The value is a PostgreSQL calendar DATE and must not shift by browser offset.
- Extended the enrollment-directory Playwright test (browser timezone `America/Los_Angeles`) to assert that `2026-04-01T00:00:00Z` remains 1 Apr 2026, not 31 Mar 2026.
- Code commit: `7233a03e9aa43e2ad5fa25a96fe27549d55c9130`; test commit: `83abb64208d83100764564e706809906dd51aa61`.


- V49/V82 fixed-IST student-attendance guards are superseded by V98; V88/V93 fixed-IST assignment/substitution guards are superseded by V101; V17's session-dependent enrollment default is removed by V100. Historical migration files remain immutable history and are not rewritten.
- V81 employment end-date constraints are date-range checks only; they do not compare against the current date. Employment/attendance eligibility remains enforced in application transactions under the authenticated school Calendar.
- Authentication, OTP/MFA, login lockout, refresh-session and token expiry timestamps remain absolute instants and continue using UTC/database timestamps; they are intentionally outside school-local calendar conversion.


## Validation snapshot — 2026-12-09 (PR head `b48596533383e1dd8205e4b01b7edb03550dd3e9`)

- Backend CI: **PASS** — all migrations applied to ephemeral PostgreSQL, full Go/PostgreSQL integration suite passed, and `go vet` passed.
- Frontend CI: TypeScript/Vite production build **PASS**; Playwright browser acceptance is **in progress** at this snapshot.
- Local Windows validation and authenticated manual role/date acceptance remain pending. Do not apply migrations to the persistent `school_management` database during validation.
- Existing schools must have their timezones explicitly reconciled and dual-runtime validated before applying V97/V98/V99/V101/V102 in a real deployment. No timezone may be inferred or bulk-defaulted to IST.
- Timezone work remains incomplete for unimplemented/future modules such as exams/results, fees/payments, persistent notifications and external scheduled jobs. Confirm external scheduler ownership and DST/change semantics before adding infrastructure.


### Staff credential verification timestamp display — 2026-12-09

- Staff Qualifications and Certifications previously rendered `verified_at` with a browser-default `Intl.DateTimeFormat`, which could show a different wall-clock time from the school's configured timezone.
- Both verification metadata displays now use the shared `formatSchoolTimestamp(verified_at, schoolTimezone)` helper. The stored UTC instant is unchanged; only presentation uses the authenticated tenant timezone. If the school's timezone is unresolved, the shared formatter preserves the raw timestamp rather than silently using browser time.
- Commit: `f02d71a326be52709ad105c0cef8871aaf893856`. Frontend build and Playwright validation for this commit are pending CI.


### Student profile and Platform Admin date display audit — 2026-12-09

- `StudentProfileDetail` now formats `student.created_at` through `formatSchoolTimestamp(..., schoolTimezone)`. Academic admission, enrolled-on and ended-on fields remain date-only and use `formatSchoolDateOnly`, preserving their stored calendar day without browser timezone conversion. Enrollment ordering remains chronological and does not depend on viewer timezone.
- Platform Admin account creation is a platform-global timestamp, not a school-local event. Its date-only display now explicitly uses UTC, matching the platform audit table's explicit UTC convention rather than inheriting the browser timezone.
- Commits: `e5d72e1c2b516dd8742d878b901af729c47df3fc` and `ac50afa5653c1262cda399d17b77d092c025da6c`.


### Student health history timestamp display audit — 2026-12-09

- Student health history version `changed_at` is an actual timestamp and now uses `formatSchoolTimestamp(..., schoolTimezone)`, avoiding browser-local rendering. Physical measurement `measured_on` remains a calendar DATE and uses `formatSchoolDateOnly`; no timezone conversion is applied to the stored day.
- If the school timezone is unresolved, the timestamp helper preserves the original source value rather than silently using the browser timezone.
- Code commit: `43b2242b876754a5f715f279d111f0ad3f9d3734`.


### Student health history timezone UI acceptance — 2026-12-09

- Extended `frontend/e2e/student-management.spec.ts` with an end-to-end assertion for medical history `changed_at`: the browser runs in `America/Los_Angeles`, while the authenticated school timezone is `Asia/Kolkata`; the rendered previous-version timestamp must show 14 Nov 2026, not the browser-local 13 Nov 2026.
- This complements the shared timestamp-helper tests by exercising the Student Health history UI. Physical measurement `measured_on` remains a DATE-only display.
- Test commit: `4a8a4e1cfedeacc7d371b33eda206810cfca5205`.


### Student enrollment directory DATE-only rendering — 2026-12-09

- `StudentManagementPage` enrollment directory now renders `enrolled_at` with `formatSchoolDateOnly`; the removed page-local formatter had constructed a browser-local `Date` and formatted it with the browser timezone. The value is a PostgreSQL calendar DATE and must not shift by browser offset.
- Extended the enrollment-directory Playwright test (browser timezone `America/Los_Angeles`) to assert that `2026-04-01T00:00:00Z` remains 1 Apr 2026, not 31 Mar 2026.
- Code commit: `7233a03e9aa43e2ad5fa25a96fe27549d55c9130`; test commit: `83abb64208d83100764564e706809906dd51aa61`.


- V49/V82 fixed-IST student-attendance guards are superseded by V98; V88/V93 fixed-IST assignment/substitution guards are superseded by V101; V17's session-dependent enrollment default is removed by V100. Historical migration files remain immutable history and are not rewritten.
- V81 employment end-date constraints are date-range checks only; they do not compare against the current date. Employment/attendance eligibility remains enforced in application transactions under the authenticated school Calendar.
- Authentication, OTP/MFA, login lockout, refresh-session and token expiry timestamps remain absolute instants and continue using UTC/database timestamps; they are intentionally outside school-local calendar conversion.


## Validation snapshot — 2026-12-09 (PR head `b48596533383e1dd8205e4b01b7edb03550dd3e9`)

- Backend CI: **PASS** — all migrations applied to ephemeral PostgreSQL, full Go/PostgreSQL integration suite passed, and `go vet` passed.
- Frontend CI: TypeScript/Vite production build **PASS**; Playwright browser acceptance is **in progress** at this snapshot.
- Local Windows validation and authenticated manual role/date acceptance remain pending. Do not apply migrations to the persistent `school_management` database during validation.
- Existing schools must have their timezones explicitly reconciled and dual-runtime validated before applying V97/V98/V99/V101/V102 in a real deployment. No timezone may be inferred or bulk-defaulted to IST.
- Timezone work remains incomplete for unimplemented/future modules such as exams/results, fees/payments, persistent notifications and external scheduled jobs. Confirm external scheduler ownership and DST/change semantics before adding infrastructure.


### Staff credential verification timestamp display — 2026-12-09

- Staff Qualifications and Certifications previously rendered `verified_at` with a browser-default `Intl.DateTimeFormat`, which could show a different wall-clock time from the school's configured timezone.
- Both verification metadata displays now use the shared `formatSchoolTimestamp(verified_at, schoolTimezone)` helper. The stored UTC instant is unchanged; only presentation uses the authenticated tenant timezone. If the school's timezone is unresolved, the shared formatter preserves the raw timestamp rather than silently using browser time.
- Commit: `f02d71a326be52709ad105c0cef8871aaf893856`. Frontend build and Playwright validation for this commit are pending CI.


### Student profile and Platform Admin date display audit — 2026-12-09

- `StudentProfileDetail` now formats `student.created_at` through `formatSchoolTimestamp(..., schoolTimezone)`. Academic admission, enrolled-on and ended-on fields remain date-only and use `formatSchoolDateOnly`, preserving their stored calendar day without browser timezone conversion. Enrollment ordering remains chronological and does not depend on viewer timezone.
- Platform Admin account creation is a platform-global timestamp, not a school-local event. Its date-only display now explicitly uses UTC, matching the platform audit table's explicit UTC convention rather than inheriting the browser timezone.
- Commits: `e5d72e1c2b516dd8742d878b901af729c47df3fc` and `ac50afa5653c1262cda399d17b77d092c025da6c`.


### Student health history timestamp display audit — 2026-12-09

- Student health history version `changed_at` is an actual timestamp and now uses `formatSchoolTimestamp(..., schoolTimezone)`, avoiding browser-local rendering. Physical measurement `measured_on` remains a calendar DATE and uses `formatSchoolDateOnly`; no timezone conversion is applied to the stored day.
- If the school timezone is unresolved, the timestamp helper preserves the original source value rather than silently using the browser timezone.
- Code commit: `43b2242b876754a5f715f279d111f0ad3f9d3734`.


### Student health history timezone UI acceptance — 2026-12-09

- Extended `frontend/e2e/student-management.spec.ts` with an end-to-end assertion for medical history `changed_at`: the browser runs in `America/Los_Angeles`, while the authenticated school timezone is `Asia/Kolkata`; the rendered previous-version timestamp must show 14 Nov 2026, not the browser-local 13 Nov 2026.
- This complements the shared timestamp-helper tests by exercising the Student Health history UI. Physical measurement `measured_on` remains a DATE-only display.
- Test commit: `4a8a4e1cfedeacc7d371b33eda206810cfca5205`.


### Student enrollment directory DATE-only rendering — 2026-12-09

- `StudentManagementPage` enrollment directory now renders `enrolled_at` with `formatSchoolDateOnly`; the removed page-local formatter had constructed a browser-local `Date` and formatted it with the browser timezone. The value is a PostgreSQL calendar DATE and must not shift by browser offset.
- Extended the enrollment-directory Playwright test (browser timezone `America/Los_Angeles`) to assert that `2026-04-01T00:00:00Z` remains 1 Apr 2026, not 31 Mar 2026.
- Code commit: `7233a03e9aa43e2ad5fa25a96fe27549d55c9130`; test commit: `83abb64208d83100764564e706809906dd51aa61`.


- V49/V82 fixed-IST student-attendance guards are superseded by V98; V88/V93 fixed-IST assignment/substitution guards are superseded by V101; V17's session-dependent enrollment default is removed by V100. Historical migration files remain immutable history and are not rewritten.
- V81 employment end-date constraints are date-range checks only; they do not compare against the current date. Employment/attendance eligibility remains enforced in application transactions under the authenticated school Calendar.
- Authentication, OTP/MFA, login lockout, refresh-session and token expiry timestamps remain absolute instants and continue using UTC/database timestamps; they are intentionally outside school-local calendar conversion.


## Validation snapshot — 2026-12-09 (PR head `b48596533383e1dd8205e4b01b7edb03550dd3e9`)

- Backend CI: **PASS** — all migrations applied to ephemeral PostgreSQL, full Go/PostgreSQL integration suite passed, and `go vet` passed.
- Frontend CI: TypeScript/Vite production build **PASS**; Playwright browser acceptance is **in progress** at this snapshot.
- Local Windows validation and authenticated manual role/date acceptance remain pending. Do not apply migrations to the persistent `school_management` database during validation.
- Existing schools must have their timezones explicitly reconciled and dual-runtime validated before applying V97/V98/V99/V101/V102 in a real deployment. No timezone may be inferred or bulk-defaulted to IST.
- Timezone work remains incomplete for unimplemented/future modules such as exams/results, fees/payments, persistent notifications and external scheduled jobs. Confirm external scheduler ownership and DST/change semantics before adding infrastructure.


### Staff credential verification timestamp display — 2026-12-09

- Staff Qualifications and Certifications previously rendered `verified_at` with a browser-default `Intl.DateTimeFormat`, which could show a different wall-clock time from the school's configured timezone.
- Both verification metadata displays now use the shared `formatSchoolTimestamp(verified_at, schoolTimezone)` helper. The stored UTC instant is unchanged; only presentation uses the authenticated tenant timezone. If the school's timezone is unresolved, the shared formatter preserves the raw timestamp rather than silently using browser time.
- Commit: `f02d71a326be52709ad105c0cef8871aaf893856`. Frontend build and Playwright validation for this commit are pending CI.


### Student profile and Platform Admin date display audit — 2026-12-09

- `StudentProfileDetail` now formats `student.created_at` through `formatSchoolTimestamp(..., schoolTimezone)`. Academic admission, enrolled-on and ended-on fields remain date-only and use `formatSchoolDateOnly`, preserving their stored calendar day without browser timezone conversion. Enrollment ordering remains chronological and does not depend on viewer timezone.
- Platform Admin account creation is a platform-global timestamp, not a school-local event. Its date-only display now explicitly uses UTC, matching the platform audit table's explicit UTC convention rather than inheriting the browser timezone.
- Commits: `e5d72e1c2b516dd8742d878b901af729c47df3fc` and `ac50afa5653c1262cda399d17b77d092c025da6c`.


### Student health history timestamp display audit — 2026-12-09

- Student health history version `changed_at` is an actual timestamp and now uses `formatSchoolTimestamp(..., schoolTimezone)`, avoiding browser-local rendering. Physical measurement `measured_on` remains a calendar DATE and uses `formatSchoolDateOnly`; no timezone conversion is applied to the stored day.
- If the school timezone is unresolved, the timestamp helper preserves the original source value rather than silently using the browser timezone.
- Code commit: `43b2242b876754a5f715f279d111f0ad3f9d3734`.


### Student health history timezone UI acceptance — 2026-12-09

- Extended `frontend/e2e/student-management.spec.ts` with an end-to-end assertion for medical history `changed_at`: the browser runs in `America/Los_Angeles`, while the authenticated school timezone is `Asia/Kolkata`; the rendered previous-version timestamp must show 14 Nov 2026, not the browser-local 13 Nov 2026.
- This complements the shared timestamp-helper tests by exercising the Student Health history UI. Physical measurement `measured_on` remains a DATE-only display.
- Test commit: `4a8a4e1cfedeacc7d371b33eda206810cfca5205`.


### Student enrollment directory DATE-only rendering — 2026-12-09

- `StudentManagementPage` enrollment directory now renders `enrolled_at` with `formatSchoolDateOnly`; the removed page-local formatter had constructed a browser-local `Date` and formatted it with the browser timezone. The value is a PostgreSQL calendar DATE and must not shift by browser offset.
- Extended the enrollment-directory Playwright test (browser timezone `America/Los_Angeles`) to assert that `2026-04-01T00:00:00Z` remains 1 Apr 2026, not 31 Mar 2026.
- Code commit: `7233a03e9aa43e2ad5fa25a96fe27549d55c9130`; test commit: `83abb64208d83100764564e706809906dd51aa61`.


## Timetable and staff account timezone context corrections — 2026-12-09

- Timetable API handlers now bridge the authenticated school Calendar for Save Period, Reorder Period, and Save Entry. Previously these handlers passed only the raw request context while the repository date-sensitive operations require a Calendar; repository integration tests did not expose the missing HTTP boundary bridge.
- `SaveTimetableEntry` now resolves the authenticated Calendar and locks/verifies the school's timezone before INSERT/UPDATE, matching the current/future substitution validation performed by V63.
- `DisableStaffAccount` now resolves and locks/verifies the school's timezone before the refresh-principal advisory lock and account row locks. The Staff Handler bridges the authenticated Calendar and rejects unresolved timezone with HTTP 409.
- Added unit coverage for timetable Calendar propagation/unresolved behavior and staff account disable's fail-closed HTTP behavior.
- See [Consumer Inventory Supplement 11](./SCHOOL-TIMEZONE-CONSUMER-INVENTORY-SUPPLEMENT-11.md).
- Runtime commits: `c4c7c27`, `c9d5ef9`, `de53424`, `f04a630`, `f8bc65f`, `c41ae42`.
- The six residual fixed-IST SQL lifecycle trigger functions are still unchanged; the global lock protocol remains under investigation.


## Staff credential and manual Leave caller audit — 2026-12-09

- Reviewed Change/Reset Staff Password, Update Staff Account, Enable Staff Account, Disable Staff Account, and Staff Profile Update against the column-scoped V67/V70 triggers. Password and username changes update token-version/credential fields but not status; re-enable transitions disabled to active. Neither path evaluates the active-to-disabled current/future substitution guard, so no unnecessary timezone dependency was added.
- DisableStaffAccount remains timezone-aware before refresh-principal and account row locks; staff profile inactivation already locks the school timezone before profile lifecycle locks.
- Manual Staff Attendance Leave creation and correction already resolve the authenticated school Calendar and verify/lock timezone before staff leave timeline advisory locks and attendance/leave row locks. V94's existing principal and deterministic timetable-slot advisory lock sequence is preserved.
- No trigger migration was introduced. See [Consumer Inventory Supplement 12](./SCHOOL-TIMEZONE-CONSUMER-INVENTORY-SUPPLEMENT-12.md) for the caller matrix and concurrency acceptance list.


### Platform timezone update concurrency acceptance — 2026-12-09

- Added a PostgreSQL integration test that holds the exact school-row `FOR SHARE` lock used by timezone-aware tenant operations, then invokes the real Platform Admin `UpdateSchoolTimezone` repository method concurrently.
- The test asserts the Platform Admin update cannot return while the tenant operation holds its shared lock, then verifies the update succeeds and persists the new timezone after the tenant transaction commits.
- This strengthens the earlier lock-helper NOWAIT test by exercising the actual authorized Platform Admin repository path. It does not yet prove every trigger/direct-SQL writer protocol.
- See [Consumer Inventory Supplement 13](./SCHOOL-TIMEZONE-CONSUMER-INVENTORY-SUPPLEMENT-13.md).
- Test commit: `52b8d01ec4b14ee0660cf272fdf3e190f68f8c9b`; documentation commit: `921b49755d9d42545ea0f628c2119d9771ccf0df`.


### Deterministic PostgreSQL lock-wait assertion — 2026-12-09

- Strengthened the Platform Admin timezone update concurrency test to observe the actual repository query in `pg_stat_activity` with `wait_event_type='Lock'`, rather than relying on a fixed sleep before releasing the tenant's shared school lock.
- The test now fails if the repository query does not reach a PostgreSQL lock wait within a bounded timeout.
- Code commit: `af7965afc2a17f246ee72ac2ccac3cc8400286d5`; Supplement 13 update: `d71f7736f14def7fe4a5c6c284f1eb1228ebef93`.


### Trigger caller audit — Supplement 14

- Supplement 14 records additional feature-branch caller ordering for substitution creation/cancellation, assignment end with timetable resolutions, staff disable, manual attendance leave correction, and timetable edits.
- It corrects the stale Supplement 10 note: `UserRepository.DisableStaffAccount` now acquires the school timezone lock before the principal advisory lock and row locks.
- It identifies a remaining limitation of the proposed global BEFORE STATEMENT gate: arbitrary direct-SQL transactions may already hold unrelated row locks before reaching a guarded statement. The gate is therefore not certified safe for arbitrary direct SQL and remains unimplemented.
- Supplement 14 commit: `6eb3f80ed703d0b5cd1abafc0142a2439f775286`; Supplement 10 correction: `981e0a5d7628b2e8a535489a5eceef2cca1b39f5`.


### Direct-SQL lock boundary — Supplement 15

- Supplement 15 evaluates a BEFORE STATEMENT all-school `FOR SHARE` lock gate as an alternative to a global advisory key.
- It is also not certified safe for arbitrary multi-statement direct SQL: a transaction may already hold a domain row before the statement trigger requests the gate, while an application transaction holds the gate and waits for that row.
- The repository has not established a dedicated restricted runtime DB role, stored-procedure-only write boundary, or deployment grants that prevent arbitrary direct DML. Backend configuration uses a shared `DB_USER` connection; infrastructure-level write restrictions remain unverified.
- Neither the global advisory gate nor all-school row-lock gate is approved. Do not add a row-trigger school lock as a shortcut.
- Before migrating the six residual fixed-IST guards, obtain production role grants / deployment evidence and enforce a controlled write boundary, or get explicit deployment-owner acceptance of a narrowly bounded direct-SQL writer contract.
- Supplement 15 commit: `110575c9ef5e70344e2b046a60ddde7b2c706cbf`.


### Runtime / migration database identity evidence — Supplement 16

- The API pool and `cmd/migrate` both currently use the same `DB_USER` / `DB_PASSWORD` configuration. The checked-in development example and Backend CI both use `postgres`; CI runs migrations and integration tests under that identity.
- The reviewed repository contains no deployment provisioning evidence for production PostgreSQL roles/grants or a separate migration credential. This does not establish what production currently uses; it means a restricted direct-DML boundary cannot be certified from this repository.
- Supplement 16 recommends a tested least-privilege runtime role and separate migration identity, with PostgreSQL CI applying migrations as the elevated role and running integration tests as the runtime role. SECURITY DEFINER trigger execution and object ownership must be included in that validation.
- No credential split or privilege migration is included in this documentation-only batch; doing so without the full role/grant design could break existing trigger paths.
- Supplement 16 commit: `4b91b3799b4c4290cbc4aecad78fa84697b61bfe`.


### Focused frontend attendance/report re-audit — Supplement 17

- Rechecked student attendance, staff attendance, staff operational reports, staff workload reports, and timetable management frontend consumers.
- Student and staff attendance derive current date from the authenticated school timezone and visibly block date-sensitive actions when timezone is unresolved.
- Staff operational reports use school-local date/month selection and block date-based loading without a configured timezone.
- UTC formatting/arithmetic found in the reviewed staff attendance component is limited to date-only calendar labels, month iteration, and weekday calculations; it does not reinterpret date-only values as instants.
- No new frontend code defect was established in this batch; see Supplement 17.
- Supplement 17 commit: `cfb28302458ddfb8f67bf70d3c3a9c27cc0979bd`.


### Timezone-stable academic read paths — Supplement 18

- Student enrollment history now holds and verifies the school timezone row lock after deriving school-local today and before evaluating date-sensitive class-in-charge visibility.
- Teacher subject-assignment dependency preview now runs authorization and both date-sensitive preview queries in one transaction while holding the school timezone row lock.
- This closes a read-consistency gap: a concurrent Platform Admin timezone change can no longer occur between deriving local today and completing these date-sensitive academic reads.
- No trigger behavior or domain lock ordering was changed. See Supplement 18.
- Code commits: `aa6c5b6`, `90453b6`; supplement commit: `41f533a23b636c1c28051b3430ea51e232cd3e0e`.


### Leave approval / substitution lock re-audit — Supplement 19

- Rechecked the V60 substitution INSERT trigger, V92 shared eligibility locks, V94 deterministic slot locks, and `StaffLeaveRepository.Decide`.
- The inspected application paths use the established slot-key format. Staff-profile locks in substitution eligibility and leave projection are both `FOR SHARE`, so the differing slot/profile acquisition order alone does not establish a deadlock.
- Leave approval locks its request row before V94 obtains slot locks; the inspected substitution INSERT validation does not lock that leave-request row, so no reverse request-row dependency was established in these paths.
- V94 still contains a fixed-IST current-date predicate. Do not replace it in isolation: the direct-SQL writer boundary and trigger-level lock-order safety remain uncertified.
- No SQL trigger behavior changed. See Supplement 19 for the reviewed sequences and remaining deployment gate.


### Lifecycle trigger row-lock audit — Supplement 20

- V63 takes substitution-slot advisory locks inside a timetable-entry UPDATE trigger, after the target row has entered the UPDATE path; timetable app paths take period-set locks before timetable rows. A trigger-only school lock/gate cannot be added safely without coordinated writer ordering.
- V67 checks substitution coverage from the users status UPDATE path; V70 checks from auth-principal and staff-profile lifecycle UPDATE paths. These row triggers do not establish a common pre-row school timezone lock for arbitrary direct SQL writers.
- V92's `FOR SHARE` eligibility lock change and V94's deterministic overlapping-academic-year slot-lock ordering must be preserved.
- No trigger behavior changed. Remaining fixed-IST predicates stay gated on complete caller/role inventory and concurrency proof. See Supplement 20.


### Application guarded-writer inventory — Supplement 21

- `UpdateStaffProfile` acquires school timezone, refresh-principal and staff leave-timeline locks before the staff-profile upsert that can trigger V70.
- `DisableStaffAccount` acquires school timezone and refresh-principal locks before canonical `auth_principals.status` disable, which syncs `users.status` and invokes the status lifecycle guards.
- Username/password/token-version-only updates and disabled→active enable paths do not enter the guarded disable/inactivation predicates.
- Substitution, timetable, assignment and leave-approval application lock sequences are summarized in Supplement 21. These known app paths do not certify arbitrary direct SQL writers or production DB grants.
- No runtime behavior changed. Deployment-owner role/grant evidence and restricted-role CI remain prerequisites.


### Database identity and privilege boundary — Supplement 22

- Current code has one `DB_USER` / `DB_PASSWORD` identity shared by API, migrations and operational commands.
- Backend CI runs migrations and integration tests as PostgreSQL `postgres` superuser.
- This is not proof of production DB role configuration. No production grants/deployment manifests were found in the inspected tree.
- Proposed separation: non-login object owner, controlled migrator, least-privilege runtime, read-only operations identity, and explicitly development-only convenience credentials.
- CI should provision with setup-only credentials, migrate as migrator, then run integration tests as a runtime-equivalent non-superuser; assert both positive application privileges and negative DDL/ownership privileges.
- Do not implement grants or split config until deployment owner confirms hosting, proxy, backup/restore, operational access and migration execution model. Exact trigger/table/sequence/function grants must be derived from the repository SQL call graph.
- See [Supplement 22](SCHOOL-TIMEZONE-DATABASE-ROLE-SEPARATION-SUPPLEMENT-22.md). No runtime, migration or CI behavior changed.


### Trigger execution identity audit — Supplement 23

- V96 `school_local_date`, V99 student date guards, V101 assignment guards, and inspected V97/V98/V102 timezone trigger functions execute as invoker (not SECURITY DEFINER); runtime grants must cover their SQL reads/row locks and helper execution.
- V60 `grant_staff_substitution_permissions()` is a SECURITY DEFINER exception with fixed `search_path=pg_catalog,public` and explicit PUBLIC EXECUTE revocation. Preserve and test its owner/ACL/trigger relationship.
- V4 already documents audit_events INSERT/SELECT-only application access and separate table ownership.
- See [Supplement 23](SCHOOL-TIMEZONE-TRIGGER-PRIVILEGE-INVENTORY-SUPPLEMENT-23.md). This is a scoped inventory, not a complete grant matrix; no privileges or runtime behavior changed.


### Read-only runtime privilege audit — Supplement 24

- Added `backend/scripts/audit_runtime_db_privileges.sql`, a psql read-only inventory of role attributes/memberships, schema/table/sequence/function ACLs, object ownership, trigger function security settings, RLS policies and default privileges.
- It is not a grant generator. Reconcile results against repository SQL and trigger dependencies; separately review RLS.
- PostgreSQL trigger function EXECUTE ACL is checked at trigger creation, not every time an existing trigger fires. The audit output is informational and not a requirement to grant runtime EXECUTE on every trigger function.
- Script has now executed successfully against the local developer database using the `postgres` superuser, validating the catalog queries only. This is not an ephemeral restricted-role test and does not establish least privilege; see Supplement 25. No credentials, grants, migrations, runtime code or CI configuration changed.
- See [Supplement 24](SCHOOL-TIMEZONE-RUNTIME-PRIVILEGE-AUDIT-SUPPLEMENT-24.md).


### Local runtime privilege audit results — Supplement 25

- The read-only audit ran against local `school_management_test` as `postgres`: the role is superuser/CREATEROLE/CREATEDB/BYPASSRLS, all 58 application relations and 49 sequences report broad effective privileges, 113 trigger definitions were inventoried, and the output reports zero RLS policies and zero default-privilege rows.
- `school_runtime` does not exist in the local cluster. No role or grant was created; no shared database was modified.
- These results validate the script's local catalog execution only. They are not a runtime least-privilege assessment and must not be used as a grant matrix.
- Next gate is an isolated PostgreSQL cluster or ephemeral CI service, followed by migration under a dedicated migrator/object-owner design and integration tests under a restricted runtime identity. Keep the existing superuser CI path until that complete path passes.
- See [Supplement 25](SCHOOL-TIMEZONE-RUNTIME-PRIVILEGE-AUDIT-SUPPLEMENT-25.md).

### PostgreSQL migration identity lab — Supplement 26

- An isolated PostgreSQL 18.6 cluster verified the role prototype: `school_migrator` has no inherited owner privileges, can explicitly SET ROLE to NOLOGIN `school_owner`, and creates objects owned by `school_owner`; a separate `school_runtime` probe is denied table access and schema CREATE by default.
- PostgreSQL startup `options=-c role=school_owner` also worked for the migrator login. Source inspection of the pinned golang-migrate v4.20.1 PostgreSQL driver and lib/pq v1.10.9 indicates the URL startup `options` parameter is forwarded to PostgreSQL. This still needs an end-to-end regression test through the actual migration library.
- The inspected V13/V60 SECURITY DEFINER functions and explicit PUBLIC EXECUTE revocations make function owner/ACL/search_path preservation a hard requirement. The inspected V96+ timezone guards use invoker context and require runtime SQL privileges.
- This was a scoped migration sample, not a full scan of all up/down files. No project runtime configuration, migration runner, CI, shared database, role, or grant changed.
- See [Supplement 26](SCHOOL-TIMEZONE-POSTGRES-MIGRATION-IDENTITY-SUPPLEMENT-26.md). Keep superuser CI unchanged until full migration and restricted-runtime integration validation passes.

### Migration-only startup role wiring — Supplement 26 follow-up

- `backend/cmd/migrate` now accepts optional `DB_MIGRATION_ROLE` and adds the validated PostgreSQL startup option only to the migration DSN. The authenticated login remains `DB_USER`; API/runtime database configuration is unchanged.
- Added URL construction/validation tests and a gated end-to-end golang-migrate test that verifies `current_user`, `session_user`, and ownership of both the migration probe object and migration-version table.
- Added the optional setting to `backend/.env.example`. Leave it unset in existing development environments until the role membership is provisioned.
- The end-to-end test requires `RUN_MIGRATION_ROLE_INTEGRATION_TESTS=1` and must run only against the disposable PostgreSQL lab. CI remains on the existing superuser path pending a successful lab run and the complete migration/privilege audit.
- See [Supplement 26](SCHOOL-TIMEZONE-POSTGRES-MIGRATION-IDENTITY-SUPPLEMENT-26.md).

### Complete migration SQL privilege inventory — Supplement 27

- Static scan completed for all 102 up and 102 down migration files. No PostgreSQL login-role creation, extension/language/database setup, object ownership transfer, or `SET ROLE` statements were found.
- Up migrations contain extensive tables/functions/triggers and a small explicit set of SECURITY DEFINER trigger-function `REVOKE ... FROM PUBLIC` statements. No direct SQL `GRANT` statements were found in the migration chain.
- V4 explicitly requires deployment-managed audit_events grants: runtime INSERT/SELECT only, no UPDATE/DELETE/TRUNCATE, and runtime must not own the append-only table. Deployment grant implementation is not present in the repository.
- Critical blocker: a new owner role can own newly created objects, but cannot automatically alter legacy objects owned by another role. The local audit saw application objects owned by postgres. Existing-environment migration requires a reviewed object-level ownership reconciliation plan; no blanket REASSIGN OWNED.
- Backend CI passed at commit `7c48371` using the existing superuser CI identity; it did not run the gated owner-role integration test. See [Supplement 27](SCHOOL-TIMEZONE-MIGRATION-SQL-PRIVILEGE-INVENTORY-SUPPLEMENT-27.md).


---

## Migration preflight and dirty-version recovery — 13 Dec 2026

The V95–V99 preflight and operational recovery contract is now recorded in [School Timezone Migration Preflight and Dirty-Version Recovery — Supplement 28](SCHOOL-TIMEZONE-MIGRATION-PREFLIGHT-RECOVERY-SUPPLEMENT-28.md). In particular, V97 intentionally refuses to replace the staff-attendance date guard until every existing school has an explicitly reconciled valid IANA timezone. A dirty V97 marker must be investigated against the installed function and trigger state; do not force a version or edit migration history based only on the dirty marker. The custom migration runner does not currently expose a guarded force/recovery command.


### Disposable PostgreSQL migration identity CI — Supplement 29

- Backend PR CI [49059092067](https://github.com/TheSumitNain/school-management-system/actions/runs/49059092067) passed on exact commit `1c953f4888de8a1eb9805cc0bbc4d599fe360278`.
- CI provisioned separate NOLOGIN `school_owner`, NOINHERIT `school_migrator`, and restricted `school_runtime` roles; the actual golang-migrate startup-role integration test passed.
- The complete migration chain ran as the migrator login with `DB_MIGRATION_ROLE=school_owner`; the restricted runtime login executed the read-only privilege audit; protected-object ownership assertions, PostgreSQL integration tests and `go vet` all passed.
- This supersedes earlier CI-superuser-path status notes only for the clean disposable CI database and exact commit. It does not reconcile legacy ownership in existing databases or prove production grants, host configuration, secrets, backup/restore or live authenticated acceptance.
- Frontend Playwright remained in progress when recorded; full browser acceptance remains open. PR #8 remains Draft.
- See [Supplement 29](SCHOOL-TIMEZONE-MIGRATION-CI-IDENTITY-VERIFICATION-SUPPLEMENT-29.md). No production database, grant, credential or runtime setting was changed.
