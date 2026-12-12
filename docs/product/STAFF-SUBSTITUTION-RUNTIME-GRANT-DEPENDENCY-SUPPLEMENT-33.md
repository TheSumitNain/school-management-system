## Cancel-only privilege isolation — Batch 102

> **Runtime privilege evidence reconciliation (12 Dec 2026):** This supplement's dated CI status, pending-work list and grant statements are a historical checkpoint, not the current release decision. The current backend evidence is run [48932310680](https://github.com/TheSumitNain/school-management-system/actions/runs/48932310680), PASS on application source head `528df2243cd37527968cf2b6a549af0f35ecda76`, including the full Go/PostgreSQL integration suite and `go vet`. For the consolidated operation-by-operation disposable-fixture privilege boundary, use [Supplement 99](STAFF-SUBSTITUTION-OPERATION-GRANT-MATRIX-SUPPLEMENT-99.md), together with the operation-specific Cancel/Replace proofs in [102](STAFF-SUBSTITUTION-CANCEL-ONLY-PRIVILEGE-SUPPLEMENT-102.md) and [104](STAFF-SUBSTITUTION-REPLACE-PRIVILEGE-SUPPLEMENT-104.md). Do not use this historical note as a production grant instruction or independent proof that every scenario in this supplement has been separately re-certified. Production provisioning, browser acceptance, School Admin live acceptance and Windows validation remain governed by the [current-status ledger](STAFF-SUBSTITUTION-CURRENT-STATUS.md).


`STAFF-SUBSTITUTION-CANCEL-ONLY-PRIVILEGE-SUPPLEMENT-102.md` records the new negative-privilege proof: the restricted runtime test revokes `INSERT` on `staff_substitutions`, confirms the absence through the runtime connection, retains audit INSERT and narrow cancellation UPDATE, then executes the real Cancel path successfully. This proves Cancel does not require substitution INSERT. Source commit `f3a056146988008456a61417815fe158d79a0591`. At the time this historical note was written, backend CI had not yet completed; that status is superseded by the current source-head verification below.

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

The shared RBAC tests above establish ALLOW/DENY/delegation behavior. Batch 94 adds a feature-specific live-revocation assertion to `TestStaffSubstitutionRuntimeRoleCanCreatePostgresIntegration`: after create/replace/cancel and lifecycle/audit checks, the privileged setup pool revokes the fixture School Admin role. The same still-open `school_runtime` pool then attempts a fresh history read and must receive `ErrStaffSubstitutionAccessDenied`. This checks that feature authorization is re-evaluated against live role state on the same runtime pool.

## Latest restricted-runtime validation — Batches 94–96

