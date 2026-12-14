# Staff Substitution — page completion specification

> **Current status:** See [STAFF-SUBSTITUTION-CURRENT-STATUS.md](STAFF-SUBSTITUTION-CURRENT-STATUS.md) for the authoritative Done / Pending / Blocked ledger, current source SHA, CI evidence and release checklist.

> **Latest exact PR-head CI evidence — 14 Dec 2026:** PR #8 head `2ba3e778ec04ba89b35371f893de612aaa102896`. Frontend PR CI [49206665363](https://github.com/TheSumitNain/school-management-system/actions/runs/49206665363) **PASS** on this exact head: TypeScript/Vite production build and all four Playwright shards. Backend PR CI [49206665376](https://github.com/TheSumitNain/school-management-system/actions/runs/49206665376) **PASS** on this exact head: Go/PostgreSQL integration, disposable migration-owner/runtime-role provisioning, restricted-runtime privilege/ownership checks and `go vet`. Authenticated School Admin live acceptance and actual desktop/mobile Light/Dark visual acceptance remain OPEN. Production DB-role provisioning and deployment-equivalent restricted-runtime proof remain BLOCKED pending deployment-owner evidence and review. PR #8 remains OPEN + DRAFT; persistent `school_management` remains untouched.

Status: implementation audit and requirements baseline  
> **Latest automated CI evidence — 14 Dec 2026:** application/test head `714b7716a7212030b030a541926ffd9ed819cbe0`. Frontend PR CI [49202191997](https://github.com/TheSumitNain/school-management-system/actions/runs/49202191997) **PASS**: TypeScript/Vite production build and all four Playwright shards passed. Backend PR CI [49202192052](https://github.com/TheSumitNain/school-management-system/actions/runs/49202192052) **PASS**: Go tests, PostgreSQL integration, disposable migration-owner/runtime-role provisioning, restricted-runtime privilege/ownership checks and `go vet`. The later PR-head commits are documentation-only; consult [STAFF-SUBSTITUTION-CURRENT-STATUS.md](STAFF-SUBSTITUTION-CURRENT-STATUS.md) for the latest branch/docs head and authoritative release gates. Authenticated School Admin live acceptance and actual desktop/mobile Light/Dark visual acceptance remain OPEN. Production DB-role provisioning and deployment-equivalent restricted-runtime proof remain BLOCKED pending deployment-owner evidence and review. Persistent `school_management` remains untouched; PR #8 remains OPEN + DRAFT.

Status: implementation audit and requirements baseline  
Scope: School Admin → Staff → Staff Substitution  
Branch: `feature/academic-assignment-lifecycle`

## Product outcome

A school administrator can identify a dated lesson affected by a teacher's absence, select a genuinely eligible substitute, assign or cancel the cover safely, and retain an auditable history. A dated cover must never rewrite the recurring weekly timetable.

This page integrates with Staff Directory/employment, Staff Leave & Holidays, Teacher Subject Assignments, Timetable, permissions and audit history. It does not own leave approval, attendance marking, payroll or recurring timetable editing.

## Competitor-informed expectations

The reviewed substitution products commonly provide:
- affected lessons for an absent teacher, rather than a generic staff picker;
- substitute eligibility based on class/subject and free period;
- checks for leave and existing cover conflicts;
- workload visibility to help distribute cover fairly;
- explicit assign, replace/cancel and uncovered decisions;
- a dated cover visible in the substitute's timetable while preserving the recurring timetable;
- a searchable history and notifications when cover changes.

These are product expectations, not permission to copy another product's workflow. The implementation must use this application's school-scoped staff, assignment, leave, timetable and audit rules.

## Current implementation audit

### Already present
- Separate dated substitution records; recurring timetable rows are not rewritten.
- School-scoped read/manage permissions.
- Academic-year timetable entry selection and cover-date weekday validation.
- Active staff / active login and active Teaching profile enforcement in database guards; dated substitution eligibility also respects the inclusive employment_end_date for both the original and substitute teacher, even if their employment status remains active.
- Existing active covers also protect both teachers' employment-period boundaries: V109 rejects later joining-date or final-working-date edits that would put an active cover outside employment. V106/V109 profile-row locking serializes concurrent Create and employment-date updates.
- Matching active class/subject assignment validation.
- Recurring slot and active-cover conflict protections, including database uniqueness and concurrency locks.
- Optional link to an approved full-day leave request for the original teacher.
- Approved leave conflict protection for the substitute.
- Half-day leave availability is conservatively date-wide today: any approved leave (full-day or half-day, either session) excludes the teacher from substitute candidates, and approving leave for a teacher with active cover on that date is blocked. Period-level half-day compatibility is deferred until school session-to-period mapping exists; do not infer first/second-half from period number.
- Dedicated server-side eligible-candidate lookup scoped to the selected lesson and cover date. It checks active Teaching employment/login, effective class/subject assignment, recurring period conflict, approved leave and existing active cover in one bounded query. Approved leave overlap uses `effective_end_date` (not the immutable original `end_date`) so dates released by partial cancellation become eligible again, matching the V86 database guard. The optional original-teacher leave reference is also checked against `effective_end_date` by V107, so a released date cannot remain falsely linked to a partially cancelled request.
- Lesson selection uses `GET /school/timetable/substitution-lesson-options` with 300 ms debounced server-side search and 50-row pagination; replacement mode resolves the original lesson by exact entry ID. Verify no full-year timetable list is fetched by the substitution workspace.
- Candidate workload context (daily and Monday–Sunday weekly active cover counts), used only for advisory deterministic ordering.
- Candidate picker loading, retry/error and no-eligible-candidate states; changing lesson/date clears the previous selection.
- While the 300 ms lesson-search debounce or its server request is pending, keep the previous result visible only as non-selectable context: disable the lesson selector and pagination, show the searching state, and suppress stale empty-result messaging until the latest query settles.
- Transactional create guards remain authoritative if availability changes after the candidate read.
- Atomic replacement endpoint/service/repository workflow: locks the existing active cover, cancels it, inserts the replacement and writes both audit events in one transaction; any failure rolls back to the original active cover. PostgreSQL integration now exercises simultaneous replacement attempts against the same source cover and expects one winner plus one clean conflict.
- Replacement candidate lookup can exclude only the exact active cover being replaced; the exclusion is validated against school, lesson and cover date.
- UI replacement action reuses the lesson/date candidate picker, requires a replacement reason, retains the old cover until the replacement succeeds, and presents a confirmation summary naming the lesson/date and old/new substitute before commit.
- Shared Staff Management Playwright acceptance exercises assignment and stale-candidate conflict recovery, with separate create and replacement race tests (clear and reselect after availability changes), plus a transport-level test proving an obsolete in-flight candidate request is aborted when the cover date changes; replacement confirmation details, cancellation history and audit refresh are also covered. PostgreSQL integration covers exclusion-aware candidate lookup, invalid exclusion IDs, atomic rollback and concurrent replacement serialization. Service tests cover replacement input validation and repository forwarding.
- Cancellation of today/future coverage; completed cover cannot be cancelled.
- Immutable snapshots and append-only audit events; cancelled history is retained.
- Paginated history, staff/date filters and full CSV export.
- While the complete CSV is being prepared, all history filters—including the debounced staff-search input and staff selector—remain disabled until export succeeds or fails.
- Full CSV export must carry the currently selected from-date, to-date and staff principal filter unchanged on every paginated request; the browser acceptance test verifies both page 1 and page 2.
- CSV export must fail closed without downloading partial data if page totals, page number or page size change; a record ID repeats or is invalid; or a page contains fewer/more records than its expected size. The browser regression covers malformed metadata and record responses.
- Changing the selected staff filter while viewing a later history page resets the history to page 1 and sends the selected staff ID with the existing date range; pagination must reflect the filtered total, not the previous unfiltered total.
- Refreshing history on a page that no longer exists after records are removed must recover to the last valid page (page 1 when the total falls below one page), refetch that page, and never leave an empty stale page presented as the current result. Rapid filter changes must also cancel the prior page request before the new filter result is rendered. Page recovery invalidates only the exact target history-page query, not lesson lookup, candidate, or timetable-year queries.
- Switching away from the Substitutions tab must preserve its date range, staff filter, and pagination when the user returns. Keep the workspace mounted while hidden, disable its queries while inactive, and cancel in-flight substitution, lesson-option, and scoped leave reads plus the direct paginated CSV export on tab exit so hidden UI does not generate background requests.
- Changing either history date boundary resets both substitution and uncovered-decision lists to page 1; each list sends the updated date range and its own 50-row pagination state to the server. When a date change replaces an in-flight page request, the obsolete substitution-history and uncovered-history requests must be aborted through the query `AbortSignal`; their late responses must not repopulate the new filter result or display stale rows.
- Timezone-aware school date handling and school-timezone mutation guards.
- Shared Staff Management Playwright coverage includes assignment/no-candidate behavior and the explicit uncovered decision flow; responsive acceptance covers the Substitutions tab and its separate uncovered-history query.

### Requirement-to-contract-to-verification traceability

Use this matrix to navigate from each product promise to its backend contract and the verification layer. The detailed requirements above remain normative; the backend contract defines server/database enforcement. A listed test layer is coverage location, not a claim that the currently open browser/release gates have passed. Current pass/fail evidence is maintained only in [STAFF-SUBSTITUTION-CURRENT-STATUS.md](STAFF-SUBSTITUTION-CURRENT-STATUS.md).

| Product requirement / user outcome | Backend contract / enforcement | Verification evidence required or described |
|---|---|---|
| Select an affected lesson within the school and academic year; validate weekday/date; use bounded search | [Substitution lesson lookup](../backend/STAFF-SUBSTITUTIONS.md#substitution-lesson-lookup); school/AY-scoped endpoint, SQL search and pagination | Handler tests for search/pagination/invalid query; frontend E2E for debounce and page size; browser gate still requires a completed current-source Playwright run |
| Show only eligible substitute teachers; clear stale selection and handle availability races | [Eligible candidate lookup](../backend/STAFF-SUBSTITUTIONS.md#eligible-candidate-lookup); database create guards remain authoritative | Backend/service and PostgreSQL eligibility/conflict integration; frontend query/component tests; admin Playwright candidate and stale-conflict scenarios |
| Create a dated cover without changing the recurring timetable | [Lifecycle and eligibility](../backend/STAFF-SUBSTITUTIONS.md#lifecycle-and-eligibility), [concurrency guarantees](../backend/STAFF-SUBSTITUTIONS.md#concurrency-guarantees) | PostgreSQL integration for tenant, assignment, leave, timetable conflict, concurrency and audit rollback; admin Playwright assignment flow |
| Replace an active cover atomically and preserve the old cover if replacement fails | [Atomic replacement](../backend/STAFF-SUBSTITUTIONS.md#atomic-replacement); one transaction for cancel, insert and audit | PostgreSQL rollback and concurrent replacement integration; admin Playwright replacement confirmation and conflict recovery |
| Cancel only eligible dated covers and retain history | [Lifecycle and eligibility](../backend/STAFF-SUBSTITUTIONS.md#lifecycle-and-eligibility), [audit and verification](../backend/STAFF-SUBSTITUTIONS.md#audit-and-verification) | PostgreSQL cancellation-boundary/audit checks; admin Playwright cancellation and history scenarios |
| Explicitly record an uncovered lesson; resolve it only when a cover is successfully assigned | [Explicit uncovered-period decisions](../backend/STAFF-SUBSTITUTIONS.md#explicit-uncovered-period-decisions); separate table and transactional resolution | PostgreSQL uncovered lifecycle/audit integration; admin Playwright no-candidate, declaration, history and pagination scenarios |
| Let a substitute view only their own upcoming covers | [Substitute-facing timetable visibility](../backend/STAFF-SUBSTITUTIONS.md#substitute-facing-timetable-visibility-and-notifications); principal derived from authentication | Repository integration for principal isolation; staff-substitution-timetable.spec.ts for authenticated read, pagination and responsive layout |
| Enforce permissions and tenant boundaries for reads and mutations | Endpoint-specific permission contract in the relevant backend sections; school-scoped repository/database operations | Handler authorization-order tests, tenant-isolation integration and admin/teacher Playwright permission scenarios |
| Enforce employment, leave, timezone and concurrency invariants even when data changes after the UI read | [Employment-date enforcement](../backend/STAFF-SUBSTITUTIONS.md#employment-date-database-enforcement), [concurrent eligibility locks](../backend/STAFF-SUBSTITUTIONS.md#concurrent-eligibility-locks), [school-timezone lifecycle guards](../backend/STAFF-SUBSTITUTIONS.md#school-timezone-lifecycle-guards) | Migration-chain PostgreSQL integration and CI migration-owner/runtime-role fixture; production-role and local Windows gates remain separately tracked |
| Keep history filters, pagination, export and responsive UI reliable | Product requirements above; read endpoints remain school-scoped and bounded | Admin Playwright history/export and staff-responsive.spec.ts; exact PR-head frontend CI [49206665363](https://github.com/TheSumitNain/school-management-system/actions/runs/49206665363) passed all four Playwright shards. Authenticated live and manual visual acceptance remain separate open gates |
| Notifications, period-level half-day eligibility and excluded-candidate explanations | Explicitly deferred product decisions; do not imply delivery or infer half-day mapping | No acceptance pass is required for deferred behavior; any scope change needs a product decision, contract update and new tests |

### Remaining gaps and explicit deferrals
1. **Test organization:** teacher-facing timetable integration has a dedicated `staff-substitution-timetable.spec.ts` covering authenticated-principal scoping, academic-year query scope, 50-row pagination, page-level and teacher cover-panel overflow at mobile/tablet/desktop widths, plus 844×390 landscape-phone and 1024×768 landscape-tablet checks. Admin substitution workflows remain covered in shared `staff-management.spec.ts` and `staff-responsive.spec.ts`, including debounced lesson lookup, assignment, weekday validation, no-candidate/uncovered declaration, stale-candidate conflict recovery, replacement confirmation, cancellation/history, substitution-history pagination/export, staff/date-filter page resets, history refresh page recovery, uncovered-history pagination, obsolete in-flight substitution/uncovered history request cancellation, tab-switch filter persistence with inactive-query cancellation and exact one-request-per-active-history-list mutation refresh counts, export failure, read-only permission behavior and responsive widths. A separate admin-only spec remains a maintainability option, not a functional blocker.
2. **Excluded-candidate explanations:** the server returns only eligible candidates. A reason-coded list of otherwise-active teachers is deliberately deferred until a permission/data contract can prevent disclosure of unrelated staff, leave and timetable information.
3. **Timetable payload minimization:** resolved. The substitution workspace uses `GET /school/timetable/substitution-lesson-options` with 300 ms debounced server-side search and 50-row pagination; replacement resolves the original lesson by exact entry ID. The obsolete full-year timetable query hook, query key and import were removed. No per-row timetable fetch is used.
4. **Notifications:** delivery remains deferred. Current success messages describe only saved assignment/decision state; they do not claim a notification was delivered.
5. **Half-day leave precision:** current candidate and leave-approval guards conservatively treat any approved leave as unavailable for the entire date, including either half-day session. Period-level eligibility remains deferred until the school defines an explicit session-to-period mapping; period numbers must not be used to guess first/second-half boundaries.
6. **Historical verification checkpoint (11 Dec 2026; superseded):** source/documentation head `c1690d6d00f7d08a300ba17b753b06181c2c56b0` has successful backend CI run [48808957580](https://github.com/TheSumitNain/school-management-system/actions/runs/48808957580), including PostgreSQL integration and `go vet`; frontend build and Chromium installation passed in [48808958003](https://github.com/TheSumitNain/school-management-system/actions/runs/48808958003), but its serial full Playwright suite remained in progress beyond the usual 30-minute window and is not counted as a pass. The suite is configured with `fullyParallel: false` and CI retries; the frontend workflow timeout was therefore raised from 30 to 60 minutes in commit `646e040bb6e9a27e48b8bafab4a1d07867c7b9a2` to allow the complete acceptance suite to finish rather than treating a time-limited run as a test result. On that workflow-change head, frontend PR run [48814675942](https://github.com/TheSumitNain/school-management-system/actions/runs/48814675942) was pending, backend PR run [48814675934](https://github.com/TheSumitNain/school-management-system/actions/runs/48814675934) was queued, and backend push run [48814660091](https://github.com/TheSumitNain/school-management-system/actions/runs/48814660091) was in progress when recorded; none is counted as final-head green. That 11 Dec checkpoint is superseded by the exact PR-head frontend result recorded in the current-status ledger; do not treat its pending/cancelled runs as current. The current automated browser gate passed on PR head `2ba3e778` in [49206665363](https://github.com/TheSumitNain/school-management-system/actions/runs/49206665363). The uncovered-history pagination and date-filter page-reset regression is explicitly covered in `staff-management.spec.ts`.

7. **Final-head CI result and Playwright fixture correction (12 Dec 2026):** backend PR run [48915634063](https://github.com/TheSumitNain/school-management-system/actions/runs/48915634063) completed **PASS** on head `e419a27e5da9b92dc8a3f2124e207ae82718b1dd`, including disposable migration-owner/runtime-role provisioning, migrations, restricted runtime privilege audit, PostgreSQL integration and `go vet`. Frontend PR run [48915634059](https://github.com/TheSumitNain/school-management-system/actions/runs/48915634059) was cancelled when the documentation checkpoint changed the PR head; its build and Chromium install had passed, but the Playwright result was not complete and is not counted.

   **Correction to the earlier harness hypothesis:** do not add a live API/backend service to the frontend Playwright job based only on `ECONNREFUSED 127.0.0.1:8081`. `frontend/e2e/README.md` defines this as mocked-API browser acceptance, the relevant specs intercept API calls with `page.route("**/api/**", ...)`, and `playwright.config.ts` intentionally starts only Vite. The Vite proxy is reached only when a request escapes its fixture. The earlier suggestion to connect frontend CI to Backend CI's PostgreSQL/API environment is withdrawn.

   **Reproduced fixture root cause from the failed-run artifact:** in [48814781705](https://github.com/TheSumitNain/school-management-system/actions/runs/48814781705), 19 unique failed Staff Management tests (38 snapshots including retries) showed the Substitutions workspace in the explicit “Timezone is unresolved” state, with no date range and no history request. The E2E `staffUser` / `/auth/me` fixture still returned legacy `timezone` and `timezone_configured` keys, but the current `AuthUser` contract and app consume `school_timezone` and `school_timezone_configured`. Consequently, the page correctly disabled date-dependent history until a manual range was selected, so tests expecting the default date window and 50/51 pagination could not reach their intended assertions. This is a test fixture regression, not a production timezone fallback defect.

   Commits [b98108c](https://github.com/TheSumitNain/school-management-system/commit/b98108c8b35178b4cea46352a5856f87a86c24e6), [9a9c31e](https://github.com/TheSumitNain/school-management-system/commit/9a9c31e9b28078fe0d313cc903d37431f6cd4371) and [2cc987d](https://github.com/TheSumitNain/school-management-system/commit/2cc987d88be2f4a8f97094484f1f6cadc46e6fc2) update all three substitution-relevant E2E fixture locations: the shared Staff Management auth helper, the Staff responsive auth fixture, and the teacher-owned substitution timetable auth fixture. They use the current `school_timezone` / `school_timezone_configured` response contract while retaining the explicit unconfigured-timezone test path. These commits change tests only; no application runtime behavior or DB/API service topology was changed. Fresh final-head frontend and backend CI must finish before this fixture correction is considered verified. Next: inspect the fresh Playwright result; if substitution failures remain, triage their individual traces and route fixtures, then run focused substitution acceptance before the full suite.

   **Current gate: NOT COMPLETE.** Authenticated School Admin live workflow acceptance and manual desktop/mobile Light/Dark visual acceptance remain OPEN. Production DB-role provisioning and deployment-equivalent restricted-runtime proof remain BLOCKED pending the deployment owner's actual provisioning artifact/procedure and review. These gates are tracked in the current-status ledger; local Windows focused validation is not listed as a current release gate. PR #8 remains Draft; do not start the main Timetable page until the Staff Substitution exit gate closes.

## Functional requirements

### A. Identify the affected lesson
- Choose an active academic-year timetable lesson and a cover date inside that lesson's academic year.
- Cover date must match the recurring lesson's weekday and the school's calendar/timezone.
- Show class, section, subject, period/time, room and original teacher after lesson selection.
- If an approved full-day leave request exists for the original teacher and date, allow linking it. Linking is optional because absences may be recorded outside the leave workflow.
- Do not allow the original teacher to be selected as their own substitute.
- Empty, loading, error and retry states are required for timetable and leave reads. Approved-leave lookup must be scoped to the selected original teacher and exact cover date, only after lesson-weekday validation, and use the standard 50-row page cap.

### B. Eligible substitute candidates
The UI must not treat all active staff as eligible. Provide a server-authoritative candidate result for the selected lesson/date. During replacement, the lookup may exclude only the exact active source cover being replaced. A candidate is assignable only when all of these hold:
- same school; active employment on the cover date (the inclusive final working date must be on or after the cover date); active staff account/login; active Teaching profile;
- active teacher-subject assignment covering the selected section, subject, academic year and cover date;
- no recurring timetable lesson in the same weekday/period;
- no approved leave covering the date;
- no active substitution occupying the same date/period;
- no conflicting active cover or other database-enforced slot conflict.

Candidate result should explain exclusions with actionable reasons where the caller is allowed to see them. Do not leak cross-school or unrelated staff/leave data.

Show useful workload context (for example, current day's and current week's active cover counts) for eligible candidates. Workload is advisory, not an eligibility rule and not an automatic assignment. Tie-break or rank suggestions must be deterministic and transparent.

### C. Assignment
- Assign one substitute to one dated lesson.
- Require a reason (max 1,000 characters).
- Revalidate all eligibility inside the write transaction; candidate results are advisory and may become stale.
- Prevent double-submit in the UI and duplicate active cover in the database.
- If availability changed after selection, return a conflict with a refresh/reselect instruction.
- Keep the recurring timetable unchanged.
- Create audit history in the same transaction as the assignment.

### D. Replacement and cancellation
- Replacement must preserve history: cancel the current eligible cover and create a new dated cover; never overwrite teacher identity/reason snapshots.
- Confirm cancellation/replacement with the lesson/date and substitute details.
- Completed historical coverage cannot be cancelled or rewritten.
- Cancellation must be idempotent from the user's perspective and handle concurrent changes with a clear conflict/not-found response.
- Preserve cancellation actor/time and audit event.

### E. Uncovered lesson — product decision locked
- If no candidate is eligible, clearly show “No eligible substitute available”; never silently assign an ineligible teacher.
- A School Admin with `staff.substitutions.manage` may explicitly mark the dated lesson as uncovered. This is a separate first-class decision, never a fake substitution row.
- Persist each uncovered declaration with school, timetable entry, academic year, cover date, mandatory reason, actor and timestamp. Keep resolved declarations as history; allow at most one open declaration for a lesson/date.
- The database must validate same-school lesson scope, academic-year bounds and weekday, reject an uncovered declaration while an active substitution exists, and protect tenant isolation.
- When a valid substitute assignment is committed for that lesson/date, resolve any open uncovered declaration in the same transaction and link it to the created substitution. Audit both the declaration and its resolution.
- Cancelling a cover does not silently rewrite a resolved historical decision or automatically invent a new uncovered decision. The School Admin explicitly marks the lesson uncovered again if that is the chosen operational decision.
- Show open and resolved uncovered decisions in a dedicated, date-filtered history area with reason, actor, timestamp and resolution details. Keep this separate from substitution records and their pagination/export semantics.
- Do not create attendance or payroll entries from an uncovered decision.

### F. History
- Keep the existing 50-row page size, date range and staff filters, chronological ordering, stable pagination and full CSV export.
- CSV exports must neutralize spreadsheet-formula prefixes (`=`, `+`, `-`, `@`, including leading whitespace) in every exported text cell while preserving valid CSV quoting and Unicode content.
- Show original teacher → substitute, class/section, subject, period/time, cover date, reason, status, created/cancelled actor and timestamps where available.
- Status semantics: Scheduled (active future), Completed (active past), Cancelled (cancelled record). These are derived from school-local date plus persisted status; do not add redundant status columns.
- History remains available after staff profile changes, timetable edits and cancellation through immutable snapshots.

### G. Notifications and timetable integration
- A substitute teacher can view their own active upcoming dated covers from the read-only Timetable page. The query is scoped to the authenticated principal, school, academic year and configured school date; it does not accept a client-supplied teacher ID. It uses a separate paginated read and never mutates recurring timetable entries.
- Notification delivery is deferred: current code provides transient browser toasts only, not a persisted substitute notification workflow. Do not claim a notification was sent.
- Keep the page's audit trail authoritative even if a notification channel is unavailable.

## API and data-access contract

### Candidate availability read
Proposed focused endpoint (final route naming must follow the existing router conventions):
`GET /school/staff-substitutions/eligible-candidates?timetable_entry_id={id}&cover_date=YYYY-MM-DD&exclude_substitution_id={optional_id}`

- Require `staff.substitutions.manage` (or a deliberately designed read permission that does not disclose candidate workload to unauthorized users).
- Validate the timetable entry and cover date within school scope and academic year.
- Return eligible candidates with principal ID, display name, workload summary and eligibility state.
- Optionally return non-eligible candidates with concise reason codes only when the caller is authorized to see those staff records.
- Use a bounded number of SQL statements, preferably one candidate query with joins/aggregates; no N+1 queries.
- Candidate reads must forward the query library's `AbortSignal` through the API request. Changing the lesson, cover date or replacement exclusion key must not allow an obsolete in-flight response to repopulate the current candidate list; server-side write revalidation remains mandatory. When the retained workspace receives a permission downgrade, cancel in-flight reads for every newly inaccessible scope: history and uncovered history when substitution read is removed; timetable-year, lesson-options and candidate reads when substitution management or timetable read is removed; and the selected-teacher leave lookup when leave read is removed. Disabled query observers alone are not treated as cancellation.
- Substitution create/cancel/replace mutations invalidate substitution history, uncovered-decision history and audit history. Candidate availability caches are marked stale without an immediate refetch after create/replace because those successful flows clear the assignment form; cancel refreshes active candidate queries because the assignment form may remain open. Marking a period uncovered invalidates only uncovered-decision history and audit history. These mutations must not invalidate timetable-year or debounced lesson-option queries. For an unchanged, valid active page, each affected history list must issue exactly one refresh request per successful mutation; an additional request is expected only when the refreshed total proves the current page is out of range and page recovery fetches the corrected page.
- Avoid returning the full staff directory, full leave history or unrelated timetable data.
- Candidate lookup must not reserve a slot. Create remains the final atomic validation boundary.

### Mutations
Keep create, cancel and replacement as transactional commands. Replacement is implemented through a dedicated transaction/service method so the old cover is not lost if the new cover fails. Do not implement replacement as two uncoordinated browser requests.

### Database
- Existing foreign keys, scoped constraints, uniqueness, triggers, advisory locks and audit transactions remain authoritative.
- Add only forward migrations if a genuinely new persisted workflow is approved.
- Do not weaken historical snapshot, lifecycle, leave-overlap or concurrency guards to make the UI easier.
- Substitution history is append-only: only `active -> cancelled` is permitted; cancelled rows cannot be reactivated or deleted. Employment-period edits must continue to cover every active substitution (V109).
- Create-time database guards must enforce both teachers' employment interval: cover date is on/after each joining date (V110) and on/before each inclusive final working date (V106). Candidate filtering alone is not an integrity boundary.
- V92 uses `FOR SHARE` for original/substitute staff profiles and the substitute user: these locks are mutually compatible across concurrent Create requests and remain compatible with timetable foreign-key `KEY SHARE` locks, while conflicting with employment/profile updates. V109 validates active substitutions before an incompatible date edit can commit.
- Review query plans/indexes for candidate availability and history filters before adding indexes; avoid speculative indexes.

## UI, accessibility and responsive acceptance
- Follow existing design tokens and shared controls; compact data typography and semantic status colours.
- All fields have consistent labels, required markers, errors and focus behavior.
- Keyboard accessible selection, dialogs and actions; visible focus and accessible names.
- No horizontal page overflow at 320, 360, 390, 768, 1024, 1270 and 1440px. For admin Substitutions, verify page, workspace and individual panels at 844×390 landscape-phone and 1024×768 landscape-tablet. For the teacher-owned cover view, verify the page and teacher cover panel at both landscape viewports.
- Loading, empty, error/retry, no-candidate, stale-candidate conflict, success, cancellation confirmation and permission-denied states.
- If the school timezone is unresolved, do not infer Active/Scheduled/Completed from a missing date; show a neutral Unavailable status and keep date-dependent actions disabled.
- Do not add a search box unless candidate volume requires it; if added, debounce it and filter server-side.

## Automated verification gate
- Backend unit tests: input/date validation, permissions, candidate eligibility and reason codes, workload aggregates, service/repository errors. PostgreSQL integration also proves V106 rejects Create after either teacher's end date, accepts the inclusive final day, and V109 rejects profile-date edits that would invalidate an existing active cover.
- PostgreSQL integration: tenant isolation; academic-year/weekday/date bounds; assignment coverage/effective dates; approved leave; partially cancelled leave released-date eligibility (candidate query and database guard); inclusive employment-end-date eligibility for both original and substitute teachers (candidate query and database guard); recurring timetable conflicts; active cover conflicts; concurrency races; stale candidate writes; immutable snapshots; audit rollback; replacement atomicity; cancellation boundaries.
- Historical substitution lifecycle fixtures must use a cover date inside the fixture Academic Year and inside both teachers' employment intervals. When earlier boundary probes move joining dates to the live cover date, restore the dates only after active rows are cancelled; do not bypass V106/V110 with trigger disabling or direct constraint changes.
- Frontend component/query tests: query enablement, no unnecessary requests, leave lookup only for a selected lesson/date with a matching weekday, candidate refresh on lesson/date changes, stale result clearing, mutation conflict handling and permission behavior.
- Authorization ordering: candidate lookup and uncovered Mark/paginated List must deny an unauthorized actor before validating workflow-specific IDs, date filters, exclusion IDs, reason text or pagination; integration tests cover both valid and malformed input.
- Playwright acceptance: admin substitution assignment, candidate eligibility, no-candidate/uncovered flow, stale availability conflict, obsolete candidate-request cancellation, replacement/cancel, history filters/pagination/export and permission gating in shared staff-management specs; teacher-owned cover read, query isolation, pagination and responsive widths in `staff-substitution-timetable.spec.ts`; assert page/panel overflow at 320, 360, 390, 768, 1024, 1270 and 1440px and at 844×390 landscape-phone and 1024×768 landscape-tablet orientations.
- CI gate: all migrations apply; all Go/PostgreSQL tests pass; `go vet`; frontend typecheck/build; dedicated and full Playwright acceptance suites pass.
- Deployment database-role gate: API runs with `DB_USER=school_runtime` and no `DB_MIGRATION_ROLE`; a separate migration job uses `DB_USER=school_migrator` plus `DB_MIGRATION_ROLE=school_owner`. Production provisioning must be reviewed against the operation-by-operation minimum effective-grant matrix, must keep runtime away from owner/migrator membership and DDL, and must be exercised in a deployment-equivalent disposable environment. See `STAFF-SUBSTITUTION-DEPLOYMENT-ROLE-PROVISIONING-REVIEW-SUPPLEMENT-98.md`; no production grant is approved by CI fixture evidence.

## Explicitly not assumed
- No separate approval workflow: current product contract is direct assignment by a user with `staff.substitutions.manage`. Add approval only after a school policy/role requirement is confirmed.
- No automatic substitute assignment.
- No paid SMS/WhatsApp dependency.
- No payroll calculation or attendance marking from this page.
- No modification of recurring timetable records.

## Completion rule

This page is not complete until the requirements above are either implemented or explicitly deferred with a documented product decision, backend + database + UI behavior agree, dedicated automated coverage exists, and the relevant CI checks pass. Do not move on to the main Timetable page before then.


## Current evidence boundary — 12 Dec 2026

The requirement-to-contract-to-verification matrix above maps intended behavior and test locations; it does not certify that the current browser/release gates passed. Backend PASS evidence, cancelled reruns, and the open external gates are recorded only in [STAFF-SUBSTITUTION-CURRENT-STATUS.md](STAFF-SUBSTITUTION-CURRENT-STATUS.md). The backend contract at `../backend/STAFF-SUBSTITUTIONS.md` remains the authority for server/database invariants. The latest application behavior source before the replacement-query correction was `9766054741e3e12ae6dad111752c5cf52f1714dd`; commit `8dfaa802` adds school-calendar-derived integration fixtures and documentation. Backend PR run `48960687351` passed on `8dfaa802`. Frontend run `48960687382` completed with 222 passed / 26 failed; one Staff Substitution lifecycle test exposed duplicate exact-entry lesson-option reads when entering replacement. See the current-status ledger for the trace-backed correction and current release gates.

## Historical CI and branch-checkpoint archive

> The dated checkpoint entries from this heading to the end of this file are retained as an audit trail. Their queued, running, pending, failed or cancelled states describe only the time they were recorded and are **not the current release status**. For current branch/PR SHA, latest verified CI, open gates and the release decision, use [STAFF-SUBSTITUTION-CURRENT-STATUS.md](STAFF-SUBSTITUTION-CURRENT-STATUS.md). Never infer current status from the last historical paragraph alone.

## Final-head verification checkpoint — 12 Dec 2026

Source/documentation head: `fe776bdf1b2ba45ffbe6d31268c78c6ee315e9bc` (`fe776bd`). The latest backend PR workflow [48916609715](https://github.com/TheSumitNain/school-management-system/actions/runs/48916609715) completed **PASS** on this exact head. The latest frontend PR workflow [48916609565](https://github.com/TheSumitNain/school-management-system/actions/runs/48916609565) remains **PENDING** on the same head; its GitHub Actions run currently has no jobs assigned, so no Playwright result exists yet. Do not count this as a pass or infer a test failure from the queue state. The corrected auth fixtures in commits `b98108c`, `9a9c31e` and `2cc987d` remain unverified until this full browser run completes.

A fresh recursive repository-tree review at this head found the CI workflows, runtime privilege audit SQL and integration-test role fixtures, but no checked-in production deployment manifest or provisioning script among the repository paths. This corroborates the evidence boundary in Supplement 98; it does not establish that external hosting configuration is absent. Production role provisioning remains **NOT APPROVED / BLOCKED** pending the deployment owner's actual manifest/script or managed-database procedure and a deployment-equivalent restricted-role test. No production grants, secrets or database settings were changed.

**Open exit gates remain:** (1) final-head full Playwright acceptance; (2) deployment-owner provisioning artifact and deployment-equivalent restricted-role validation; (3) authenticated School Admin live acceptance; and (4) local Windows focused validation. Backend CI is green, but the page is **NOT COMPLETE** while these gates remain open. PR #8 remains Draft; do not start the main Timetable page until the Staff Substitution exit gate closes.


## CI checkpoint — 12 Dec 2026, source head b2454cd

- Backend CI run [48920624985](https://github.com/TheSumitNain/school-management-system/actions/runs/48920624985): **PASS** for source head `b2454cd36c848826dac773cb2486b7655f6370a3`, including PostgreSQL integration and `go vet`.
- Frontend build/typecheck/design-token/Vite production build: **PASS** in run [48920625028](https://github.com/TheSumitNain/school-management-system/actions/runs/48920625028).
- Full Playwright browser suite in run 48920625028: **FAIL — 218 passed, 30 failed**. Do not report browser acceptance as complete.
- Staff Substitution failures include: history export all matching pages (spec line 4352), malformed pagination/record export validation (4489), dated-cover assignment/cancellation history (5948), uncovered-history date-filter pagination (8698), and history refresh after total shrink (8890). Other Staff Management and unrelated platform/page suites also failed; the aggregate 30 failures are not all Staff Substitution defects.
- Successful Staff Substitution scenarios in the same run include CSV filter preservation, failed-later-page protection, formula neutralization, empty-export disablement, history-only permission, obsolete candidate-request cancellation, candidate refresh after availability races, staff-filter pagination, date-range reset and aborting an in-progress CSV export on tab exit.
- Diagnostics show Vite proxy `ECONNREFUSED 127.0.0.1:8081` for at least the uncovered-history and substitution-history refresh requests. The frontend workflow starts Vite but no backend service; determine why the affected tests' route fixtures do not intercept these requests before changing workflow topology. The responsive workspace test separately failed on a stale Dashboard heading expectation; it is not evidence of Staff Substitution horizontal overflow. The Staff Management responsive test also failed and needs its own exact trace/error review.

**Next task:** repair only the demonstrated Playwright fixture/selector failures, beginning with route registration and request interception for the five Staff Substitution failures; inspect traces for the remaining failures before changing application code. Re-run focused Staff Substitution tests, then the full suite. Keep docs/checkpoints current after that batch.

**Still blocked / not approved:** production DB-role provisioning artifact and deployment-equivalent restricted-role proof; authenticated School Admin live acceptance; local Windows focused validation. PR #8 remains Draft. No production grants/secrets/database settings were changed. Do not start the main Timetable page until these exit gates close.


## Source-head checkpoint — 12 Dec 2026, `d73ebbc`

- The previous frontend run [48927760232](https://github.com/TheSumitNain/school-management-system/actions/runs/48927760232) completed **FAIL** after a successful production build. Its artifact [16597161732](https://github.com/TheSumitNain/school-management-system/actions/runs/48927760232) was inspected. Two Staff Substitution defects were confirmed: malformed-export errors omitted the explicit “No partial CSV was created” assurance and repeated validation toasts made the E2E alert locator ambiguous; replacement confirmation omitted the original teacher's name even though the test requires both teacher identities.
- Commit `f567f12` restores the explicit no-partial-CSV message, makes the repeated-toast assertions target the latest matching alert, and names the original teacher in the replacement confirmation. Frontend run [48930179924](https://github.com/TheSumitNain/school-management-system/actions/runs/48930179924) was in progress at checkpoint creation.
- Commit `d73ebbc` adds V111: V70 principal-disable/profile-inactivation and V72 leave-approval overlap guards now lock the affected school timezone row and compare against `school_local_date()`. V93 was already timezone-aware through V101. Backend runs [48930288789](https://github.com/TheSumitNain/school-management-system/actions/runs/48930288789) and [48930283983](https://github.com/TheSumitNain/school-management-system/actions/runs/48930283983), and frontend run [48930288796](https://github.com/TheSumitNain/school-management-system/actions/runs/48930288796), were pending at checkpoint creation; no pass is claimed.
- Remaining release gates: final-head backend/frontend CI; production provisioning artifact plus deployment-equivalent restricted-role proof; authenticated School Admin live acceptance; and local Windows focused validation. PR #8 remains Draft; Staff Substitution is **NOT COMPLETE** until these gates close. Do not start the main Timetable page.


## Migration regression checkpoint — 12 Dec 2026, source head `7c8705a`

Backend run [48930364522](https://github.com/TheSumitNain/school-management-system/actions/runs/48930364522) failed in `TestStaffLeaveApprovalDoesNotLockPeriodsFromNonOverlappingAcademicYearsPostgresIntegration`. Source review traced the regression to V111 redefining the approved-leave trigger with a school-wide `CROSS JOIN timetable_periods`, undoing V94's overlapping-academic-year lock scope. V111 DOWN repeated the broad expansion, so rollback would also discard V94's contention optimization.

The V67 legacy `users.status` login-disable guard also retained a fixed `Asia/Kolkata` date. The corrective batch preserves V94's overlap join in both V111 directions, adds V112 using `lock_school_timezone_row()` + `school_local_date()` with fail-closed missing-school handling, and updates the V67 integration assertion. Fresh final-head backend CI is required; no pass is claimed.

Frontend Playwright run [48930364539](https://github.com/TheSumitNain/school-management-system/actions/runs/48930364539) was still in progress at checkpoint creation. Other open gates: deployment-owner provisioning artifact and deployment-equivalent restricted-role proof; authenticated School Admin live acceptance; local Windows focused validation. Production provisioning remains **NOT APPROVED / BLOCKED**. PR #8 remains Draft.


## Final-head CI checkpoint — 12 Dec 2026, `c2bbb808`

- Backend PR run [48931510328](https://github.com/TheSumitNain/school-management-system/actions/runs/48931510328) and backend push run [48931506433](https://github.com/TheSumitNain/school-management-system/actions/runs/48931506433) completed **PASS** on exact source head `c2bbb808271154cacc25bf9777baee7d375552ab`. This includes the full Go/PostgreSQL integration suite, migration-owner/runtime-role separation, runtime privilege audit and `go vet`.
- Frontend PR run [48931510287](https://github.com/TheSumitNain/school-management-system/actions/runs/48931510287) is still **IN PROGRESS** on the same source head. TypeScript/Vite production build and Chromium installation passed; the serial Playwright browser acceptance step has not completed. No browser pass/fail is claimed. Do not reuse older-head Playwright results as evidence for this commit.
- V112 login-disable guard source review confirms the school-row timezone lock, school-local date helper and fail-closed missing-school branch. Current V112 integration coverage inspects the stored function definition; it does not yet exercise the trigger's allow/block behavior against a dated active cover. Treat that as a test-strengthening item, not as a reported production defect.
- PR #8 remains Draft. Staff Substitution is **NOT COMPLETE** until final-head Playwright, deployment-owner provisioning artifact plus deployment-equivalent restricted-runtime validation, authenticated School Admin live acceptance and local Windows focused validation are all closed. No production grants, secrets or database settings were changed.


## V112 behavioral-guard coverage — 12 Dec 2026

The workflow integration test now exercises the legacy `users.status='disabled'` path in its own rollback-scoped savepoint, in addition to the existing `auth_principals.status` lifecycle check. It asserts that disabling the substitute's legacy user login is rejected while a future active substitution exists. This specifically invokes the V112 `users`-table lifecycle trigger; the earlier V112 function-definition assertion remains a separate schema-definition check. Change is on source commit `d9e6a6792e25b70882ca8816922669c34db53cd4`. Backend CI runs [48932271577](https://github.com/TheSumitNain/school-management-system/actions/runs/48932271577) and [48932266613](https://github.com/TheSumitNain/school-management-system/actions/runs/48932266613), and frontend run [48932271618](https://github.com/TheSumitNain/school-management-system/actions/runs/48932271618), were queued/running at this checkpoint; no result is claimed. The test is not considered passed until the current-head PostgreSQL integration suite completes successfully.


## Historical source-head checkpoint — 12 Dec 2026, `528df224`

- Branch `feature/academic-assignment-lifecycle` and PR #8 both point to `528df2243cd37527968cf2b6a549af0f35ecda76`; PR #8 remains open and Draft.
- The V112 behavioral regression test was added in source commit `d9e6a6792e25b70882ca8816922669c34db53cd4` (`backend/internal/repository/staff_substitution_v60_workflow_integration_test.go`). The following commit `528df224` updates only `docs/backend/STAFF-SUBSTITUTIONS.md`; this completion spec and deployment supplement had not yet been synchronized at the time of this checkpoint.
- Backend CI run [48932310680](https://github.com/TheSumitNain/school-management-system/actions/runs/48932310680) completed **PASS** on exact head `528df224`, including Go/PostgreSQL integration tests and `go vet`. This is the first verified passing backend run for the V112 behavioral-test head.
- Frontend CI run [48932310900](https://github.com/TheSumitNain/school-management-system/actions/runs/48932310900) is **IN PROGRESS** on the same head. TypeScript/Vite production build and Chromium installation passed; the Playwright browser acceptance suite is still running. No browser-suite result is claimed.
- Still open: final-head Playwright result; production provisioning artifact and deployment-equivalent restricted-runtime proof; authenticated School Admin live acceptance; local Windows focused validation. These require the relevant CI, deployment owner, School Admin and local Windows environment evidence. PR #8 remains Draft; Staff Substitution is **NOT COMPLETE**. Do not start the main Timetable page until these exit gates close.


## Documentation-head correction — 12 Dec 2026

The preceding `528df224` checkpoint identifies the **source-code/test head**, not the current branch head after documentation synchronization. The completion spec was then committed as `2ef44a14109c0c2e64ca9652c4fdc8fd9f568a08`, and the deployment supplement as `e576eec6a3c7e4f2d4c9bad565491a207ab48ba4`. At the time of this historical checkpoint, the branch and PR #8 pointed to `e576eec6a3c7e4f2d4c9bad565491a207ab48ba4`; later documentation-only commits superseded that branch head. These are documentation-only commits; application code and the tested source tree remain at `528df224`. Frontend run [48932310900](https://github.com/TheSumitNain/school-management-system/actions/runs/48932310900) is running against that unchanged source tree; its Playwright step remains in progress. Do not describe `528df224` as the current branch/PR head.


## Browser CI retry — 12 Dec 2026

Frontend run [48932310900](https://github.com/TheSumitNain/school-management-system/actions/runs/48932310900) was **CANCELLED** during Playwright; the production build and Chromium installation had passed, but this is not a browser acceptance pass. The cancelled job was explicitly rerun as job `150498920976`; its state at this checkpoint was **QUEUED**. Wait for this retry's Playwright result before closing the browser gate. The retry runs the same unchanged application source; the intervening commits are documentation-only.


## Current-head evidence refresh — 12 Dec 2026, `cf215ff2`

This is a current evidence pointer, not a new implementation claim. The latest source-changing commit remains `d9e6a6792e25b70882ca8816922669c34db53cd4`; all intervening branch commits through `cf215ff27aa00d28f7576b4e14a05fb981c0b043` are documentation-only. Backend workflow [48938633189](https://github.com/TheSumitNain/school-management-system/actions/runs/48938633189) passed on the exact current documentation head, including PostgreSQL integration and `go vet`. Frontend workflow [48938633184](https://github.com/TheSumitNain/school-management-system/actions/runs/48938633184) passed dependency installation, TypeScript/Vite production build and Chromium setup; its full Playwright suite remains in progress. Do not mark browser acceptance passed until the workflow completes successfully and its test summary is reviewed.

The current release decision remains **NOT COMPLETE**. Production role provisioning is **NOT APPROVED / BLOCKED** pending the actual deployment-owner artifact/procedure and deployment-equivalent restricted-runtime proof. Authenticated School Admin live acceptance and local Windows focused validation also remain open. The authoritative live gate matrix is the [current-status ledger](STAFF-SUBSTITUTION-CURRENT-STATUS.md).


## Documentation-only checkpoint after CI launch — 12 Dec 2026

Documentation commit `53f1d230f283e4a9d54dced94faeace19079788e` publishes the synchronized current-status ledger, this completion specification, deployment-role Supplement 98 and supplement index. It changes no frontend/backend source, tests or migrations. Frontend run [48938633184](https://github.com/TheSumitNain/school-management-system/actions/runs/48938633184) continues to validate the unchanged application source at parent docs head `cf215ff27aa00d28f7576b4e14a05fb981c0b043`; frontend workflow path filters exclude documentation-only changes. Backend run [48938633189](https://github.com/TheSumitNain/school-management-system/actions/runs/48938633189) passed on that same source tree. The current live gate decision remains in the [status ledger](STAFF-SUBSTITUTION-CURRENT-STATUS.md).


## PR workflow path-filter correction — 12 Dec 2026

The earlier assumption that docs-only commits could not retrigger PR workflows was incorrect. GitHub evaluates PR path filters against the overall PR diff; this PR still includes frontend/backend paths, so a docs-only PR-head update can start new workflows and supersede an in-progress browser run. Frontend run [48938633184](https://github.com/TheSumitNain/school-management-system/actions/runs/48938633184) was cancelled before Playwright completed. The current-status ledger records the new current-head workflow pair and is authoritative. Do not treat build/Chromium success or a cancelled Playwright job as browser acceptance.


## School-local integration fixture checkpoint — 12 Dec 2026

The substitution-related PostgreSQL integration fixtures now share `integrationSchoolCalendarDateAt`, which derives dates from the immutable calendar attached by the existing authenticated school-calendar helper. V60 workflow, V61 slot concurrency, V72/V94 leave races, assignment lifecycle concurrency and timetable-period concurrency fixtures use school-local weekday/date calculations and bound `DATE` values for academic-year bounds. The tenant-isolation fixture uses `America/Los_Angeles` for its foreign school and calculates the cover date from that tenant's own calendar. This closes test-fixture timezone inconsistencies, not a production behavior gap. Backend CI must pass on this fixture change, and the full Playwright run [48958969117](https://github.com/TheSumitNain/school-management-system/actions/runs/48958969117) must finish before browser acceptance can be evaluated. Production provisioning, authenticated School Admin acceptance and local Windows validation remain separate open gates.


## Replacement lookup regression — 12 Dec 2026

The full Playwright run [48960687382](https://github.com/TheSumitNain/school-management-system/actions/runs/48960687382) completed with 222 passed / 26 failed. Eight other Staff Substitution scenarios passed; the create/replace/cancel lifecycle scenario failed because opening replacement issued two exact-entry lesson-option reads: one with the old debounced search and one with the cleared search. The UI correction uses an empty search immediately whenever a replacement target exists; the E2E contract now permits exactly one exact-entry lookup and still prohibits mutation-triggered full lesson-list refetches. The browser gate remains open until fresh CI passes. The other 25 suite failures are outside this page.


## Historical source-head browser and backend evidence — 12 Dec 2026, `d300f56f`

- PR #8 and `feature/academic-assignment-lifecycle` are aligned at `d300f56f01bb70e610920eaadab656b81d071c8c`; PR remains open and Draft.
- Backend CI [48964838695](https://github.com/TheSumitNain/school-management-system/actions/runs/48964838695) completed **PASS** on this exact head. Migration-owner/runtime-role separation, clean migration application, restricted-runtime privilege audit, protected-object ownership assertions, full PostgreSQL integration tests and `go vet` all passed.
- Frontend CI [48964838721](https://github.com/TheSumitNain/school-management-system/actions/runs/48964838721) completed with **223 passed / 25 failed**. Dependency installation, TypeScript/Vite production build and Chromium installation passed; the overall Playwright command failed due to the remaining suite failures.
- Reviewed the completed Playwright logs rather than attributing the whole suite failure to Staff Substitution. All dedicated substitution scenarios passed: CSV multi-page export/filter preservation/failure and malformed-metadata handling/formula neutralization/empty-state disabling; read-only history permissions; timezone-unavailable handling; dated cover assignment and cancellation history; leave conflict; obsolete candidate abort and stale-candidate races; history page clamping, filters and refresh recovery; uncovered-history date reset; and teacher-facing dated cover display.
- The shared `staff-responsive.spec.ts` test also reached the Substitution tab and passed its workspace/panel fit assertions at 320, 360, 390, 768, 1024, 1270 and 1440px. It failed later at the Leave/Holiday step because the expected `Holiday calendar` button was not found; the later landscape loop was therefore not executed. Do not report the whole shared responsive test as passed or claim landscape acceptance from this run.
- The other 24 failures are in platform onboarding, academic assignments, attendance, monthly/operational reports, student management, teacher assignments, timetable conflict preview and generic workspace responsiveness. The additional shared Staff Management responsive failure is isolated to its later Leave/Holiday step, after the Substitution viewport checks. These are not relabelled as substitution functional defects.
- Current browser conclusion: dedicated Staff Substitution functional E2E coverage passed on this head; narrow/tablet/desktop workspace fit passed in the shared test; landscape responsive acceptance and an overall green Playwright suite remain open.
- Release gates still open: production deployment-owner provisioning artifact/procedure plus deployment-equivalent restricted-runtime proof; authenticated School Admin live acceptance; local Windows focused validation; and completion of the unexecuted landscape substitution checks. No production grants, secrets or database settings were changed. PR #8 remains Draft.


## Local Windows validation checkpoint — 12 Dec 2026

A user-supplied Windows terminal log records `npm run typecheck` and `npm run build` as successful (Vite transformed 1706 modules). `go vet ./...` returned to the prompt without diagnostics. The backend `go test -count=1 -p 1 ./...` output showed all listed packages passing, but the Go command then emitted a Windows `unlinkat ... api.test.exe` file-lock cleanup error; it is not recorded as a clean full pass.

The selected Playwright command ran 164 tests and ended **99 passed / 65 failed**. The local log does not include the checked-out Git SHA. Nine Staff Substitution scenarios appear in the failure list: multi-page CSV export, failed-later-page CSV export, dated cover assignment/cancellation history, stale-candidate race, history page clamping, staff-filter reset, completed-cover history, explicit uncovered decision, and uncovered-history pagination. This checkpoint records the observed failures only; it does not assign a root cause. Inspect the exact local run's trace/error-context artifacts and capture the local HEAD before changing product code or test expectations.

This local result is separate from CI run [48969857038](https://github.com/TheSumitNain/school-management-system/actions/runs/48969857038), whose build/Chromium steps passed and whose full Playwright suite reported 223 passed / 25 failed; that CI failure list contains no dedicated Staff Substitution functional test. See the [current-status ledger](STAFF-SUBSTITUTION-CURRENT-STATUS.md) for the authoritative gate decision and detailed local failure list.


## Current PR-head browser evidence — 12 Dec 2026, `324117e7`

- Backend CI [48974903986](https://github.com/TheSumitNain/school-management-system/actions/runs/48974903986) passed on exact PR head `324117e74e039411afcb3b2a84ae4408be80be4b`, including migration-owner/runtime-role separation, migrations, restricted-runtime privilege audit, protected-object ownership, PostgreSQL integration and `go vet`.
- Frontend CI [48974903963](https://github.com/TheSumitNain/school-management-system/actions/runs/48974903963) completed with **223 passed / 25 failed**. TypeScript/Vite build and Chromium setup passed; the Playwright suite did not pass overall.
- The 25 failed test names include no Staff Substitution functional scenario. The job log shows successful substitution E2E scenarios for history/export pagination and filtering, failed-page export safety, malformed CSV metadata, spreadsheet formula neutralization, empty export state, read-only history permissions, unresolved timezone, dated assignment/cancellation, partial leave eligibility, candidate request cancellation and availability races, history page clamping/filter reset/refresh, completed coverage, uncovered decision/history, debounced staff lookup, and export cancellation/locking.
- The shared Staff Management responsive test passed Substitution workspace and history-panel fit assertions at widths 320, 360, 390, 768, 1024, 1270 and 1440px. It failed later at the Holiday row text assertion (`staff-responsive.spec.ts:174`), before the final landscape checks. Do not claim landscape acceptance from this run.
- The 25 suite failures are outside the dedicated substitution functional scenarios and include other platform pages, Academic Assignments, Attendance, Leave/Reports, Student Management, Teacher Assignments, Timetable and generic workspace responsiveness. Do not change substitution source or weaken assertions without a reproduced causal link.
- Current conclusion: dedicated Staff Substitution functional browser scenarios and seven-width workspace/panel fit checks passed on this head; full-suite browser acceptance and substitution landscape checks remain open. Production deployment-role provisioning, authenticated School Admin acceptance and local Windows focused validation also remain open. PR #8 remains Draft.
- The authoritative live gate matrix and subsequent evidence are maintained in [STAFF-SUBSTITUTION-CURRENT-STATUS.md](STAFF-SUBSTITUTION-CURRENT-STATUS.md).


## Current Windows focused Staff Substitution acceptance — 12 Dec 2026, `19f8369c`

- The user fast-forwarded the local Windows branch to exact PR head `19f8369c43b7a1758b4493b84a5813bb0b524d34` and ran the focused Playwright suite from `frontend`:
  ```cmd
  npm run test:e2e -- e2e/staff-management.spec.ts e2e/staff-substitution-timetable.spec.ts --grep "substitution|substitute|uncovered"
  ```
- Result: **26 passed / 26, 0 failed**, two workers, 1.8 minutes. Coverage includes the teacher timetable dated substitute-cover scenario plus substitution history/export/permission/timezone/dated assignment/cancellation/leave eligibility/candidate-race/debounce/pagination/uncovered-history scenarios.
- This closes the focused local Windows Staff Substitution functional E2E gate. It is not a full Playwright suite pass, does not close responsive landscape acceptance, and is not production DB-role provisioning or authenticated School Admin live acceptance.
- Backend CI [48977128388](https://github.com/TheSumitNain/school-management-system/actions/runs/48977128388) passed on exact PR head `19f8369c`. Frontend CI [48977128431](https://github.com/TheSumitNain/school-management-system/actions/runs/48977128431) had passed build/Chromium setup and was still running full Playwright at the time of the ledger update; no full-suite result is inferred.
- See `STAFF-SUBSTITUTION-CURRENT-STATUS.md` for the live gate matrix. PR #8 remains Draft.


## Responsive landscape acceptance clarification — 12 Dec 2026

- The current shared admin responsive test is `frontend/e2e/staff-responsive.spec.ts`. Its Staff Substitution workspace and history panels are checked at 320, 360, 390, 768, 1024, 1270 and 1440px before it navigates to Leave & Holidays.
- The 844×390 landscape-phone and 1024×768 landscape-tablet checks for Staff Substitution are in the later shared landscape loop, after a Holiday row assertion. The prior shared responsive run failed at that Holiday assertion, so the substitution landscape assertions were not reached. Do not treat landscape as passed or as a product defect; it is currently an unexecuted acceptance check.
- A dedicated `frontend/e2e/staff-substitution-responsive.spec.ts` has now been added. It reuses the authenticated staff fixture, validates the seven existing mobile/tablet/desktop widths, then independently checks 844×390 landscape-phone and 1024×768 landscape-tablet workspace/panel fit without navigating through Leave/Holidays. The new spec is not yet executed; treat it as added coverage, not a pass. Keep the full shared responsive result separately classified; a later unrelated Holiday failure must not mask whether substitution landscape assertions executed.
- Focused Staff Substitution functional E2E remains 26/26 PASS on local source SHA `19f8369c`. The PR/documentation head at the time of this spec update is `71a5247eac373f5fd6d0a6d46b8ff4cae51bfe5d`; subsequent documentation-only commits do not change application source `d300f56f01bb70e610920eaadab656b81d071c8c`.
- PR-head CI runs [48977514431](https://github.com/TheSumitNain/school-management-system/actions/runs/48977514431) (backend) and [48977514423](https://github.com/TheSumitNain/school-management-system/actions/runs/48977514423) have both ended **CANCELLED**. Backend PostgreSQL integration and `go vet` steps individually completed successfully, but the overall backend job was cancelled; frontend build/Chromium setup passed but Playwright was cancelled. Neither workflow is counted as a complete pass. Earlier frontend run [48977128431](https://github.com/TheSumitNain/school-management-system/actions/runs/48977128431) was cancelled during Playwright and is not a pass. See the current-status ledger for live state.

- The CI runs listed above were triggered on documentation head `9cf3dcbd` and validate application source `d300f56f`; the subsequent docs-only commits do not create new application test evidence. PR #8 remains Draft.


- Final status recheck: both workflows above are cancelled overall. Backend test and vet steps individually succeeded; frontend Playwright did not complete. Current PR #8 is open and Draft at the time of this documentation update. Current-status ledger controls the latest documentation SHA and remaining gates.


## Isolated admin responsive test added — 12 Dec 2026

- Added `frontend/e2e/staff-substitution-responsive.spec.ts` to isolate the School Admin Substitution responsive acceptance from the unrelated Leave/Holiday fixture path.
- The test authenticates using the existing responsive fixture, checks the seven established widths (320, 360, 390, 768, 1024, 1270 and 1440px), then checks 844×390 landscape-phone and 1024×768 landscape-tablet page/workspace/history-panel overflow.
- The test file was created in commit `3acec05ff0c2c1c545b2aa2c69ed1a4f4015693f` and refined in `c5796860f1f71c066bef24e2901e646290938c95`. User executed it from `frontend` with `npm run test:e2e -- e2e/staff-substitution-responsive.spec.ts`: **1 passed / 1, 0 failed**, test duration 8.0s and total duration 13.1s. This closes the isolated responsive/landscape acceptance gate on local checkout `b5b3dec8`.
- The existing shared `staff-responsive.spec.ts` remains unchanged and still covers the broader Staff Management flow. PR #8 remains Draft; full Playwright, production DB-role provisioning and authenticated admin live acceptance remain open.


## Responsive acceptance result — 12 Dec 2026

- **PASS:** `npm run test:e2e -- e2e/staff-substitution-responsive.spec.ts` — 1/1 passed, 0 failed (8.0s test; 13.1s total).
- The run was performed after the user's Windows checkout fast-forwarded to `b5b3dec8698e3cad77d9f92c1480c8a1cccb0dcc`.
- The passing test includes 320, 360, 390, 768, 1024, 1270 and 1440px plus 844×390 phone landscape and 1024×768 tablet landscape. It checks document horizontal overflow, substitution workspace fit and history panel fit.
- The full frontend browser suite remains a separate open gate. The latest recorded frontend CI run [48977514423](https://github.com/TheSumitNain/school-management-system/actions/runs/48977514423) was cancelled during Playwright; this local isolated test does not retroactively turn that workflow into a pass.


## Historical CI result — 12 Dec 2026, ff21f891 (superseded by 469b469b)

This checkpoint supersedes the older frontend-CI cancellation notes above. Historical checkpoints remain for audit trail; the current-status ledger remains the live gate dashboard.

- Backend PR workflow [48978514885](https://github.com/TheSumitNain/school-management-system/actions/runs/48978514885) passed on exact PR head ff21f891ff9b59c69b9c543e6e9fcf8121735de0: migration-owner/runtime-role separation, migrations, restricted-runtime privilege audit, protected-object ownership, PostgreSQL integration and go vet all passed.
- Frontend PR workflow [48978514881](https://github.com/TheSumitNain/school-management-system/actions/runs/48978514881) completed 224 passed / 25 failed. Build and Chromium setup passed. The full frontend suite therefore remains open; this is not a pass.
- All dedicated Staff Substitution functional scenarios passed, including dated cover lifecycle, leave eligibility, candidate availability races, history/export safety, pagination/filtering and uncovered decisions.
- The dedicated e2e/staff-substitution-responsive.spec.ts passed in CI, covering 320, 360, 390, 768, 1024, 1270 and 1440px plus 844x390 phone landscape and 1024x768 tablet landscape. This independently closes substitution responsive/landscape acceptance in CI, in addition to the earlier local 1/1 pass.
- The shared e2e/staff-responsive.spec.ts failed on a later Leave/Holiday assertion. It does not establish a substitution landscape failure; the isolated substitution responsive test passed. Do not change substitution source or weaken its tests based on this shared-flow failure.
- Diagnostic artifact: [playwright-browser-acceptance-results (16619421726)](https://github.com/TheSumitNain/school-management-system/actions/runs/48978514881/artifacts/16619421726). Application source remains d300f56f01bb70e610920eaadab656b81d071c8c; PR/documentation head is ff21f891.
- Production deployment-role provisioning and authenticated School Admin live acceptance remain separate release blockers. PR #8 remains Draft.


## Historical browser CI evidence — 12 Dec 2026, `469b469b` (superseded by the populated responsive-fixture update)

Frontend PR workflow [48980413782](https://github.com/TheSumitNain/school-management-system/actions/runs/48980413782) completed on exact PR head `469b469b8c6f05cc6279949a82de7a21242c316d`: TypeScript/Vite production build and Chromium installation passed; the full Playwright suite completed **223 passed / 25 failed / 1 flaky** in 18.0 minutes. Every Staff Substitution-named test in the run passed, including `staff-substitution-responsive.spec.ts`, `staff-substitution-timetable.spec.ts`, dated assignment/cancellation, stale-candidate and leave eligibility, history pagination/filtering, uncovered decisions and CSV export. The shared `staff-responsive.spec.ts` failure snapshot shows the Leave tab active before the Substitutions tab was reached; it is not a Staff Substitution responsive failure. The one flaky test is Staff experience form date-picker focus. Diagnostics: [artifact 16620475524](https://github.com/TheSumitNain/school-management-system/actions/runs/48980413782/artifacts/16620475524). Full browser-suite acceptance remains open because of failures in other page/workflow suites; do not infer a substitution defect or change its implementation without a reproduced substitution-specific failure. Backend CI [48980413764](https://github.com/TheSumitNain/school-management-system/actions/runs/48980413764) passed on the same exact PR head. Production DB-role provisioning and authenticated School Admin live acceptance remain independent open release gates. PR #8 remains Draft.


## Responsive acceptance fixture enhancement — 12 Dec 2026

The isolated admin responsive test now renders populated substitution and uncovered-history cards rather than only empty states. Long teacher names, class/section/subject labels, room names and reasons exercise real wrapping; an active cover also renders Replace/Cancel controls. The cover date is derived in the configured Asia/Kolkata timezone and stays within the default month filter. The spec checks each record and its details region for horizontal overflow at all seven standard widths plus phone/tablet landscape. This changes only E2E coverage, not application runtime behavior. Fresh full-head CI is required; the previous frontend run was cancelled during Playwright after the test file changed.


## Current PR-head verification checkpoint — 12 Dec 2026, tested code head `23a95aa8`

The authoritative live release status is maintained in [STAFF-SUBSTITUTION-CURRENT-STATUS.md](STAFF-SUBSTITUTION-CURRENT-STATUS.md). This checkpoint separates the tested code head from subsequent documentation-only commits so that CI evidence is not misattributed.

- Backend PR workflow [48983997591](https://github.com/TheSumitNain/school-management-system/actions/runs/48983997591) completed **PASS** on exact tested code/documentation head `23a95aa8cb4469292400d36933b30835a00e4878`.
- Frontend PR workflow [48983997605](https://github.com/TheSumitNain/school-management-system/actions/runs/48983997605) passed TypeScript/Vite production build and Chromium installation; the serial full Playwright browser acceptance job remained **IN PROGRESS** at the time of this checkpoint. No final browser result is claimed.
- The responsive test enhancement in this branch adds populated cover and uncovered-history records with long content and record/details/action fit assertions at standard widths and landscape sizes. The currently running Playwright job is the first full CI execution intended to validate this strengthened fixture.
- Documentation-only status reconciliation was committed after the tested code head; it does not alter application runtime or E2E test source. Do not treat the documentation commit as a new browser-tested head.
- The prior completed full Playwright run [48980413782](https://github.com/TheSumitNain/school-management-system/actions/runs/48980413782) remains **223 passed / 25 failed / 1 flaky**. Every substitution-named test passed, but the overall full-suite gate remains open.
- Production deployment-role provisioning remains **BLOCKED / NOT APPROVED** pending the deployment owner's actual provisioning artifact/procedure and deployment-equivalent restricted-runtime proof. Authenticated School Admin live acceptance remains **OPEN**. PR #8 remains Draft.


## Current-head verification checkpoint — 12 Dec 2026, code/test head `76b02aad`

The authoritative live release decision and gate matrix remain in [STAFF-SUBSTITUTION-CURRENT-STATUS.md](STAFF-SUBSTITUTION-CURRENT-STATUS.md).

- Backend PR CI [48986172332](https://github.com/TheSumitNain/school-management-system/actions/runs/48986172332) completed **PASS** on exact code/test head `76b02aad9ae068269eaabf5e53cb82eb2fe834a0`.
- Frontend PR CI [48986172195](https://github.com/TheSumitNain/school-management-system/actions/runs/48986172195) passed TypeScript/Vite build and Chromium setup; full Playwright completed **223 passed / 26 failed**. No Staff Substitution-named test appears in the failure list. The populated responsive scenario, dated cover lifecycle, replacement stale-candidate handling, history/filter/pagination, uncovered decision and CSV export scenarios passed. Full repository browser acceptance remains open due to other feature/shared-suite failures. Artifact: [16621914699](https://github.com/TheSumitNain/school-management-system/actions/runs/48986172195/artifacts/16621914699).
- User synced the local Windows checkout to `76b02aad` and ran `npm run test:e2e -- e2e/staff-substitution-responsive.spec.ts`: **1/1 PASS (13.6s)**, including phone/tablet landscape with populated long-content records. This is the first local pass of the enhanced fixture; do not rerun unchanged.
- This checkpoint does not close production DB-role provisioning (**BLOCKED / NOT APPROVED**) or authenticated School Admin live acceptance (**OPEN**). PR #8 remains Draft.


## Latest documentation-head CI checkpoint — 12 Dec 2026, PR head `c8f25496`

The authoritative gate matrix is in [STAFF-SUBSTITUTION-CURRENT-STATUS.md](STAFF-SUBSTITUTION-CURRENT-STATUS.md). The latest workflow ran against the unchanged application/E2E code head `76b02aad9ae068269eaabf5e53cb82eb2fe834a0`; `c8f25496` is a documentation head, not a new runtime/test source revision.

- Backend CI [48989020407](https://github.com/TheSumitNain/school-management-system/actions/runs/48989020407): **PASS**.
- Frontend CI [48989020417](https://github.com/TheSumitNain/school-management-system/actions/runs/48989020417): build and Chromium setup **PASS**; full Playwright **223 passed / 26 failed**. Diagnostics: [artifact 16623961140](https://github.com/TheSumitNain/school-management-system/actions/runs/48989020417/artifacts/16623961140).
- Failure list covers Platform Admin, Academic Assignments/Staff Management, staff reports/responsive, Student Management, Teacher Assignments, Timetable retry and workspace-responsive suites. No Staff Substitution-named test appears in the failures; no substitution code change is justified by this run.
- The dedicated local Windows populated responsive test remains **1/1 PASS (13.6s)** on code/test head `76b02aad`. Do not rerun unchanged.
- Full browser acceptance remains open. Production deployment-role provisioning remains **BLOCKED / NOT APPROVED**; authenticated School Admin live acceptance remains **OPEN**. PR #8 remains Draft.

This is a later documentation-head checkpoint than the `76b02aad` entry above; all earlier entries are retained as historical evidence.


## Current-head browser reconciliation — 12 Dec 2026, `bd6c3819`

- Backend PR CI [48993131150](https://github.com/TheSumitNain/school-management-system/actions/runs/48993131150) passed on exact head `bd6c3819cb8b46f4e3284e9f8f2dd99974b766c9`.
- Frontend PR CI [48993131111](https://github.com/TheSumitNain/school-management-system/actions/runs/48993131111) passed TypeScript/Vite build and Chromium installation, then completed Playwright with **237 passed / 11 failed / 1 flaky**. Artifact [16625400885](https://github.com/TheSumitNain/school-management-system/actions/runs/48993131111/artifacts/16625400885).
- All logged Staff Substitution scenarios passed, including the populated responsive/landscape spec, dated cover lifecycle, candidate/leave races, uncovered/no-candidate behavior and CSV export. The failed tests are in other feature/shared suites; the full repository browser gate remains open.
- The nine commits after `76b02aad` contain documentation and unrelated E2E fixture/selector changes; no Staff Substitution runtime source or dedicated responsive spec changed. PR #8 remains Draft.
- Production DB-role provisioning remains NOT APPROVED / BLOCKED pending deployment-owner evidence and deployment-equivalent restricted-runtime proof. Authenticated School Admin live acceptance remains OPEN. Do not move to the main Timetable page until the Staff Substitution exit gate closes.
