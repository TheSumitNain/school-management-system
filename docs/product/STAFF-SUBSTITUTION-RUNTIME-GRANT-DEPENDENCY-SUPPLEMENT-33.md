# Staff Substitution Runtime Grant Dependency Analysis — Supplement 33

**Date:** 2026-12-11  
**Batch:** 50, amended in Batch 92 and refreshed in Batch 93  
**Scope:** Derive candidate PostgreSQL object privileges from repository SQL and V60–V110 trigger definitions. This is a dependency analysis, not a grant script.

## Decision

Do not apply persistent grants yet. Every operation first runs live RBAC authorization, and successful operations must be proven using the actual restricted login. Direct repository SQL alone is not sufficient to derive trigger privileges.

## Repository-level authorization dependencies

`authorizeAcademic` and `loadEffectivePermissions` establish these read dependencies:

| Relation | Why runtime reads it |
|---|---|
| `auth_principals`, `users`, `schools` | Verify active staff principal, same-school identity, user and school status |
| `principal_roles`, `roles`, `role_permissions`, `permissions` | Resolve active role grants and active permission catalogue |
| `role_permission_delegations` | Validate exact active delegation for custom-role grants |
| `user_permission_overrides` | Apply user-specific ALLOW and DENY overrides |
| `staff_profiles` | Validate active teaching staff in role grant and trigger paths |

The School Admin special-case check also reads `principal_roles` and `roles`. Runtime access must be read-only for these authorization relations in this feature path; permission revocation must take effect through fresh live reads.

## Direct feature repository statements

| Relation | Candidate operation | Evidence |
|---|---|---|
| `timetable_entries` | SELECT for Create lookup | `CreateStaffSubstitution` |
| `staff_substitutions` | SELECT; INSERT; narrow UPDATE of cancellation fields | List/Create/Cancel/Replace repository methods |
| `staff_substitution_uncovered_periods` | SELECT; INSERT for Mark; no direct UPDATE/DELETE | Uncovered Mark/List repository methods |
| `audit_events` | INSERT for application lifecycle events | Assignment, cancellation and replacement repository methods |
| `schools` | SELECT and row lock through timezone verification helper | `lockAndVerifySchoolTimezone` |
| `academic_years` | SELECT in V60 validation | V60 trigger |
| `staff_profiles` | SELECT in RBAC; trigger validation reads | Authorization and V60 validation |
| `users` | SELECT in RBAC and V60 validation | Authorization and V60 validation |
| `teacher_subject_assignments` | SELECT in V60 validation | V60 trigger |
| `staff_leave_requests` | SELECT in V60/V107 validation | V60 and V107 triggers |
| `sections`, `classes`, `subjects`, `timetable_periods` | SELECT for immutable snapshot construction | V60 and V105 trigger validation |

## Trigger-owned side effects and V108 security boundary

V60/V105/V106/V107 initially contained trigger-side reads, row locks, audit inserts, and uncovered-record resolution. V108 deliberately converts the protected trigger functions to `SECURITY DEFINER`, assigns them to `school_owner`, fixes `search_path=pg_catalog, public`, and keeps the API runtime role free of protected-table UPDATE privileges.

Consequences for the application role:

- Successful substitution INSERT may invoke the V60/V105/V106/V107 trigger chain without granting runtime UPDATE on timetable, staff, user, leave, or uncovered-history relations.
- The V105 uncovered AFTER INSERT resolver may update an open uncovered decision as the trusted function owner; this does **not** justify granting runtime UPDATE on `staff_substitution_uncovered_periods`.
- The V105 audit trigger writes `audit_events` under its trusted function owner. The direct repository audit INSERTs for substitution assignment/cancellation/replacement remain application-role writes and require INSERT on `audit_events`.
- The V105 guard rejects DELETE and all updates except one valid open-to-resolved transition. Runtime must not receive UPDATE/DELETE merely because the trigger supports the transition.
- Trigger function EXECUTE ACL alone is not the acceptance test. Successful DML must fire triggers under the actual runtime login and prove the complete path.

## Candidate privilege shape (not yet grants)

1. SELECT on the authorization relations above.
2. SELECT on repository-read and validation relations needed by the relevant operations.
3. `staff_substitutions`: SELECT + INSERT and narrowly scoped UPDATE on cancellation fields only; no DELETE/TRUNCATE.
4. `staff_substitution_uncovered_periods`: SELECT + INSERT only; no UPDATE/DELETE/TRUNCATE.
5. `audit_events`: INSERT only where direct repository audit writes occur; no UPDATE/DELETE/TRUNCATE.
6. No schema CREATE, database CREATE, object ownership, owner-role membership, or migration DDL privileges.

