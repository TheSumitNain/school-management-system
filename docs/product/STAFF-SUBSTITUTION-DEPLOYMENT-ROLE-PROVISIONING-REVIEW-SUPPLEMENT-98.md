> **Current evidence pointer (15 Dec 2026):** The application now includes V115's owner-controlled schedule-mutex assertion on restricted-runtime INSERT/UPDATE to `staff_substitutions` and `staff_substitution_uncovered_periods`. Backend CI [49465779024](https://github.com/TheSumitNain/school-management-system/actions/runs/49465779024) passed V115 migration/ownership checks, runtime ACL audit, PostgreSQL integration and `go vet`; frontend CI [49464589367](https://github.com/TheSumitNain/school-management-system/actions/runs/49464589367) passed build and all Playwright shards. Runtime grant checks include table and column DML for the authoritative source tables. **This remains disposable-CI evidence only. Production provisioning is still NOT APPROVED / BLOCKED** because no actual deployment-owner provisioning artifact/procedure or deployment-equivalent restricted-runtime proof has been supplied. No production or persistent local database/role/grant was changed. See [current status](STAFF-SUBSTITUTION-CURRENT-STATUS.md) and [timetable concurrency audit](TIMETABLE-CONCURRENCY-LOCK-AUDIT.md) for current lock evidence.

