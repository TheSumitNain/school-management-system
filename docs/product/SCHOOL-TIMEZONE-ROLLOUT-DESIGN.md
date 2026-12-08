# School Timezone Rollout — Implementation Design Handoff

**Status:** Source audit only; no production implementation authorized.  
**Baseline:** 6952edb46827124176600e13a5e61066c1f9219f  
**Date:** 2026-12-08

## Safety boundary

The target is an explicitly configured IANA timezone per school. Existing school rows contain no country, address, region, locale or timezone evidence. Do not bulk-assign Asia/Kolkata. Legacy rows remain unresolved until tenant-by-tenant verification. A timezone column alone must not enable school-local lifecycle behavior.

## Confirmed implementation surfaces

### Onboarding
- Handler: `backend/internal/handlers/school_onboarding_handler.go`
- Service: `backend/internal/services/school_onboarding.go`
- Repository: `backend/internal/repository/school_onboarding_repository.go`
- Frontend: `frontend/src/features/platform-admin/api.ts` and `pages/PlatformAdminPage.tsx`

The current request accepts name, code, School Admin username and initial password. The repository transaction inserts the school, creates the first staff principal, assigns the School Admin role, inserts `platform.school.created` audit, then commits. Validate timezone before opening the transaction; persist it in the school insert and include it in creation audit metadata in that same transaction. Return it in the API response and frontend types.

### School directory and permissions

`GET /platform/schools` returns ID/name/code/status/created_at. Repository authorization checks active Platform Admin + `platform.schools.read`. The frontend uses this shared directory in the School permissions tab. `platform.schools.update` exists in the permission catalogue, but the inspected router has no school metadata update endpoint.

Extend the directory with nullable timezone and derived configured/unresolved state. Keep directory reads under `platform.schools.read`; do not require update permission for the existing delegation consumer. Show mutation controls only to callers with `platform.schools.update`. Avoid per-school detail requests.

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

**Current status:** inventory and identifier-policy decisions are not complete. This handoff records confirmed source findings and implementation gates. No schema, migration, API, UI or production code has changed.
