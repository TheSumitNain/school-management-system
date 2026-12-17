# Staff Substitutions — backend contract

> **Current status:** See [Staff Substitution current-status ledger](../product/STAFF-SUBSTITUTION-CURRENT-STATUS.md) for the authoritative release gates and current CI evidence. This file defines backend behavior/contracts; dated CI notes below are historical unless repeated in that ledger.


> Product-to-backend-to-test navigation: see the [requirement-to-contract-to-verification traceability matrix](../product/STAFF-SUBSTITUTION-PAGE-COMPLETION-SPEC.md#requirement-to-contract-to-verification-traceability).

## Lifecycle and eligibility

- A substitution is school-scoped and requires both the original teacher and substitute to be active staff principals with active Teaching profiles and active same-school staff accounts.
- The original recurring timetable entry is not rewritten. A dated substitution is a separate, auditable record.
- An optional original-teacher leave reference must be approved, full-day, same-school and cover the substitution date through `effective_end_date`; V107 locks the leave row and rejects dates released by partial cancellation rather than trusting immutable original `end_date`.
- A staff account cannot be disabled while it is the original teacher or substitute on any active substitution dated today or later in that school's configured timezone. V111 applies `lock_school_timezone_row()` and `school_local_date()` to the V70 principal-disable/profile-inactivation guards and approved-leave overlap guard; V112 applies the same school-local date protocol to the legacy `users.status` login-disable guard.
- The School Admin must first cancel or reassign every affected active substitution. Past-dated active rows do not block account disable because their coverage date has elapsed.
- This rule is enforced by a database trigger on canonical principal status changes, not only by the UI or repository. It therefore also covers direct SQL and the staff-profile inactivation trigger.
- The repository returns ErrStaffProfileHasActiveSubstitutions for the known lifecycle conflict so the UI can explain why disable/inactivation is blocked. Other database failures remain errors and must not be reported as successful disable operations.

## Concurrency guarantees

- New substitution inserts first take the same refresh-principal advisory locks used by account/profile lifecycle operations, in ascending principal-ID order, then lock both canonical principal rows in that order. They re-check that both canonical principals remain active staff before the V60 profile/assignment validators run. This preserves the established advisory → principal → profile lock order and prevents profile-inactivation deadlocks.
- Disabling a principal takes the same database row lock. If substitution creation wins, the disable trigger sees the committed active substitution and rejects the disable; if disable wins, the later substitution insert sees the disabled principal and is rejected.
- The trigger lock order is deterministic for both teachers to avoid opposite-direction teacher-pair deadlocks.
- V70 extends principal-disable and profile-inactivation protection; V111 replaces fixed-IST date checks with the affected school's configured local date while preserving V94's overlapping-academic-year lock scope. V112 migrates the legacy user-login guard to the same school-local calendar. Rollbacks restore fixed-IST comparisons but retain V94's scoped lock expansion. No existing substitution rows are deleted or rewritten.

## Audit and verification

- Substitution create/cancel operations retain their existing append-only audit events and transaction boundaries.
- PostgreSQL integration coverage asserts that both the original teacher and substitute cannot be disabled while a future active substitution exists, and that their canonical account status remains active after the rejected operation.
- Full backend CI must apply the complete migration chain, run all Go/PostgreSQL integration tests, and run go vet before this change is considered verified.

## Atomic replacement

- `POST /school/staff-substitutions/{id}/replace` requires `staff.substitutions.manage` and accepts a new substitute principal ID plus a replacement reason.
- The repository locks the existing school-scoped substitution row and accepts only an active cover dated today or later in the school's configured timezone. The original teacher, lesson, period, date and approved-leave reference are copied from the locked source record; clients cannot alter the replacement scope.
- Cancellation of the source row, creation of the new active row, and both append-only audit events occur in one database transaction. Any validation, eligibility, audit or commit failure rolls the whole operation back, preserving the original active cover.
- The replacement candidate lookup accepts `exclude_substitution_id` only when it identifies the active record for the same school, timetable lesson and cover date. It excludes that source row from conflict counts and also excludes its current substitute from the new candidate choices, while keeping unrelated active covers in the conflict check.
- The new substitute is still revalidated by the database triggers at insert time; the candidate read does not reserve availability.
- The frontend replacement flow uses the same lesson/date-scoped candidate picker, makes the user provide a replacement reason, and shows the original cover as active until the atomic mutation succeeds.

## Eligible candidate lookup

- `GET /school/staff-substitutions/eligible-candidates?timetable_entry_id={id}&cover_date=YYYY-MM-DD` requires `staff.substitutions.manage`.
- The query is school-scoped and returns only candidates that are active Teaching staff with an active login, a matching teacher-subject assignment effective on the cover date, no recurring timetable lesson in the same weekday/period, no approved leave on the date, and no active cover in the same date/period.
- Results include advisory daily and Monday-to-Sunday weekly active-cover counts. They are sorted by daily count, weekly count, name and principal ID to provide a stable workload-aware suggestion order.
- The endpoint uses a bounded SQL read and does not reserve the slot. The create transaction and database triggers remain authoritative and revalidate eligibility to handle concurrent changes.
- A valid lesson/date with no eligible candidates returns an empty `candidates` array. An invalid, out-of-school, closed-year, out-of-year or wrong-weekday lesson/date is rejected.
- The UI clears the selected candidate when lesson/date changes, disables selection until a valid availability result exists, exposes a retry state, and explains when no eligible teacher is available.

## Explicit uncovered-period decisions

The uncovered workflow is implemented as `staff_substitution_uncovered_periods`, separate from `staff_substitutions`; never use a null/fake substitute or a synthetic cancelled substitution.

- A School Admin with `staff.substitutions.manage` explicitly records an uncovered dated lesson with a mandatory reason.
- Persist school, academic year, timetable entry, cover date, actor and timestamps. Validate school scope, academic-year range and timetable weekday in the database.
- Declarations are retained as history with open/resolved lifecycle; a partial unique index enforces at most one open declaration per school, lesson and cover date.
- Reject an open declaration while an active substitution already covers the lesson/date.
- An AFTER INSERT database trigger resolves any open declaration in the same transaction as a successful create or replacement assignment, links it to the resulting substitution and writes an audit event. Failed assignment leaves the declaration open.
- Cancelling a cover does not mutate a resolved declaration or silently create a new one. An administrator explicitly records a new uncovered decision when appropriate.
- Uncovered decisions do not mark staff attendance, student attendance or payroll.
- `GET /school/staff-substitutions/uncovered` uses `staff.substitutions.read`; `POST /school/staff-substitutions/uncovered` uses `staff.substitutions.manage`. Every query and mutation is school-scoped.

## Substitution lesson lookup

- `GET /school/timetable/substitution-lesson-options?academic_year_id={id}&search={term}&page=1&page_size=50` requires `timetable.read`.
- Search and pagination execute in SQL and are scoped to the authenticated school and selected academic year. Search matches class, section, subject, period and teacher username; page size is capped at 100.
- The Staff Substitution form uses a 300 ms debounced search and requests 50 lessons per page instead of downloading every recurring timetable entry.
- Replacement mode supplies the original `entry_id`, so the selected lesson remains available even outside the first search page. School and academic-year scoping still apply.
- Handler tests cover trimmed search, pagination metadata, exact lesson filtering and invalid query rejection. Frontend E2E checks the debounced search request and 50-row page size.

## Substitute-facing timetable visibility and notifications

- `GET /school/timetable/my-substitution-covers?academic_year_id={id}&page=1&page_size=50` requires `timetable.read`.
- The endpoint derives the teacher from the authenticated principal; it accepts no teacher ID from the client. It returns only that principal's active, upcoming dated covers for the requested school-scoped academic year, using the configured school calendar date.
- The read is bounded and paginated (maximum 100 rows), verifies the caller has an active Teaching profile, and returns an empty list for non-teaching timetable readers. It never exposes another teacher's cover records.
- The read-only Timetable page renders these date-specific covers separately from the recurring weekly grid. The original weekly timetable is never rewritten.
- Repository integration coverage verifies the assigned substitute can read their own cover while the original teacher cannot see it in the substitute-cover list. Frontend E2E verifies the teacher-facing view and mobile/tablet/desktop layout.
- Notification delivery remains deferred: the application currently provides transient browser toasts, not a persisted in-app notification inbox/delivery workflow. Do not treat a toast as a notification to the substitute or claim delivery.

## Employment-date database enforcement

The substitution write path enforces the teacher employment interval at the database boundary, not only in candidate discovery:

- V110 rejects a cover date earlier than either the original teacher's or substitute teacher's `joining_date`.
- V106 rejects a cover date after either teacher's inclusive `employment_end_date`.
- V109 prevents later joining/final-working-date edits from moving either teacher's employment period outside an existing active cover.
- These trigger-only functions run as `school_owner` with fixed `search_path=pg_catalog,public`; the API runtime role has no direct EXECUTE privilege and receives no broad UPDATE grant on staff profiles.

See [Staff Substitution Joining-Date Database Guard Supplement 70](../product/STAFF-SUBSTITUTION-JOINING-DATE-DATABASE-GUARD-SUPPLEMENT-70.md) for the migration and restricted-runtime integration proof.


## Concurrent eligibility locks

V92 keeps original/substitute staff-profile and substitute-user eligibility locks at `FOR SHARE`. These locks are mutually compatible across concurrent Create operations and compatible with timetable teacher foreign-key `KEY SHARE` locks, avoiding the assignment-end lock inversion V92 was designed to prevent. They still conflict with profile/status UPDATE locks, so V109 and the V60 eligibility trigger serialize employment-date changes against substitution creation. The V60 trigger remains behind the migration-owner SECURITY DEFINER boundary; the runtime role receives no protected-table UPDATE grant.


## School-timezone lifecycle guards

- V111 removes fixed-IST comparisons from the V70 staff principal-disable/profile-inactivation guards and V72 approved-leave overlap guard; V112 does the same for the V60 `users.status` login-disable guard.
- Each trigger locks the affected school row through `lock_school_timezone_row(school_id)` and derives the current date through `school_local_date(school_id, statement_timestamp())`. A missing school fails with SQLSTATE `PZ001`; unresolved or invalid school timezone behavior remains fail-closed through the shared helper.
- The approved-leave trigger retains V94's lock expansion only across timetable periods in academic years overlapping the leave interval. Both V111 UP and DOWN preserve this scope; neither restores V72's school-wide `CROSS JOIN` scan.
- V112 applies the same helper/lock pattern to the legacy `users.status` trigger. Its integration coverage inspects the stored function definition and behaviorally attempts `users.status='disabled'` while a future active substitution exists; the trigger must reject that lifecycle change.
- The substitution PostgreSQL integration fixtures (V60 workflow, V61 slot concurrency, V72/V94 leave races, assignment-end/entry concurrency, and timetable period edit/reorder concurrency) derive dates from the immutable `schooltime.Calendar` attached to the authenticated school context. A shared test helper captures one school-local date per fixture and uses it for weekday/date arithmetic and academic-year bounds; SQL uses bound `DATE` values rather than session `CURRENT_DATE`. The tenant-isolation fixture explicitly uses a separate `America/Los_Angeles` calendar for its foreign school, proving that cover-date setup follows the foreign tenant's configured timezone. Do not reintroduce fixed `Asia/Kolkata` offsets or `CURRENT_TIMESTAMP AT TIME ZONE 'Asia/Kolkata'` in these fixtures.
- V93 assignment-end validation was already migrated to the school-local calendar by V101 and is not duplicated in V111.
- The migration includes catalog assertions that the three updated trigger functions use the timezone helper and contain no fixed `Asia/Kolkata` date conversion.


## Current verification boundary — 12 Dec 2026

This contract describes backend behavior and database invariants; it is not a live CI dashboard. The product requirement and verification map is maintained in [the completion specification](../product/STAFF-SUBSTITUTION-PAGE-COMPLETION-SPEC.md#requirement-to-contract-to-verification-traceability). Current pass/cancelled workflow evidence and external release gates are maintained only in [the current-status ledger](../product/STAFF-SUBSTITUTION-CURRENT-STATUS.md). The latest backend behavior contract remains unchanged by the current frontend-only replacement-query correction. E2E instrumentation commits `f3416179` / `db107b64` and the school-calendar integration fixture batch `8dfaa802` are covered by backend PR run [48960687351](https://github.com/TheSumitNain/school-management-system/actions/runs/48960687351), which passed migrations, restricted-runtime audit, PostgreSQL integration and `go vet`. The nine substitution-related fixture files plus shared calendar helper now derive dates from configured school calendars. CI disposable-role success is not production provisioning approval.

## Historical CI and source-head checkpoint archive

> The dated CI notes below are historical snapshots and may refer to superseded source or documentation heads. They are retained for traceability, not as the current status dashboard. Use [Staff Substitution current-status ledger](../product/STAFF-SUBSTITUTION-CURRENT-STATUS.md) for the authoritative current evidence and release gates.

## Final-head CI checkpoint — 12 Dec 2026, `c2bbb808`

- Backend PR run [48931510328](https://github.com/TheSumitNain/school-management-system/actions/runs/48931510328) and backend push run [48931506433](https://github.com/TheSumitNain/school-management-system/actions/runs/48931506433) completed **PASS** on exact source head `c2bbb808271154cacc25bf9777baee7d375552ab`. This includes the full Go/PostgreSQL integration suite, migration-owner/runtime-role separation, runtime privilege audit and `go vet`.
- Frontend PR run [48931510287](https://github.com/TheSumitNain/school-management-system/actions/runs/48931510287) is still **IN PROGRESS** on the same source head. TypeScript/Vite production build and Chromium installation passed; the serial Playwright browser acceptance step has not completed. No browser pass/fail is claimed. Do not reuse older-head Playwright results as evidence for this commit.
- V112 login-disable guard source review confirms the school-row timezone lock, school-local date helper and fail-closed missing-school branch. The V112 integration test also exercises the legacy `users.status='disabled'` rejection against a future active substitution; the substitution workflow and concurrency fixture dates are now derived from their configured school calendars rather than fixed IST.
- PR #8 remains Draft. Staff Substitution is **NOT COMPLETE** until final-head Playwright, deployment-owner provisioning artifact plus deployment-equivalent restricted-runtime validation, authenticated School Admin live acceptance and local Windows focused validation are all closed. No production grants, secrets or database settings were changed.


## V112 behavioral-guard coverage — 12 Dec 2026

The workflow integration test now exercises the legacy `users.status='disabled'` path in its own rollback-scoped savepoint, in addition to the existing `auth_principals.status` lifecycle check. It asserts that disabling the substitute's legacy user login is rejected while a future active substitution exists. This specifically invokes the V112 `users`-table lifecycle trigger; the earlier V112 function-definition assertion remains a separate schema-definition check. Change is on source commit `d9e6a6792e25b70882ca8816922669c34db53cd4`. Backend CI runs [48932271577](https://github.com/TheSumitNain/school-management-system/actions/runs/48932271577) and [48932266613](https://github.com/TheSumitNain/school-management-system/actions/runs/48932266613), and frontend run [48932271618](https://github.com/TheSumitNain/school-management-system/actions/runs/48932271618), were queued/running at this checkpoint; no result is claimed. The test is not considered passed until the current-head PostgreSQL integration suite completes successfully.


## Source and documentation head clarification — 12 Dec 2026

The V112 behavioral test source commit is `d9e6a6792e25b70882ca8816922669c34db53cd4`; backend CI [48932310680](https://github.com/TheSumitNain/school-management-system/actions/runs/48932310680) passed on source head `528df2243cd37527968cf2b6a549af0f35ecda76`. Subsequent commits `2ef44a14109c0c2e64ca9652c4fdc8fd9f568a08` and `e576eec6a3c7e4f2d4c9bad565491a207ab48ba4` update product/deployment documentation only. At the time this historical checkpoint was written, branch and PR #8 pointed to `e576eec6a3c7e4f2d4c9bad565491a207ab48ba4`; later documentation-only commits superseded that branch head. No application source changed after the backend pass. Frontend run [48932310900](https://github.com/TheSumitNain/school-management-system/actions/runs/48932310900) is still running on the unchanged `528df224` source tree; Playwright has not completed.


## Browser CI retry note — 12 Dec 2026

Frontend run [48932310900](https://github.com/TheSumitNain/school-management-system/actions/runs/48932310900) was cancelled while Playwright was running (build and Chromium setup had passed). It is not a pass. The cancelled job was rerun as job `150498920976`, currently **QUEUED**. Backend CI remains **PASS** on application source head `528df224`; intervening branch commits are documentation-only.


## School-local fixture calendar correction — 12 Dec 2026

The substitution-related PostgreSQL integration fixtures now use the shared `integrationSchoolCalendarDateAt` helper for configured-school dates across V60 workflow, V61 slot concurrency, V72 leave races, assignment lifecycle concurrency and timetable-period concurrency. The tenant-isolation fixture uses a separate `America/Los_Angeles` calendar for the foreign tenant rather than a fixed IST offset. This removes test-only fixed-calendar dependencies without changing production behavior. The V112 legacy login-disable behavior remains covered against a future active cover. These fixture changes require a fresh backend PostgreSQL integration run before they are considered verified.


## School-calendar fixture CI verification — 12 Dec 2026

The school-calendar-derived integration fixture batch at `8dfaa802` completed backend PR CI **PASS** in [48960687351](https://github.com/TheSumitNain/school-management-system/actions/runs/48960687351) and backend push CI **PASS** in [48960682560](https://github.com/TheSumitNain/school-management-system/actions/runs/48960682560). Both runs included migration-owner/runtime-role separation, migrations, restricted-runtime privilege audit, PostgreSQL integration and `go vet`. The subsequent replacement lesson-options debounce correction is frontend-only and does not change this backend contract or its test result.
