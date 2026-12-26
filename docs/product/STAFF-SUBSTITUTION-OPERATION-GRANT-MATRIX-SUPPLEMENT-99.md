> **Current backend evidence pointer (13 Dec 2026; exact PR head `651ec5e6`):** Backend PR CI [49068499583](https://github.com/TheSumitNain/school-management-system/actions/runs/49068499583) completed **PASS** on exact PR head `651ec5e61ca04db57ba21e8554d3bb237ea5c08f`, including disposable migration-owner/runtime-role setup, migrations through V112, runtime privilege audit, protected-object ownership assertions, PostgreSQL integration tests and `go vet`. This validates the disposable CI fixture only; it is not production provisioning approval or a production grant manifest. Production provisioning remains **NOT APPROVED / BLOCKED** pending the deployment owner's actual provisioning artifact/procedure and deployment-equivalent restricted-runtime proof. Frontend/browser and authenticated School Admin acceptance gates remain independently tracked in the current-status ledger.

> **Backend evidence correction (12 Dec 2026):** The latest source-changing commit is `d9e6a6792e25b70882ca8816922669c34db53cd4`. Backend run [48937608053](https://github.com/TheSumitNain/school-management-system/actions/runs/48937608053) passed on docs checkpoint `be6e670f`, which contains that same source tree; it completed migration-owner/runtime setup, migrations, restricted-runtime privilege audit, ownership checks, PostgreSQL integration and `go vet`. The older `528df224` label is the docs-only backend-contract commit, not the source-changing commit. This matrix remains disposable-CI evidence only and is not a production grant manifest. Production provisioning, deployment-equivalent runtime proof and other release gates remain open per the current-status ledger.

# Staff Substitution Operation-by-Operation Runtime Grant Matrix — Supplement 99

> **Current source/CI reconciliation (12 Dec 2026):** This matrix has been cross-checked against current branch repository source and the restricted-runtime integration fixtures at code/test head `bd6c3819cb8b46f4e3284e9f8f2dd99974b766c9`. Backend PR CI [48993131150](https://github.com/TheSumitNain/school-management-system/actions/runs/48993131150) passed the full Go/PostgreSQL integration suite and `go vet` on that exact head. The operation-level matrix is therefore consolidated and CI-validated for the disposable fixture. It remains **NOT APPROVED for production** until the actual deployment-owner provisioning artifact/procedure, complete application-wide authorization grants and deployment-equivalent restricted-runtime evidence are reviewed.


> **Current evidence pointer (12 Dec 2026):** Operation-specific assertions described in this matrix have subsequently been included in the full backend PostgreSQL integration suite that passed in run [48932310680](https://github.com/TheSumitNain/school-management-system/actions/runs/48932310680) on application source head `528df2243cd37527968cf2b6a549af0f35ecda76`. The later docs-head backend run [48936494113](https://github.com/TheSumitNain/school-management-system/actions/runs/48936494113) also completed PASS, including the PostgreSQL integration suite and `go vet`; it revalidated the same unchanged application source `528df224`. The older `48797727430` and `48807424519` paragraphs below are historical checkpoints, not the latest backend status. This remains disposable-CI fixture evidence only; production approval is still blocked by the deployment-owner provisioning artifact/procedure and deployment-equivalent restricted-runtime validation. Consult the current-status ledger for all release gates.


> **Scope and evidence boundary.** This is an operation-by-operation least-privilege review matrix for the disposable CI runtime fixture, not a production provisioning manifest or approval. Its dated CI references are historical; the authoritative current CI and release-gate status is [STAFF-SUBSTITUTION-CURRENT-STATUS.md](STAFF-SUBSTITUTION-CURRENT-STATUS.md). Production grants must not be applied from this document alone; the deployment owner artifact/procedure and deployment-equivalent restricted-runtime proof remain mandatory.

**Date:** 2026-12-11  
**Branch:** `feature/academic-assignment-lifecycle`  
**Scope:** Consolidate the actual disposable `school_runtime` GRANT statements with repository SQL and SECURITY DEFINER trigger boundaries. This is a review matrix, not a production grant manifest.

## Shared authorization read surface

Every operation calls live `staffSubstitutionAuthorize` / `timetableAuthorize` before its protected workflow query. The restricted integration fixtures grant SELECT on:

`auth_principals`, `users`, `schools`, `principal_roles`, `roles`, `role_permissions`, `permissions`, `role_permission_delegations`, `user_permission_overrides`, and `staff_profiles`.

These grants support live principal/school state and effective role/delegation/override resolution. They are SELECT-only in the reviewed substitution fixture paths. The shared auth resolver is broader application infrastructure, so a production-wide grant must be reconciled with its complete query surface, not inferred solely from this feature's test list.

## Operation matrix

| Operation | Direct relation privileges evidenced in disposable fixture | Direct SQL purpose | Runtime integration evidence |
|---|---|---|---|
| Substitution list | `SELECT staff_substitutions` + shared authorization SELECT | Tenant/date/staff-filtered history read | `TestStaffSubstitutionRuntimeRoleCanListPostgresIntegration`; `TestStaffSubstitutionRuntimeRoleListsNonEmptyPostgresIntegration` |
| Candidate availability | `SELECT timetable_entries`, `academic_years`, `staff_profiles`, `users`, `teacher_subject_assignments`, `staff_substitutions`, `staff_leave_requests` + shared authorization SELECT | One scoped lesson/candidate/workload query and invalid-lesson existence check | Candidate query executes through `school_runtime` in `TestStaffSubstitutionRuntimeRoleCanCreatePostgresIntegration`; expected eligible teachers are asserted |
| Create substitution | `SELECT timetable_entries` and the candidate/validation relations above; `INSERT staff_substitutions`; `INSERT audit_events`; shared authorization SELECT | Read selected lesson, insert assignment, append direct lifecycle audit, read inserted snapshot | `TestStaffSubstitutionRuntimeRoleCanCreatePostgresIntegration` |
| Cancel substitution | `SELECT staff_substitutions`; narrow column `UPDATE` on `status`, `cancelled_by_principal_id`, `cancelled_at`, `updated_at`; `INSERT audit_events`; shared authorization SELECT | Lock current assignment, update only terminal lifecycle fields, append direct cancellation audit | Same restricted lifecycle integration test; verify the exact columns and protected immutable columns |
| Replace substitution | `SELECT staff_substitutions`; narrow lifecycle column `UPDATE`; `INSERT staff_substitutions`; `INSERT audit_events`; shared authorization SELECT | Atomically cancel old row, insert replacement snapshot, append both lifecycle audit events | Same restricted lifecycle integration test; rollback and terminal-state assertions |
| Mark uncovered | `SELECT staff_substitution_uncovered_periods` + shared authorization SELECT; `INSERT staff_substitution_uncovered_periods` | Insert an open decision and read back its immutable snapshot | `TestStaffSubstitutionRuntimeRoleCanMarkAndListUncoveredPostgresIntegration` |
| List uncovered history | `SELECT staff_substitution_uncovered_periods` + shared authorization SELECT | Count and page the tenant/date-filtered immutable history | Same uncovered runtime integration test |


## Trigger and audit-effect matrix — source cross-check

| Operation | Direct repository write | Trusted trigger effect | Audit behavior | Runtime privilege boundary |
|---|---|---|---|---|
| List substitutions | None | None required by list query | No audit write | SELECT on `staff_substitutions` plus shared authorization SELECT |
| Candidate availability | None | No write trigger | No audit write | SELECT-only candidate relations; no lifecycle INSERT/UPDATE |
| Create substitution | INSERT `staff_substitutions`; direct INSERT `audit_events` | Eligibility/employment/leave/timetable guards validate insert; V105 may resolve a matching open uncovered decision | One direct `staff.substitution.assigned` event; uncovered resolution event is trigger-side | Substitution INSERT + audit INSERT; no lifecycle UPDATE, DELETE or TRUNCATE |
| Cancel substitution | UPDATE four lifecycle columns; direct INSERT `audit_events` | Lifecycle guards validate terminal transition | One direct `staff.substitution.cancelled` event | Narrow column UPDATE only; no substitution INSERT, table-level UPDATE, DELETE or TRUNCATE |
| Replace substitution | UPDATE four lifecycle columns; INSERT replacement row; two direct INSERTs into `audit_events` | New-row guards revalidate eligibility; V105 may resolve matching open uncovered decision | One cancellation event for old row and one assignment event for replacement, in same transaction | Narrow lifecycle UPDATE + substitution INSERT + audit INSERT; no immutable-column UPDATE, DELETE or TRUNCATE |
| Mark uncovered | INSERT and read-back SELECT on `staff_substitution_uncovered_periods` | V105 snapshots the lesson and validates school/year/weekday/link constraints | V105 SECURITY DEFINER audit trigger appends one marked event | Uncovered SELECT + INSERT; no direct audit INSERT and no UPDATE/DELETE/TRUNCATE |
| List uncovered history | SELECT count + paginated SELECT on `staff_substitution_uncovered_periods` | None | No audit write | Uncovered SELECT only; no INSERT/UPDATE/DELETE/TRUNCATE |

The trigger-produced audit/resolution writes run through trusted SECURITY DEFINER functions; they are not a reason to grant the runtime direct UPDATE on uncovered history or direct EXECUTE on trigger-only functions. Create/Cancel/Replace audit rows are direct repository writes and therefore require audit INSERT. The separate uncovered integration fixture explicitly demonstrates Mark + List with no audit INSERT grant and denies UPDATE/DELETE on uncovered history plus UPDATE/DELETE/TRUNCATE on audit history.

## Privileges intentionally not required by these feature paths

- No runtime `UPDATE`, `DELETE` or `TRUNCATE` on `staff_substitution_uncovered_periods`.
- No runtime `UPDATE`, `DELETE` or `TRUNCATE` on `audit_events`.
- No runtime `DELETE` or `TRUNCATE` on `staff_substitutions`.
- No runtime UPDATE on immutable `staff_substitutions` columns: `school_id`, `timetable_entry_id`, `period_id`, `cover_date`, `original_teacher_principal_id`, `substitute_teacher_principal_id`, `reason`, `created_by_principal_id`.
- No runtime UPDATE on timetable, staff profile, user, teacher-subject assignment, authorization or leave relations for substitution trigger side effects.
- No direct runtime EXECUTE on trigger-only V109/V110 SECURITY DEFINER functions. Protected trigger functions are owned by `school_owner`, SECURITY DEFINER, fixed `search_path=pg_catalog, public`; trigger execution is validated by actual DML rather than granting the application role function execution.
- No sequence privilege is presumed: PostgreSQL 18 disposable integration runs must prove identity-column inserts without adding a sequence grant.
- No schema/database CREATE, object ownership, superuser, CREATEROLE, CREATEDB, migration role membership or `SET ROLE school_owner` capability.

## Important distinction: repository writes vs trigger side effects

Create/cancel/replace directly insert lifecycle audit events through repository SQL, so their test fixture explicitly grants `INSERT` on `audit_events`. The uncovered repository path does not directly insert an audit event; the V105 SECURITY DEFINER audit trigger appends it. The uncovered runtime fixture therefore grants INSERT only on `staff_substitution_uncovered_periods`, and the integration test asserts exactly one audit event appears. Do not add runtime audit INSERT solely because the trigger writes audit history.

Similarly, V105 may resolve an open uncovered decision from a trusted SECURITY DEFINER trigger after substitution creation. That trusted trigger effect does not grant the application role UPDATE on uncovered history.

## Evidence limitations / remaining proof

1. The lifecycle integration fixture separates Create from lifecycle UPDATE: Create succeeds after only INSERT is restored, and the runtime connection confirms no table-level UPDATE on `staff_substitutions`.
2. Cancel is now independently exercised after revoking `INSERT` on `staff_substitutions` while retaining `audit_events` INSERT and the narrow lifecycle UPDATE columns. The runtime connection asserts substitution INSERT is absent, then the real Cancel operation succeeds. This proves Cancel does not depend on creating a new substitution.
3. Batch 104 adds an explicit Replace privilege matrix assertion: only four lifecycle UPDATE columns are allowed; table-level UPDATE, immutable-column UPDATE, DELETE and TRUNCATE are denied, while substitution INSERT and audit INSERT are required. Successful Replace also asserts exactly one cancellation audit for the old row and one assignment audit for the replacement. This assertion was validated by backend CI run `48797727430` on source head `d7a8e4a`.
4. Candidate lookup now has an isolated SELECT-only proof inside `TestStaffSubstitutionRuntimeRoleCanCreatePostgresIntegration`: the test revokes lifecycle INSERT and narrow UPDATE grants, asserts those privileges are absent through the runtime connection, runs the candidate query and verifies the expected candidates, then restores only the lifecycle grants needed by subsequent create/cancel/replace assertions. This narrows the candidate path's privilege evidence without duplicating the large timetable fixture. The new assertion was validated by backend CI run `48797727430` on source head `d7a8e4a`.
5. The uncovered runtime test is the cleanest isolated grant fixture: it grants shared authorization SELECT, uncovered-history SELECT and uncovered-history INSERT only. It proves the trigger appends one audit event without a direct audit INSERT grant, and explicitly denies UPDATE/DELETE on uncovered history and UPDATE/DELETE/TRUNCATE on audit history.
6. The feature tests do not constitute a complete application-wide runtime grant manifest. Authorization loaders and other API modules may need additional objects; do not use this matrix as a blanket role provisioning script.
7. The deployment provisioning artifact remains unavailable in the reviewed repository locations. Production role provisioning and persistent grants remain blocked pending deployment-owner evidence and a deployment-equivalent disposable test.

## Release decision

**Operation matrix status: reviewed, not approved for production.** Candidate lookup has a SELECT-only proof; Create succeeds without lifecycle UPDATE; Cancel succeeds without substitution INSERT. Replace has an explicit least-privilege assertion in Batch 104, validated by backend CI run `48797727430` on source head `d7a8e4a`. The production deployment mechanism must also be inspected. No persistent grant, migration, schema or deployment secret was changed.

## Source files reviewed

- `backend/internal/repository/staff_substitution_repository.go`
- `backend/internal/repository/staff_substitution_candidates.go`
- `backend/internal/repository/staff_substitution_uncovered_repository.go`
- `backend/internal/repository/staff_substitution_runtime_role_integration_test.go`
- `backend/internal/repository/staff_substitution_runtime_uncovered_integration_test.go`
- `backend/internal/repository/staff_substitution_authorization_order_integration_test.go`
- `docs/product/STAFF-SUBSTITUTION-RUNTIME-GRANT-DEPENDENCY-SUPPLEMENT-33.md`
- `docs/product/STAFF-SUBSTITUTION-DEPLOYMENT-ROLE-PROVISIONING-REVIEW-SUPPLEMENT-98.md`

## Historical CI state at review

At this earlier review checkpoint, PR workflow runs Backend `48789039154` and Frontend `48789039013` were repeatedly cancelled or queued. This historical status is superseded by the current CI evidence below; re-check GitHub Actions before closing the exit gate.

## Current CI evidence — 11 Dec 2026

Historical backend CI run [48797727430](https://github.com/TheSumitNain/school-management-system/actions/runs/48797727430) passed on source head `d7a8e4ae1805b7330bbdb83d2214aad3117508bd`. The current PR-head backend run is recorded below. Candidate lookup remains SELECT-only; Create succeeds without lifecycle UPDATE; Cancel succeeds without substitution INSERT and proves the exact four-column lifecycle UPDATE boundary with no table-level UPDATE, immutable-column UPDATE, DELETE or TRUNCATE, plus exactly one successful cancellation audit event. Replace proves the same narrow UPDATE boundary and its exact cancellation/replacement audit metadata. Mark/List uncovered remains covered by its separate restricted-runtime integration test and V105 SECURITY DEFINER audit path.

The complete backend PostgreSQL integration suite and `go vet ./...` passed again on PR head `0d4dabaf54bc0c347d2e69e43b98b182f38f9a43` in run [48807424519](https://github.com/TheSumitNain/school-management-system/actions/runs/48807424519), including disposable migration-owner/runtime separation. Frontend run [48807424515](https://github.com/TheSumitNain/school-management-system/actions/runs/48807424515) passed TypeScript/Vite production build and Chromium installation; Playwright remained in progress at the latest checkpoint. Earlier run [48801644100](https://github.com/TheSumitNain/school-management-system/actions/runs/48801644100) was cancelled before Playwright completed and is not counted as a pass.

**Operation matrix: backend CI-validated for the disposable integration fixture; NOT approved for production.** Deployment provisioning, application-wide runtime grant surface, frontend browser acceptance, and School Admin live acceptance remain open. Do not apply persistent grants from this matrix.


## Current-source audit — 12 Dec 2026

The current branch source was re-read after the last CI run:
- `staff_substitution_repository.go`: Create, Cancel and Replace direct SQL write paths and their audit statements.
- `staff_substitution_candidates.go`: bounded candidate SELECT and conflict/leave/assignment reads.
- `staff_substitution_uncovered_repository.go`: Mark INSERT plus read-back SELECT; List count/page SELECT.
- `staff_substitution_runtime_role_integration_test.go`: shared authorization SELECT, candidate-only privilege revocation, Create/Cancel/Replace write assertions, narrow four-column UPDATE checks, and denied protected writes.
- `staff_substitution_runtime_uncovered_integration_test.go`: isolated uncovered SELECT/INSERT grants, SECURITY DEFINER audit observation, and denied UPDATE/DELETE/TRUNCATE checks.

**Result:** CI-fixture operation matrix consolidation and source cross-check are complete. Production grant approval is still open because the deployment-owner artifact/procedure and full application-wide authorization grant surface are not available for review. No production grants, migrations, secrets or deployment settings changed.


## Shared authorization read-surface reconciliation — 12 Dec 2026, head `79c7e59e`

The Staff Substitution repository delegates authorization through `staffSubstitutionAuthorize` → `timetableAuthorize` → `authorizeAcademic` → `loadEffectivePermissions`. Source review of `academic_repository.go` and `principal_authorization_repository.go` confirms the effective-permission read dependencies:
- Principal/school identity: `auth_principals`, `users`, `schools`.
- Active role and permission catalogue: `principal_roles`, `roles`, `role_permissions`, `permissions`.
- Delegation and user overrides: `role_permission_delegations`, `user_permission_overrides`.
- Teacher-role employment eligibility: `staff_profiles`.

The resolver checks active principal/user/school state, active role membership, role scope and principal type, permission catalogue activity, exact non-revoked delegation identity, active teaching employment for the teacher role, delegated ALLOW overrides and explicit DENY overrides. The fixture grants SELECT on the ten shared authorization tables listed above plus `staff_substitutions`, scoped to the disposable integration DB. This confirms the CI fixture's shared authorization read surface matches the source path. It is not a production grant manifest and does not prove production effective privileges. No production grants or settings changed.