Latest completed backend validation is PR run [48788094336](https://github.com/TheSumitNain/school-management-system/actions/runs/48788094336) on PR head `3d58604d075e8960077c1eea91d20bc1fadb26d2`. It passed disposable migration-owner provisioning, role separation, full migration application, restricted-runtime privilege audit SQL, protected-object ownership assertions, backend tests including PostgreSQL integration, and `go vet`.

The passing integration suite includes:
- Same-open-pool live School Admin role revocation denial.
- Restricted-runtime create, replace and cancel lifecycle, lifecycle audit assertions and terminal-history trigger protections.
- Restricted-runtime candidate availability query with `academic_years` read dependency; expected eligible teachers are returned.
- Restricted-runtime uncovered Mark/List workflow, duplicate-open conflict and append-only audit/history checks.
- Authorization-before-input-validation regressions for candidate lookup and uncovered Mark/List.

On PR head `a1fdfd9de8d509e2bfc2d24199be49d732768249`, frontend run [48789039013](https://github.com/TheSumitNain/school-management-system/actions/runs/48789039013) passed TypeScript/Vite build and Chromium setup, but its Playwright step was cancelled. Backend run [48789039154](https://github.com/TheSumitNain/school-management-system/actions/runs/48789039154) passed migration-owner provisioning, migration-role separation, full migration application, runtime privilege audit SQL and protected-object ownership assertions, but its backend test step was cancelled. Reruns have been requested; latest poll showed the backend job restarting and no new frontend job result yet. Neither workflow is green.

Candidate query direct read dependencies are now evidenced under `school_runtime`: `timetable_entries`, `academic_years`, `staff_profiles`, `users`, `teacher_subject_assignments`, `staff_substitutions`, `staff_leave_requests`, plus the shared authorization read surface. `academic_years` was added only to the disposable integration grant fixture after the real query exposed that dependency.

These tests remain disposable-DB evidence. No persistent grants are approved. The candidate matrix above still needs operation-by-operation review of the deployment provisioning mechanism, exact column-level lifecycle UPDATE, every route/tenant boundary, and School Admin acceptance.
## Candidate SELECT-only least-privilege proof — Batch 100

The same test now also separates Create from lifecycle UPDATE: after candidate lookup it restores `INSERT` on `staff_substitutions` and `audit_events` only, executes the real Create path, and asserts `has_table_privilege(..., 'UPDATE')` on `staff_substitutions` is false. It grants the narrow cancellation columns only immediately before the subsequent Cancel/Replace assertions. Thus Create is independently shown not to depend on lifecycle UPDATE. The historical note that a backend run was still required is superseded by the current source-head verification below.

Source commit `9cd20fc0ded06c6e476fdf3a28eec1828eebfd6b` strengthens `TestStaffSubstitutionRuntimeRoleCanCreatePostgresIntegration`: before candidate lookup, the test revokes lifecycle INSERT on `staff_substitutions`/`audit_events` and narrow lifecycle UPDATE on `staff_substitutions`, checks those privileges are absent via the restricted connection, runs the real candidate query and asserts both eligible teachers, then restores only the lifecycle grants required for the following mutation checks. This isolates candidate lookup from lifecycle write privileges without duplicating the full fixture. At that historical checkpoint, CI runs `48790036892` (backend) and `48790036735` (frontend) were queued for that source commit. This pending status is superseded by the later source-head backend verification below.

## Operation-by-operation matrix review — Batch 99

`STAFF-SUBSTITUTION-OPERATION-GRANT-MATRIX-SUPPLEMENT-99.md` now consolidates the exact disposable test grants by operation. It distinguishes direct repository audit INSERTs for create/cancel/replace from the V105 SECURITY DEFINER audit trigger for uncovered Mark, and records the candidate query's direct SELECT relations. It also identifies the remaining proof gap: the lifecycle fixture currently bundles create/cancel/replace grants, and the candidate query is tested inside the broader create fixture rather than with a dedicated candidate-only least-privilege set. Therefore the matrix is reviewed but not approved for production.

## Safety

All candidate grants in runtime integration tests are applied only to the disposable `school_management_test` database. No persistent role grants, production schema changes, or deployment configuration changes were made.


## Replace least-privilege assertion — Batch 104

Batch 104 extends the restricted-runtime lifecycle test immediately before Replace. Through the actual runtime connection it requires substitution INSERT and audit INSERT, denies table-level UPDATE, DELETE and TRUNCATE, permits UPDATE only on `status`, `cancelled_by_principal_id`, `cancelled_at` and `updated_at`, and denies UPDATE on immutable/source columns. After successful Replace it asserts exactly one cancellation audit event for the old row and exactly one assignment audit event for the replacement. Existing failed-Replace rollback assertions remain. This is disposable test evidence only. The requirement for a completed backend CI run was satisfied by run `48797727430` on source head `d7a8e4a`; it does not approve production grants.


## Current source-head CI checkpoint — 11 Dec 2026

The latest source head is `d7a8e4ae1805b7330bbdb83d2214aad3117508bd`. Backend CI run [48797727430](https://github.com/TheSumitNain/school-management-system/actions/runs/48797727430) completed successfully: disposable PostgreSQL role provisioning, migrations/runtime privilege checks, `go test -count=1 ./cmd/migrate`, `go test -count=1 -p 1 ./...`, and `go vet ./...` passed. This includes the strengthened Cancel and Replace operation-specific privilege assertions.

Frontend run [48797727527](https://github.com/TheSumitNain/school-management-system/actions/runs/48797727527) has passed the TypeScript/Vite production build and Chromium installation; Playwright browser acceptance is still running at this checkpoint. Earlier pending/queued CI statements are historical checkpoints and are superseded for backend validation by the completed run cited here. Do not treat the frontend run as passed until its conclusion is success.

No persistent database grants or production role changes are authorized. Deployment provisioning evidence, deployment-equivalent restricted-role validation, and School Admin live acceptance remain separate gates.


## PR-head verification checkpoint — 11 Dec 2026

The responsive acceptance/doc alignment batch is on PR head `0d4dabaf54bc0c347d2e69e43b98b182f38f9a43`. Backend run [48807424519](https://github.com/TheSumitNain/school-management-system/actions/runs/48807424519) passed disposable migration-owner/runtime separation, full Go/PostgreSQL integration and `go vet`. Frontend run [48807424515](https://github.com/TheSumitNain/school-management-system/actions/runs/48807424515) passed TypeScript/Vite production build and Chromium setup, but its Playwright suite was not completed at that checkpoint. The earlier frontend run [48801644100](https://github.com/TheSumitNain/school-management-system/actions/runs/48801644100) was cancelled during Playwright and is not a pass.

The follow-up documentation reconciliation produced PR head `bf214dcfdbdc34746f9ebff7b7b3cb9f1b406265`. Backend run [48808332392](https://github.com/TheSumitNain/school-management-system/actions/runs/48808332392) and frontend run [48808332175](https://github.com/TheSumitNain/school-management-system/actions/runs/48808332175) were active at the latest checkpoint; do not count either as passed until completed successfully. All runtime grants described here remain disposable-fixture evidence only. Deployment provisioning and live School Admin acceptance remain separate gates.


## Final documentation reconciliation checkpoint — 11 Dec 2026

The evidence above records the implementation-code CI result on `0d4dabaf54bc0c347d2e69e43b98b182f38f9a43` and the interim documentation head `bf214dcfdbdc34746f9ebff7b7b3cb9f1b406265`. The final documentation reconciliation commit supersedes that interim head; its backend and frontend workflows must both complete successfully before the final exit-gate report is closed. Do not treat an in-progress or cancelled Playwright run as acceptance.