No identity-sequence grant is presumed. PostgreSQL 18 CI must prove the actual INSERT path before any sequence privilege is added. Do not widen privileges based on trigger body side effects after V108; those execute under the trusted owner.

## Acceptance tests required before a grant set is approved

- List feature records with runtime login and same-school RBAC.
- Create substitution without leave reference and with valid approved leave reference.
- Cancel and replace an eligible record.
- Mark an uncovered period and list its history as `school_runtime`; assert duplicate-open conflict and exactly one audit event.
- Prove runtime cannot UPDATE/DELETE uncovered history or UPDATE/DELETE/TRUNCATE audit history.
- Exercise V106 employment-end and V107 effective-leave-end guards (accepted and rejected boundary cases).
- Verify audit rows are inserted, then verify UPDATE / DELETE / TRUNCATE on audit_events still fail with SQLSTATE 42501 after all legitimate API grants.
- Verify direct DELETE of staff_substitutions fails and trigger-protected identity fields cannot be changed.
- Verify no cross-school data is returned or changed.
- Verify permission revocation / DENY override immediately blocks the same runtime actor.

## Authorization evidence — existing coverage (Batch 93 review)

The requested permission-revocation and explicit-DENY concern is already represented in the existing repository integration suite; no duplicate test was added.

- `role_repository_integration_test.go` exercises live effective permission resolution after an ALLOW override, replacement with an explicit DENY override, deletion of that override, and immediate denial after revoking the exact delegation backing an ALLOW override. The test also checks cross-school override isolation and protected School Admin override behavior.
- `exact_delegation_revocation_v16_integration_test.go` independently proves that revoking an exact delegation does not reactivate a custom-role grant or ALLOW override when a new delegation for the same permission is created; explicit rebinding is required.
- `authorizeAcademic` reloads the actor and calls the shared `loadEffectivePermissions` on each repository operation. The resolver loads current role/delegation/override rows and removes explicitly denied permissions. This is a live DB check, not a token-cached permission decision.

This establishes shared RBAC behavior and source-level wiring. Batch 94 extends `TestStaffSubstitutionRuntimeRoleCanCreatePostgresIntegration`: after the runtime pool successfully completes create/replace/cancel and verifies lifecycle/audit invariants, the privileged setup pool revokes the fixture School Admin role. The same still-open `school_runtime` connection then attempts a fresh history read and must receive `ErrStaffSubstitutionAccessDenied`. This specifically tests that runtime authorization is re-evaluated against live RBAC state rather than a cached permission snapshot. The new assertion is awaiting latest-head Backend CI; it is not yet counted as passing.

## Latest implementation evidence — Batch 93

The added `TestStaffSubstitutionRuntimeRoleCanMarkAndListUncoveredPostgresIntegration` uses a separate `school_runtime` pool for the actual Mark and List repository calls. Its disposable-only candidate grants are SELECT on the RBAC read surface and uncovered history, plus INSERT on uncovered history. It asserts the connection identity, exact returned history, duplicate-open conflict, one audit event, and denial of UPDATE/DELETE on uncovered history and UPDATE/DELETE/TRUNCATE on audit history.

The fixture's School Admin role assignment is seeded in a separate privileged transaction with the trigger bypass scoped only to that seed. User/auth-principal and timetable fixtures are then created in a fresh transaction with normal triggers enabled. The username uses a bounded lowercase hexadecimal suffix to satisfy the database's 3–32 character username constraint.

The first corrected test attempt exposed that username fixture constraint and was cancelled before test execution in the subsequent superseded PR attempt. The current feature head at this review is `e8dacffe0427abf6570394c37d5044259b59389f`. Latest CI evidence:
- Backend push run `48779606837`: PostgreSQL integration currently running after migration/ownership/privilege-audit steps passed.
- Backend PR run `48779612375`: PostgreSQL integration currently running after the same prerequisite steps passed.
- Frontend PR run `48779612398`: TypeScript/Vite build passed; Playwright acceptance suite currently running.

Do not mark the uncovered runtime test or overall exit gate validated until the latest-head runs complete successfully. These are duplicate push/PR checks for the same source head, not independent feature coverage.

## Safety

All candidate grants in runtime integration tests are applied only to the disposable `school_management_test` database. No persistent role grants, production schema changes, or deployment configuration changes were made.
