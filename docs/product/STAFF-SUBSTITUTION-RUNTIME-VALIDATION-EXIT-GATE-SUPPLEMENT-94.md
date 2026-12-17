> **Historical evidence log — not the live gate dashboard.** The dated workflow/source checkpoints in this file are snapshots from their recording time and are superseded for present pass/fail decisions by [STAFF-SUBSTITUTION-CURRENT-STATUS.md](STAFF-SUBSTITUTION-CURRENT-STATUS.md). In particular, use the ledger for the current application source SHA, browser result, production provisioning decision, School Admin acceptance and Windows validation. Do not infer current status from the latest dated paragraph in this supplement.

## Latest cancel-only privilege checkpoint — Batch 102

- Source commit: `f3a056146988008456a61417815fe158d79a0591` adds a restricted-runtime Cancel proof after revoking `INSERT` on `staff_substitutions`; the test asserts the privilege is absent, retains audit INSERT and narrow lifecycle UPDATE, and successfully cancels the replacement row.
- Documentation commit: `bd945b2c8438fc5f2a48f4acaf2d74d526a802df` adds Supplement 102.
- Latest PR head: `53ac37b8c61f7c14882fd3db1efa964ede96c8c2`. Backend run [48790784250](https://github.com/TheSumitNain/school-management-system/actions/runs/48790784250) has completed container initialization and checkout; Go setup is in progress, with role provisioning, PostgreSQL integration and vet still pending. Frontend run [48790784262](https://github.com/TheSumitNain/school-management-system/actions/runs/48790784262) has passed dependency installation, TypeScript/Vite build and Chromium setup; Playwright is in progress. These are in-progress runs, not green workflows.
- At this historical checkpoint, the Cancel-only assertion was implemented but CI was pending. This status is superseded by the current source-head backend verification below. Frontend browser acceptance and deployment-role proof remain separate gates.



## Replace least-privilege checkpoint — Batch 104

Batch 104 adds runtime-connection assertions for the Replace write boundary and exact old-row cancellation/new-row assignment audit events. The existing rollback path still verifies that a failed replacement preserves the original active row and its original assignment audit only. At this historical checkpoint, the new assertions were awaiting backend CI; that status is superseded by the current source-head verification below. No production grants are approved.


## Current source-head exit-gate checkpoint — 11 Dec 2026

Source head: `d7a8e4ae1805b7330bbdb83d2214aad3117508bd`. Backend CI [48797727430](https://github.com/TheSumitNain/school-management-system/actions/runs/48797727430) passed the complete PostgreSQL integration suite and `go vet ./...`, including the latest Cancel/Replace restricted-runtime privilege assertions. Frontend CI [48797727527](https://github.com/TheSumitNain/school-management-system/actions/runs/48797727527) passed build and Chromium setup; Playwright remains in progress and is not yet accepted.

Remaining exit gates: (1) Playwright completion on the final source head; (2) deployment owner supplies the actual production provisioning manifest/script or managed-database procedure; (3) review and test that procedure with a deployment-equivalent restricted role; (4) School Admin live acceptance; and (5) final consolidated release report and CI on the final documentation commit. No persistent grants, schema changes, or deployment-secret changes are approved by this test evidence.


## Documentation-head checkpoint — 11 Dec 2026

The latest documentation reconciliation head is `bf214dcfdbdc34746f9ebff7b7b3cb9f1b406265`. Backend CI run [48808332392](https://github.com/TheSumitNain/school-management-system/actions/runs/48808332392) and frontend CI run [48808332175](https://github.com/TheSumitNain/school-management-system/actions/runs/48808332175) were in progress at the time this checkpoint was written; neither is recorded as a pass. The previous source-head backend evidence remains valid for its tested source head, but final exit-gate closure requires successful CI on the final documentation head as well.

Open gates remain: (1) full Playwright completion on final head; (2) deployment owner supplies actual production provisioning manifest/script or managed-database procedure; (3) inspect and exercise it in a deployment-equivalent disposable environment with the restricted runtime role; (4) School Admin live acceptance; and (5) final consolidated release report after all gates are evidenced. Production provisioning remains NOT APPROVED / BLOCKED.


## Final documentation reconciliation note — 11 Dec 2026

The previous checkpoint `bf214dcfdbdc34746f9ebff7b7b3cb9f1b406265` was superseded by a final documentation reconciliation commit. CI must be rechecked against that final PR head; the earlier implementation-code backend pass does not replace final-head CI. Playwright completion, deployment-owner provisioning evidence, deployment-equivalent restricted-role testing and School Admin live acceptance remain open. Production provisioning remains blocked.


## Browser CI evidence update — 12 Dec 2026

Run [48920625028](https://github.com/TheSumitNain/school-management-system/actions/runs/48920625028), source head `b2454cd36c848826dac773cb2486b7655f6370a3`: frontend build and production bundle passed; Playwright failed with 218 passed / 30 failed. Staff Substitution browser exit gate is therefore **OPEN**. Five substitution-specific failing tests cover export pagination, malformed export metadata, dated cover assignment/cancellation, uncovered-history date filtering, and history refresh after a shrinking total. At least two history requests hit Vite proxy `ECONNREFUSED 127.0.0.1:8081`; inspect route fixtures and traces before attributing these to runtime product code. The workspace-responsive failure shown in its snapshot is on Dashboard with a heading expectation mismatch, not a substitution overflow measurement.

Backend CI run `48920624985` passed on the same source head. This does not close browser acceptance. Remaining non-browser gates remain production provisioning evidence + deployment-equivalent restricted-role proof, authenticated School Admin live acceptance, and local Windows focused validation. Production provisioning remains NOT APPROVED / BLOCKED.


## Source-head checkpoint — 12 Dec 2026

At source head `d73ebbc80cd338844a436beb524f8580fd3cb323`, V111 migrates the V70 staff principal-disable/profile-inactivation guards and V72 approved-leave overlap guard from fixed IST to `lock_school_timezone_row()` + `school_local_date()`. V93 was already school-timezone aware under V101. The frontend run [48927760232](https://github.com/TheSumitNain/school-management-system/actions/runs/48927760232) failed after build success; trace review confirmed two substitution issues, corrected in `f567f12`: restore the no-partial-CSV assurance in validation toasts and show the original teacher name in replacement confirmation. Latest-head CI was pending when this note was written; no green status is assumed.

The runtime role boundary remains a separate deployment gate. V111 does not grant runtime DDL, direct school timezone UPDATE, or protected-table UPDATE privileges. Production provisioning remains **NOT APPROVED / BLOCKED** pending the actual deployment-owner artifact/procedure and deployment-equivalent restricted-role test.


## Migration regression and timezone-login checkpoint — 12 Dec 2026

At source head `7c8705ad1b5dcf8059c9478d8343727f0f34768b`, backend run [48930364522](https://github.com/TheSumitNain/school-management-system/actions/runs/48930364522) failed because V111 had reverted V94's academic-year-overlap lock scope in the approved-leave guard. V111 DOWN had the same rollback defect. The V67 legacy login-disable guard also retained fixed `Asia/Kolkata` date handling.

The corrective batch preserves V94's `academic_years` overlap join in both V111 UP and DOWN, adds V112 for the legacy `users.status` guard using the secured school-timezone row lock and `school_local_date()`, and updates the V67 integration assertion. These changes require fresh backend CI; no pass is assumed until that run completes.

Frontend build passed and Playwright remained in progress in run [48930364539](https://github.com/TheSumitNain/school-management-system/actions/runs/48930364539) at checkpoint time. Production provisioning remains **NOT APPROVED / BLOCKED**; deployment-owner artifact, deployment-equivalent restricted-role proof, School Admin live acceptance and local Windows focused validation remain open.


## Current release-gate evidence correction — 12 Dec 2026

This supplement remains a historical evidence log; the current-status ledger is authoritative. The latest verified source-changing commit is `d9e6a6792e25b70882ca8816922669c34db53cd4` (V112 legacy `users.status` behavioral integration test). Backend run [48937608053](https://github.com/TheSumitNain/school-management-system/actions/runs/48937608053) completed **SUCCESS** on docs head `be6e670f`, with the unchanged source tree through `d9e6a679`; migration-owner/runtime separation, migrations, restricted-runtime privilege audit, protected-object ownership, PostgreSQL integration and `go vet` all passed.

Frontend run [48937608033](https://github.com/TheSumitNain/school-management-system/actions/runs/48937608033) on the same docs head passed the TypeScript/Vite production build and Chromium installation, but its Playwright step was **CANCELLED**. A later PR run [48937916936](https://github.com/TheSumitNain/school-management-system/actions/runs/48937916936), associated with docs head `3941952122cfd4b2758b6074fa75bc9f5cdef54f`, also completed build and Chromium setup successfully but the Playwright step was **CANCELLED**; the workflow had not yet reported a final conclusion at the time checked. Its paired backend run [48937916880](https://github.com/TheSumitNain/school-management-system/actions/runs/48937916880) was cancelled before PostgreSQL integration or `go vet` ran. No Playwright pass is established. No PR workflow run was returned for the then-current docs head `afbd0e615e218851595a2643d3f553703d9f7e0c` when checked.

The remaining gates are unchanged: (1) a completed successful Playwright browser suite on the current source tree; (2) the actual deployment-owner production DB-role provisioning artifact/procedure and deployment-equivalent restricted-runtime proof; (3) authenticated School Admin live acceptance; and (4) local Windows focused validation. Production provisioning remains **NOT APPROVED / BLOCKED**. CI disposable-role success is not production approval. PR #8 remains Draft.
