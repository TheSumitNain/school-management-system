# Staff Substitution API Authorization Review — Supplement 29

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
| `SUB-AUTH-03-COVERAGE` | Route-level test coverage for all seven routes | PARTIAL — 3 covered, 4 missing |
| `SUB-AUTH-03-READ-MANAGE` | Explicit read-only/manage-only separation across all seven routes | PENDING |
| `SUB-AUTH-03-AUTHN` | Substitution-specific unauthenticated route matrix | PENDING; generic middleware tests exist |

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

This closes the previously unverified authorization-order cases for uncovered mark/history and candidate lookup. It is not a foreign-record-ID tenant-isolation test: actual foreign school rows and identifiers remain a separate pending gate. Existing cross-school tests that pass a foreign `schoolID` are not equivalent to testing a real foreign record ID.

**Integration-test commit:** `62fa72e512b5dcb647403df70bed3d72d9b65f68`.

**Verification status:** source committed; PostgreSQL integration test not yet executed. The existing integration fixture is guarded by `RUN_POSTGRES_INTEGRATION_TESTS=1` and requires `school_management_test`; do not run against persistent `school_management`.