> **Current evidence pointer (13 Dec 2026; CI-tested application/PR head `57d198700dd99167533b36fba5ce759e3524a954`):** Backend CI [49103543164](https://github.com/TheSumitNain/school-management-system/actions/runs/49103543164) **PASS** (migrations through V112, restricted-runtime audit, protected-object ownership, PostgreSQL integration and `go vet`). Frontend CI [49103543172](https://github.com/TheSumitNain/school-management-system/actions/runs/49103543172) completed build/Chromium setup **PASS** and Playwright **240 passed / 9 failed**; all nine failures are outside Staff Substitution (diagnostics [16672430938](https://github.com/TheSumitNain/school-management-system/actions/runs/49103543172/artifacts/16672430938)). These are disposable-CI results only. Repository review still found no checked-in deployment-owner provisioning artifact/procedure. Production provisioning remains **NOT APPROVED / BLOCKED** pending the actual deployment procedure and deployment-equivalent restricted-runtime proof. Local `school_management_test` role setup/migrations remain gated on the read-only ownership preflight; the manual `school_management` database remains untouched.

> **Historical evidence pointer — superseded 13 Dec 2026:**
# Staff Substitution Deployment Database-Role Provisioning Review — Supplement 98

> **Historical evidence pointer — superseded 12 Dec 2026:** At that earlier checkpoint, the current-status ledger recorded backend source-head run [48932310680](https://github.com/TheSumitNain/school-management-system/actions/runs/48932310680) and docs-checkpoint run [48936494113](https://github.com/TheSumitNain/school-management-system/actions/runs/48936494113) as PASS on unchanged application source head `528df2243cd37527968cf2b6a549af0f35ecda76`. The dated CI paragraphs below are historical snapshots. CI's disposable role setup does not establish production provisioning; this review remains NOT APPROVED / BLOCKED until the deployment owner supplies the actual provisioning artifact/procedure and deployment-equivalent restricted-runtime validation is completed. Browser, authenticated School Admin and Windows acceptance are independent gates.


> **Current status:** See [STAFF-SUBSTITUTION-CURRENT-STATUS.md](STAFF-SUBSTITUTION-CURRENT-STATUS.md) for the authoritative release decision and gate matrix. This supplement records deployment-role requirements and evidence boundaries; it does not certify production provisioning.


**Date:** 2026-12-11  
**Branch:** `feature/academic-assignment-lifecycle`  
**Scope:** Review the checked-in application/migration configuration boundary and identify the deployment provisioning requirements for the restricted PostgreSQL runtime role. No deployment or database changes are made.

## Source findings

1. `backend/internal/config/config.go` loads a single `DB_USER` / `DB_PASSWORD` pair into the application configuration.
2. `backend/cmd/api/main.go` calls `database.Connect(ctx, cfg)` using that configuration. The API connection path does not read or apply `DB_MIGRATION_ROLE`.
3. `backend/internal/database/connection.go` builds the API pool directly from `DB_USER`, `DB_PASSWORD`, host, port and database name.
4. `backend/cmd/migrate/main.go` is a separate process. It uses the same base DB connection settings and optionally applies `DB_MIGRATION_ROLE` as a PostgreSQL startup role; the setting is explicitly migration-process-only.
5. `backend/.env.example` documents `DB_MIGRATION_ROLE` as migration-process-only and says not to set it for the API.
6. `.github/workflows/backend-ci.yml` provisions `school_owner`, `school_migrator` and `school_runtime` only inside its disposable PostgreSQL service. This is CI fixture provisioning, not production provisioning.

No checked-in deployment manifest or production provisioning script was found in the reviewed common locations (`Dockerfile`, Compose manifests, Render/Fly/Railway manifests, and backend runtime env template). Therefore the repository does not currently provide enough evidence to certify how production creates these roles or applies the feature-specific grants. Absence in these reviewed locations is not proof that no external deployment configuration exists.

## Required deployment split (recommendation; not applied)

| Process | Login (`DB_USER`) | Startup role | Purpose |
|---|---|---|---|
| API service | `school_runtime` | none | Normal application queries and feature operations under least privilege |
| Migration job | `school_migrator` | `school_owner` via `DB_MIGRATION_ROLE` | Controlled schema migrations through the NOLOGIN owner |

Requirements:
- API secret store must provide only the runtime login credentials; never owner or migrator credentials.
- Migration job credentials must be separate from API credentials and unavailable to the API process.
- `school_migrator` must remain `NOINHERIT`, non-superuser and unable to perform owner DDL without explicitly setting the approved owner role.
- `school_runtime` must not be a member of `school_owner` or `school_migrator`, must not own protected objects, and must not be able to `SET ROLE` to either.
- Provisioning must be repeatable/idempotent and must fail deployment if role attributes, memberships, object ownership, or effective grants drift from the reviewed manifest.
- Keep TLS verification enabled in production (`DB_SSLMODE=verify-full`) and use managed secrets; do not commit credentials.

## Grant evidence boundary

The integration tests prove selected operation paths using disposable grants, not a complete production grant manifest:

- Read/list path: authorization read surface plus `staff_substitutions` SELECT.
- Candidate path: authorization read surface plus `staff_profiles`, `users`, `timetable_entries`, `academic_years`, `teacher_subject_assignments`, `staff_substitutions` and `staff_leave_requests` SELECT.
- Create path: SELECT dependencies, INSERT on `staff_substitutions` and `audit_events`.
- Lifecycle cancel path: narrow UPDATE columns `status`, `cancelled_by_principal_id`, `cancelled_at`, `updated_at` on `staff_substitutions`.
- Uncovered path: authorization/validation SELECT dependencies and `staff_substitution_uncovered_periods` SELECT + INSERT; no runtime UPDATE/DELETE/TRUNCATE.
- Audit history remains append-only for runtime; no UPDATE/DELETE/TRUNCATE.

These candidate per-test grants are now consolidated at the disposable-CI evidence level in [Supplement 99](STAFF-SUBSTITUTION-OPERATION-GRANT-MATRIX-SUPPLEMENT-99.md), including the operation-specific relation reads/writes, exact four-column lifecycle UPDATE boundary, direct audit writes, SECURITY DEFINER audit/resolution effects, and denied mutation privileges. The production effective-grant review remains open: the deployment artifact/procedure and complete shared authorization resolver surface must be inspected before any production approval. Do not infer that the union of fixture grants is approved for production.

## Operation-matrix reconciliation — 12 Dec 2026

> **Operation-matrix reconciliation (12 Dec 2026):** The operation-by-operation minimum-privilege matrix for the **disposable CI fixture** is now consolidated and source-cross-checked in [Supplement 99](STAFF-SUBSTITUTION-OPERATION-GRANT-MATRIX-SUPPLEMENT-99.md). It covers List, Candidate, Create, Cancel, Replace, Mark Uncovered and List Uncovered, including the direct repository writes, narrow cancellation UPDATE columns, direct versus SECURITY DEFINER audit effects, and denied mutation privileges. This resolves the earlier documentation gap at the CI-fixture evidence level only. It does **not** sign off production effective grants: the actual deployment artifact/procedure, application-wide shared authorization query surface, deployment-equivalent proof and reviewer approval are still missing. Backend CI [48993131150](https://github.com/TheSumitNain/school-management-system/actions/runs/48993131150) passed on exact code/test head `bd6c3819`; disposable CI is not production approval.


## Deployment-owner evidence intake checklist

The following is the minimum evidence package to request from the deployment owner. It is a review checklist, not an authorization to provision roles or grants.

| Evidence item | Required contents | Review outcome |
|---|---|---|
| Deployment topology | Hosting/provider, API service identity, migration-job identity, database endpoint/database name, and which process receives each secret (secret values must never be copied into this document) | Confirm API and migration credentials are isolated. |
| Actual provisioning artifact | Version-controlled SQL/IaC/automation or the provider's managed-database procedure, with its owner and revision | Confirm the artifact is the one actually used by the target environment. |
| Role attributes and membership | Login/NOLOGIN, superuser/create-role/create-db flags, INHERIT/NOINHERIT, role memberships and ability to SET ROLE | Prove runtime cannot assume owner or migrator privileges. |
| Ownership and grants | Schema/table/sequence/function ownership; table, column, sequence and function privileges; default privileges; grants on security-definer functions | Compare effective privileges with the approved operation-by-operation minimum matrix. |
| Trigger and audit effects | Exact trigger functions, SECURITY DEFINER owner/search_path, audit insert behavior and indirect writes for create/cancel/replace/uncovered paths | Confirm the API runtime can invoke only intended paths and cannot directly mutate protected rows. |
| Connection security | Production TLS mode/certificate verification and secret-manager references (not secret values) | Confirm verified TLS and no credentials committed or shared with the API beyond its runtime login. |
| Repeatability and recovery | Idempotency behavior, drift detection, failure behavior, rollback/recovery procedure | Confirm provisioning fails closed on unexpected role/grant/ownership drift. |
| Deployment-equivalent proof | Disposable environment using the same provisioning artifact/procedure and equivalent provider settings; captured role/ACL audit plus full restricted-runtime integration result | Verify the exact resulting privileges, not a hand-created approximation. |

**Acceptance record:** record reviewer, deployment owner, target environment, artifact revision, execution date, effective-role/ACL audit reference, restricted-runtime test run, deviations and explicit approval decision. Redact credentials, tokens, private keys and secret values.

Do not mark the gate approved if any artifact is missing, if the test uses broader privileges than production, or if the effective grants cannot be tied back to the supplied provisioning revision.

## Release gate decision

**Deployment provisioning review: NOT APPROVED / BLOCKED.** There is no reviewed production provisioning artifact to validate, and the full effective grant matrix is not yet signed off. Do not create/apply persistent grants or change deployment secrets from this supplement.

To close this gate, the deployment owner must provide the actual provisioning manifest/script or managed-database procedure. Review it against the role split above, then run a disposable deployment-equivalent provisioning test and re-run all restricted-runtime integration tests against the exact resulting privileges.

## Historical CI and review checkpoint archive

> The dated checkpoints below preserve the evidence available at each review point. They are not a live status feed and older entries may be superseded. The current production-provisioning decision and release gate matrix are maintained in [STAFF-SUBSTITUTION-CURRENT-STATUS.md](STAFF-SUBSTITUTION-CURRENT-STATUS.md). Production provisioning remains unapproved unless that ledger records new deployment-owner evidence and restricted-runtime validation.

## CI checkpoint

At document creation, latest PR head `a1fdfd9de8d509e2bfc2d24199be49d732768249` has:
- Backend run [48789039154](https://github.com/TheSumitNain/school-management-system/actions/runs/48789039154): migration setup, role separation, migrations, runtime privilege audit and object ownership checks passed; PostgreSQL integration tests still running.
- Frontend run [48789039013](https://github.com/TheSumitNain/school-management-system/actions/runs/48789039013): TypeScript/Vite build and Chromium setup passed; Playwright still running.

Neither workflow is marked green in this checkpoint. No production grant, migration, schema, deployment manifest or secret was changed.

## Latest CI checkpoint — 11 Dec 2026

Latest source head: `d7a8e4ae1805b7330bbdb83d2214aad3117508bd`. Backend CI [48797727430](https://github.com/TheSumitNain/school-management-system/actions/runs/48797727430) passed the disposable PostgreSQL integration suite and `go vet ./...`, including the current restricted-runtime Cancel/Replace grant assertions. Frontend CI [48797727527](https://github.com/TheSumitNain/school-management-system/actions/runs/48797727527) passed the production build and Chromium installation; Playwright is still in progress at this checkpoint.

**Deployment provisioning review remains NOT APPROVED / BLOCKED.** CI provisions disposable test roles only; it does not establish the production provisioning mechanism. The deployment owner must provide the actual provisioning artifact or managed-database procedure, which must be reviewed and exercised with a deployment-equivalent restricted role before any production grant approval. Frontend browser acceptance and School Admin live acceptance are separate gates. No persistent database grants, deployment secrets, schema, or production role configuration were changed.


## Documentation-head CI checkpoint — 11 Dec 2026

The current PR documentation head is `bf214dcfdbdc34746f9ebff7b7b3cb9f1b406265`. Backend run [48808332392](https://github.com/TheSumitNain/school-management-system/actions/runs/48808332392) and frontend run [48808332175](https://github.com/TheSumitNain/school-management-system/actions/runs/48808332175) were still in progress at the latest review; their results are not assumed. Earlier backend run [48807424519](https://github.com/TheSumitNain/school-management-system/actions/runs/48807424519) passed on code head `0d4dabaf54bc0c347d2e69e43b98b182f38f9a43`, including disposable role provisioning, migrations, full PostgreSQL integration and `go vet`. Earlier frontend run [48807424515](https://github.com/TheSumitNain/school-management-system/actions/runs/48807424515) passed build and Chromium setup but had not completed Playwright at its checkpoint.

**Deployment provisioning remains NOT APPROVED / BLOCKED.** No production provisioning artifact or managed-database procedure has been provided in the inspected repository. The deployment owner must supply it; review and a deployment-equivalent restricted-role test must follow. School Admin live acceptance and final-head browser acceptance are also open. No persistent database grants, deployment secrets, schema, or production role configuration were changed.


## Final documentation reconciliation note — 11 Dec 2026

The previous documentation checkpoint `bf214dcfdbdc34746f9ebff7b7b3cb9f1b406265` was superseded by a final documentation reconciliation commit. CI must be checked against the final PR head. The backend pass on implementation-code head `0d4dabaf54bc0c347d2e69e43b98b182f38f9a43` remains valid for that tested head only; it does not validate later documentation commits or production provisioning. Deployment provisioning remains NOT APPROVED / BLOCKED until the deployment owner provides the actual artifact/procedure and it passes deployment-equivalent restricted-role testing. School Admin live acceptance remains open.


## CI evidence update — 12 Dec 2026

The current source head `b2454cd36c848826dac773cb2486b7655f6370a3` has backend CI run `48920624985` **PASS**. Frontend run `48920625028` built successfully but its Playwright suite failed (218 passed / 30 failed). This does not alter the production provisioning decision: no deployment-owner production manifest/script or managed-database procedure has been provided or validated, and CI disposable-role fixtures are not production evidence. **Production provisioning remains NOT APPROVED / BLOCKED.** Required next evidence is the actual deployment artifact/procedure followed by a deployment-equivalent restricted-runtime-role test. School Admin live acceptance and local Windows focused validation also remain open; PR #8 remains Draft.


## Source-head review — 12 Dec 2026

V111 at source head `d73ebbc80cd338844a436beb524f8580fd3cb323` changes only substitution lifecycle trigger date resolution: V70 principal-disable/profile-inactivation and V72 leave-approval overlap now use the school's configured timezone through the secured school-row lock and `school_local_date()`. It does not provision or grant any production role privileges. The latest frontend run [48927760232](https://github.com/TheSumitNain/school-management-system/actions/runs/48927760232) failed after the build succeeded; trace-backed UI/test corrections are committed in `f567f12`. Latest-head backend/frontend workflows [48930288789](https://github.com/TheSumitNain/school-management-system/actions/runs/48930288789), [48930283983](https://github.com/TheSumitNain/school-management-system/actions/runs/48930283983), and [48930288796](https://github.com/TheSumitNain/school-management-system/actions/runs/48930288796) were pending at note creation.

**Production provisioning remains NOT APPROVED / BLOCKED.** CI role fixtures do not prove production grants. Deployment owner must provide the actual provisioning artifact/procedure and complete deployment-equivalent restricted-runtime testing. School Admin live acceptance and local Windows focused validation remain open. PR #8 remains Draft.


## Final-head CI checkpoint — 12 Dec 2026, `c2bbb808`

- Backend PR run [48931510328](https://github.com/TheSumitNain/school-management-system/actions/runs/48931510328) and backend push run [48931506433](https://github.com/TheSumitNain/school-management-system/actions/runs/48931506433) completed **PASS** on exact source head `c2bbb808271154cacc25bf9777baee7d375552ab`. This includes the full Go/PostgreSQL integration suite, migration-owner/runtime-role separation, runtime privilege audit and `go vet`.
- Frontend PR run [48931510287](https://github.com/TheSumitNain/school-management-system/actions/runs/48931510287) is still **IN PROGRESS** on the same source head. TypeScript/Vite production build and Chromium installation passed; the serial Playwright browser acceptance step has not completed. No browser pass/fail is claimed. Do not reuse older-head Playwright results as evidence for this commit.
- V112 login-disable guard source review confirms the school-row timezone lock, school-local date helper and fail-closed missing-school branch. Current V112 integration coverage inspects the stored function definition; it does not yet exercise the trigger's allow/block behavior against a dated active cover. Treat that as a test-strengthening item, not as a reported production defect.
- PR #8 remains Draft. Staff Substitution is **NOT COMPLETE** until final-head Playwright, deployment-owner provisioning artifact plus deployment-equivalent restricted-runtime validation, authenticated School Admin live acceptance and local Windows focused validation are all closed. No production grants, secrets or database settings were changed.


## V112 behavioral-guard coverage — 12 Dec 2026

The workflow integration test now exercises the legacy `users.status='disabled'` path in its own rollback-scoped savepoint, in addition to the existing `auth_principals.status` lifecycle check. It asserts that disabling the substitute's legacy user login is rejected while a future active substitution exists. This specifically invokes the V112 `users`-table lifecycle trigger; the earlier V112 function-definition assertion remains a separate schema-definition check. Change is on source commit `d9e6a6792e25b70882ca8816922669c34db53cd4`. Backend CI runs [48932271577](https://github.com/TheSumitNain/school-management-system/actions/runs/48932271577) and [48932266613](https://github.com/TheSumitNain/school-management-system/actions/runs/48932266613), and frontend run [48932271618](https://github.com/TheSumitNain/school-management-system/actions/runs/48932271618), were queued/running at this checkpoint; no result is claimed. The test is not considered passed until the current-head PostgreSQL integration suite completes successfully.


## Current branch / CI evidence checkpoint — 12 Dec 2026, `528df224`

- PR #8 and `feature/academic-assignment-lifecycle` are aligned at `528df2243cd37527968cf2b6a549af0f35ecda76`; PR remains open and Draft.
- Backend CI [48932310680](https://github.com/TheSumitNain/school-management-system/actions/runs/48932310680) completed **PASS** on this exact head. It validates the CI migration-owner/runtime-role fixture and runtime privilege audit, but it is not evidence that production credentials or grants have been provisioned.
- Frontend CI [48932310900](https://github.com/TheSumitNain/school-management-system/actions/runs/48932310900) remains **IN PROGRESS**: production build and Chromium installation passed; Playwright is still running.
- No production provisioning manifest, script, managed-database procedure, or deployment-owner sign-off has been supplied/verified in this checkpoint. Therefore production provisioning remains **NOT APPROVED / BLOCKED**. The next required evidence is the actual production provisioning artifact/procedure, its review, and a deployment-equivalent test proving the API runtime principal is restricted and cannot mutate protected objects directly.
- Authenticated School Admin live acceptance and local Windows focused validation remain separate open gates. Do not treat CI fixtures as substitutes for either. No production grants, secrets, or database settings were changed. PR #8 remains Draft.


## Documentation-head correction — 12 Dec 2026

The `528df224` value in the preceding checkpoint is the verified **application source head**, not the current branch head after docs-only updates. The completion-spec sync commit is `2ef44a14109c0c2e64ca9652c4fdc8fd9f568a08`; this supplement sync commit is `e576eec6a3c7e4f2d4c9bad565491a207ab48ba4`. Current branch and PR #8 head: `e576eec6a3c7e4f2d4c9bad565491a207ab48ba4`. No application source changed in these commits. Backend CI passed on source head `528df224`; frontend Playwright remains in progress on that same unchanged source tree. Production provisioning remains blocked; no production grant or secret was changed.


## Browser acceptance retry — 12 Dec 2026

Frontend run [48932310900](https://github.com/TheSumitNain/school-management-system/actions/runs/48932310900) was cancelled during Playwright after successful production build and Chromium installation. No browser pass is claimed. The job was rerun as `150498920976` and is **QUEUED**. Production provisioning remains independently blocked pending deployment-owner evidence and deployment-equivalent restricted-runtime proof.


## Documentation publication pointer — 12 Dec 2026

The current coordinated documentation checkpoint is `53f1d230f283e4a9d54dced94faeace19079788e`. It does not alter the source tree evaluated by backend run [48938633189](https://github.com/TheSumitNain/school-management-system/actions/runs/48938633189) or frontend run [48938633184](https://github.com/TheSumitNain/school-management-system/actions/runs/48938633184), both of which target the parent documentation head `cf215ff27aa00d28f7576b4e14a05fb981c0b043`. PR-level path filters consider the overall PR diff, which still contains frontend changes; a docs-only PR-head update can therefore retrigger and cancel a running browser job. The current-status ledger records the latest run state. Production approval remains blocked pending the actual deployment-owner evidence package and deployment-equivalent restricted-runtime test.


## PR workflow path-filter correction — 12 Dec 2026

A docs-only commit can retrigger PR workflows because path filtering is evaluated against the overall PR diff, not only the latest commit's files. The frontend job [48938633184](https://github.com/TheSumitNain/school-management-system/actions/runs/48938633184) was cancelled before Playwright completed. This cancellation is not a browser pass or test failure. Use the current-status ledger for the latest workflow IDs and gate state; avoid further PR-head commits while a full browser run is in progress.


## Current evidence refresh — 12 Dec 2026

Backend PR run [48960687351](https://github.com/TheSumitNain/school-management-system/actions/runs/48960687351) and push run [48960682560](https://github.com/TheSumitNain/school-management-system/actions/runs/48960682560) both passed on `8dfaa802`. Frontend run [48960687382](https://github.com/TheSumitNain/school-management-system/actions/runs/48960687382) completed with 222 passed / 26 failed; one Staff Substitution test failed due to duplicate exact-entry lookup during replacement, with trace-backed UI/E2E correction prepared. This does not change the production provisioning decision: it remains **NOT APPROVED / BLOCKED** until the deployment owner supplies the actual provisioning artifact/procedure and deployment-equivalent restricted-runtime proof. Authenticated School Admin acceptance and local Windows validation remain open.


## Historical CI evidence — 12 Dec 2026, ff21f891 (superseded)

Backend run [48978514885](https://github.com/TheSumitNain/school-management-system/actions/runs/48978514885) passed on the exact PR head, including migration-owner/runtime-role separation, migrations, restricted-runtime privilege audit, protected-object ownership, PostgreSQL integration and go vet. Frontend run [48978514881](https://github.com/TheSumitNain/school-management-system/actions/runs/48978514881) completed 224 passed / 25 failed. All dedicated Staff Substitution functional scenarios and the dedicated responsive/landscape spec passed; the shared Staff Management responsive failure is in the Leave/Holiday path. Diagnostic artifact: [16619421726](https://github.com/TheSumitNain/school-management-system/actions/runs/48978514881/artifacts/16619421726). These CI role fixtures do not change the production provisioning decision: it remains NOT APPROVED / BLOCKED until the deployment owner supplies the real provisioning artifact/procedure and deployment-equivalent restricted-runtime proof. Authenticated School Admin live acceptance remains open. PR #8 remains Draft.


## Current-head evidence refresh — 12 Dec 2026, `469b469b`

Backend PR CI [48980413764](https://github.com/TheSumitNain/school-management-system/actions/runs/48980413764) passed on exact PR head `469b469b8c6f05cc6279949a82de7a21242c316d`, including migration-owner/runtime-role separation, migrations, restricted-runtime privilege audit, protected-object ownership, PostgreSQL integration and `go vet`. Frontend PR CI [48980413782](https://github.com/TheSumitNain/school-management-system/actions/runs/48980413782) completed with build and Chromium setup passing but Playwright **223 passed / 25 failed / 1 flaky**. Every Staff Substitution-named browser test passed; the shared Staff responsive failure remained on the Leave tab before reaching Substitutions. Artifact [16620475524](https://github.com/TheSumitNain/school-management-system/actions/runs/48980413782/artifacts/16620475524). This does not change the production provisioning decision: **NOT APPROVED / BLOCKED** until the deployment owner supplies the actual provisioning artifact/procedure and deployment-equivalent restricted-runtime proof. Authenticated School Admin acceptance remains open. PR #8 remains Draft.


## Current branch verification after responsive fixture enhancement — 12 Dec 2026

Backend run [48982704204](https://github.com/TheSumitNain/school-management-system/actions/runs/48982704204) passed on prior head `7a555040799138e9d5371cc37e7fba96c7c3397e). Frontend run [48982704209](https://github.com/TheSumitNain/school-management-system/actions/runs/48982704209) was cancelled while Playwright was executing after the responsive spec was strengthened with populated history fixtures; build and Chromium installation had passed. The new test-only change requires fresh frontend CI. Production provisioning remains NOT APPROVED / BLOCKED pending deployment-owner evidence and deployment-equivalent restricted-runtime proof. Authenticated School Admin live acceptance remains open. No production grants, secrets or database settings were changed.


## Current evidence pointer — 12 Dec 2026, code/test head `76b02aad`

Backend CI [48986172332](https://github.com/TheSumitNain/school-management-system/actions/runs/48986172332) passed on exact code/test head `76b02aad9ae068269eaabf5e53cb82eb2fe834a0`. Frontend CI [48986172195](https://github.com/TheSumitNain/school-management-system/actions/runs/48986172195) passed build/Chromium and completed 223 passed / 26 failed; the failure list contains no Staff Substitution-named test. The user's current-head local responsive test passed 1/1 (13.6s), including phone/tablet landscape. Artifact [16621914699](https://github.com/TheSumitNain/school-management-system/actions/runs/48986172195/artifacts/16621914699). Production provisioning remains **NOT APPROVED / BLOCKED** pending deployment-owner evidence and deployment-equivalent restricted-runtime proof. Authenticated School Admin live acceptance remains open. PR #8 remains Draft.


## CI evidence boundary — 12 Dec 2026, documentation head `c8f25496`

Backend PR workflow [48989020407](https://github.com/TheSumitNain/school-management-system/actions/runs/48989020407) passed. Frontend PR workflow [48989020417](https://github.com/TheSumitNain/school-management-system/actions/runs/48989020417) completed with build/Chromium setup passing and Playwright 223 passed / 26 failed; no Staff Substitution-named test appears in the failure list. Artifact [16623961140](https://github.com/TheSumitNain/school-management-system/actions/runs/48989020417/artifacts/16623961140). This CI result does not provide production provisioning evidence and does not alter this supplement's **NOT APPROVED / BLOCKED** decision. The deployment owner must still supply the actual provisioning artifact/procedure and deployment-equivalent restricted-runtime proof. Authenticated School Admin live acceptance remains open; PR #8 remains Draft.


## Frontend CI evidence refresh — 12 Dec 2026, head `79c7e59e`

Frontend PR run [48994755172](https://github.com/TheSumitNain/school-management-system/actions/runs/48994755172) completed with TypeScript/Vite build and Chromium setup passing, but Playwright **236 passed / 11 failed / 2 flaky**. Artifact: [16625633571](https://github.com/TheSumitNain/school-management-system/actions/runs/48994755172/artifacts/16625633571). The full job log was reviewed by test name: every Staff Substitution-specific test passed, including the dedicated populated phone/tablet-landscape responsive spec, dated cover creation/cancellation, teacher-owned cover visibility, leave eligibility, stale-candidate recovery, uncovered history, lookup debounce, history filters/pagination and CSV export safeguards. No substitution-specific failure or flaky test was listed. Failures belong to Platform Admin, Staff Management attendance/shared responsive, Student Management, Teacher Assignments and Timetable; the two flaky cases are Staff profile education/experience and Teacher Assignment preview race. Backend run [48994755158](https://github.com/TheSumitNain/school-management-system/actions/runs/48994755158) passed on the same head. This narrows the browser gate for this feature but does not close the full repository browser gate. Production provisioning remains **NOT APPROVED / BLOCKED** pending deployment-owner evidence and deployment-equivalent restricted-runtime proof. Authenticated School Admin acceptance remains open. PR #8 remains Draft.
