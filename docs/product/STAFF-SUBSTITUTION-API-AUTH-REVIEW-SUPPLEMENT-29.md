# Staff Substitution API Authorization Review — Supplement 29

> **Historical review boundary (12 Dec 2026):** The route-level test gaps and static-review findings below describe the source checkpoint when this review was written. Later route/tenant evidence is indexed in Supplements 90 and 95–97, while current product-to-contract-to-verification coverage is in the [completion specification](STAFF-SUBSTITUTION-PAGE-COMPLETION-SPEC.md#requirement-to-contract-to-verification-traceability). Current backend suite status is in the [ledger](STAFF-SUBSTITUTION-CURRENT-STATUS.md). Do not treat the old “missing” list as today's open gate without checking those later records; live School Admin acceptance remains separate.


**Date:** 2026-12-11  
**Branch:** `feature/academic-assignment-lifecycle`  
**Scope:** Route-level permission registration and existing HTTP authorization test coverage for Staff Substitution. Static source review only. No application code or database changes were made.

## Relationship to prior audit records

- Supplement 28 remains the runtime privilege review baseline.
- Supplement 29 closes the source-mapping portion of `SUB-AUTH-03` and records the exact HTTP-route test gaps.
- This review does not prove restricted PostgreSQL runtime privileges, real School Admin acceptance, or foreign-record isolation. Those remain separate gates.
- The Access Matrix is a UI/page visibility and workflow blueprint; its workspace-entry predicate must not be treated as an API authorization rule.

## Seven registered API routes

Source: `backend/cmd/api/main.go`, `setupRouterWithHandlers`, Staff Substitution route block.

| Operation | Method and route | Required route permission | Existing route-level test |
|---|---|---|---|
| List substitutions | `GET /school/staff-substitutions` | `staff.substitutions.read` | Covered |
| List uncovered periods | `GET /school/staff-substitutions/uncovered` | `staff.substitutions.read` | Missing |
| Mark uncovered period | `POST /school/staff-substitutions/uncovered` | `staff.substitutions.manage` | Missing |
| Eligible candidates | `GET /school/staff-substitutions/eligible-candidates` | `staff.substitutions.manage` | Missing |
| Create substitution | `POST /school/staff-substitutions` | `staff.substitutions.manage` | Covered |
| Cancel substitution | `POST /school/staff-substitutions/:substitutionID/cancel` | `staff.substitutions.manage` | Covered |
| Replace substitution | `POST /school/staff-substitutions/:substitutionID/replace` | `staff.substitutions.manage` | Missing |

All seven routes also use the shared authentication middleware. Route permission middleware is the HTTP boundary; repository authorization is a separate defense-in-depth check.

## Existing HTTP authorization evidence

Source: `backend/cmd/api/main_test.go`, `TestStaffLeaveAndSubstitutionRoutesEnforceDedicatedLivePermissions`.

The table-driven test currently includes these three substitution cases:

1. List substitutions — read permission.
2. Create substitution — manage permission.
3. Cancel substitution — manage permission.

For each case it verifies:
- No effective permissions returns HTTP 403.
- The exact required permission passes route middleware and reaches the handler. The test expects HTTP 503 because the handler is deliberately constructed with a nil service; this is a route-gate assertion, not a successful business-operation test.

The same test does **not** include the uncovered list, uncovered mark, eligible-candidate or replace routes.

Generic middleware behavior is separately tested in `backend/internal/middleware/auth_test.go`:
- `TestRequirePermission` covers granted, missing, malformed/missing context and empty policy behavior.
- `TestRequireAnyPermission` covers alternative permissions and fail-closed behavior.
- Authentication tests cover missing/invalid tokens and session/principal checks.

These generic tests do not replace a route-by-route Staff Substitution matrix.

## Handler tests are not route authorization tests

Source: `backend/internal/handlers/staff_substitution_handler_availability_test.go`.

The handler tests cover service-result mapping, input validation, candidate query parameter handling, actor/school context forwarding, and unavailable-service behavior. They construct handlers directly with context values; they do not exercise the seven registered API routes with the live permission middleware.

Do not count handler unit tests as evidence that a route has the correct `RequirePermission` declaration.

## UI rule versus API rule

The Access Matrix documents the Substitutions workspace-entry rule as:

- `staff.substitutions.read`, OR
- `users.read` AND `staff.substitutions.manage`.

This is a UI visibility/navigation rule only. It does not grant API access. The API routes above require their exact read or manage permission. In particular, manage-only users are not automatically granted substitution-history read endpoints.

## Required follow-up test matrix

Add route-level cases to `backend/cmd/api/main_test.go` (or a dedicated substitution routes test file), without duplicating generic middleware tests:

| Test group | Expected behavior |
|---|---|
| Read-only principal | Both read routes pass; all five manage routes return 403 |
| Manage-only principal | All five manage routes pass; both read routes return 403 |
| No substitution permissions | All seven routes return 403 |
| Exact permission per route | Each route reaches its handler |
| Missing/invalid authentication | All seven routes return 401 through shared auth middleware |

For allowed cases, a nil service may continue to provide a controlled 503 proving the route gate was passed, provided the test clearly asserts that status as the expected handler reachability signal.

## Finding register

| Finding ID | Description | Status |
|---|---|---|
| `SUB-AUTH-03-ROUTES` | All seven route registrations and exact permissions mapped from current branch source | DONE |
| `SUB-AUTH-03-EXISTING` | Existing route-level HTTP permission tests inventoried | DONE |
| `SUB-AUTH-03-COVERAGE` | Source test coverage for all seven routes | DONE — all seven cases added; execution pending |
| `SUB-AUTH-03-READ-MANAGE` | Explicit read-only/manage-only separation across all seven routes | DONE in source; execution pending |
| `SUB-AUTH-03-AUTHN` | Missing/invalid token coverage across all seven substitution routes | Source DONE; execution pending |

## Change and verification boundary

- GitHub source inspected on `feature/academic-assignment-lifecycle`.
- No Go tests were executed during this static review.
- No application source, migration, database, grant, CI or runtime configuration was changed.
- This document records verified source state and pending test work; it does not mark Staff Substitution authorization complete.


## Follow-up implementation — 2026-12-11

The route-level test table in `backend/cmd/api/main_test.go` was expanded after the static review:

- Added the four previously missing routes: uncovered list, uncovered mark, eligible candidates, and replace.
- All seven substitution routes now assert denial (403) with no effective permission.
- Each read route now asserts that manage-only permission is insufficient.
- Each manage route now asserts that read-only permission is insufficient.
- Each exact route permission is asserted to pass the route middleware and reach the nil-service handler (503).

This closes the route test-matrix source-coverage gap, subject to actual test execution. The 503 is intentionally a middleware reachability signal; it does not claim successful service behavior.

**Implementation commit:** `624763aca5d003628a08be697d3e2ffa49e8d16d`.

**Verification:** fetched the updated branch file and confirmed all seven named cases, opposite-permission assertion, and no-permission assertion are present. Go tests and formatting have not yet been executed in this environment. Do not mark runtime test execution or CI green until the corresponding workflow result is inspected.


## Follow-up integration coverage — 2026-12-11

Added `TestStaffSubstitutionUncoveredAndCandidateOperationsAuthorizeBeforeDataAccessPostgresIntegration` to `backend/internal/repository/staff_substitution_authorization_order_integration_test.go`.

The test uses the ordinary staff fixture created by `newPostgresIntegrationRepository` and verifies that all three repository operations reject the actor with `ErrStaffSubstitutionAccessDenied` before data lookup/write:

- `MarkStaffSubstitutionUncovered` (manage permission).
- `ListStaffSubstitutionUncoveredPage` (read permission).
- `ListStaffSubstitutionCandidates` (manage permission).

This closes the previously unverified authorization-order cases for uncovered mark/history and candidate lookup. This is not the foreign-record-ID test; actual foreign identifiers are covered separately by `TestStaffSubstitutionRejectsActualForeignSchoolRecordsPostgresIntegration` in `staff_substitution_tenant_isolation_integration_test.go`.

**Integration-test commit:** `62fa72e512b5dcb647403df70bed3d72d9b65f68`.

**Verification status:** source committed; PostgreSQL integration test not yet executed. The existing integration fixture is guarded by `RUN_POSTGRES_INTEGRATION_TESTS=1` and requires `school_management_test`; do not run against persistent `school_management`.


## Follow-up fixture feasibility — Batch 30

**Date:** 2026-12-11  
**Scope:** Determine whether the existing PostgreSQL integration fixtures can support genuine cross-tenant record-ID tests. No application, migration, grant or database changes were made.

### Confirmed fixture building blocks

- `staff_substitution_v60_workflow_integration_test.go` already creates a rollback-scoped transaction with an authorized School Admin actor, teaching staff, academic year, classes, sections, subjects, periods, teacher-subject assignments, timetable entries and real substitution records.
- `school_system_role_provisioning_v13_integration_test.go` confirms that inserting a second `schools` row provisions that tenant's system School Admin and Teacher roles through the V13 trigger.
- The existing workflow fixture's `schoolID + 999999` check remains a wrong-school-scope argument test, not a foreign-record test.

### Constraints for a genuine foreign-record fixture

A valid second-tenant substitution cannot be fabricated by inserting only a foreign `school_id`. V60/V105 composite foreign keys and validation triggers require a consistent tenant graph: foreign-school users and staff profiles, academic year, class/section/subject, period, teacher assignments and timetable entry. The foreign substitution must be inserted against that graph and its own valid teacher/creator principals. A separate foreign timetable entry/date is needed for an uncovered decision because an active substitution and an open uncovered declaration for the same lesson/date conflict by design.

### Required assertions for the next implementation

Use the authorized home-school actor and home-school ID while passing actual foreign identifiers:

1. Cancel foreign substitution ID → `ErrStaffSubstitutionNotFound`; verify foreign row remains active.
2. Replace foreign substitution ID → `ErrStaffSubstitutionNotFound`; verify no replacement/cancellation occurred.
3. Home-school substitution list → no foreign substitution ID.
4. Home-school uncovered history → no foreign uncovered ID.
5. Mark uncovered using a real foreign timetable-entry ID under home-school scope → rejected; no home-school uncovered row created.
6. Candidate lookup using a real foreign timetable-entry ID under home-school scope → `ErrStaffSubstitutionNotFound` and no foreign candidate data returned.

This test now exists and runs in a rollback-scoped transaction using real generated foreign-school IDs. The assertions cover home-school list exclusion, cancel/replace denial with foreign substitution ID, foreign row remaining active with no duplicate replacement, uncovered history exclusion, foreign timetable ID rejection for Mark (with no home-school row created), and foreign timetable ID rejection for candidate lookup.

### Batch 30 disposition

- `SUB-AUTH-02-SQL`: DONE — source predicates and composite tenant constraints previously reviewed.
- `SUB-AUTH-02-TEST`: DONE in source — actual second-school record-ID isolation test exists; latest integration execution must remain green.
- `SUB-AUTH-03-COVERAGE`: source DONE; Go test execution pending.
- `SUB-AUTH-03-READ-MANAGE`: source DONE; Go test execution pending.
- `SUB-AUTH-03-AUTHN`: PENDING — no dedicated seven-route unauthenticated matrix confirmed.
- No new test code was committed in this batch because the second-tenant graph must be complete and constraint-valid before its IDs can serve as reliable isolation evidence.


## Follow-up authentication boundary tests — Batch 31

**Date:** 2026-12-11

Added `TestStaffSubstitutionRoutesRejectMissingAndInvalidAuthentication` to `backend/cmd/api/main_test.go`.

- Exercises all seven registered Staff Substitution routes.
- For every route, sends both a request with no Authorization header and a request with an invalid bearer token.
- Expects HTTP 401 in both cases.
- Uses the actual router setup with the shared authentication middleware, rather than invoking handlers directly.

**Implementation commit:** `d575847b3b44b43c8672e6622c0a7f92724bc9c1`.

**Verification boundary:** source was fetched back from the feature branch and the new test function was confirmed. Go formatting and execution have not been run here. This closes the source-coverage gap for `SUB-AUTH-03-AUTHN`, not the test-execution gate.


## CI and authentication-test source revalidation — Batch 32

**Date:** 2026-12-11  
**Commit under validation:** `10dfe46e48c8e0422533e3ee0164f4f00f54d962`

### Authentication test source review

Re-fetched `backend/cmd/api/main_test.go` from the feature branch and checked the new test against the actual `fakeTokenValidator` implementation:

- The fake validator accepts only the literal test token `valid-test-token`; every other bearer token returns an invalid-token error.
- The new test passes no Authorization header for the missing-token case and `Bearer invalid-test-token` for the invalid-token case.
- All seven registered substitution route paths are present in the test table.
- Each route is expected to return 401 in both cases.

This validates the test's intended inputs against the fake validator behavior at source level; it does not replace execution.

### GitHub Actions snapshot

- Backend run [48711315497](https://github.com/TheSumitNain/school-management-system/actions/runs/48711315497): ephemeral PostgreSQL initialization and all migrations completed successfully; backend Go/PostgreSQL integration test step was still running at the time of this checkpoint; `go vet` had not started.
- Frontend run [48711315546](https://github.com/TheSumitNain/school-management-system/actions/runs/48711315546): TypeScript/Vite production build completed successfully; Playwright suite was still running.
- No final workflow conclusion is available in this checkpoint. Do not report overall CI as passed.

### Batch 32 disposition

- Authentication test source semantics: DONE.
- Seven-route missing/invalid authentication source coverage: DONE.
- Backend test execution: RUNNING at checkpoint.
- Backend vet: PENDING at checkpoint.
- Frontend build: PASS.
- Frontend Playwright: RUNNING at checkpoint.
- Actual foreign-record isolation fixture and restricted runtime-role tests remain separate open gates.


## Actual second-school record isolation fixture — schema gate (Batch 33)

**Date:** 2026-12-11

### Source/schema facts rechecked

- V13 school creation trigger provisions School Admin and Teacher roles for every inserted school; the school row can be inserted as `pending_setup`. A foreign School Admin assignment is not required to create valid foreign substitution fixture records.
- V4 user insert provisions a staff `auth_principals` row when `principal_id` is omitted. The global canonical username check applies, so fixture usernames must be unique and valid.
- V17 requires school-scoped academic year, class, section, subject and teacher-subject assignment records. Section links its class and academic year to the same school.
- V26 timetable entries require the assignment, teacher, section, subject, period and creator to belong to the same school; each recurring lesson needs its own valid period/slot.
- V28 staff profiles require a valid employee code, name, designation, mobile number and composite user-school identity. V57 adds the principal/school uniqueness needed by later composite references.
- V60 substitution trigger requires active original/substitute staff profiles, active logins, an active matching substitute assignment, a future/valid AY date matching the timetable weekday, and no conflicting recurring lesson/cover.
- V105 uncovered trigger locks and resolves the timetable entry using both `id` and `school_id`; its composite foreign keys enforce school scope.

### Test fixture plan — no fake IDs

The next integration test must create real IDs inside one rollback-scoped PostgreSQL transaction:

1. Use the existing integration helper's home school and an authorized home School Admin actor.
2. Insert a second school and rely on V13 to provision its system roles.
3. Create two foreign teaching staff users/profiles, a foreign AY, class, section, subject, two periods, assignments and two timetable entries.
4. Insert one valid foreign substitution on lesson/period 1 and one valid foreign open-uncovered decision on lesson/period 2 for the same valid cover date. Separate periods avoid the active-cover/open-uncovered conflict on a single lesson/date.
5. Using the home actor and home school ID, assert:
   - home substitution list excludes the foreign substitution ID;
   - cancel and replace by actual foreign substitution ID return `ErrStaffSubstitutionNotFound`;
   - home uncovered list excludes the foreign uncovered ID;
   - mark-uncovered using the actual foreign timetable-entry ID is rejected;
   - candidate lookup using the actual foreign timetable-entry ID returns `ErrStaffSubstitutionNotFound`.

The test must not use `schoolID + 999999`, fabricated IDs, or a foreign-school-ID-only authorization test as a substitute for foreign record isolation.

### Batch 33 disposition

- Second-school trigger behavior and fixture prerequisites: SOURCE-VERIFIED.
- Foreign fixture construction: PENDING implementation.
- Actual foreign record ID assertions: PENDING implementation and PostgreSQL execution.
- No migration, grant, schema, CI, or production database changes.


## Actual foreign-record tenant-isolation integration test added — Batch 34

**Date:** 2026-12-11  
**Test:** `backend/internal/repository/staff_substitution_tenant_isolation_integration_test.go`  
**Function:** `TestStaffSubstitutionRejectsActualForeignSchoolRecordsPostgresIntegration`

### Fixture and assertions added

- Uses the standard PostgreSQL integration helper and a rollback-scoped transaction.
- Creates a real second school; V13 provisions its system roles and V60 grants the substitution permissions to its School Admin role.
- Creates two foreign teaching identities and a foreign School Admin identity. The latter is required by V17's database guard for teacher-subject assignment creation; the fixture uses that same-school admin as the assignment actor.
- Creates a foreign academic year, class, section, subject, two periods, two matching assignments and two actual timetable entry IDs.
- Creates a real future foreign substitution on period 1 and a real open uncovered decision on period 2 for the same date. Separate periods avoid the same-lesson/date conflict.
- Uses the actual generated foreign IDs to assert:
  1. Home-school substitution list excludes foreign substitution.
  2. Cancel and replace by foreign substitution ID return `ErrStaffSubstitutionNotFound`.
  3. Home-school uncovered list excludes foreign uncovered decision.
  4. Mark-uncovered with foreign timetable entry ID is rejected as `ErrInvalidStaffSubstitution` by the scoped FK/trigger path.
  5. Candidate lookup with foreign timetable entry ID returns `ErrStaffSubstitutionNotFound`.

### Source-level review notes

- Rechecked V17 assignment guard: a teacher assignment must be created by an active same-school School Admin with `teacher_assignments.manage`; fixture now provisions a foreign admin rather than using a teacher as the assignment actor.
- Rechecked V60: substitution requires active original/substitute staff, matching teacher assignment, active user and valid date; fixture supplies those prerequisites.
- Rechecked V105: uncovered insert derives the lesson snapshot from the school-scoped timetable entry and requires the recorder's same-school user identity; fixture uses the foreign original teacher as recorder.

### Batch 34 disposition

- Actual second-school fixture source: ADDED.
- Actual foreign record-ID tenant-isolation assertions: ADDED.
- Go formatting/compilation and PostgreSQL execution: PENDING CI.
- Runtime-role privilege acceptance: STILL PENDING; this test runs with the existing integration DB identity and does not prove restricted `school_runtime` grants.


### Batch 35 fixture hardening — home actor employment profile

A source-level review of the shared `newPostgresIntegrationRepository` helper found that it creates a school, user and principal but intentionally does **not** create a `staff_profiles` row. Since repository authorization requires active staff employment, Batch 35 adds a valid home-school staff profile for the actor before assigning the School Admin role. Without this, the new test could stop at the employment authorization gate instead of exercising tenant isolation.

- Home actor profile fixture: ADDED.
- Test source formatting/compilation and PostgreSQL execution: PENDING latest CI.
- No application runtime code, schema, migration, grants or deployment configuration changed.


### Batch 35 CI finding — role assignment follows the real School Admin chain

Backend CI for source head `fa8bde0a6ceb237179b6dbd8afd8e5a630bbd0ad` executed the new PostgreSQL integration test and failed at fixture setup:

`only a same-school School Admin may assign routine staff roles`

The database guard in V24 intentionally allows a Platform Admin with `platform.school_admins.create` to assign the School Admin system role, but routine Teacher role assignments must be performed by a same-school School Admin with `roles.assign`. The fixture was corrected accordingly:
- Platform Admin selection now requires `platform.school_admins.create`.
- Platform Admin assigns the foreign School Admin role.
- The foreign School Admin then assigns both Teacher roles.
- The skip reason now names the exact required bootstrap permission.

This is a test-fixture correction, not a product authorization change. The corrected source is on the PR head after this CI run; its PostgreSQL execution remains pending a fresh backend CI run. The earlier frontend run was cancelled after build success and is not a completed Playwright result.


## Batch 36 — foreign-tenant fixture timezone correction

**Date:** 2026-12-11  
**CI run inspected:** Backend [48713034798](https://github.com/TheSumitNain/school-management-system/actions/runs/48713034798) on PR head `abcf184bbe3a335cdd9ba6684ab7f1e27b758dc3`.

### Failure evidence

The only Go test reported as failed in this backend run was `TestStaffSubstitutionRejectsActualForeignSchoolRecordsPostgresIntegration`. Fixture setup failed while inserting a foreign timetable entry:

```text
staff_substitution_tenant_isolation_integration_test.go:224:
create foreign timetable lesson: ERROR: school timezone is not configured (SQLSTATE PZ002)
```

The second school is inserted with a null timezone. V96's `school_local_date` deliberately fails closed for a school without a configured timezone, and the timetable/assignment date-sensitive trigger path evaluates the foreign school's timezone. The integration calendar context attached to the test is for the home school only; it does not configure the foreign tenant.

### Correction

- Configure the newly inserted foreign fixture school to `Asia/Kolkata` inside the same rollback-scoped transaction, before creating foreign assignments/timetable entries.
- Keep the tenant fixture and all generated IDs transaction-local; rollback still removes the entire second-school graph.
- No migration, production database, permanent GRANT, application runtime behavior, or shared database is changed.

### Validation boundary

- Failure cause: CONFIRMED from the backend job log and V96 source.
- Fixture correction: COMMITTED in source; fresh backend CI execution required.
- Foreign-record isolation assertions: still NOT VERIFIED until the corrected test executes successfully.
- Restricted `school_runtime` role validation: still a separate pending gate.
- Do not claim backend CI green or run `go vet` green from this failed workflow; vet was skipped after the integration test failure.

### Next batch

Inspect the fresh backend run for the corrected head. If the tenant-isolation test passes, continue to the isolated restricted-runtime role matrix; do not change the grant model until the exact object-owner/migrator/runtime identity design is documented and approved.



## Batch 37 — PostgreSQL trigger execution and row-lock privilege boundaries

**Date:** 2026-12-11  
**Scope:** Static PostgreSQL privilege semantics and the Staff Substitution V60/V105/V106/V107 invoker-trigger inventory. No grant or database mutation.

### Confirmed privilege distinctions

1. **Trigger firing is not a normal function call.** PostgreSQL checks the creating role's EXECUTE privilege when a trigger is created. At DML time, the trigger fires as part of the statement; do not infer that the DML role must have EXECUTE on every trigger function merely because the trigger invokes it. The runtime audit query's can_execute column is useful inventory data, but it is not by itself a pass/fail requirement for already-installed triggers.
2. **Invoker context is the default.** The Staff Substitution trigger functions reviewed in V60/V105/V106/V107 are not SECURITY DEFINER. Their SQL side effects therefore execute with the invoking database role's table privileges. A runtime-role test must exercise the trigger-bearing DML, not just call repository methods as a superuser.
3. **Row locking is a separate ACL requirement.** PostgreSQL locking clauses such as FOR UPDATE/FOR SHARE require row-read privileges and UPDATE privilege on the locked table (the exact grant can be column-scoped where supported). A plain SELECT grant is not enough to conclude that a trigger's row-lock query will work. Review every lock target separately and prove it with the restricted identity.
4. **Sequence access is independent.** INSERT permission on a table does not imply permission to call its backing sequence. Any INSERT path using nextval/serial/identity behavior must be checked against the actual sequence ACLs or identity-generation semantics.
5. **Ownership is not a least-privilege grant.** Runtime must not own application tables, sequences, schemas, or trigger functions. Migration/object-owner and runtime identities must remain distinct; ownership conveys powers that ordinary table ACLs do not.

### Staff Substitution lock/side-effect review checklist

| Trigger path | Required proof under runtime identity |
|---|---|
| V60 substitution validation | Read and lock every referenced timetable/assignment/staff row; validate role, employment, active status and date constraints; prove any required UPDATE privilege for row locks. |
| V105 uncovered insert | Read/lock the scoped timetable entry; read snapshot dependencies; insert the uncovered row; insert audit event; verify no DELETE/TRUNCATE capability. |
| V105 automatic resolution after substitution insert | Update only the intended open uncovered decision; append audit event; verify ordinary substitution still succeeds when an open decision exists. |
| V106 employment end-date guard | Read/lock both staff profile rows in deterministic principal order; prove lock ACLs and the expected concurrent-update serialization. |
| V107 optional leave reference | Read/lock the referenced leave request and validate the released date suffix; prove lock ACLs and partial-cancellation behavior. |

This is a test checklist, not a ready-to-apply GRANT script. Do not translate it into broad table UPDATE grants without reviewing the exact SQL, column-level ACL support, repository writes, and concurrent-lock behavior.

### Restricted-role acceptance cases still required

- As the intended runtime login, run each trigger-bearing INSERT/UPDATE path against a disposable migrated PostgreSQL cluster whose objects are owned by the intended migrator/object-owner identity.
- Positive cases: substitution without uncovered history; substitution that resolves an open uncovered row; mark uncovered; resolve by substitution; original/substitute employment-end-date guards; optional leave-reference guard.
- Negative cases: direct mutation/deletion/truncation of audit history; deletion/truncation of uncovered history; schema CREATE; object ownership changes; trigger disabling; unauthorized DDL; cross-tenant record IDs.
- Inspect has_table_privilege, has_column_privilege, has_sequence_privilege, schema CREATE/USAGE, object ownership, role memberships and default privileges. Pair catalog inspection with actual SQL execution; catalog output alone is not behavioral proof.
- Verify runtime login cannot SET ROLE to migrator/owner or inherit a role that supplies owner-level powers.

### Batch 37 disposition

- Trigger EXECUTE ACL interpretation: DOCUMENTED; do not treat can_execute=false alone as a runtime trigger failure.
- Invoker-context side-effect requirement: DOCUMENTED from the reviewed trigger definitions.
- Row-lock privilege as an explicit separate acceptance gate: ADDED.
- Sequence, ownership, membership and default-privilege boundaries: ADDED to the acceptance checklist.
- Actual restricted-role execution: PENDING; no school_runtime identity or live grant state is assumed.
- No migration, permanent GRANT/REVOKE, application runtime behavior, or shared/production database changed.

### Next batch

Inspect CI run 48713763202 and 48713763383 to completion. Then derive the precise lock-target inventory from the trigger SQL and repository statements before building a disposable-cluster role test. Do not generate or apply grants until the owner/migrator/runtime model is explicit.



## Batch 38 — exact row-lock targets from V60/V105–V107

**Date:** 2026-12-11  
**Evidence:** Direct source review of migrations V60, V105, V106 and V107 on the feature branch. This inventory is limited to lock clauses visible in those trigger bodies; it is not a complete grant matrix.

### Explicit lock targets

| Migration/function | SQL lock clause | Exact locked relation(s) | Runtime ACL gate |
|---|---|---|---|
| V60 validate_v60_staff_substitution | SELECT te.* ... FOR UPDATE | public.timetable_entries | SELECT plus UPDATE privilege required for row locking |
| V60 validate_v60_staff_substitution | PERFORM ... FROM staff_profiles ... FOR UPDATE | public.staff_profiles | SELECT plus UPDATE privilege required for row locking |
| V60 validate_v60_staff_substitution | JOIN users ... FOR UPDATE OF sp,u | public.staff_profiles and public.users | SELECT plus UPDATE privilege on each explicitly locked relation |
| V60 validate_v60_staff_substitution | PERFORM ... FROM teacher_subject_assignments ... FOR UPDATE | public.teacher_subject_assignments | SELECT plus UPDATE privilege required for row locking |
| V105 guard_v105_staff_substitution_uncovered_period | SELECT te.* ... FOR UPDATE | public.timetable_entries | SELECT plus UPDATE privilege required for row locking |
| V106 guard_v106_staff_substitution_employment_end_date | PERFORM ... FROM staff_profiles ... FOR SHARE | public.staff_profiles | SELECT plus UPDATE privilege required for row locking |
| V107 guard_v107_staff_substitution_effective_leave_end | PERFORM ... FROM staff_leave_requests ... FOR SHARE | public.staff_leave_requests | SELECT plus UPDATE privilege required for row locking |

The explicit V60 FOR UPDATE OF sp,u locks both named relations. Do not reduce this to a staff_profiles-only permission check. The lock clauses also do not prove that every other relation read by the trigger needs UPDATE: distinguish plain SELECT dependencies from actual lock targets.

### Other direct trigger side effects to include

- V60 snapshot reads: academic_years, sections, classes, subjects, staff_profiles and timetable_periods; the approved-leave validation reads staff_leave_requests when a reference is supplied.
- V105 snapshot reads: sections, classes, subjects, staff_profiles, timetable_periods and academic_years; it reads staff_substitutions to prevent duplicate coverage.
- V105 audit trigger inserts into audit_events.
- V105 AFTER INSERT resolution trigger updates staff_substitution_uncovered_periods when a matching open decision exists. This UPDATE must be exercised with an open row present; the no-open-row happy path does not prove it.
- V106 reads staff_profiles after acquiring its deterministic FOR SHARE locks.
- V107 acquires the leave-request row lock and validates school, original teacher, approval status, full-day duration, start date and effective end date.

### Boundary and unresolved items

- This batch identifies SQL lock targets; it does not prove the effective grants of any actual login.
- PostgreSQL column-level UPDATE grants may be sufficient for row-locking syntax, but the exact practical minimum must be demonstrated on the project's PostgreSQL version with the intended role and table definitions. Do not issue broad table UPDATE grants based solely on this inventory.
- Foreign-key checks, unique/exclusion indexes, trigger chains on referenced tables, audit append-only guards, and identity/sequence behavior need separate execution coverage.
- The full runtime matrix must also inspect role memberships, SET ROLE reachability, schema USAGE/CREATE, ownership, default privileges and DDL denial.

### Batch 38 disposition

- Explicit lock-target list for V60/V105/V106/V107: SOURCE-VERIFIED.
- Plain SELECT dependencies and V105 audit/update side effects: SOURCE-VERIFIED.
- Effective ACL state and minimum viable grants: NOT VERIFIED.
- Restricted-role SQL execution: PENDING.
- No role, grant, migration, application code or database was modified.

### Next batch

Check whether the fresh backend CI completed and whether the corrected foreign-record isolation fixture passed. Continue the runtime matrix only in a disposable PostgreSQL cluster; do not infer a role model from the current superuser-based integration workflow.


## Batch 39 — CI identity boundary and runtime audit-script completeness

**Date:** 2026-12-11  
**Evidence:** Current feature-branch CI workflow, completed backend workflow run 48714118361, workflow job steps/logs, and backend/scripts/audit_runtime_db_privileges.sql.

### CI identity actually used

The backend workflow provisions an ephemeral PostgreSQL 18 service with POSTGRES_USER=postgres and POSTGRES_DB=school_management_test. Its job environment sets DB_USER=postgres; the migration command and the complete Go/PostgreSQL integration suite therefore execute through the postgres login. The completed run reports success for migration application, backend tests and go vet.

This is valid evidence that the current suite passes on the ephemeral PostgreSQL service and that the foreign-record fixture correction is included in a successful backend run. It is **not** evidence that the Staff Substitution paths work under a least-privilege application login: postgres is the bootstrap/superuser identity in this workflow. No restricted-role acceptance can be inferred from this CI pass.

### Existing audit script boundary

The checked-in audit script is explicitly read-only. Its header gives school_runtime as an example runtime_role value, but the script itself does not create or provision that role, grant membership, or establish ownership. The checked CI workflow likewise provisions only the postgres service login and does not create a distinct runtime login. The example role name must therefore not be treated as proof that a deployable role already exists.

The script already inventories role attributes, direct memberships, schema USAGE/CREATE, relation-level privileges, sequence privileges, routine EXECUTE, trigger-to-function metadata, RLS policies, default ACLs and relation/routine ownership. The following coverage gaps were identified for the next audit-script batch:

- Database-level CONNECT, CREATE and TEMP privileges, plus database owner and database ACL.
- Column-level SELECT/INSERT/UPDATE/REFERENCES effective privileges. This matters because a narrow column UPDATE grant may satisfy a row-lock requirement without granting UPDATE on every column.
- Schema ownership, plus explicit distinction between runtime direct ownership and inherited/SET ROLE access to owner roles.
- Transitive membership paths, not only direct membership rows. Effective privilege functions may include inherited access; the report should make the membership path explainable.
- Explicit SET ROLE reachability and whether a role can assume an owner/migrator identity, including indirect membership chains.

These are audit-reporting gaps, not proof of a current privilege vulnerability. No GRANT/REVOKE or role changes should be proposed until the actual deployment identity model and owner/migrator separation are documented.

### Batch 39 disposition

- Corrected foreign-record tenant-isolation integration test: BACKEND CI PASS on head afa5beb (run 48714118361).
- Backend CI least-privilege validation: NOT COVERED; workflow uses postgres.
- Runtime role provisioning / owner model: NOT ESTABLISHED by the checked workflow or read-only audit script.
- Audit script coverage: relation/sequence/routine baseline exists; database ACL, column ACL, schema ownership and transitive SET ROLE explanation remain to be added.
- No role, grant, migration, application code or database was modified.

### Next batch

Extend the read-only audit script to report the missing ACL and membership dimensions, with PostgreSQL 18-compatible catalog queries. Keep it non-mutating. Then design a disposable-cluster test harness with distinct migrator/object-owner/runtime logins only after the repository's intended deployment model is agreed; do not silently invent production role names or privileges.


## Batch 40 — extend read-only audit for database, column and role-path ACLs

**Date:** 2026-12-11  
**Scope:** Extend backend/scripts/audit_runtime_db_privileges.sql only. No GRANT/REVOKE, role creation, migration or database mutation.

### Added report sections

- Current database owner and effective CONNECT, CREATE and TEMP privileges for the supplied runtime role.
- Effective column-level SELECT, INSERT, UPDATE and REFERENCES privileges for non-dropped columns in application relations. This complements relation-level ACLs and avoids assuming table-level UPDATE is the only possible row-lock permission.
- Schema ownership, direct runtime ownership flag and effective USAGE/CREATE privileges.
- Recursive membership paths from the supplied runtime role, including whether every edge in a path inherits privileges and whether every edge permits SET ROLE. The recursive path is cycle-protected and bounded.

### Interpretation constraints

- These are read-only catalog/effective-privilege reports. They do not create roles or validate actual DML.
- Database ACL output includes the raw ACL for review; the boolean privilege checks are the effective answer for CONNECT/CREATE/TEMP.
- Column privilege output is intentionally exhaustive and may be large in a mature schema; filter the output at the psql/reporting layer when reviewing a specific dependency set.
- Membership paths show reachable chains. A path is marked SET ROLE reachable only when every membership edge on that path allows SET ROLE; it does not establish that the target role is safe to assume.
- The script still requires an already-existing login/role supplied by the operator. It does not establish a deployment role model.

### Verification boundary

- SQL source was updated and reviewed for PostgreSQL 18 catalog fields already used by the existing script (including inherit_option and set_option).
- The audit SQL has **not yet been executed** against a disposable PostgreSQL 18 database in this batch. Syntax/runtime validation remains pending.
- No database was connected to or modified by this documentation/source-only change. No role or grant was created.

### Batch 40 disposition

- Database ACL reporting: ADDED; execution pending.
- Column-level ACL reporting: ADDED; execution pending.
- Schema ownership reporting: ADDED; execution pending.
- Transitive membership / SET ROLE path reporting: ADDED; execution pending.
- Restricted runtime acceptance: STILL PENDING.


## Batch 41 — execute the read-only audit SQL in ephemeral PostgreSQL CI

**Date:** 2026-12-11  
**Change:** Added a backend CI step immediately after migrations to execute backend/scripts/audit_runtime_db_privileges.sql against the ephemeral PostgreSQL 18 service using the existing postgres CI login as the audit subject.

### Why this validation is useful

- The step executes every report query, catching SQL syntax, catalog-column and function-signature errors that source review cannot establish.
- It runs only against the disposable CI service database created for the workflow.
- The audit script is read-only; the new step does not create roles, grant/revoke privileges or mutate application data.
- Using postgres as the subject validates query execution only. It does **not** simulate or certify a restricted runtime identity.

### CI evidence boundary

- Existing backend run 48714666685 passed migrations, the full Go/PostgreSQL integration suite and go vet before this workflow change.
- The new workflow step is in commit 49157094f500f9053d3892eba49f2f15b14953a1. A fresh backend CI run is required to establish that the audit SQL executes successfully.
- Restricted-role positive/negative SQL execution remains pending. No runtime role model or grants are introduced by this change.

### Batch 41 disposition

- Audit SQL execution step: ADDED to ephemeral PostgreSQL 18 backend CI.
- SQL execution result for the new step: PENDING fresh CI.
- Restricted runtime acceptance: NOT TESTED.
- No database migration, role, grant, production/shared database or application behavior changed.


## Batch 42 — restricted-role test harness prerequisites from existing integration fixtures

**Date:** 2026-12-11  
**Files inspected:** backend/internal/repository/refresh_session_repository_integration_test.go, school_calendar_integration_test_helper_test.go, and the existing Staff Substitution PostgreSQL integration suites.

### Existing integration harness facts

- newPostgresIntegrationRepository loads backend/.env when present, then uses config.Load() and connects a single pgxpool using DB_USER / DB_PASSWORD.
- It explicitly refuses any DB_NAME other than school_management_test. Preserve this safety guard.
- The helper creates school, timezone, user/principal fixtures through that same connection identity. Many Staff Substitution tests then perform fixture INSERT/UPDATE operations directly through the returned pool and construct repositories over that same pool.
- Current backend CI applies migrations and runs all integration tests with DB_USER=postgres. The audit SQL CI step also currently uses that same login.
- There is no existing DB_RUNTIME_USER / DB_RUNTIME_PASSWORD configuration or restricted-role integration-test gate in the inspected helper/workflow.
- Staff Substitution integration coverage already includes rollback-scoped fixtures, real second-school IDs, trigger/constraint paths, authorization ordering, concurrency races, and audit-failure rollback scenarios. These should be reused rather than duplicated.

### Consequence for a safe least-privilege test design

A single-identity substitution of postgres with a restricted login would break fixture provisioning and cleanup, and could obscure whether failures come from test setup or actual repository operations. The harness must separate:

1. **Setup/owner connection:** creates isolated fixtures and performs cleanup with an explicitly privileged test identity.
2. **Runtime connection:** opens a second pool using a separately provisioned non-superuser login and is the only pool passed to the repository operation under test.
3. **Assertions:** use the setup connection for read-only verification of persisted state, audit rows and rollback outcomes.
4. **Role provisioning:** occurs only in the disposable PostgreSQL CI service, never in a developer's persistent school_management database. It must be explicit, reproducible and aligned with a reviewed ownership/default-privilege model.

### Runtime test cases to reuse

- Positive: create a valid substitution; resolve an existing open uncovered-period row through the V105 trigger; mark a period uncovered; validate employment-end-date and effective approved-leave dependencies.
- Negative: cross-school identifiers, direct UPDATE/DELETE/TRUNCATE of append-only audit and uncovered-history records, unauthorized DDL/schema CREATE, ownership changes, trigger disabling, and attempts to assume migrator/object-owner roles.
- Transactional: force audit insert failure and confirm the application operation rolls back; confirm trigger-side uncovered-period updates are visible only on successful commit.
- The runtime pool must not be used for fixture setup, cleanup, or privileged assertions. Each test must prove it actually connected as the intended runtime login (current_user/session_user and non-superuser attributes).

### Decision and remaining prerequisites

- Do not add a test role or grant list in this batch: the repository does not yet define a deployable owner/migrator/runtime role model.
- Before role provisioning, determine whether migrations execute as a dedicated object owner, whether runtime connects directly as that owner or via membership, and how deployment tooling sets default privileges for future objects.
- The read-only audit script now executes successfully in the ephemeral PostgreSQL 18 CI service (Batch 41 step). That execution used postgres and validates SQL compatibility only.
- No application code, test helper, role, grant, migration or database was changed in Batch 42.

### Batch 42 disposition

- Existing single-identity fixture coupling: CONFIRMED.
- Safe two-pool test architecture: SPECIFIED, not implemented.
- Exact production role names / owner model: NOT ESTABLISHED.
- Restricted-role positive/negative execution: PENDING.


## Batch 43 — existing migration-owner role mechanism discovered

**Date:** 2026-12-11

### New repository evidence

- backend/cmd/migrate/main.go already supports optional DB_MIGRATION_ROLE. It authenticates using DB_USER, then sends PostgreSQL startup option `-c role=<DB_MIGRATION_ROLE>`. The authenticated login and effective migration role are intentionally distinct.
- backend/cmd/migrate/main_test.go contains TestMigrationDatabaseURLSetsOnlyMigrationStartupRole and TestMigrationStartupRoleEndToEnd.
- The opt-in end-to-end test is gated by RUN_MIGRATION_ROLE_INTEGRATION_TESTS=1. It creates a uniquely named probe schema/table through golang-migrate and verifies:
  - current_user equals DB_MIGRATION_ROLE;
  - session_user equals the authenticated DB_USER;
  - the probe table and golang-migrate versions table are owned by DB_MIGRATION_ROLE.
- The test cleans up its probe schema and versions table. It is currently not enabled by the inspected backend CI workflow.
- Migration V4 explicitly states that audit_events must be owned by a separate migration/administrative role; application role should receive only required INSERT/SELECT and must not own the table.
- V13 and V60 contain SECURITY DEFINER school-provisioning/permission-trigger functions and explicitly REVOKE ALL ... FROM PUBLIC. When migrations are executed with DB_MIGRATION_ROLE set, these objects are created under that effective role; verify actual function owner in the disposable database before relying on that assumption.
- No migration in the inspected set provisions the owner/migrator/runtime roles or establishes runtime default privileges. DB_MIGRATION_ROLE is a mechanism, not role provisioning or runtime grant configuration.

### Revised role-model finding

- A migration login + NOLOGIN owner role is already supported by application migration code and has an opt-in end-to-end ownership test. This is stronger evidence than the previous statement that no owner model exists at all.
- Still not proven: deployment actually provisions/uses this mechanism; production runtime identity; membership/SET ROLE ACLs; grants/default privileges for runtime; and restricted-role repository behavior.
- Backend CI currently applies all migrations with DB_USER=postgres and does not set DB_MIGRATION_ROLE or RUN_MIGRATION_ROLE_INTEGRATION_TESTS. Thus current CI still does not exercise the split-identity path.
- Next safe step is to enable the existing migration-role integration test only against the ephemeral CI PostgreSQL service, with disposable role/schema setup, then migrate a fresh CI database under the owner role and audit object/function owners. Do not alter production deployment settings or add permanent grants in this step.

### Batch 43 disposition

- Migration login/effective owner-role mechanism: CONFIRMED IN SOURCE.
- End-to-end test implementation: EXISTS, OPT-IN, NOT YET CI-EXECUTED.
- Production deployment adoption: NOT ESTABLISHED.
- Runtime least-privilege grants and actual application operations: PENDING.
- No application code, migrations, role, grant, or persistent database changed.


## Batch 44 — CI-only migration owner-role exercise

- Updated backend CI to provision a disposable `school_owner NOLOGIN` role in its ephemeral PostgreSQL database.
- The workflow grants database CREATE and TEMP separately from schema USAGE/CREATE. This distinction matters: TEMP is a database privilege, not a schema privilege.
- CI runs the existing `RUN_MIGRATION_ROLE_INTEGRATION_TESTS=1` test with `DB_MIGRATION_ROLE=school_owner`, then applies the complete migration set with that effective owner role.
- Authenticated connection remains the CI bootstrap `postgres` login; migration SQL runs with `current_user=school_owner` while `session_user=postgres`.
- This is a disposable CI validation only. It does not create roles or grants in any persistent/deployed database, and it does not yet test application repository operations under a restricted runtime identity.
- First workflow attempt was superseded before the role-provisioning step after correcting the SQL privilege target (TEMP moved from SCHEMA to DATABASE). Do not count that cancelled attempt as a pass.
- Corrected workflow commit: `b48b8d41a33e1f184497f2efec73583f11a629d0`. Backend CI run `48715811957` is queued/pending at the time of this note.
- Remaining acceptance: confirm the opt-in role test passes; confirm full migrations run as owner; inspect actual ownership of audit_events, substitution tables and SECURITY DEFINER functions; then design a separate restricted runtime login and exact operation grant tests.


## Batch 45 — migration-owner CI proof and protected-object ownership assertions

**Date:** 2026-12-11

### Completed CI evidence

Backend CI run `48715811957` completed successfully after the migration-owner workflow changes:

- Disposable owner role provisioning: PASS.
- Existing migration login/effective owner end-to-end test: PASS.
- Complete migration set applied with `DB_MIGRATION_ROLE=school_owner`: PASS.
- Read-only privilege audit SQL: PASS.
- Full Go/PostgreSQL integration suite: PASS.
- `go vet ./...`: PASS.

This is a full successful backend CI run on the workflow version that provisions the disposable owner and migrates under that role.

### Additional ownership assertion gate added

- Added `backend/scripts/assert_migration_object_ownership.sql`, a read-only assertion script.
- It requires the expected migration role to exist and be NOLOGIN + non-superuser.
- It asserts ownership of `audit_events`, `staff_substitutions`, and `staff_substitution_uncovered_periods`.
- It asserts the owner and SECURITY DEFINER flag for selected V4/V13/V60/V105/V106/V107 functions:
  - V13 `provision_school_system_roles`: SECURITY DEFINER.
  - V60 `grant_staff_substitution_permissions`: SECURITY DEFINER.
  - V4 audit mutation guard and V105–V107 substitution guards: invoker functions.
- Backend CI now executes this assertion immediately after migrations and before the ordinary privilege inventory.
- This new assertion gate is not yet validated by CI; the preceding run predates its addition. Await the new workflow run before treating object-owner assertions as passed.

### Remaining boundaries

- The migration-owner role is now exercised in ephemeral CI, but actual deployment adoption is not established.
- Backend integration tests still run using the bootstrap postgres login; they are not restricted-runtime tests.
- Runtime login role, exact table/column/sequence/function grants, default privileges, and SET ROLE reachability remain unresolved.
- No production or persistent database roles/grants were changed.


### Batch 45 CI result update

Backend CI run `48716135425` completed successfully with the new protected-object assertion enabled:

- Owner role NOLOGIN/non-superuser check: PASS.
- Protected table ownership assertions: PASS.
- Selected V4/V13/V60/V105/V106/V107 function owner and SECURITY DEFINER assertions: PASS.
- Full Go/PostgreSQL integration suite: PASS.
- `go vet ./...`: PASS.

The PR-triggered duplicate backend run was superseded/cancelled by concurrency; the push run above is the completed successful evidence. Frontend PR run `48716194153` is still executing Playwright at the time of this update.

### Additional identity limitation found

The migration CI still authenticates as the PostgreSQL `postgres` superuser and then SET ROLEs to `school_owner`. This proves effective object ownership but does not prove that an ordinary non-superuser migration login can assume the owner role. The next CI improvement is a dedicated `school_migrator LOGIN NOINHERIT` membership with explicit SET ROLE permission, used by the existing end-to-end test and full migration run.


## Batch 46 — replace superuser migration login with dedicated NOINHERIT migrator

**Date:** 2026-12-11

### CI changes

- Added disposable `school_migrator LOGIN NOINHERIT NOSUPERUSER NOCREATEDB NOCREATEROLE NOREPLICATION`.
- Granted it database CONNECT and membership in `school_owner NOLOGIN`. With the member role's NOINHERIT attribute, the membership is expected to be INHERIT FALSE; SET ROLE remains permitted.
- The existing `RUN_MIGRATION_ROLE_INTEGRATION_TESTS=1` end-to-end test now authenticates as `school_migrator`, sets effective role to `school_owner`, and asserts `session_user=school_migrator` / `current_user=school_owner`.
- The complete migration chain now runs with the same non-superuser login and owner startup role.
- Extended `assert_migration_object_ownership.sql` to assert migrator attributes and the exact membership's SET/INHERIT flags.
- Bootstrap postgres remains limited to disposable CI role provisioning and read-only catalog assertions. It is no longer the migration login.

### Safety and status

- Static migration password exists only in ephemeral GitHub Actions PostgreSQL service; no production secret or persistent database is touched.
- This remains a migration identity test, not the API runtime least-privilege test. The API still uses DB_USER and has no separate runtime role configuration in the inspected code.
- Backend CI for the new non-superuser migrator workflow is pending; do not mark it passed until the full run completes.
- Deployment configuration/adoption of school_migrator + school_owner is still not established.
