## 2026-12-04 — Leave Balance recorded for upcoming Phase 2

- Leave Balance is **not part of current Phase 1 completion**. It is now explicitly recorded under Phase 2 in the canonical [Staff Leave & Holidays specification](STAFF-LEAVE-HOLIDAYS-SPECIFICATION.md).
- Planned employee/leave-type/Academic-Year balance ledger with distinct Total Allotted, Used (approved), Pending and Available values.
- Planning calculation only: Available = Total Allotted − approved Used; Pending is displayed separately and is not deducted until approval by the proposed default. Final policy must be confirmed before implementation.
- Phase 2 design must settle entitlement eligibility/configuration, joining/leaving proration, accrual, half-day/weekend/holiday counting, cancellations/reversals, advance/negative balances, carry-forward caps/expiry and immutable year-transition history.
- Current Leave Applications table will display clearly labelled illustrative sample values only, as a visual reminder. They are not linked to staff, not fetched from an API and must not be treated as real balance or used for decisions.
- No schema, balance ledger, quota calculation or leave-deduction logic is introduced in this UI reminder batch.

---

## 2026-11-28 — Qualifications & Experience credential verification implementation (in progress)

- Approved workflow implemented on `work`: separate non-delegable `staff.credentials.verify` permission; V74 automatically grants it to existing and future School Admin system roles; `users.update` alone does not authorize verification.
- Backend adds qualification/certification Verify and Reject operations, school-scoped live permission checks, verifier metadata, required rejection reason, and transactional audit events.
- Editing factual qualification/certification details resets prior verification to Pending and clears reviewer metadata; unchanged values preserve the decision. Prior employment remains self-reported.
- Profile UI now exposes permission-gated Verify/Reject controls, reason entry, status, reviewer account ID and review time; History & Activity labels verification decisions. UI clarifies that no document has been uploaded or reviewed.
- No delete/archive operation was added. Document upload remains deferred and excluded from completion percentage.
- Latest code checkpoint before this documentation update: `3211eb7273db3a9d22c38c112afe6bd76df2bf48` on `work`.
- Backend Go/PostgreSQL/vet CI [46157756067](https://github.com/TheSumitNain/school-management-system/actions/runs/46157756067): **PASS**, including migrations, full Go/PostgreSQL integration tests and vet. Frontend CI [46157304037](https://github.com/TheSumitNain/school-management-system/actions/runs/46157304037): **SUCCESS**, including TypeScript, design-token check, production build and 200 Playwright tests (198 passed; 2 flaky tests passed on retry). Both new credential-verification Playwright tests passed. The remaining flaky cases are an Academic Structure timing test and a Staff Reports navigation-selector test, outside this tab's workflow. Authenticated local Windows acceptance remains pending. Do not call Qualifications & Experience complete until local role, responsive and end-to-end acceptance pass.

---

## 2026-11-28 — Account & Access responsive UX batch

- Mobile Staff Directory row actions now collapse into a permission-aware three-dot popover; desktop action icons remain unchanged. The popover uses a body portal so it is not clipped by the table's horizontal scroll container and supports outside-click, Escape and viewport-change dismissal.
- Shared sidebar now switches to a hamburger drawer at widths up to 900px, including iPad mini portrait (768px). At 901px and above, the fixed sidebar remains visible. Dashboard's independent 740px content-stacking breakpoint is unchanged.
- Account & Access Effect selector is now disabled when no individual-override delegation exists, matching the already-disabled permission picker and Save button.
- Added Playwright tests for mobile row-action visibility and permitted actions, no-delegation override control locking, and sidebar breakpoints at 768px/900px/901px.
- Code checkpoint: `613016782d95b32516511963f774fac2efcb11f8` on `work`.
- Follow-up polish in code commit `613016782d95b32516511963f774fac2efcb11f8`: explicitly hide the three-dot trigger above 520px, and extend the Playwright test to assert desktop-hidden/mobile-visible behaviour.
 Frontend CI [46146670940](https://github.com/TheSumitNain/school-management-system/actions/runs/46146670940) and Backend CI [46146671047](https://github.com/TheSumitNain/school-management-system/actions/runs/46146671047) were pending; local Windows checks remain pending.
- User previously confirmed mobile bottom-sheet and tablet centred modal behaviour. New row menu/sidebar behaviour still requires local verification.
- Account & Access is not closed; keep the page open until automated CI and authenticated local responsive checks pass. Document upload remains deferred/excluded; `main` untouched.

---

## 2026-11-28 — Teacher and Non-teaching experience gaps

- Access map now explicitly records missing Teacher self-profile, self-service leave, Homework/Notices pages and role-specific Teacher dashboard; Non-teaching staff currently have no default role or self-service workspace. See ACCESS-18/19 in [STAFF-MANAGEMENT-ACCESS-MATRIX.md](STAFF-MANAGEMENT-ACCESS-MATRIX.md).
- Directory status visibility gap ACCESS-20: Employment status is a table column; Login status is available via filter/profile overview but not a dedicated table column.
- These are recorded as product/workflow gaps for the next role experience batch, not silently resolved by broadening permissions.
- Current verification: Backend CI green; frontend build/typecheck green; Playwright acceptance suite still running; local Windows verification pending.

---

## 2026-11-28 — Staff access matrix, Teacher eligibility and workload scope

- Canonical role/page/permission/lifecycle matrix: [STAFF-MANAGEMENT-ACCESS-MATRIX.md](STAFF-MANAGEMENT-ACCESS-MATRIX.md).
- ACCESS-11 implemented on work: active Teaching profile required for Teacher role; DB and repository guards; effective permissions suppress legacy invalid assignments; staff-type conversion requires revoking Teacher role first; clear 422/409 API responses and UI guidance.
- ACCESS-12 implemented on work: timetable-only Teacher navigation is My Workload, with self-scoped title/summary/export and hidden staff filters; School Admin retains school-wide report.
- Updated PostgreSQL fixtures and added Playwright coverage. Initial Backend CI failed due old fixtures and a legacy authorization expectation; those were corrected. Latest Backend CI and Frontend CI are pending/in progress; local verification remains pending. Do not claim complete until green.
- Current code head before this docs commit: a73f16c2c750fae9d18f2601e0f6766c553f8fd1. See docs/project/STATUS.md for continuation state.

---

## 2026-11-28 — ACCESS-11 Teacher-role eligibility guard implemented

- Added V73 PostgreSQL guards so the Teacher system role is assigned only to an active Teaching employee, and a profile cannot be converted away from Teaching until the Teacher role is revoked.
- Added repository validation, a clear HTTP 422 response, effective-permission suppression for legacy inconsistent assignments, and UI filtering/message in Account & Access.
- Added a PostgreSQL integration test and Playwright test for Non-teaching staff. Existing assignments are not auto-rewritten.
- Verification: Backend CI and Frontend CI were pending at commit d38e4e23996a99ab98a86462e8cb2a8a7967bd29 when checked. Local tests not yet run. Do not call this fixed until CI + local focused tests pass.
- Full implementation details and operator workflow are in [STAFF-MANAGEMENT-ACCESS-MATRIX.md](STAFF-MANAGEMENT-ACCESS-MATRIX.md).
- Next: resolve CI, run focused tests, then continue Account & Access audit and role-specific lifecycle.

---

## 2026-11-28 — Staff Management role/page audit findings

- Source audit completed for all Staff workspace tab visibility predicates and the complete default system-role bundles.
- V4/V58/V59/V60 provision 63 School Admin permission grants in the database (base 51 + attendance 4 + leave/holiday 6 + substitution 2). Effective runtime permissions are 62 because the legacy staff.leave.manage_types grant is deliberately suppressed; the catalogue is system-maintained and read-only. These migrations backfill existing schools and provision future schools.
- Teacher system role is exactly seven keys: students.read_basic, attendance.read, attendance.mark, attendance.update_same_day, timetable.read, homework.read, notices.read. New Teaching staff receive this role transactionally; Non-teaching staff do not receive it by default; existing accounts are not backfilled.
- Role-less Non-teaching users currently receive only shared Dashboard and Settings navigation. Teacher sees Dashboard, Staff, Students, Attendance, Timetable and Settings; Staff opens at Workload Report because Teacher has timetable.read. This Teacher navigation/label needs UX review.
- Identified P0 security gap ACCESS-11: manual Teacher role assignment does not enforce active Teaching employee classification, even though onboarding defaults and teacher resource APIs rely on that classification. This is recorded as an implementation task; not yet fixed.
- Identified that staff attendance/leave/holiday/substitution permissions are non-delegable, Account & Access tab is visible to all Staff Directory readers with per-panel denial messages, and the Workload Report UI says “School-wide” even though Teacher backend scope is own workload.
- Canonical evidence and stable gap IDs are in [STAFF-MANAGEMENT-ACCESS-MATRIX.md](STAFF-MANAGEMENT-ACCESS-MATRIX.md).
- Next implementation batch: enforce Teacher-role assignment only for active Teaching profiles in UI, repository and database; add PostgreSQL + Playwright regression tests. Do not alter existing assignments automatically.
- work only; main untouched. Document upload remains deferred and excluded.

---

## 2026-11-28 — Staff Management access blueprint started

- Added [STAFF-MANAGEMENT-ACCESS-MATRIX.md](STAFF-MANAGEMENT-ACCESS-MATRIX.md) as the canonical role/page/permission/lifecycle map and cross-chat continuation record.
- Batch 1 has begun with an evidence-based audit of shared navigation, Staff workspace gates, profile Account & Access, Platform Admin permission delegation, custom role grants, individual ALLOW/DENY overrides, and employment-vs-login status.
- Confirmed control locations: Platform Admin → Delegate school permissions; School Admin → Roles & permissions for custom-role permission grants; Staff Directory → employee profile → Account & Access for individual role assignments and permission overrides; Staff Directory → Edit employee profile for employment Active/Inactive; Staff Directory account actions for login Disable/Enable.
- Important distinction: employment Inactive and login Disabled are separate states. Disabling a login revokes active sessions; enabling requires a new temporary password and forces password change at next sign-in. Reactivating employment alone does not enable a disabled login.
- The access matrix deliberately separates code-confirmed behaviour from unverified role bundles and page gates. No page is newly declared 100% complete by this audit.
- Next batch: enumerate every Staff workspace tab's exact visibility predicate, inspect seeded School Admin/Teacher roles and permissions, then reconcile UI gates with backend route/resource authorization and add authenticated role-specific tests.
- Work remains on `work`; `main` untouched. Document upload remains deferred and excluded from current completion scope.

---

## 2026-11-27 — default teaching-role onboarding implementation (verification pending)

- Teaching staff account creation now assigns the existing school-scoped Teacher system role in the same database transaction as the login and employee profile. The role assignment is recorded in the audit log with an onboarding source marker.
- Non-teaching staff receive no Teacher role or teaching permissions by default. No broad school-wide staff attendance/leave permissions were added.
- PostgreSQL integration coverage was added for the teaching default role, non-teaching exclusion, and rollback when account/profile or role-audit writes fail.
- **Verification pending:** run the focused PostgreSQL integration test and the full backend suite locally. Do not treat this change as complete until those tests pass.
- No migration is required because each school already has the protected Teacher system role. Existing accounts are not backfilled automatically; that requires a separate role/assignment audit before any bulk change.
- Competitor benchmark: see [COMPETITOR-BENCHMARK.md](COMPETITOR-BENCHMARK.md). The next usability task is a role-aware, task-first dashboard with explicit access guidance.

---

## 2026-11-27 — Staff Attendance scale verification checkpoint

- Automated Attendance technical verification now includes Daily pagination through a 1,001-employee roster, Monthly CSV export of all 1,001 employees, and real PostgreSQL pagination across 1,004 same-school staff profiles.
- Frontend CI [45947477220](https://github.com/TheSumitNain/school-management-system/actions/runs/45947477220) **PASS** with 182 Playwright tests, TypeScript, Vite build and design-token checks. Backend CI [45947590210](https://github.com/TheSumitNain/school-management-system/actions/runs/45947590210) **PASS** with the complete migration chain, Go/PostgreSQL integration tests and `go vet`.
- The 1,000-item bulk-write cap is an API safety ceiling, not a limit on the number of staff visible in Attendance. The UI bulk action remains limited to the currently visible unmarked page and requires count confirmation.
- Attendance is technically verified for this automated batch, but is **not declared 100% complete** until local authenticated School Admin acceptance of daily marking, correction permissions, approved-leave/holiday context, monthly summary/export and mobile/landscape behavior.
- Continue one page at a time: finish Attendance acceptance before moving to the next Staff Management page. Document upload remains deferred and is excluded from current completion scope. `main` remains untouched.

---

## 2026-11-26 — paginated staff reads bounded and snapshot-consistent

- Staff Directory, Attendance Daily/Monthly, Qualifications/Experience reports, Leave Requests and Substitutions now keep authorization and their count/page reads in a single read-only repeatable-read transaction for pool-backed requests. Existing caller-owned transactions retain their isolation level.
- Leave and Substitution page repositories authorize the active actor/school before validating date filters, then read count and rows from the same snapshot. This preserves fail-closed authorization ordering.
- Attendance limit is bounded to 1–100 (default 50) and offset to 0–1,000,000 at the handler/service/repository boundaries; Daily search and status filters are applied server-side before pagination.
- Backend CI [45827227688](https://github.com/TheSumitNain/school-management-system/actions/runs/45827227688) **PASS** on `ec0825d386889bbc84bd4a243f0d58fe2ced6881`: all migrations, Go/PostgreSQL integration tests and `go vet`. Frontend CI [45825300711](https://github.com/TheSumitNain/school-management-system/actions/runs/45825300711) **PASS** on the preceding frontend checkpoint with 154 Playwright tests.
- No schema migration or persistent school-data change. Changes remain on `work`; `main` remains untouched.

---

## 2026-11-26 — Staff directory and attendance read snapshots hardened

- Staff Directory page counts and page rows now run in one read-only repeatable-read transaction for pool-backed requests. The directory summary's authorization and aggregate query also share one snapshot. Caller-owned transactions retain their existing isolation.
- Staff Attendance Daily and Monthly totals and rows now use the same read-only repeatable-read pattern for pool-backed requests, preventing page totals from drifting away from returned rows while attendance is being marked or corrected.
- Backend CI [45826370084](https://github.com/TheSumitNain/school-management-system/actions/runs/45826370084) **PASS** on `34d626dc613cfe1d0d94332c7fedd9a842fdabc5`: full migrations, Go/PostgreSQL integration tests and `go vet`.
- Frontend CI [45825300711](https://github.com/TheSumitNain/school-management-system/actions/runs/45825300711) **PASS** on the preceding frontend checkpoint: TypeScript, Vite production build and 154 Playwright tests.
- No schema migration or persistent school-data change. Changes remain on `work`; `main` remains untouched.

---

## 2026-11-26 — Staff Attendance global filters and consistent pagination verified

- Daily Attendance now applies employee search (name, employee code, designation) and status filters on the server before pagination. Supported status filters are all, unmarked, present, absent, late and half-day; search is trimmed and bounded to 100 Unicode code points.
- Daily count and page rows are read in one read-only repeatable-read transaction for pool-backed requests, so the filtered total cannot disagree with the returned page because an attendance mark changed between separate queries. Caller-owned transactions retain their existing isolation.
- Daily and Monthly pagination remain bounded (default 50, maximum 100). Bulk marking is still limited to visible, unmarked employees on the current page and remains atomic.
- PostgreSQL integration and service/handler tests cover search/status filtering, filter validation and exact filtered totals. Playwright now verifies that searching for a staff member beyond the first 50-row page returns that employee, and that status filters update the filtered total before pagination.
- Backend CI [45825300901](https://github.com/TheSumitNain/school-management-system/actions/runs/45825300901) **PASS** on `c78032b27df34672e7e7cc0d258cc8ce90b78917`: full migrations, Go/PostgreSQL integration tests and `go vet`. Frontend CI [45825300711](https://github.com/TheSumitNain/school-management-system/actions/runs/45825300711) **PASS** on the same checkpoint: TypeScript, Vite production build and **154 Playwright tests passed**.
- No schema migration or persistent school-data change. Changes remain on `work`; `main` remains untouched.

---

## 2026-11-26 — Staff qualification and experience report consistency hardened

- Qualifications/Certifications and Experience report endpoints now validate supported filter enums, enforce page sizes from 1–200, and cap offsets at 1,000,000 in both handler and repository layers. Backend CI [45824021653](https://github.com/TheSumitNain/school-management-system/actions/runs/45824021653) **PASS** on `e1032f027b5b1e14a000bbe337c760ea6fe60c51`, including full migrations, Go/PostgreSQL integration and `go vet`.

- School-wide Qualifications/Certifications and Experience report reads now execute aggregate count and paginated row queries in one read-only repeatable-read transaction for pool-backed requests. This prevents concurrent record changes from making a response's total/count summary disagree with its returned rows.
- Existing caller-owned transactions are respected; the repository uses a nested transaction/savepoint and does not attempt to change the caller's isolation level.
- Backend CI [45821044755](https://github.com/TheSumitNain/school-management-system/actions/runs/45821044755) **PASS** on `dfd88270723ab8e4ab069380c7c66d6a12b97d37`: full migrations, Go tests including PostgreSQL integration, and `go vet`.
- A dedicated PostgreSQL integration test exercises both report endpoints through the production pool-backed transaction path, including permission resolution and count/page queries under read-only repeatable-read isolation. Backend CI [45823465290](https://github.com/TheSumitNain/school-management-system/actions/runs/45823465290) **PASS** on `e9a4e4d1963053d8d4d9a0718f2037d933fb5f14`.
- Frontend CI [45818884034](https://github.com/TheSumitNain/school-management-system/actions/runs/45818884034) **PASS** on `a105ebd50c6e32c2160750c39743059c02786d7d`: TypeScript, Vite production build and 153 Playwright tests, including staff qualification/experience report and complete-export coverage.
- No schema migration or persistent school data change. Changes remain on `work`; `main` remains untouched.

---

## 2026-11-26 — Staff Attendance pagination, page recovery and complete exports verified

- Staff Attendance Daily and Monthly APIs use bounded `limit`/`offset` pagination (default 50, maximum 50) with exact school-scoped totals. Daily reads apply the date-aware employment roster; monthly reads retain employees whose employment overlaps the selected month and aggregate only in-period attendance.
- The workspace provides Previous/Next navigation for both registers. Search, status filters and displayed attendance totals are scoped to the loaded daily page. Bulk actions are limited to the currently displayed page (at most 50 staff) and submit only unmarked rows; already-marked rows are skipped and never overwritten. Backend bulk endpoints reject requests above 50 and use conflict-safe inserts so concurrent duplicate submissions do not replace existing attendance.
- If roster changes make the selected page invalid, the workspace returns to the last valid page and invalidates cached attendance pages so an old cached total cannot remain visible after the reset.
- Monthly CSV export fetches every attendance page, validates offsets, totals, row counts and unique staff identities, and refuses to download a partial report if pagination cannot be verified. Free-text attendance remarks and leave reasons remain excluded. The Staff Operational Reports attendance view also loads all monthly pages.
- PostgreSQL integration tests verify daily/monthly page ordering, distinct rows across pages and exact totals; service/handler tests cover bounds and invalid query parameters. Playwright covers multi-page rosters, complete CSV export through the final staff record, and recovery when the roster shrinks while page 2 is open.
- Backend CI [45818884079](https://github.com/TheSumitNain/school-management-system/actions/runs/45818884079) **PASS** on `a105ebd50c6e32c2160750c39743059c02786d7d`: full migration chain, Go/PostgreSQL integration suite and `go vet`. Frontend CI [45818884034](https://github.com/TheSumitNain/school-management-system/actions/runs/45818884034) **PASS** on the same commit: TypeScript, Vite production build and **153 Playwright tests passed**.
- No schema migration or persistent school data change. Changes remain on `work`; `main` remains untouched.

---


## 2026-11-26 — Staff Type enforced across teacher assignment, reads and substitution

- Teacher subject and class-in-charge assignment writes require a same-school profile explicitly classified as Teaching with active employment, alongside the existing active principal, Teacher role, School Admin permission and tenant checks. The eligible-teacher API excludes Unclassified, Non-teaching, inactive-employment and inactive-login accounts.
- V65 adds database guards for both assignment tables and prevents changing a Teaching employee to Non-teaching or Inactive while active subject/class-in-charge assignments remain. Row locking serializes concurrent assignment creation against profile changes.
- Teacher-only timetable and workload reads now require an active Teaching profile. Attendance section access, student enrollment history and paginated enrollment directory also enforce active Teaching eligibility; legacy assignments do not preserve teacher-only access after a profile becomes Unclassified or inactive.
- V66 adds a database guard requiring both original and substitute employees to have active Teaching profiles before creating or changing dated substitution coverage.
- PostgreSQL integration coverage verifies rejection of Non-teaching, Unclassified and inactive assignment targets; legacy teacher-only read denial across timetable, workload, attendance and enrollment history/directory; and substitution rejection when either participant is Non-teaching. Existing School Admin permissions remain intact.
- Backend CI [45797481249](https://github.com/TheSumitNain/school-management-system/actions/runs/45797481249) **PASS** on commit `4a10038`, including the full migration chain, Go/PostgreSQL integration suite and `go vet`.
- No persistent database migration has been applied. V66 is included in the repository migration chain only; `main` remains untouched.

---

## 2026-11-26 — Staff Type classification and directory filter implemented; role-assignment gap remains

- Add Staff and Edit Staff require an explicit Teaching / Non-teaching classification in Step 1. The value is persisted in `staff_profiles.staff_type`, included in audit metadata, and shown in the directory, profile and CSV export.
- The server-paginated Staff Directory now filters by Teaching, Non-teaching and Unclassified. The filter is included in CSV export requests, combined with the existing employment/login/profile filters, and validated server-side. Legacy rows with no profile or a NULL/empty type remain discoverable under Unclassified.
- Existing staff profiles remain unclassified (`NULL`) until a School Admin explicitly chooses a type; no historical type is inferred.
- The wizard still creates a login for every employee and does not assign a role. The target Step 3 says login is conditional and a role is required when login is enabled, with Teacher as the default for teaching staff. Profile-only onboarding remains blocked by the identity-schema approval gate.
- Keep role assignment separate until the role-mapping, authorization and atomicity contract is approved. Do not create implicit role grants or change the current permission/delegation rules. Teaching classification alone does not grant Teacher access.
- The current role-assignment workflow is not claimed to be broken; this is a remaining Add Staff onboarding gap.

---

## 2026-11-26 — Staff modal keyboard focus containment verified

- Corrected the shared modal focus trap to ignore non-rendered, hidden, `aria-hidden` and `inert` controls. Tab and Shift+Tab now wrap correctly when focus begins on the dialog container as well as at the first/last visible control.
- Added a Playwright regression for the Add Staff wizard: initial dialog focus, Shift+Tab/Tab wrapping, Escape close, and focus restoration to the Add Staff trigger. The test fixture explicitly grants `users.create`.
- Frontend CI [45774923847](https://github.com/TheSumitNain/school-management-system/actions/runs/45774923847) **PASS**: TypeScript, Vite production build and **152 Playwright tests passed**. Backend CI [45774923832](https://github.com/TheSumitNain/school-management-system/actions/runs/45774923832) **PASS**: complete migration chain, Go/PostgreSQL integration suite and `go vet`.
- No new schema migration or persistent school-data change. Automated verification is green for this checkpoint; authenticated School Admin browser sign-off remains outstanding. `main` remains untouched.

---

## 2026-11-26 — Staff substitution history page recovery and full CI verification

- Added a page-clamp safeguard to Substitution History: if concurrent changes or refreshed server data reduce the filtered total below the currently selected page, the workspace returns to the last valid page instead of leaving an empty out-of-range view.
- Added a Playwright regression that opens page 2 of a 51-row history, simulates the server total shrinking to 50, refreshes and verifies the view returns to page 1 with correct navigation state.
- Frontend CI [45753794052](https://github.com/TheSumitNain/school-management-system/actions/runs/45753794052) **PASS** on `d7fabf411e7a18cba4cf16902c668b27b41fd585`: TypeScript, Vite production build and **144 Playwright tests passed**. Backend CI [45753794146](https://github.com/TheSumitNain/school-management-system/actions/runs/45753794146) **PASS** on the same checkpoint: full migrations, Go/PostgreSQL integration suite and `go vet`.
- No schema migration or persistent school data change. Manual authenticated School Admin browser sign-off and previously documented approval gates remain outstanding; `main` remains untouched.

---

## 2026-11-26 — Staff Leave/Substitution pagination and complete report export verified

- Staff Leave Requests and Substitution History now use bounded server-side pages (default 50, maximum 100), exact filtered totals, stable ordering, and Previous/Next navigation. Query keys include pagination state and filters reset to page one.
- Staff Leave report CSV export fetches every matching page in bounded batches and fails visibly if pagination metadata is invalid or the server stops returning rows before the reported total. The export continues to use the privacy allowlist and does not expose free-text leave reasons.
- Empty leave/substitution API responses preserve arrays and include pagination metadata. The earlier 1,000-row SQL caps were also removed from Leave Requests, Substitution History and the school-scoped Holiday Calendar.
- Added backend handler coverage, frontend pagination/export acceptance, and fixture/response-contract checks. Latest Frontend CI [45737923385](https://github.com/TheSumitNain/school-management-system/actions/runs/45737923385) **PASS** on `b164d1b9ffe838e25df9034b39b27340847b522e`, including TypeScript, production build and **132 Playwright tests**. Latest Backend CI [45737923468](https://github.com/TheSumitNain/school-management-system/actions/runs/45737923468) **PASS** on the same commit, including migrations, Go tests, PostgreSQL integration and `go vet`.
- This closes the previously open Leave/Substitution bounded-pagination and complete Leave CSV-export items for the implemented workflows. It does not claim manual sign-off on a live authenticated school account or approval-gated product decisions.
- No schema migration or persistent school data change in this batch. Changes remain on `work`; `main` remains untouched.

---



## 2026-11-25 — Staff Directory aggregate summary and lazy full-list loading

- The overview now loads aggregate counts from `GET /school/staff/summary`; it no longer downloads all staff records. The Dashboard staff metric uses the same summary endpoint instead of the unbounded list API.
- The Directory uses bounded PostgreSQL pagination, search and server-side filters without requesting the legacy full staff list. Full-list retrieval is lazy-loaded only by Reports, Leave, Substitutions and ID Cards where existing workflows still need full row-level data.
- Staff mutations invalidate the aggregate summary query. Backend authorization and integration tests cover summary count consistency, School Admin/live `users.read` access and school scoping; Playwright verifies Dashboard, overview and Directory avoid unbounded list requests.
- Backend CI [45644907855](https://github.com/TheSumitNain/school-management-system/actions/runs/45644907855) **PASS** and Frontend CI [45644907743](https://github.com/TheSumitNain/school-management-system/actions/runs/45644907743) **PASS** on `5c3584666626115c76983cf933e52c9936edfb34`; all **130 Playwright tests** passed.
- No schema migration or persistent database change. This improves the large-school directory path without changing the legacy report/ID-card data contracts.

---

## 2026-11-25 — Staff Directory server-side pagination

- The directory now requests bounded PostgreSQL pages (default 50, maximum 100) instead of downloading every staff row for directory search and filtering. Search is case-insensitive across username, employee name, employee code, designation and mobile; employment, account and profile-completeness filters are applied server-side. Stable ordering uses normalized employee name/username plus ID.
- The UI provides Previous/Next navigation, accurate total counts, resets pagination when filters change, and exports all matching rows by fetching every filtered page. Existing unfiltered staff data remains available to overview/report/ID-card consumers.
- Added service/handler/PostgreSQL integration tests and a browser test for server-side filtering, page totals and navigation. Backend CI [45641156564](https://github.com/TheSumitNain/school-management-system/actions/runs/45641156564) **PASS** and Frontend CI [45641156148](https://github.com/TheSumitNain/school-management-system/actions/runs/45641156148) **PASS** on `d896f8b28b2de81c94ff4d243f91c045093b6a00`; the frontend suite passed **130 Playwright tests**.
- No schema migration or persistent database change. This closes the Staff Directory server-pagination requirement in Phase 1; profile-only onboarding and Bulk Import remain separately blocked on the unapproved identity-schema migration.

---

## 2026-11-25 — Staff attendance audit-history refresh verified

- Attendance mark, bulk-mark and update mutations invalidate staff audit-history queries as well as attendance queries. The History & Activity query's 30-second freshness window does not prevent explicit invalidation from refreshing the history.
- Existing Playwright coverage verifies the end-to-end path: open a staff member's audit history, perform individual and bulk attendance writes, reopen the profile, and confirm another audit-history read occurs.
- Frontend CI [45623944157](https://github.com/TheSumitNain/school-management-system/actions/runs/45623944157) **PASS** and Backend CI [45623944253](https://github.com/TheSumitNain/school-management-system/actions/runs/45623944253) **PASS** on `248287a36ea205aa4ef2bb1ed7205984b9e632e3`; full browser acceptance and backend migration/integration/vet checks passed.
- No schema migration, persistent database or application data changed. Manual authenticated-school sign-off and existing identity-schema, leave-policy and payroll approval gates remain separate; private document/photo storage remains deferred.

## 2026-11-25 — Staff ID card and audit-history privacy review

- ID card eligibility is restricted to active, complete staff profiles with employee code, full name and designation. Disabled login does not incorrectly exclude an active employee. The printable card allowlist excludes mobile/email, username, login status, passwords and permissions; optional validity date rejects past dates.
- Staff History & Activity requires `school.audit.read` in both UI and backend. Unauthorized viewers do not trigger an audit fetch; repository authorization rechecks live permission and same-school actor/target membership. Events are scoped by authenticated school and staff principal, metadata is excluded from API JSON, results are capped at 100, newest-first and paginated.
- Existing Playwright and PostgreSQL tests cover permission denial, event rendering, employee switching, pagination, profile reopen refresh, cross-school denial and metadata privacy.
- No new production defect found. Backend [45602855583](https://github.com/TheSumitNain/school-management-system/actions/runs/45602855583) and Frontend [45602855658](https://github.com/TheSumitNain/school-management-system/actions/runs/45602855658) **PASS** on `bb7e0af18c3eb2af3e0bb4129c1408f0a41f12f5`; this checkpoint changes documentation only.
- No production behavior, schema, persistent database or application data changed. Existing identity-schema, leave-policy and payroll approval gates remain unchanged; private document/photo storage remains deferred and excluded from completion estimates.

## 2026-11-25 — Staff report CSV formula-injection regression verification

- Added browser regression coverage for tab-prefixed user-controlled report values in CSV exports, ensuring spreadsheet formula-like input is escaped as text.
- Backend CI [45602855583](https://github.com/TheSumitNain/school-management-system/actions/runs/45602855583) **PASS** and Frontend CI [45602855658](https://github.com/TheSumitNain/school-management-system/actions/runs/45602855658) **PASS** on `bb7e0af18c3eb2af3e0bb4129c1408f0a41f12f5`; complete ephemeral PostgreSQL migration/integration suite, Go tests, `go vet`, frontend production build and Playwright suite all passed.
- Report audit reconfirmed tenant-scoped queries, bounded filters/pagination, active-only qualification/certification reporting, intentional retention of former employees in experience history, and privacy exclusions for credential references, verifier notes and free-text descriptions.
- Verification/test-only checkpoint; no production behavior, schema, persistent database or application data changed. Existing identity-schema, leave-policy and payroll approval gates remain unchanged; private document/photo storage remains deferred and excluded from completion estimates.


## 2026-11-25 — Staff Leave decision/cancellation concurrency regression

- Added PostgreSQL coverage for concurrent approval and cancellation of the same pending leave request. The test requires one winner, one not-found loser, final status matching the winner, and exactly one corresponding audit event.
- Backend CI [45600058755](https://github.com/TheSumitNain/school-management-system/actions/runs/45600058755) **PASS** on `decc195c592003394d0b01e72f9498c9162b3c0e`: full ephemeral migration chain, complete Go/PostgreSQL integration suite, and `go vet`.
- Leave and holiday workflow audit found no new production defect. Leave entitlement policy (quotas, accrual, carry-forward/balances) remains an explicit school-approval gate; `requires_approval=false` remains pending by design until automatic approval behavior is explicitly authorized. No balances or payroll effects are claimed.
- Test-only change; no production code, schema, persistent database or application data changed.


## 2026-11-25 — Staff Attendance bulk API and transaction verification

- Backend CI [45598938508](https://github.com/TheSumitNain/school-management-system/actions/runs/45598938508) **PASS**: bulk attendance HTTP handler contract tests cover authenticated school context, payload forwarding, invalid date rejection, and missing authentication.
- Backend CI [45599478011](https://github.com/TheSumitNain/school-management-system/actions/runs/45599478011) **PASS** on `41851e988b17bd90a32c9cf623913aa61556ae28`: full migration chain, Go unit/integration suite including PostgreSQL, and `go vet`.
- Bulk attendance service coverage now checks invalid actor/school, invalid status/remarks, empty/duplicate/non-positive IDs, and the 1,000-target batch boundary.
- PostgreSQL integration coverage verifies concurrent bulk marking serializes through the unique school/staff/date constraint: one complete transaction wins, one conflicts, and only the winning records/audit events persist.
- Automated backend verification is green. Existing frontend CI remains applicable because no frontend source or browser test files changed. Manual authenticated-school browser sign-off, approved leave-entitlement policy, identity-schema approval, and persistent-database migration remain separate gates. No production behavior/schema/data changed.

## 2026-11-25 — Latest Staff Management verification on b8e46ac

- Backend CI [45593176075](https://github.com/TheSumitNain/school-management-system/actions/runs/45593176075) **PASS**: complete Go tests, PostgreSQL integration suite and `go vet`.
- Frontend CI [45593176068](https://github.com/TheSumitNain/school-management-system/actions/runs/45593176068) **PASS**: TypeScript, Vite production build and full Playwright browser acceptance suite.
- Rechecked staff profile/query lifecycle: employee-specific qualification, certification, experience and audit queries are keyed by principal ID and removed when the profile closes; authentication/session changes clear the shared React Query cache, preventing previous-school records from remaining available after sign-out/account changes.
- Closed the older substitution test-gap note below: current `staff_substitution_v60_workflow_integration_test.go` contains forced audit-failure rollback checks for both assignment and cancellation, and `staff_substitution_v61_concurrency_integration_test.go` verifies concurrent substitute-slot serialization. These are included in the passing backend suite above.
- No new production defect found in this review. No document upload work was started; private storage and staff-scoped secure download remain approval-gated. This verification does not claim manual authenticated-school browser sign-off or persistent-database migration.

## 2026-11-25 — Staff Management consolidated automated-acceptance audit

- Re-audited the Staff Management browser suite across `staff-management.spec.ts`, `staff-reports.spec.ts`, `staff-monthly-report.spec.ts` and `staff-responsive.spec.ts`. Coverage includes directory/profile onboarding and account controls, qualification/experience records and reports, academic assignments, history pagination, attendance, leave/holidays, substitutions, workload, CSV privacy, ID cards, permission-limited views and responsive layouts.
- Frontend CI [45546968103](https://github.com/TheSumitNain/school-management-system/actions/runs/45546968103) **PASS** on `129a6e1e3383a783529940e5e99892d992169737` (TypeScript, Vite production build and full Playwright suite). A GitHub compare against current `work` HEAD confirms the 13 commits since that frontend checkpoint changed only backend report tests and documentation; no frontend source, E2E spec, package manifest or lockfile changed. Therefore that successful browser run remains applicable to the current frontend tree.
- Latest Backend CI [45550085168](https://github.com/TheSumitNain/school-management-system/actions/runs/45550085168) **PASS** on `f9291fe9e721188907d136f49cb1363a35b93922`, including ephemeral PostgreSQL migrations/integration tests and `go vet`.
- Automated acceptance is verified for the current code tree; this is not a claim of manual authenticated-school browser sign-off. Remaining explicit gates: school-approved leave quota/accrual/carry-forward policy; identity-schema approval for profile-only onboarding and Bulk Import; external private-storage selection/approval for document/photo upload; separate approval for payroll and sensitive personal fields. These are not counted as defects and were not implemented. Persistent databases were not migrated.

## 2026-11-25 — Staff report API filter-forwarding and qualification pagination verification

- Backend CI [45550085168](https://github.com/TheSumitNain/school-management-system/actions/runs/45550085168) **PASS** on `f9291fe9e721188907d136f49cb1363a35b93922`: all migrations applied to ephemeral PostgreSQL, the complete Go test suite including PostgreSQL integration passed, and `go vet` passed.
- Added qualification-report PostgreSQL assertions for both first and second page boundaries, total-count consistency and stable record ordering.
- Added handler tests proving valid qualification/certification and experience report filters plus limit/offset values reach the service unchanged. Existing malformed query tests continue to require HTTP 400.
- Regression coverage only; no production behavior, schema, persistent database or application data changed. Approval-gated work and document/photo-storage deferral remain unchanged.

## 2026-11-25 — Staff report pagination verification update

Backend CI [45547729975](https://github.com/TheSumitNain/school-management-system/actions/runs/45547729975) **PASS** on `64ee5559d50eb7ac58582ba3fd0c62fcf684506a`, including the full Go/PostgreSQL integration suite and `go vet`. New coverage verifies multi-page Experience History repository results/counts/filtering and HTTP 400 handling for malformed pagination/filter query parameters. Combined with Frontend CI [45546968103](https://github.com/TheSumitNain/school-management-system/actions/runs/45546968103), report pagination is verified across database, handler and browser layers. Regression tests only; no production schema or data changes. Approval-gated work and document/photo-storage deferral remain unchanged.

## 2026-11-25 verification — substitution concurrency and audit rollback

- The V60 database-guard fixture now uses a username within the enforced 3–32 lowercase ASCII character limit. This is test-fixture-only; no production behavior or schema changed.
- Backend CI [45546585508](https://github.com/TheSumitNain/school-management-system/actions/runs/45546585508) **PASS** on `c516b63716bbba555d6abdbb78328476b149791f`: ephemeral PostgreSQL migrations, full Go/PostgreSQL integration suite and `go vet` all passed.
- The successful run verifies the new V61 repository-level concurrent assignment race and transactional audit-failure rollback regressions alongside the V60 database guards. No persistent database or application data changed; existing leave-policy/identity-schema approval gates and document/photo storage deferral remain unchanged.

## 2026-11-25 — Staff Leave and Substitution consistency audit

- Re-verified Staff Leave repository workflows and PostgreSQL integration coverage: school-scoped authorization, active staff/leave-type eligibility, concurrent overlap serialization per school/staff, pending/approved overlap rejection, row-locked decisions, self-approval prevention, rejection-reason validation, and transactional audit rollback for decisions/cancellations.
- Re-verified School Holiday writes use school-scoped transactions and audit events; integration coverage checks duplicate/conflicting dates and rollback on audit failure. Holiday overlays remain informational for attendance; no attendance status is automatically mutated.
- Re-verified Staff Substitution validation and database guards: same-school timetable/period scope, matching original teacher and weekday, active original/substitute staff, enabled substitute login, matching active class/subject assignment, optional approved full-day leave reference for the original teacher/date, duplicate active cover constraints, teacher-period conflicts, and timetable write serialization. Current/future active covers block relevant timetable, assignment and staff/login lifecycle changes; cancellation retains immutable history and releases the recurring slot.
- Substitution repository create/cancel writes and their audit events share a transaction. Follow-up test gap retained: the inspected substitution integration suite does not contain a dedicated forced-audit-failure rollback scenario or a true concurrent repository-level assignment race test. Existing unique constraints, database triggers, V61 lock-order coverage and database-guard integration tests are present; this follow-up is not being represented as a known production defect.
- No application code, schema migration, production data, leave-policy entitlement rules, or attendance auto-marking behavior changed. No approval-gated policy was introduced.

## 2026-11-25 — School-wide staff report browser acceptance audit

- Re-inspected the complete Staff Management Playwright spec and confirmed dedicated scenarios exist for Qualifications & Certifications and Staff Experience History. The scenarios exercise the respective aggregate report endpoints, type/status filters, visible result rows and CSV export privacy allowlists.
- The qualification CSV regression asserts credential references and verification notes are absent; the experience CSV regression asserts free-text descriptions are absent. The complete frontend Playwright suite passed in CI [45543354522](https://github.com/TheSumitNain/school-management-system/actions/runs/45543354522) on `4eb297516f652de07d4900455fcab4a119b0da57`. Backend CI [45543354503](https://github.com/TheSumitNain/school-management-system/actions/runs/45543354503) also passed on the same code checkpoint.
- This closes the previously documented gap about not locating dedicated report-screen Playwright scenarios. It does not claim separate browser coverage for every pagination interaction. No schema migration, persistent database or application data changed.

## 2026-11-25 — Staff profile Unicode validation acceptance

- Staff profile form limits for full name (160), designation (100) and email (254) now enforce the same Unicode-code-point limits as backend validation. Employee code (32) and mobile number constraints were already aligned.
- Playwright regression coverage includes supplementary Unicode input. Frontend CI [45543354522](https://github.com/TheSumitNain/school-management-system/actions/runs/45543354522) **PASS** and Backend CI [45543354503](https://github.com/TheSumitNain/school-management-system/actions/runs/45543354503) **PASS** on `4eb297516f652de07d4900455fcab4a119b0da57`.
- No schema migration, persistent database or application data changed. This acceptance does not remove the existing approval gates for identity/profile schema, Bulk Import, leave policy, sensitive personal fields or external private document/photo storage.

# Staff Management — Product and Implementation Roadmap

**Status:** The implemented School Admin Staff Management workflows are automated-test and browser-verified. Phase 1 remains partially met because profile-only onboarding is blocked on identity-schema approval; Phase 4 remains partial pending school leave-policy approval; Phase 6 remains partial because Bulk Import shares the identity-schema gate. Payroll and document storage remain separately deferred.  
**Scope:** Phase 1 School Admin web workspace, with Teacher self-service as a separate future experience.  
**Last updated:** 2026-11-26

**Latest verification checkpoints (2026-11-26):** Backend CI [45744694365](https://github.com/TheSumitNain/school-management-system/actions/runs/45744694365) **PASS** and Frontend CI [45744694369](https://github.com/TheSumitNain/school-management-system/actions/runs/45744694369) **PASS** on `185f3e3a2e97f8801a4f7cfc313c293cd235743c`. Backend verification includes the full migration chain, Go/PostgreSQL integration suite and `go vet`; the attendance tests cover single-write audit rollback, update rollback preserving original values, daily/monthly read permission enforcement, cross-school denial and inactive-employee history retention. Frontend verification includes TypeScript, Vite production build and **134 Playwright tests passed**. New browser regressions prove users with only `staff.attendance.read` or only `staff.substitutions.read` can open their permitted workspace without triggering staff-directory/profile API reads. Leave/Substitution pagination has direct PostgreSQL coverage for multi-page ordering, filtered totals, date overlap and cross-school denial. Leave Requests and Substitution History use bounded server-side pagination (default 50, maximum 100), exact filtered totals and page navigation; the Leave report CSV fetches every matching page and retains its privacy allowlist. Automated acceptance is verified; manual authenticated-school browser sign-off remains distinct. Phase 4 and Phase 6 remain partial for their separately documented policy/schema approval gates.

This document defines what Staff Management will build, in what order, the screens/tabs and forms users will see, each field's required/optional status, the key workflows, security boundaries and acceptance criteria. It is a roadmap, not evidence that a feature is implemented. Check [Project Status](../project/STATUS.md) before each phase and verify existing code before changing it.

## 1. Product decisions and goals

**Schema implementation gate:** The current principal-keyed staff profile cannot support the approved profile-without-login workflow. The architecture proposal and dependent-table migration sequence are documented in [Staff Identity and Profile Schema Design](../backend/STAFF-IDENTITY-SCHEMA-DESIGN.md). This is not an approved migration: profile-only onboarding and Bulk Import remain blocked until the explicit decisions in that design are reviewed and approved. No database has been changed.


Build one school-scoped **Staff Management** module for both teaching and non-teaching employees. The first implementation and acceptance focus on teacher workflows, while the underlying profile model must support non-teaching employees without a redesign.

The module must let a School Admin maintain employee records; manage personal, employment, qualification and document information; assign teachers to academic years, classes, sections and subjects; manage login accounts and access separately from employment; preserve lifecycle history; and progressively manage attendance, leave, workload, reports, ID cards and payroll.

The Teacher's daily-work experience (own timetable, assigned classes, attendance, homework, marks, notices and leave) is a **separate Teacher Dashboard**, not another tab inside School Admin Staff Management.

### Explicit decisions

1. Teaching and non-teaching employees use the same staff foundation and directory, distinguished by Staff Type.
2. A staff profile does not require a login account. Login identity and effective access are managed separately. A teacher who needs system access receives an account through the guided workflow.
3. Staff accounts are school-specific. The same person working at two schools has separate school accounts and records. Staff usernames remain globally unique and case-insensitive under the existing RBAC contract.
4. Employment status and login-account status are separate. An inactive employee cannot sign in. Reactivating employment must not silently re-enable a disabled account.
5. Deactivate/relieve/archive instead of hard-deleting records that have history or dependencies. Preserve attendance, leave, assignments, timetable, payroll and audit history.
6. Reuse Academic Structure's academic years, classes, sections and subject catalogue. Do not create duplicate master-data screens or models.
7. No paid SMS/OTP dependency. Parent OTP and parent-facing workflows remain deferred under the project-wide Phase 1 boundary.
8. Staff document upload/download and profile photograph upload are explicitly deferred until the project is ready to go live and an external private-storage provider and access model are selected and approved. Until then, the Documents profile tab is an explanatory disabled state; do not build upload APIs, local-disk storage, file metadata writes, expiry reminders or mock uploads.
9. DOB, gender, home addresses and emergency contacts require a separate field-level access, minimization, retention and legal/privacy review before collection or storage. Do not expose these fields through directory/list/report/ID-card APIs.
10. This roadmap does not authorize speculative database migrations. Confirm the existing schema/API and define each required additive migration before implementation.

## 2. Navigation and tab plan

### 2.1 School Admin Staff Management — 9 permission-gated workspaces

| # | Workspace | Phase | Purpose |
|---:|---|---|---|
| 1 | Overview | P0 | Staff summary, setup gaps and quick actions |
| 2 | Staff Directory | P0 | Search, filter, create and manage employee profiles |
| 3 | Academic Assignments | P0 | Class-in-charge and subject/class/section assignments |
| 4 | Attendance | P1 | Daily staff attendance and monthly register |
| 5 | Leave & Holidays | P1 | Leave requests, approvals and school holiday calendar; balances remain deferred |
| 6 | Substitutions | P1 | Dated teacher cover, timetable validation and cancellation history |
| 7 | Workload Report | P1 | School-wide scheduled teacher periods and workload summary |
| 8 | Reports | P1, expanded P2 | Employment, attendance, leave, assignments, qualifications, certifications and experience |
| 9 | ID Cards | P2 | Permission-gated selection, preview and print of approved staff identity fields |

**Account & Access is not a separate top-level tab.** It belongs to the selected employee's profile because it is specific to that employee. This avoids splitting one employee workflow across distant pages.

Tab visibility and actions are permission-aware. A hidden tab is not authorization: every API operation must enforce live permissions and school/resource scope on the server.

### 2.2 Staff profile — 9 tabs

Selecting a staff row opens a full profile page (preferred for deep profiles and direct links; a responsive drawer may be used for a compact quick view). The profile has **9 tabs**; Workload & Timetable is shown only when the viewer has `timetable.read`:

| # | Profile tab | Phase | Contents |
|---:|---|---|---|
| 1 | Overview | P0 | Identity summary, employment/account status, current assignments and recent activity |
| 2 | Personal Details | P0 / gated fields | Supported name and contact fields; sensitive personal fields stay unavailable until schema, access and privacy approval |
| 3 | Employment | P0 | Employee code, staff type, department, designation, employment type, dates and status |
| 4 | Qualifications & Experience | P0 | Education, specialization, certifications, experience and previous employment |
| 5 | Documents | Deferred | Explanatory disabled state only; upload/download waits until go-live storage approval |
| 6 | Academic Assignments | P0 | Class-in-charge and subject teaching assignments with history |
| 7 | Workload & Timetable | P1 | Current-year teacher-specific scheduled periods and timetable rows; unscheduled slots are not confirmed availability |
| 8 | Account & Access | P0 | Login lifecycle, roles, delegated permissions and password reset |
| 9 | History & Activity | P0 | Employment, assignment and relevant audit/activity events |

Tabs with no records must show an explanatory empty state and an action when the viewer has permission. Sensitive fields/documents must be field-authorized; directory access does not imply access to every profile field. DOB, gender, addresses and emergency contacts are deferred pending dedicated schema, field-level permission, retention and privacy approval. Do not collect them through placeholder/local-only forms.

## 3. Forms and field specifications

**Field notation:** **Required** means required for the described operation; **Optional** may be left blank. Conditional fields are required only when their condition applies. Required/Optional status must be visible beside the label. Backend validation is authoritative.

### 3.1 Form A — Add Staff (guided 4-step form, P0)

Open from Overview → Add Staff or Staff Directory → Add Staff. Use the shared accessible modal/wizard for the short creation flow; if it grows beyond a comfortable modal size, use a dedicated full-page wizard without changing the four-step sequence. Keep the directory in place when using a modal.

#### Step 1 — Staff Type & Identity

| Field | Required? | Rules / behavior |
|---|---|---|
| Staff Type (Teaching / Non-teaching) | Required | Default Teaching only from a teacher-specific action; otherwise make choice explicit |
| Full Name | Required | Trim whitespace; reasonable length and human-name validation |
| Employee Code | Required | Unique within the school; normalize before duplicate check |
| Mobile Number | Required | Valid Indian mobile format for current India-focused release |
| Email | Optional | Valid format; normalize case; apply uniqueness only if data contract requires it |
| Photograph | Deferred | Profile-photo upload is deferred with document storage; do not accept or persist a local/mock upload |

#### Step 2 — Employment Details

| Field | Required? | Rules / behavior |
|---|---|---|
| Designation | Required | Select from school designation master; controlled setup if catalogue is absent |
| Department | Optional initially | Select from school department master; avoid duplicate free text |
| Joining Date | Optional | Shared school-timezone-aware DatePicker; store date-only value |
| Employment Type | Optional initially | Permanent, Contract, Part-time, Temporary, Internship, Visiting Faculty; keep machine values separate from labels |
| Employment Status | Required | Active / Inactive; default Active for new employee |
| Reporting Manager | Optional | Active staff in same school; prevent self-reference/cycles |
| Work Location / Branch | Optional | Only if multiple locations are configured |

#### Step 3 — Login & Access

Show this step for Teaching staff by default, and for any non-teaching employee when Create login account is selected.

**Current implementation gaps:** the existing Add Staff wizard still requires a username and initial password for every employee because `staff_profiles` is currently coupled to `users`. The optional profile-only path described below is a target product behavior, not yet implemented. Do not generate hidden credentials or create placeholder accounts; profile-only onboarding (single or bulk) remains blocked pending the approved identity-schema redesign in [Staff Bulk Import Architecture Gate](../backend/STAFF-BULK-IMPORT-DESIGN.md). Staff Type is now collected and persisted in Step 1, but `CreateStaffAccountWithProfile` still creates the account/profile without inserting a `principal_roles` row. Role assignment remains a separate, permission-gated action in Account & Access. The required-role/default-Teacher behavior in this target form is not implemented; do not auto-assign Teacher until the teaching/non-teaching role mapping and assignment transaction are approved.

| Field | Required? | Rules / behavior |
|---|---|---|
| Create Login Account | Required decision | Yes / No; No is allowed for employees who do not need access |
| Username | Conditional | Required when login is enabled; preserve global case-insensitive uniqueness |
| Initial Password | Conditional | Required when current account-provisioning contract requires admin-issued temporary password; validate current password policy and never reveal after save |
| Role | Conditional | Required when login is enabled; Teacher role by default for teaching staff, otherwise an authorized school role |
| Require Password Change at First Login | Conditional | Required decision when temporary password is issued; default enabled |
| Credential Sharing Option | Conditional | After account creation or an admin password reset succeeds, offer a one-time **Copy credentials** / **Do this later** handoff; never auto-send |
| Share Channel / Recipient | Conditional | Show only supported, configured channels; confirm recipient/contact before sharing |
| Additional Permission Overrides | Optional | Not part of basic add; configure later with reason and delegation checks |

**Credential sharing workflow (required in the login provisioning phase):**
1. After staff account creation succeeds, show a one-time **Copy credentials** / **Do this later** handoff.
2. After a School Admin password reset succeeds, show the same one-time handoff with the target staff member's username and the newly entered temporary password. The reset still revokes existing sessions and requires a password change at next sign-in.
3. **Copy credentials** copies the username and temporary password to the clipboard; nothing is sent automatically. The admin must use a verified, trusted channel.
4. **Do this later** closes and clears the in-memory handoff. The plaintext password is not stored for later retrieval. If the admin later needs to share it, they must perform another password reset and share the newly generated temporary password.
5. Do not assume paid SMS/OTP or an external messaging provider. Email or messaging integrations require separate provider approval.
6. Never store plaintext passwords for later retrieval, log credentials, or put passwords in URLs. Require password change at first login whenever a temporary password is issued.
7. Sharing is optional; account creation/reset succeeds independently of whether the admin copies credentials or defers sharing.

Selecting Teacher role does not grant class/subject access. Assignment-scoped access begins only after explicit academic assignments exist. A profile-only employee can be created without login.

#### Step 4 — Review & Create

- Show values grouped by Identity, Employment and Login.
- Identify omitted optional information without blocking creation.
- Allow Back/Edit without losing values.
- Explain that creating a login provisions school-scoped access.
- Submit once; prevent duplicate clicks.
- On success, show a global success toast and open the new staff profile.
- On recoverable failure, preserve non-secret values and show field errors beneath corresponding fields. Do not retain/display password after security-sensitive failure.

### 3.2 Form B — Edit Staff Profile (P0)

Edit from the relevant profile tab. Use a focused form for the selected section, not one enormous form. Existing values must load correctly and unsaved drafts must not be overwritten by background refetch.

**Personal Details form**

| Field | Required? |
|---|---|
| Full Name | Required |
| Mobile Number | Required |
| Email | Optional |
| Date of Birth | Deferred |
| Gender | Deferred |
| Photograph | Deferred |
| Current Address | Deferred |
| Permanent Address | Deferred |
| Emergency Contact Name | Deferred |
| Emergency Contact Relationship | Deferred |
| Emergency Contact Mobile | Deferred |

**Employment form**

| Field | Required? |
|---|---|
| Employee Code | Required |
| Staff Type | Required |
| Designation | Required |
| Department | Optional |
| Joining Date | Optional |
| Employment Type | Optional |
| Reporting Manager | Optional |
| Work Location / Branch | Optional |
| Employment Status | Required |

Employee code changes must be audited and uniqueness-checked. Changing Staff Type or employment status must warn about incompatible active assignments/account effects and require explicit resolution where needed.

### 3.3 Form C — Add / Edit Qualification (P0)

Repeatable form; one staff member may have multiple qualification records.

| Field | Required? |
|---|---|
| Qualification Level (12th, Diploma, Bachelor's, Master's, PhD) | Required |
| Qualification / Degree Name | Required |
| Specialization / Subject | Optional |
| Institution / University | Optional |
| Board | Optional |
| Year of Completion | Optional |
| Grade / Percentage / CGPA | Optional |
| Certificate Document | Optional |
| Verification Status | Required, default Pending |
| Verification Notes | Optional |

Add a separate repeatable **Certification / Training** record with Certificate Name (Required), Issuing Organization (Optional), Issue Date (Optional), Expiry Date (Optional), Credential ID (Optional), Document (Optional), Verification Status (Required). Qualification mismatch should warn by default, not block assignment, unless a school policy explicitly requires it.

### 3.4 Documents tab — deferred until go-live storage approval

The Documents profile tab must remain a clear, disabled explanatory state during the current development phase. The user has explicitly deferred document upload/download until the project is ready to go live. Profile photograph upload is deferred for the same private-storage reason.

Do not implement a local-disk upload workaround, public URL, mock upload, document metadata write path, expiry reminder, or file API in this phase. Before reopening this scope, select and approve an external private-storage provider, authenticated download/preview authorization, file validation and size limits, malware/content scanning expectations, retention/deletion policy, audit events and backup/recovery responsibilities. The existing [Staff Qualifications & Documents — Backend Contract](../backend/STAFF-QUALIFICATIONS-DOCUMENTS.md) remains a security reference, not permission to implement storage now.

Qualifications, certifications and experience records remain separate structured staff records and are not blocked by this document-storage deferral.

### 3.5 Form E — Academic Assignment (P0)

The detailed approved contract and implementation batches are maintained in [Academic Assignments — Product & Technical Specification](./ACADEMIC-ASSIGNMENTS-SPECIFICATION.md).

- Keep Subject Teacher and permanent Class In-charge as separate assignment types and permissions.
- Class is derived from Section; do not ask users to select a redundant Class value.
- A section has exactly one active permanent Class In-charge. Do not show Primary / Additional responsibility.
- Effective From is required; Effective To and Notes / Reason are optional. Effective dates must remain within the selected Academic Year.
- Teacher must be an active Teaching employee with the required Teacher role. Qualification mismatch warns by default.
- Periods per week/workload target remains deferred until workload policy is approved.
- Timetable is a separate module. Timetable dependency preview and effective-date enforcement are implemented in the later timetable integration batch.
- Temporary Acting Class In-charge is a separate future coverage workflow and never overwrites the permanent assignment.

**Verified current gap:** the existing assignment schema/API/UI currently expose assignment creation time and revocation time, but not Effective From, Effective To or Notes / Reason. These fields are requirements, not yet implemented.

### 3.6 Form F — Account & Access (P0)

Actions: create account for existing profile; enable/disable login; reset password; assign/remove authorized role; add/remove individual permission override with reason; review effective permissions (read-only preview).

| Field | Required? |
|---|---|
| Username (create account) | Required |
| Temporary Password (create/reset where admin-issued) | Required by current password-reset contract |
| Role | Required when assigning |
| Permission Override (permission + ALLOW/DENY) | Required when adding |
| Reason for override | Required |
| Confirmation of disable/reset consequence | Required for consequential action |

Show employment status separately from account status. Explain that disabling an account revokes sessions. Reactivating employment does not automatically enable login. Backend resolves permissions live; JWT role/permission snapshots are not authorization truth. Preserve default-deny, DENY-over-ALLOW, delegation ceilings and exact school/resource/assignment checks. Never allow School Admin to assign permissions not delegated to that school.

### 3.7 Form G — Employment Lifecycle Change (P0 foundation; full workflow P2)

Actions: department/designation change, transfer, employment status change, resignation/relieving and rehire/reactivation.

| Field | Required? |
|---|---|
| Change Type | Required |
| Effective Date | Required |
| New Department | Conditional |
| New Designation | Conditional |
| New Reporting Manager | Optional |
| Last Working Date | Conditional for relieving |
| Reason / Notes | Required for consequential changes |
| Dependency resolution / reassignment | Conditional when active assignments or timetable entries exist |

Show impact before confirmation: active assignments, upcoming timetable entries, pending leave and later payroll dependencies. Write change and audit event transactionally. Preserve prior values in history.

### 3.8 Form H — Staff Attendance (P1)

Daily register is primary; avoid an individual modal for every employee.

| Field | Required? | Rules |
|---|---|---|
| Attendance Date | Required | Shared school-timezone-aware date-only picker |
| Department | Optional | Filter |
| Staff Type | Optional | Filter |
| Staff Search | Optional | Filter |
| Attendance Status per staff row | Required on save | Present, Absent, Late, Half-day, On Leave |
| Check-in Time | Optional | Policy-dependent |
| Check-out Time | Optional | Policy-dependent |
| Remarks | Optional | Per-row note |

Holiday/Off should be policy/calendar-derived where applicable. Prevent duplicate attendance for the same staff/date/session. Audit corrections; manual correction requires a reason and permission. Do not infer On Leave without an approved leave record unless an authorized override is explicitly supported.

### 3.9 Form I — Leave Application & Approval (P1)

**Leave type/policy setup**

| Field | Required? |
|---|---|
| Leave Type Name | Required |
| Paid / Unpaid | Required |
| Annual / Accrual Quota | Optional until policy is finalized |
| Carry Forward Rule | Optional until policy is finalized |
| Requires Approval | Required |
| Active Status | Required |

**Leave application**

| Field | Required? |
|---|---|
| Staff Member | Required |
| Leave Type | Required |
| Start Date | Required |
| End Date | Required |
| Full Day / Half Day | Required |
| Half-day Session | Conditional |
| Reason | Required |
| Supporting Document | Optional |

**Approval / rejection**

| Field | Required? |
|---|---|
| Decision (Approve / Reject) | Required |
| Decision Comment | Required for rejection; optional for approval |
| Approver | Derived from authenticated actor |
| Decision Date | System-generated |

Detect overlapping requests, invalid date ranges, inactive staff and conflicting approved leave. Display balances only after school policy is explicitly defined. Do not invent statutory entitlement rules.

### 3.10 Form J — Timetable Workload & Substitute (P1)

Workload view is read-only and derived from timetable and teacher assignments. Filters: Academic Year (Required), Teacher (Optional), Class (Optional), Subject (Optional). Show periods/week, daily distribution, free periods and conflicts.

**Substitute assignment**

| Field | Required? |
|---|---|
| Original Teacher | Required |
| Substitute Teacher | Required |
| Date | Required |
| Period(s) | Required |
| Class / Section | Required |
| Subject | Required |
| Reason | Required |
| Notes | Optional |

Validate substitute is active, eligible and not already booked for selected periods. Preserve original timetable and record temporary substitution separately with audit trail.

### 3.11 Form K — Bulk Import (P1)

Guided 4-step flow: (1) download template/upload CSV or XLSX, (2) map columns, (3) preview and validate all rows, (4) confirm import.

Minimum fields: Staff Type (Required), Full Name (Required), Employee Code (Required), Designation (Required), Mobile (Required). Department, Email, Joining Date, Employment Type and other profile fields are Optional. Username/login provisioning is separate; never import plaintext passwords.

Show row number, field, error and correction guidance for every invalid row. Detect duplicates within file and against existing school records. No writes before explicit confirmation. Specify batch/partial-success policy before implementation; show exact created/skipped/failed counts and downloadable error report.

### 3.12 Form L — Staff ID Card (P2)

Fields: Template (Required), Staff Selection (Required; one or many), Card Validity/Expiry (Optional), Print Layout (Required). The current print workspace supports Classic/Compact/Modern templates and only active, complete profiles. It prints employee name, designation, employee code, joining date, employment status and optional validity. QR is intentionally omitted until a secure verification endpoint is designed. Never print contact details, login data or permission information.

### 3.13 Form M — Payroll Setup & Processing (P2)

Payroll requires separate approval of salary/tax/compliance policy. Do not guess statutory deductions, tax treatment or salary rules.

**Salary structure**

| Field | Required? |
|---|---|
| Staff Member | Required |
| Effective From | Required |
| Pay Frequency | Required |
| Basic Salary | Required |
| Allowances | Optional / repeatable |
| Deductions | Optional / repeatable |
| Bank/payment details | Optional and highly restricted |
| Notes | Optional |

**Payroll run**

| Field | Required? |
|---|---|
| Pay Period | Required |
| Staff selection | Required |
| Attendance/leave inputs | Derived; corrections require review |
| Adjustments | Optional with reason |
| Approval | Required before finalization |
| Payment reference/date | Optional until payment is recorded |

Payroll requires stricter field-level access, audit history and restricted exports. Payslip access belongs to the future employee self-service experience. Payroll is not a P0/P1 dependency.

## 4. Overview dashboard

Overview (P0) shows only metrics supported by real APIs:
- Total staff; teaching and non-teaching staff.
- Active and inactive employment.
- Profiles missing required information.
- Teachers without current academic assignments.
- Teachers without a login account where login is expected.
- Quick actions: Add Staff, View Directory, Assign Teacher.

P1 adds today's staff attendance, staff on approved leave and pending leave approvals. P2 may add document-expiry and payroll summaries. No fake counts or client-side metrics from incomplete data. Every metric respects viewer permissions and school scope.

## 5. Directory columns and filters

Columns: employee/name/avatar; employee code; staff type; designation/department; mobile; employment status; login status (only with account-visibility permission); joining date; permitted row actions.

Filters: Staff Type, Department, Designation, Employment Status, Account Status and Academic Assignment Status. Search by name, employee code, designation, mobile and username only when account visibility permits it. Use server pagination and stable sorting. Empty, loading, error and no-results states are distinct.

## 6. Phased build sequence

Phases are dependency ordered, not a claim that every listed item is absent. Inspect and reuse current Staff Management CRUD, account lifecycle, roles/overrides and shared controls before adding features. Do not rewrite working behavior.

### Phase 0 — Audit, contract and design freeze

1. Inspect current Staff Management frontend, API handlers/services/repositories, migrations, permission catalogue and Playwright coverage.
2. Map existing fields/endpoints to this roadmap: Keep / Extend / Missing / Needs correction.
3. Confirm canonical employee/profile/account relationship; identify legacy staff accounts without complete profiles.
4. Define additive schema/API changes only where needed; document uniqueness, lifecycle, assignment and audit invariants.
5. Freeze tabs, field rules, permission matrix and API contracts.
6. Establish seed/test data and migration-safe verification plan.

**Exit gate:** approved gap analysis, data/API contract and test plan. No feature coding before this gate.

### Phase 1 — Staff Foundation (P0)

1. Staff Management shell with Overview and Staff Directory tabs.
2. Add Staff 4-step form and employee profile creation.
3. Profile page with 9 tabs (Workload & Timetable is permission-conditional); implement Personal Details, Employment, Qualifications, Documents and History foundations.
4. Preserve existing username/password/account creation, reset, role assignment and permission override behavior.
5. Separate employment status from account status; implement safe deactivate/reactivate/relieve semantics.
6. Add audit events and profile completeness indicators.
7. Support non-teaching staff in same foundation without Teacher access by default.

**Exit gate: PARTIALLY MET.** The implemented login-backed staff profile, account lifecycle, separately managed role/override, qualification/experience and audit workflows are browser-verified. The Add Staff wizard now captures and persists Staff Type, but does not assign a required role during login provisioning; new accounts are created without a `principal_roles` assignment and must be assigned later through the permission-gated Account & Access workflow. Do not auto-assign Teacher until the role-mapping contract is approved. Profile-only employee creation (and any dependent bulk onboarding) remains blocked until the identity/profile schema proposal is explicitly approved and migrated. These onboarding gates must be resolved before declaring this phase complete.

### Phase 2 — Teacher Academic Assignments (P0)

**Existing foundation:** The top-level Academic Assignments page, profile assignment history, Subject Teacher and Class In-charge CRUD routes, separate read/manage permissions, active Teaching eligibility checks, school-scoped constraints and audit-backed revocation are already present.

**Remaining implementation batches:**
1. Subject Teacher effective-date and notes/reason lifecycle, with database/API/UI validation and regression tests.
2. Permanent Class In-charge effective-date and notes/reason lifecycle, preserving one active in-charge per section.
3. Timetable integration: enforce assignment validity for scheduled dates and preview dependencies before ending/revoking assignments.
4. Temporary Acting Class In-charge coverage as a separate workflow.

See [Academic Assignments — Product & Technical Specification](./ACADEMIC-ASSIGNMENTS-SPECIFICATION.md) for the complete contract and batch exit criteria.

**Exit gate:** School Admin manages dated assignments; teacher API/UI exposes only exact authorized classes/sections/subjects; invalid or conflicting assignments are rejected; timetable dependencies are explicitly resolved; history and audit are retained.

### Phase 3 — Staff Attendance (P1)

1. Daily staff register with filters and bulk status entry. **Implemented: employee search, status filters and atomic bulk marking of visible unmarked staff.**
2. Attendance correction/reason workflow. **Implemented: individual same-day/historical correction, remarks, explicit historical confirmation and transactional audit.**
3. Monthly register and reports. **Implemented: monthly report, separate attendance/approved-leave/active-holiday context, and permission-aware CSV export with formula-injection protection.**
4. Connect approved leave and school calendar rules. **Implemented as informational context only; Daily Attendance can also record a leave type and full/half-day duration directly. Approved leave requests and holidays still never silently create or overwrite attendance marks.**

**Exit gate: MET for the currently approved Phase 3 scope (2026-11-24).** Duplicate/date/permission safeguards, audited corrections, accurate monthly reports, approved-leave/holiday informational context, permission-scoped exports and responsive browser acceptance are implemented and verified by the current Backend CI [45320435534](https://github.com/TheSumitNain/school-management-system/actions/runs/45320435534) and Frontend CI [45320435562](https://github.com/TheSumitNain/school-management-system/actions/runs/45320435562) (95 Playwright tests). This does not authorize leave-balance policy or automatic attendance changes.

### Phase 4 — Leave & Holiday Management (P1)

1. Leave type foundation. **Implemented as a centrally maintained, read-only catalogue:** the same fixed CL/SL/EL/SCL/CO/ML/PL/CCL/DL/OL list is used by Daily Attendance and Leave Requests/Approval. School roles cannot create, rename, deactivate or delete types; stale staff.leave.manage_types grants are ignored and the permission is hidden from the school permission catalogue. Catalogue changes are maintained by the product through reviewed code/migration updates.
2. Staff leave application. **Implemented:** staff/leave-type selection, inclusive dates, full/half-day request, reason, request listing and filters. Backend rejects invalid/inactive targets and overlapping pending/approved requests; per-staff transaction advisory locking serializes overlap checks. Form errors are isolated by workflow pane and recoverable values remain available.
3. Approval/rejection. **Implemented:** pending-only decisions, authenticated decision actor/time, required rejection comment, applicant self-approval denial, cancellation and transactional audit. PostgreSQL integration covers concurrency, authorization, rollback, rejection reason, audit persistence and cross-school denial. **Balance view pending:** quotas/accrual/carry-forward remain undefined until a school policy is approved; no balance is fabricated.
4. Holiday calendar. **Implemented:** school-scoped create/list/update/deactivate APIs; active-only default listing; manager-only inactive listing; explicit deactivate/reactivate confirmations; edit preserves inactive state. PostgreSQL integration covers normalized duplicates, conflicting updates, cross-school denial and audit rollback.
5. Attendance context and reporting. **Implemented:** approved leave and active holidays appear separately in daily/monthly attendance context when the viewer has the relevant read permissions. Monthly CSV export separates attendance, approved leave and holidays and protects against spreadsheet formula injection. No attendance rows are automatically created or overwritten.
6. Permission boundaries and browser acceptance. **Implemented:** the workspace requires a read permission; write/decision-only grants cannot expose leave list views. Browser coverage includes the leave workflows, holiday reactivation, form-error isolation, monthly CSV export and responsive layouts. A read-only holiday-calendar acceptance test verifies that `staff.holidays.read` without `staff.holidays.manage` exposes the active calendar but no mutation controls or inactive records (frontend and backend CI pass at `eaaea2f2f0f4a3665221a3fe0d1807f404eac6a7`).

**Exit gate: PARTIALLY MET (2026-11-24).** The end-to-end leave/holiday workflow review and permission-specific browser acceptance are complete, including read-only leave access without staff-directory permission; current Backend CI [45320435534](https://github.com/TheSumitNain/school-management-system/actions/runs/45320435534) and Frontend CI [45320435562](https://github.com/TheSumitNain/school-management-system/actions/runs/45320435562) pass. School-specific leave policy approval remains open. Leave balances, quotas, accrual and carry-forward must not be implemented until the school explicitly approves the policy. Keep attendance context informational; manual attendance conflicts require explicit human resolution.

### Phase 5 — Workload, Timetable & Substitution (P1)

1. **Initial workload summary implemented (2026-11-22):** the existing timetable read API accepts an optional `teacher_principal_id` filter applied in PostgreSQL. It retains live `timetable.read` authorization, requires a matching `staff_profiles` row in the authenticated school, and preserves the teacher self-only boundary. The Staff profile's permission-gated Workload & Timetable tab shows current-year scheduled counts and a weekly grid using actual timetable entries and the period catalogue. Unscheduled timetable slots are shown for planning context only; they do not establish teacher availability, working days or assignability. Backend CI (Go tests, PostgreSQL integration suite, `go vet`) and frontend CI (TypeScript, production build, Playwright) passed on `30270fe0927a6eb3f284d462ddd6dc2b4ca2959e`.
2. **PostgreSQL tenant/actor scope verified:** `TestAcademicFoundationAndStudentLifecyclePostgresIntegration` proves School Admin target filtering for two same-school teachers, Teacher self-only enforcement when requesting a peer, and no results for a foreign-school teacher principal ID. Backend CI run `45009905703` passed the full PostgreSQL integration suite and `go vet`.
3. If the school later approves working-day and availability rules, implement a true teacher availability/free-period view. The current unscheduled-slot grid is informational only and must not be used as a substitute for those rules.
4. **Timetable conflict feedback implemented (2026-11-22):** existing database unique-slot guards remain authoritative; repository and HTTP layers now distinguish teacher double-booking from section double-booking with stable HTTP 409 codes and actionable guidance. Repository and handler tests added; backend CI run `45010784607` passed the full Go/PostgreSQL integration suite and `go vet`. **Cross-section conflict visibility implemented (2026-11-23):** the School Admin timetable view loads all current-year school entries regardless of the selected display filter; Add Class previews the selected teacher's and section's weekday schedule and highlights occupied slots. Teacher self-only access remains enforced server-side, empty slots do not imply availability, and database constraints remain authoritative. Frontend CI [45107027353](https://github.com/TheSumitNain/school-management-system/actions/runs/45107027353) **PASS** (76 Playwright tests); Backend CI [45107027221](https://github.com/TheSumitNain/school-management-system/actions/runs/45107027221) **PASS** (Go/PostgreSQL integration and go vet) on checkpoint `82596d2b5a4e7a76345e5fe5bb65e34b3032253b`.
5. **Weekly workload reporting implemented and browser-verified (2026-11-22):** the profile view reports actual-entry-based weekday breakdowns (scheduled periods, distinct sections/subjects, first/last period), busiest day and weekly totals. The report explicitly excludes unscheduled-slot availability assumptions, approved leave and substitute coverage. Frontend CI [45012140676](https://github.com/TheSumitNain/school-management-system/actions/runs/45012140676) passed TypeScript, production build and the full Playwright browser suite; Backend CI [45012140670](https://github.com/TheSumitNain/school-management-system/actions/runs/45012140670) passed Go tests, ephemeral PostgreSQL integration and `go vet` on checkpoint `dd126cd939e1bdad8e817a9ccaf458db4b632b38`.
6. **Substitute workflow backend implemented and PostgreSQL-verified (2026-11-22):** additive migration V60 creates dated coverage records linked to an existing timetable entry; recurring teacher assignments are never rewritten for one-day cover. The database snapshots original teacher/substitute names, class, section, subject, period and room; prevents duplicate class coverage and substitute double-booking; validates weekday, active employment/login and canonical `auth_principals` status, matching active class/subject assignment and optional approved full-day leave reference; V61 locks the timetable-entry row then the shared teacher/weekday/period advisory key before validation to serialize concurrent substitution and timetable writes without lock-order inversion; protects active future cover from staff inactivation, substitute login disable and assignment revocation; V63 blocks recurring schedule changes only for current/future active covers while completed history remains immutable and no longer blocks later schedule edits; preserves audit history. API routes are documented in [Backend API](../backend/API.md). Backend CI [45016169600](https://github.com/TheSumitNain/school-management-system/actions/runs/45016169600) **PASS** (Go tests, ephemeral PostgreSQL integration and go vet) on checkpoint 8c68684ef2566bc8b5285eed1cbe2ac0352b6d20. Follow-up hardening V61–V63 was verified on code checkpoint `08c136d11a641e082db1f1be8b1d8ea82782058b`: Backend CI [45104388491](https://github.com/TheSumitNain/school-management-system/actions/runs/45104388491) **PASS** (full PostgreSQL integration and go vet), covering row-lock-first concurrency serialization, canonical principal status and completed-cover lifecycle.
7. **Substitute coverage UI implemented and browser-verified (2026-11-22):** Staff Management has a Substitutions workspace for selecting the recurring lesson, matching weekday/date, active substitute, optional approved full-day leave reference and reason; it lists dated coverage and requires explicit cancellation confirmation. Field validation is inline. Frontend CI [45015865422](https://github.com/TheSumitNain/school-management-system/actions/runs/45015865422) **PASS** (TypeScript, production build and full Playwright suite including assign/weekday-validation/cancel acceptance) on checkpoint 1cdbc59dfef59f8d4a8e98d114bc4b3f80de2da0. Follow-up Frontend CI [45104388370](https://github.com/TheSumitNain/school-management-system/actions/runs/45104388370) **PASS** (75 Playwright tests), including completed-cover history visibility and no cancellation action for past covers.
8. **School-wide workload report implemented and verified (2026-11-22):** `GET /school/timetable/workload-report` returns scheduled periods and daily section/subject counts, first/last period, employment and login status for the authenticated school. School Admin sees same-school staff; Teacher scope is self-only. Staff Management provides search, employment filtering, weekly totals, busiest day and daily details. It explicitly does not infer working days, availability or workload limits. Backend CI [45017634124](https://github.com/TheSumitNain/school-management-system/actions/runs/45017634124) **PASS** (PostgreSQL report fixture, School Admin scope, Teacher self-only scope and go vet) on checkpoint b858f1ad782ea254b8589fb5b474bdec9d90fd1d. Frontend CI [45017345426](https://github.com/TheSumitNain/school-management-system/actions/runs/45017345426) **PASS** (TypeScript, production build and Playwright report acceptance) on checkpoint a022ceb5be1e8c1f41bb2c70d84a35195b477d12.
9. **Persistent migration gate remains:** V60–V63 have been applied only to ephemeral CI PostgreSQL. No persistent local/user database was migrated. Do not apply it to a persistent database without explicit approval and the required verified backup/restore process.

**Exit gate: MET for the implemented timetable/workload/substitution scope (2026-11-24).** Database guards and PostgreSQL integration tests cover teacher/section double-booking, dated-cover concurrency, recurring timetable history, school/actor scope and audit. Browser acceptance covers assignment, validation, cancellation, completed-cover history, read-only access and responsive workload/substitution views. Current Backend CI [45320435534](https://github.com/TheSumitNain/school-management-system/actions/runs/45320435534) and Frontend CI [45320435562](https://github.com/TheSumitNain/school-management-system/actions/runs/45320435562) pass. Teacher working-day/free-period availability and workload limits remain separate school-policy decisions; workload reports describe actual scheduled entries only.

### Phase 6 — Reports, Import/Export & ID Cards (P1/P2)

1. Staff directory/employment readiness summary, monthly attendance and leave-request summaries, current-academic-year assignment summary, Qualifications & Certifications report, and Experience History report are implemented. Aggregate reports use bounded school-scoped queries, live read permissions, pagination and allowlisted CSV fields. Qualifications and Experience reports do not fetch per employee (no N+1 requests). Qualifications and Experience History report backend checks and frontend browser acceptance are verified; Frontend CI [45133733286](https://github.com/TheSumitNain/school-management-system/actions/runs/45133733286) passed TypeScript, production build and the Playwright suite (83 tests).
2. Printable Staff ID Cards workspace is implemented in the Staff Management UI. It is permission-gated and includes only active records with `profile_complete === true` plus required employee identity fields. It supports multi-select, Classic/Compact/Modern preview, optional validity date and print-only A4 layout. Only employee name, employee code, designation, joining date, employment status and optional validity are printed. Contact details, login/permission information and QR codes are excluded. ID Cards Playwright coverage is present; the latest Frontend CI [45133733286](https://github.com/TheSumitNain/school-management-system/actions/runs/45133733286) passed the production build and Playwright suite after the preview locator and eligibility fixes.
3. Bulk Staff Import is intentionally blocked on the existing identity schema. `staff_profiles.principal_id` is a required foreign key to `users`, while the approved product contract requires employee profiles to exist independently from optional login accounts. Do not create usernames/passwords as an import side effect or implement a profile-only import against the current schema. See [Staff Bulk Import Architecture Gate](../backend/STAFF-BULK-IMPORT-DESIGN.md). The decoupled identity model, compatibility/backfill plan and migration must be reviewed and explicitly approved before import implementation.
4. Permission-controlled exports remain implemented for the existing reports and directory workspace. Exports omit restricted remarks/reasons, exclude revoked assignments, omit unauthorized assignment columns, and neutralize spreadsheet formula injection.
5. Staff document upload/download, expiry reminders and verification remain deferred until the user purchases/selects an external storage service and approves its integration. Until then, do not implement upload UI, local-disk storage or file APIs.

**Exit gate: PARTIALLY MET for Phase 6 (2026-11-24).** Reports, permission-controlled exports and ID-card print workflows are implemented and browser-verified; the latest consolidated Frontend CI [45323508729](https://github.com/TheSumitNain/school-management-system/actions/runs/45323508729) passes 98 Playwright tests, and Backend CI [45323508810](https://github.com/TheSumitNain/school-management-system/actions/runs/45323508810) passes Go/PostgreSQL integration and `go vet`. Bulk Staff Import is not implemented and remains blocked until the identity-schema/product proposal is explicitly approved; its preview/confirmation/atomicity criteria apply only after that approval. Document storage remains separately deferred.

### Phase 7 — Payroll (P2, separate approval gate)

1. Approve payroll policy, salary components, deductions, statutory handling and access matrix.
2. Define salary structures and effective-dated changes.
3. Build payroll period processing, review, approval and finalization.
4. Generate payslips and reports with restricted access.

**Exit gate:** policy sign-off, reproducible calculations, transactional finalization, audit trail and restricted field-level access. Do not begin until policy is approved.

### Phase 8 — Teacher Self-Service Dashboard (separate future workstream)

A separate Teacher Dashboard, not a Staff Management tab:
- My timetable and substitutions.
- My assigned classes/subjects and permitted class rosters.
- Attendance workflows permitted by role.
- Homework, marks and syllabus workflows when those modules are approved and available.
- Notices and school communication.
- My leave requests and balances.
- My profile and approved documents.
- Payslips only after Payroll exists.

Reuse the same identity, profile and assignment foundations. Parent OTP, Parent dashboard and Driver experiences remain deferred and are not part of this roadmap.

## 7. Roles, permissions and data boundaries

| Actor | Intended access |
|---|---|
| Platform Admin | Platform operations only; no implicit access to school staff records |
| School Admin | Staff administration within exactly one school, limited by current delegated permissions |
| Teacher | Own permitted profile/account functions and explicitly assigned class/subject workflows |
| Other school staff | Only explicitly assigned permissions and resource scope |
| Parent | Not in scope; Phase 2 |

Mandatory rules:
- Default deny; authorize every API request using live permissions.
- Derive school ownership from authenticated context, never trust client-supplied school IDs.
- Teacher access is restricted to exact active class-in-charge and subject assignments, academic year, resource and allowed fields.
- Roster permission does not imply full student profiles, guardian contacts, medical information or financial data.
- DENY overrides ALLOW; custom roles and overrides cannot exceed active Platform Admin delegation.
- Account disable/revocation takes effect immediately on protected requests and revokes sessions as specified by auth contract.
- Audit profile/employment/assignment/account/role changes, attendance corrections, leave decisions, imports, exports and payroll actions. Never log passwords, tokens or document contents.
- Enforce school-scoped employee-code uniqueness, global case-insensitive username uniqueness and assignment uniqueness in backend/database.
- Keep personal, emergency-contact, identity-document and payroll data behind explicit field-level permissions.

## 8. Shared UX and quality contract

Every screen, tab, form and asynchronous action must follow [Product UX and Usability Standards](UX-STANDARDS.md) and [Frontend Documentation](../frontend/README.md).

Non-negotiable acceptance:
- Visible labels and Required/Optional indicators; helper text for non-obvious formats.
- Validate all applicable fields on submit; show each error directly below its field and associate it with the input. Map structured server errors to fields.
- Preserve non-secret values after recoverable failures; do not overwrite unsaved drafts during background refetch.
- Use shared DatePicker for editable dates and shared Select for app-owned select menus. Use school-local date-only values from the authenticated school timezone; do not fall back to IST when the school timezone is unresolved.
- Use shared modal/dialog patterns for focused forms and destructive/security-sensitive confirmations; no page-specific modal implementations.
- Global success toast plus actionable inline validation/error feedback. Prevent duplicate submissions.
- Explicit impact preview and confirmation before deactivation, assignment removal, employment termination or other consequential operations.
- Distinct loading, skeleton, empty, no-results, permission-denied, network-error, retry, success and pending states.
- Responsive mobile/tablet/desktop and landscape layouts; no clipped controls or accidental horizontal scrolling.
- Light, Dark and System themes; shared design tokens and normalized controls.
- Keyboard accessibility, visible focus, semantic labels, screen-reader associations, contrast and reduced-motion support.
- Real API behavior only; no mock success or frontend-only authorization.

## 9. Verification and definition of done

Each phase must be verified against implementation, not inferred from a route or table existing.

**Frontend**
- npm run typecheck
- npm run build
- npm run test:e2e
- Browser coverage for create/edit/disable/assignment/approval/import actions, field errors, toast, cancel/no-write, retry and duplicate-click behavior.
- Responsive widths: narrow mobile, mobile landscape, tablet and desktop.
- Supported themes and keyboard-only operation.

**Backend**
- go test -count=1 -p 1 ./...
- go vet ./...
- PostgreSQL integration tests on a dedicated test database.
- Positive and negative tests for tenant isolation, live permission checks, assignment scope, field-level access, uniqueness, lifecycle, transaction rollback and audit events.

**Database and safety**
- Additive, reviewed migrations only.
- Verify migration up/down behavior where safe; document irreversible history migrations.
- Never apply migrations to persistent local databases without explicit user approval.
- Before approved persistent migration, identify and restore-test a backup. Never delete a backup without explicit approval.
- No real school/student/staff personal data or secrets in Git or test fixtures.

Update [Project Status](../project/STATUS.md) after each verified milestone with exact code checkpoint, CI evidence, local migration state (if applicable), and remaining acceptance work. Keep planned, implemented, automated-tested and manually accepted states distinct.

## 10. Out of scope / do not build in these phases

- Parent OTP, OTP/SMS delivery or Parent login/dashboard.
- Driver app or driver workflows.
- Native mobile apps during Phase 1.
- Fees/payment gateway, live bus GPS or advanced AI analytics.
- Unapproved statutory payroll/tax assumptions.
- Biometric/RFID integration without separate approval and hardware/privacy design.
- Automatic qualification-based blocking without explicit school policy.
- Hard deletion of staff with employment, assignment, attendance, leave, payroll or audit history.
- Duplicate Academic Structure, Subject Management or Timetable modules.

## 11. Research basis

The roadmap was informed by public product pages, manuals and walkthroughs for multiple school ERP/HRMS products, including CoreAxis, School Orbit, MyClassCampus, OpenEduCat, Fedena, Teachmint, Nipun Schools and MyClassboard. Common patterns included employee directories/profiles, qualifications/documents, login/role management, teacher assignments, attendance, leave, workload/timetable, reports, ID cards and payroll. Public materials vary in age and completeness; this roadmap selects features according to this project's Phase 1 priorities, existing architecture and budget constraints rather than copying any one vendor.


## 2026-11-23 implementation checkpoint — directory safety and permissions

- Directory completeness uses a conservative rule: only explicit complete=true qualifies as complete; missing/unknown profile state is incomplete and cannot be re-enabled. Employment must also be active before account re-enable is offered.
- Staff profile edit controls are permission-gated by live `users.update` across directory rows and Overview, Personal Details and Employment. Qualification/certification/experience mutations are also hidden for read-only users. Automated regression coverage is present.
- Directory filter layout coverage now checks mobile (390px), tablet (768px) and desktop (1280px), including overflow and a mobile filter interaction.
- The mocked-session test was corrected to reset filters without reloading the page. Frontend CI [45133733286](https://github.com/TheSumitNain/school-management-system/actions/runs/45133733286) **PASS** (83 Playwright tests plus production build); Backend CI [45134091085](https://github.com/TheSumitNain/school-management-system/actions/runs/45134091085) **PASS** (Go/PostgreSQL integration and `go vet`).
- Documents remain explicitly deferred pending storage-service purchase and approval. Bulk import/profile-only onboarding remain blocked pending identity-schema design approval; no migration is authorized by this checkpoint.


## 2026-11-23 implementation checkpoint — attendance export privacy

- The Attendance workspace monthly export now omits free-text attendance remarks. It continues to include aggregate attendance counts/status, employee identifiers, approved leave dates/type and school holiday context; it does not include leave reasons.
- Playwright fixture coverage includes unique private attendance-remark and leave-reason values and checks both are absent from the downloaded monthly CSV. Frontend CI [45129975410](https://github.com/TheSumitNain/school-management-system/actions/runs/45129975410) **PASS** (production build and Playwright suite); the subsequent Backend CI [45134091085](https://github.com/TheSumitNain/school-management-system/actions/runs/45134091085) **PASS** (PostgreSQL integration and `go vet`).
- Commits: `9800956`, `bfc813e`, `41e92b7`, `a6e9684`.


## 2026-11-23 implementation checkpoint — Staff permission audit

- School Admin's runtime permission allowlist now retains the dedicated substitution permissions already provisioned by migration V60. A PostgreSQL integration assertion verifies the effective permissions, and route-level tests verify default-deny behavior for leave, holidays, substitutions, staff qualifications, certifications, experience, reports and audit history.
- Backend CI [45137329371](https://github.com/TheSumitNain/school-management-system/actions/runs/45137329371) **PASS** on code checkpoint `20814d1f` (ephemeral PostgreSQL migrations, complete Go suite including integration tests, and `go vet`).
- This checkpoint does not authorize or apply persistent migrations. Staff document storage remains deferred pending external service selection/purchase and explicit approval; Bulk Import remains blocked pending identity-schema design approval.
- Staff Management is not yet declared complete. The remaining gate is the final consolidated end-to-end/browser acceptance and any outstanding permission/security review; do not treat CI for individual workstreams as a manual acceptance sign-off.


## 2026-11-23 implementation checkpoint — timetable permission verification

- Added positive and negative route coverage for timetable current-year, workload report, periods and entries. Reads require `timetable.read`; mutations require `timetable.manage`; missing permissions are denied before handler execution.
- Backend CI [45137945323](https://github.com/TheSumitNain/school-management-system/actions/runs/45137945323) **PASS** on `cc94c773`: ephemeral PostgreSQL migrations, full Go/PostgreSQL integration suite and `go vet`.
- No persistent database change.

## 2026-11-23 implementation checkpoint — timetable write authorization

- Timetable period and entry mutation authorization now runs in the same transaction context as the write and audit event, before input validation or mutation. This does not claim serializable isolation or complete serialization against every concurrent permission revocation.
- Backend CI [45138373886](https://github.com/TheSumitNain/school-management-system/actions/runs/45138373886) **PASS** on `04590b9d`: migrations, Go/PostgreSQL integration and `go vet`.
- No persistent database change.

## 2026-11-23 implementation checkpoint — permission override browser fixture

- The permission-override Playwright fixture now uses `students.read_basic`, a genuinely delegable permission, instead of the non-delegable `staff.attendance.read`. Application behavior is unchanged.
- Frontend CI [45138964793](https://github.com/TheSumitNain/school-management-system/actions/runs/45138964793) **PASS** with production build and 86 Playwright tests; Backend CI [45138964862](https://github.com/TheSumitNain/school-management-system/actions/runs/45138964862) **PASS** with migrations, Go/PostgreSQL integration and `go vet`, both on `4ddcf02c`.
- No persistent database change.

## 2026-11-23 implementation checkpoint — School Admin staff permission bundle

- PostgreSQL role integration now verifies School Admin effective permissions for attendance read/mark/update/correction, leave read/type/request/decision, holiday read/manage, substitution read/manage and timetable read/manage. This covers provisioned role grants and runtime allowlist filtering.
- Backend CI [45139881590](https://github.com/TheSumitNain/school-management-system/actions/runs/45139881590) **PASS** on `ecefdaf4`: ephemeral migrations, Go/PostgreSQL integration and `go vet`.
- No persistent database change.

## 2026-11-23 implementation checkpoint — attendance target authorization order

- Attendance marking now checks the live mark/correct-past permission inside the write transaction before resolving the target staff profile, preventing unauthorized target-existence disclosure.
- Added a PostgreSQL integration regression test for an unprivileged actor attempting to mark a non-existent staff principal.
- Backend CI [45140616380](https://github.com/TheSumitNain/school-management-system/actions/runs/45140616380) **PASS** on `cbb64f3f`: ephemeral migrations, Go/PostgreSQL integration suite and `go vet`.
- No persistent schema or data changes.


## 2026-11-23 implementation checkpoint — attendance update authorization

- Attendance update now evaluates both same-day-update and past-correction permissions before resolving the record. Unprivileged and partial-scope callers cannot distinguish missing record IDs from records they cannot update.
- Added PostgreSQL integration regression coverage for unauthorized attendance mark and update target enumeration.
- Backend CI [45141655488](https://github.com/TheSumitNain/school-management-system/actions/runs/45141655488) **PASS** on `f340fbe0` (migrations, Go/PostgreSQL integration and `go vet`).
- No persistent database change.


## 2026-11-23 implementation checkpoint — staff handler authentication ordering

- Staff attendance, records and leave/holiday handlers now authenticate before checking service availability, avoiding disclosure of internal dependency state to unauthenticated callers while preserving 503 for authenticated nil-service cases.
- Regression tests cover affected handler actions and unauthenticated requests. Backend CI [45142232011](https://github.com/TheSumitNain/school-management-system/actions/runs/45142232011) **PASS** on `36f278e5` (migrations, Go/PostgreSQL integration and `go vet`).
- No persistent database change.


## 58. Staff leave and holiday read-permission browser acceptance (2026-11-23)

- Added a negative-permission Playwright scenario for a staff account with `staff.leave.manage_requests` and `staff.holidays.read`, but without `staff.leave.read`. It verifies that the holiday calendar remains available while Leave Requests, Applications and New Leave Request UI are absent, and that the browser makes no leave-request API calls.
- The test fixture was aligned with the actual `/api/school/staff-leave/requests` route in commit `965e5d2`.
- Frontend CI [45143798048](https://github.com/TheSumitNain/school-management-system/actions/runs/45143798048) **PASS** (production build and Playwright suite); Backend CI [45143798043](https://github.com/TheSumitNain/school-management-system/actions/runs/45143798043) **PASS** (ephemeral PostgreSQL migrations, Go/PostgreSQL integration suite and `go vet`).
- No persistent database migration or data change. Staff Management remains subject to the consolidated final browser acceptance and remaining security review. Bulk Import and document upload remain deferred under their existing approval constraints.

## 2026-11-23 implementation checkpoint — staff attendance responsive acceptance

- Added a Playwright browser acceptance test for the Staff Attendance workspace at 390px mobile, 768px tablet and 1280px desktop. It verifies no page-level horizontal overflow, that search/status controls and attendance actions remain available, that the data table stays within its own horizontal-scroll container, and that employee search continues to work.
- Frontend CI [45145808505](https://github.com/TheSumitNain/school-management-system/actions/runs/45145808505) **PASS** (TypeScript, production build and full Playwright browser suite) and Backend CI [45145808565](https://github.com/TheSumitNain/school-management-system/actions/runs/45145808565) **PASS** (ephemeral PostgreSQL migrations, Go/PostgreSQL integration suite and go vet) on commit `e7ce7a33`.
- No persistent database migration or data change. Staff Management remains subject to the consolidated final browser acceptance and remaining security review. Bulk Import and staff document storage remain deferred under their existing approval constraints.

## 2026-11-23 implementation checkpoint — monthly attendance responsive acceptance

- Added a separate Playwright browser acceptance scenario for the Staff Attendance monthly summary at 390px mobile, 768px tablet and 1280px desktop. It verifies no page-level horizontal overflow, the month selector and CSV action remain visible, and the table uses contained horizontal scrolling only where the viewport requires it.
- Frontend CI [45146424378](https://github.com/TheSumitNain/school-management-system/actions/runs/45146424378) **PASS** (TypeScript, production build and full Playwright browser suite) and Backend CI [45146424383](https://github.com/TheSumitNain/school-management-system/actions/runs/45146424383) **PASS** (ephemeral PostgreSQL migrations, Go/PostgreSQL integration suite and go vet) on commit `91807957`.
- No persistent database migration or data change. Staff Management remains subject to the consolidated final browser acceptance and remaining security review. Bulk Import and staff document storage remain deferred under their existing approval constraints.

## 2026-11-23 implementation checkpoint — strict leave and holiday date validation

- Centralized staff leave/holiday date parsing: strict canonical `YYYY-MM-DD`, valid calendar dates only, and rejection of year zero (which Go can parse but PostgreSQL `date` does not represent). Applied it to leave request creation, leave request date filters, holiday range reads and holiday creation/updates.
- Moved live permission checks ahead of user-supplied date/field validation for leave request creation and holiday reads/writes, preserving school-scoped transaction behavior for mutations. Added regression coverage for year-zero and non-canonical dates.
- Backend CI [45147539725](https://github.com/TheSumitNain/school-management-system/actions/runs/45147539725) **PASS** (ephemeral PostgreSQL migrations, full Go/PostgreSQL integration suite and go vet) on commit `b8da3ede`.
- No persistent database migration or data change. Staff Management remains subject to the consolidated final browser acceptance and remaining security review. Bulk Import and staff document storage remain deferred under their existing approval constraints.

## 2026-11-23 implementation checkpoint — responsive staff profile navigation

- Added browser acceptance for the employee profile dialog and its eight permission-visible sections at 390px mobile, 768px tablet and 1280px desktop. It verifies the dialog remains inside the viewport, the page has no horizontal overflow, narrow layouts contain section navigation in its own horizontal scroller, and Personal Details remains reachable.
- Frontend CI [45148105892](https://github.com/TheSumitNain/school-management-system/actions/runs/45148105892) **PASS** (TypeScript, production build and full Playwright browser suite) and Backend CI [45148105810](https://github.com/TheSumitNain/school-management-system/actions/runs/45148105810) **PASS** (ephemeral PostgreSQL migrations, full Go/PostgreSQL integration suite and go vet) on commit `d3d613be`.
- No persistent database migration or data change. Staff Management remains subject to the consolidated final browser acceptance and remaining security review. Bulk Import and staff document storage remain deferred under their existing approval constraints.

## 2026-11-23 implementation checkpoint — leave and substitution validation and permission acceptance

- Leave-request and substitution date filters now validate strict calendar dates, paired range endpoints and chronological order before SQL date casts; substitution creation rejects non-canonical dates and year zero.
- Substitution authorization is evaluated before request input validation. PostgreSQL integration regressions protect this ordering for both list and create operations.
- Browser acceptance now covers substitution read-only access (view-only, no assign/cancel controls or timetable fetch) and Leave & Holidays responsive layouts at mobile, tablet and desktop widths.
- Frontend CI [45168421521](https://github.com/TheSumitNain/school-management-system/actions/runs/45168421521) **PASS** with 92 Playwright tests; Backend CI [45169195285](https://github.com/TheSumitNain/school-management-system/actions/runs/45169195285) **PASS** including PostgreSQL integration and `go vet`.
- No persistent database changes. Final Staff Management acceptance is still in progress; Bulk Import and staff document storage remain deferred pending the previously stated design/approval requirements.

## 2026-11-23 implementation checkpoint — attendance read-only browser acceptance

- Added browser regression coverage proving attendance-read-only users cannot mark new records, update existing records, or submit bulk attendance; the UI disables write controls and sends no write requests.
- Frontend CI [45169926822](https://github.com/TheSumitNain/school-management-system/actions/runs/45169926822) **PASS** with the production build and full Playwright suite. Backend validation work remains under separate CI verification.

## 2026-11-23 implementation checkpoint — strict staff record dates and responsive report acceptance

- Certifications and previous-employment date fields now use strict canonical calendar-date validation for both create and update. Year zero, malformed/nonexistent dates and reversed ranges are rejected before PostgreSQL casts; year-one dates are handled correctly, including optional certification issue/expiry comparisons.
- Attendance date and month inputs reject year zero and non-canonical formats. Handler, service and repository layers now agree that year-one calendar values are valid.
- Staff profile joining-date bounds are consistent across create and edit: year 1 or later, no more than one year ahead.
- Added mobile/tablet/desktop browser checks for Substitutions and the school-wide Workload Report, plus read-only attendance and substitution permission acceptance.
- Frontend CI [45171132153](https://github.com/TheSumitNain/school-management-system/actions/runs/45171132153) **PASS**; Backend CI [45172378554](https://github.com/TheSumitNain/school-management-system/actions/runs/45172378554) **PASS** (PostgreSQL migrations/integration and `go vet`) on `617c235e`.
- No persistent DB changes. Profile-only onboarding/Bulk Import remain gated on the identity-schema design and approval; document storage remains deferred pending an external storage selection/purchase and explicit approval.

## 2026-11-23 implementation checkpoint — teacher profile timetable responsive acceptance

- Added mobile/tablet/desktop browser coverage for the teacher-specific Workload & Timetable tab inside the employee profile. It verifies the profile stays within the viewport and timetable/report tables scroll within their own containers.
- Frontend CI [45172972979](https://github.com/TheSumitNain/school-management-system/actions/runs/45172972979) **PASS**; Backend CI [45172973009](https://github.com/TheSumitNain/school-management-system/actions/runs/45172973009) **PASS** on `93da54e6` (PostgreSQL integration and `go vet` included).
- No persistent DB changes. Schema-bound profile fields and the previously deferred identity/document-storage capabilities remain subject to their approval gates.


## 2026-11-24 implementation checkpoint — credential handoff and date-stable browser acceptance

- The one-time credential handoff now clears after both successful copy and **Do this later**; Playwright covers both creation paths.
- Staff substitution, leave and holiday browser scenarios derive calendar dates from the current IST school date. The substitution database-guard integration fixture selects the next Monday in IST to keep its future-cover assertion valid over time.
- Backend CI [45315575893](https://github.com/TheSumitNain/school-management-system/actions/runs/45315575893) **PASS** and Frontend CI [45315575878](https://github.com/TheSumitNain/school-management-system/actions/runs/45315575878) **PASS** (93 Playwright tests) on checkpoint `3c9b6d57`.
- These improvements do not close the identity-schema approval gate, document-storage deferral or consolidated final Staff Management acceptance. No persistent database was changed.


## 2026-11-24 design checkpoint — staff identity and import contract consistency

- Clarified the proposal-only staff identity model: operational Staff Type is teaching/non-teaching; `unclassified` is temporary migration reconciliation only and is never teaching-eligible. Employment Type values are aligned to the product list.
- Added school-scoped designation and department references with saved display-label snapshots. Master renames do not silently rewrite historical employee labels; explicit reassignment refreshes the snapshot. New selections use active school-managed master values.
- Hardened the future CSV bulk-import contract: read-only preview, actor/school/preview-bound expiring confirmation, revalidation and duplicate checks inside the all-or-nothing write transaction, idempotent batch keys, bounded parsing and safe treatment of imported cell content.
- These remain design-only requirements. Profile-only onboarding and Bulk Import are still blocked pending explicit schema/product approval. No migration, runtime code or persistent database was changed.


## 2026-11-24 implementation checkpoint — permission-scoped Staff workspace entry

- The Staff workspace navigation now appears for users who have a relevant staff-specific read capability (attendance, leave/holidays, substitutions, academic assignments or timetable workload), as well as staff directory readers and staff creators. The page opens directly on the first permitted workspace; directory, overview metrics, reports and ID cards remain hidden without `users.read`.
- The staff directory query is disabled when `users.read` is absent, preventing an unauthorized `/school/staff` request from a user who only has access to a separate staff workspace. Added Playwright acceptance for attendance-only access, including no directory request and no directory/overview controls.
- Frontend CI [45318837352](https://github.com/TheSumitNain/school-management-system/actions/runs/45318837352) **PASS**: TypeScript, design-token check, production build and **94 Playwright tests**. Backend CI [45318837314](https://github.com/TheSumitNain/school-management-system/actions/runs/45318837314) **PASS**: migrations, Go/PostgreSQL integration suite and `go vet`.
- No database migration or persistent database change. `main` remains untouched; identity-schema approval gates and the previously agreed document/photo deferral remain in force.


## 2026-11-24 follow-up — read-only leave workspace isolation

- Added a leave-only role acceptance case: a user with `staff.leave.read` can open Leave & Holidays and view applications without receiving Staff Directory or overview access and without triggering `/school/staff`.
- Finalized permission isolation for Staff workspace entry: substitution management is not exposed as a standalone entry capability unless the user can also read staff records; cached staff-directory data is suppressed whenever `users.read` is absent, and directory errors are not surfaced in create-only views.
- Frontend CI [45319733688](https://github.com/TheSumitNain/school-management-system/actions/runs/45319733688) **PASS**: production build and **95 Playwright tests**. Backend CI [45319733387](https://github.com/TheSumitNain/school-management-system/actions/runs/45319733387) **PASS**: PostgreSQL integration, full Go tests and `go vet`.
- No database migration or persistent data change; `main` remains untouched.


## 2026-11-24 implementation checkpoint — report date and CSV download reliability

- Staff attendance CSV object URLs now remain available through the browser download handoff before cleanup, matching the other staff report exporters. The operational reports default month now derives from the shared Asia/Kolkata school-date helper rather than a hard-coded fallback year.
- Frontend CI [45320435562](https://github.com/TheSumitNain/school-management-system/actions/runs/45320435562) **PASS**: production build and 95 Playwright tests. Backend CI [45320435534](https://github.com/TheSumitNain/school-management-system/actions/runs/45320435534) **PASS**: full Go/PostgreSQL integration and `go vet`.
- No schema migration or persistent database change.


## 2026-11-24 follow-up — consolidated Staff Management CI and leave eligibility acceptance

- Frontend CI [45323508729](https://github.com/TheSumitNain/school-management-system/actions/runs/45323508729) **PASS** on `59b7a82f3a81ba1ca89db753dbc8794d9b5318f2`: TypeScript, Vite production build and **98 Playwright browser tests**. The three latest leave-request acceptance cases verify that managers without Staff Directory read access receive a safe selection gate, only active staff with `profile_complete === true` are selectable, and an empty eligible-staff set produces a clear empty state rather than a broken form.
- Backend CI [45323508810](https://github.com/TheSumitNain/school-management-system/actions/runs/45323508810) **PASS** on the same commit: full Go tests, ephemeral PostgreSQL integration suite and `go vet`.
- No persistent database migration or data change. `main` remains untouched. Profile-only onboarding/Bulk Import, external document storage and other previously recorded approval-gated work remain deferred.


## 2026-11-24 implementation checkpoint — employee profile record isolation

- Added delayed-response Playwright coverage for Qualifications & Experience proving that qualifications, certifications and previous-employment history from one employee never flash in the next employee's profile while their requests are pending.
- Added PostgreSQL integration coverage for same-school employee ownership boundaries: listing another employee's qualification, certification or experience returns no records, and updating another employee's record by ID is rejected.
- Frontend CI [45356454122](https://github.com/TheSumitNain/school-management-system/actions/runs/45356454122) **PASS** with TypeScript, Vite production build and **118 Playwright tests**. Backend CI [45356977023](https://github.com/TheSumitNain/school-management-system/actions/runs/45356977023) **PASS** with full Go tests, ephemeral PostgreSQL integration and `go vet`.
- No migration, seed, persistent database or application data changed. Phase 4 leave-policy approval and Phase 6 identity-schema approval gates remain open; document storage and sensitive personal-field collection remain deferred.


## 2026-11-24 implementation checkpoint — permission override audit history

- Fixed the staff audit-history query so `user_permission_override` events are included for the target employee using the target principal ID, while retaining the school-scoped filter.
- Added PostgreSQL integration fixtures and assertions for both permission-override set and remove events. The change contains no schema migration or persistent database change.
- Backend CI [45384692873](https://github.com/TheSumitNain/school-management-system/actions/runs/45384692873) **PASS** on `9d77be79745e99787b885c9736b3db778ec72813` (full Go tests, PostgreSQL integration and `go vet`). The previously completed frontend CI [45383871353](https://github.com/TheSumitNain/school-management-system/actions/runs/45383871353) **PASS** on `66af8c6adb08d6937f1abf13d50f1d7e9a7f3e14`; this backend-only change does not alter frontend code.
- Phase 4 leave-policy approval and Phase 6 identity-schema approval remain open. No persistent database or application data was changed.


## 2026-11-24 implementation checkpoint — staff record Unicode length parity

- Staff qualification, certification and employment-history text validation now counts Unicode code points consistently across Go service validation and frontend local validation. Browser input limits allow supplementary-plane characters up to the backend's equivalent character limit rather than truncating emoji/supplementary Unicode by UTF-16 code units.
- Backend regression tests cover 120/121 Unicode-character credential references and certification IDs on create/update, with invalid records rejected before repository writes. Frontend browser acceptance exercises 120-character Unicode credential values.
- Backend CI [45392293745](https://github.com/TheSumitNain/school-management-system/actions/runs/45392293745) **PASS**: migrations, full Go/PostgreSQL integration tests and `go vet`. Frontend CI [45392293732](https://github.com/TheSumitNain/school-management-system/actions/runs/45392293732) **PASS**: TypeScript/design-token checks, Vite production build and Playwright browser acceptance suite.
- No schema migration or persistent database/application-data change. Phase 4 leave-policy approval, Phase 6 identity-schema approval, and the previously agreed external document-storage deferral remain open; `main` remains untouched.

## 2026-11-24 implementation checkpoint — staff profile email validation

- Staff profile create/update now share an application-level email validator: optional blank values remain valid; supplied values must be 5–254 Unicode code points, contain exactly one `@`, contain no whitespace, and have a non-empty dotted domain. This matches the frontend's email-format rule and 254-character cap while remaining stricter than the database's basic storage constraint.
- Added service regression coverage for valid 254-character Unicode email values, malformed/over-limit values, and create/update repository-call boundaries.
- Backend CI [45401808973](https://github.com/TheSumitNain/school-management-system/actions/runs/45401808973) **PASS** on `22977d39356d0df4c4e04b5cb44743c393e6306e`: migrations, full Go/PostgreSQL integration tests and `go vet`.
- No schema migration or persistent database/application-data change. Phase 4 leave-policy approval, Phase 6 identity-schema approval, and external document-storage deferral remain open; `main` remains untouched.


## 2026-11-24 implementation checkpoint — staff profile email browser parity

- Tightened the frontend browser acceptance coverage for malformed email components (consecutive dots, trailing domain dot, and leading domain-label hyphen), accepted the shortest supported address, accepted a Unicode address, and verified a 254-code-point Unicode email is not truncated by the input limit.
- The frontend uses a text input with an email keyboard hint so browser-native ASCII email validation does not reject Unicode values that the shared backend/frontend validator accepts. The backend validator comment now accurately describes it as stricter than the database storage constraint.
- Frontend CI [45403612085](https://github.com/TheSumitNain/school-management-system/actions/runs/45403612085) **PASS** on `606ff51b5af809f0ceb1eadef13bf77b6ab6d995`: TypeScript, Vite production build and full Playwright browser acceptance suite. Backend CI [45403916189](https://github.com/TheSumitNain/school-management-system/actions/runs/45403916189) **PASS** on `5c5f91c75a6db42f1863dfad94a8396413580a3d`: ephemeral database migrations, full Go tests including PostgreSQL integration and `go vet`.
- No schema migration or persistent database/application-data change. Phase 4 leave-policy approval, Phase 6 identity-schema approval, and external document-storage deferral remain open; `main` remains untouched.


## 2026-11-24 implementation checkpoint — optional staff email clearing

- Added a PostgreSQL integration regression to update an existing employee profile with a blank optional email and verify the database stores SQL `NULL` while the API model returns an empty string. This protects the profile editor's ability to remove a previously saved email without violating the staff profile constraint.
- Backend CI [45404634591](https://github.com/TheSumitNain/school-management-system/actions/runs/45404634591) **PASS** on `6454bb9779254cc1a2619cbb4870f3f3630e73c7`: all migrations, full Go tests including PostgreSQL integration and `go vet`.
- No schema migration or persistent database/application-data change. Phase 4 leave-policy approval, Phase 6 identity-schema approval, and external document-storage deferral remain open; `main` remains untouched.

## 2026-11-24 implementation checkpoint — optional staff email and employment-status validation

- Added a PostgreSQL integration regression proving a new staff profile may omit optional email: storage uses SQL `NULL` while the returned API model exposes an empty string. Added a Playwright regression proving the profile editor can clear a previously saved email.
- Tightened profile updates to require an explicit `employment_status` (`active` or `inactive`) instead of silently defaulting an omitted value to `active`. This prevents incomplete update payloads from unintentionally changing an inactive employee's employment state. Added a service regression proving missing status is rejected before repository writes.
- Frontend CI [45405411349](https://github.com/TheSumitNain/school-management-system/actions/runs/45405411349) **PASS** on `ef58bb0f984baa9edd6a43037d7112bd2d1c4efe`. Backend CI [45405803945](https://github.com/TheSumitNain/school-management-system/actions/runs/45405803945) **PASS** on `b3d73d6d1f17b3ab0e6407289ca3ad4b54c65a91`; Backend CI [45406177450](https://github.com/TheSumitNain/school-management-system/actions/runs/45406177450) **PASS** on `c848ae65f8604fab545bf75b126fad67dbd40d06`, including all migrations, full Go/PostgreSQL integration tests and `go vet`.
- No schema migration or persistent database/application-data change. Phase 4 leave-policy approval, Phase 6 identity-schema approval, and external document-storage deferral remain open; `main` remains untouched.

## 2026-11-24 implementation checkpoint — school-local joining-date validation

- Staff profile creation and update now validate the optional joining date as a calendar date in `Asia/Kolkata`, with a one-year-ahead limit and a leap-day-safe anniversary boundary. This removes dependence on the backend host's local timezone and avoids comparing a date-only value against a time-of-day timestamp.
- The staff form's date picker now disables dates beyond the same school-local one-year limit, and create/edit submission validation places an out-of-range date error under the Joining date field. The update API and mutation types now require an explicit `employment_status`, matching backend validation.
- Added deterministic backend boundary tests for the school-local date transition and leap-day clamp, plus Playwright coverage that dates beyond the supported year are disabled. Backend CI [45408217416](https://github.com/TheSumitNain/school-management-system/actions/runs/45408217416) **PASS**: all migrations, full Go/PostgreSQL integration tests and `go vet`. Frontend CI [45407819629](https://github.com/TheSumitNain/school-management-system/actions/runs/45407819629) **PASS**: TypeScript, Vite production build and full Playwright browser acceptance suite.
- No schema migration or persistent database/application-data change. Phase 4 leave-policy approval, Phase 6 identity-schema approval, and external document-storage deferral remain open; `main` remains untouched.


## 2026-11-25 follow-up — staff profile date parity and credential privacy

- Staff profile create and edit now share the same Asia/Kolkata calendar-date validator for the optional joining date, including the one-year-ahead limit and leap-day-safe boundary. The update path no longer relies on the backend host's local clock. No database migration or persistent data change.
- Added explicit handler regression assertions that seeded password hashes are absent from staff-create and staff-directory responses.
- Backend CI [45534647049](https://github.com/TheSumitNain/school-management-system/actions/runs/45534647049) **PASS** on eb863eb2bbf888a08f9ac53fc4f166c2ac13e3dc, including migrations, full Go/PostgreSQL integration tests and go vet.
- Existing Phase 4 leave-policy and Phase 6 identity-schema approvals remain outstanding; sensitive personal fields, Payroll and external document/photo storage remain deferred. main remains untouched.

## 2026-11-25 follow-up — Edit Staff HTTP acceptance

- Added direct backend handler regression coverage for Edit Staff profile updates: authenticated actor/school/target propagation, complete profile payload mapping, date-only parsing, safe response allowlist and malformed joining-date rejection without a service call.
- Backend CI [45535081221](https://github.com/TheSumitNain/school-management-system/actions/runs/45535081221) **PASS** on `9eb6150429718d559f88933c04c7487181af78d9`, including migrations, full Go/PostgreSQL integration tests and `go vet`.
- No schema or persistent data change. Leave-policy and identity-schema approvals remain open; document/photo storage remains deferred; `main` remains untouched.

## 2026-11-25 follow-up — Staff account lifecycle transaction and isolation regressions

- Added PostgreSQL integration regressions proving staff profile updates roll back when their audit insert fails, reject cross-school targets without mutation, and reject duplicate employee codes atomically without a success audit event.
- Added lifecycle rollback regressions for username changes, password resets, account disable and account re-enable. Each forces the corresponding audit insert to fail and verifies the account/principal state, token version, password state and active refresh-session state remain unchanged.
- Added an inactive-employment guard regression: a disabled login cannot be re-enabled while its employee profile is inactive. Added cross-school lifecycle coverage and nil-dependency safety checks for credential lookup/password operations; handler coverage verifies incomplete or inactive employee profiles map to HTTP 409.
- The initial run exposed a malformed dollar-quote delimiter in the staff-profile audit-trigger test. Replaced it with a named PL/pgSQL dollar-quote delimiter in commit `c4345e9f2d01ed2bc7115d2606c6c3f0792b4c20`.
- Backend CI [45537146943](https://github.com/TheSumitNain/school-management-system/actions/runs/45537146943) **PASS** on `c4345e9f2d01ed2bc7115d2606c6c3f0792b4c20`: all migrations, full Go tests including PostgreSQL integration, and `go vet`.
- These are regression-test and test-fixture changes; no schema migration or persistent school data change. Leave-policy and identity-schema approvals remain open; document/photo storage remains deferred and excluded from the Staff Management completion estimate. `main` remains untouched.


## 2026-11-25 follow-up — qualification/certification verification-state integrity

- Strengthened the PostgreSQL integration regression by explicitly submitting forged `verification_status: "verified"` values on both qualification and certification create and update operations. The repository must return newly created records as `pending` and preserve the existing `pending` state after edits.
- Backend CI [45540370935](https://github.com/TheSumitNain/school-management-system/actions/runs/45540370935) **PASS** on `6f21d439daa010cd997ee0dc60e90d380d87e66a`: full migration chain, Go tests including PostgreSQL integration and `go vet`.
- This is regression-test hardening; no production behavior change, schema migration or persistent data change. A verification/approval workflow and archive/delete policy remain undefined and are not being enabled without an explicit permission and retention decision. Document/photo storage remains deferred and excluded from the Staff Management completion estimate. `main` remains untouched.


## 2026-11-25 follow-up — staff leave validation and API error contract

- Added holiday-calendar service validation tests for the 366-day maximum, invalid/reversed/missing dates, year zero, and repository non-invocation on invalid input; valid school-scoped filters are forwarded unchanged.
- Added leave-handler tests for stable 400/403/404/409/500 responses and for suppressing internal database error details from client responses.
- Backend CI [45601046350](https://github.com/TheSumitNain/school-management-system/actions/runs/45601046350) **PASS** on `53a31c317a72af379b10d71fe6beb7672f842bf5`: full migrations, Go/PostgreSQL integration tests and `go vet`.
- Regression-test changes only; no schema or persistent database changes. Leave balances, accrual and carry-forward remain blocked on explicit school policy approval. Document/photo storage remains deferred and excluded from the Staff Management completion estimate; `main` remains untouched.


## 2026-11-25 follow-up — leave decision payload and holiday-manager access

- Fixed chunked/unknown-length leave decision request parsing so approval/rejection comments are not dropped; added a handler regression.
- Aligned the holiday calendar GET route with the existing frontend permission model: either `staff.holidays.read` or `staff.holidays.manage` may reach the handler. Repository checks continue to distinguish active-only reads from inactive-record management access. Added route-level regression coverage for manage-only access.
- Backend CI [45602173749](https://github.com/TheSumitNain/school-management-system/actions/runs/45602173749) **PASS** on `42ca6cf7709a742dd53029c284cae5c25d671a7c`: full migrations, Go/PostgreSQL integration tests and `go vet`.
- No persistent database change. Leave entitlement policy remains approval-gated; document/photo storage remains deferred and excluded from the Staff Management completion estimate. `main` remains untouched.


## 2026-11-25 follow-up — staff audit history lifecycle and immediate refresh

- Audit-history coverage now includes account disabled/enabled, username updated, password reset/changed, role assigned/revoked and individual permission override set/removed events. PostgreSQL integration fixtures mirror the production metadata needed for school-scoped target resolution; Playwright verifies the corresponding event labels.
- Fixed stale open audit-history panels after account/profile/credential changes, qualification/certification/experience mutations, role assignment/removal and permission-override save/removal. These mutations now invalidate the selected employee's audit-history query; browser regressions verify role and override changes trigger a fresh history read.
- Frontend CI [45617925032](https://github.com/TheSumitNain/school-management-system/actions/runs/45617925032) **PASS**: TypeScript, Vite build and full Playwright suite. Backend CI [45618359896](https://github.com/TheSumitNain/school-management-system/actions/runs/45618359896) **PASS**: all migrations, full Go/PostgreSQL integration suite and `go vet`.
- No schema or persistent data change. Existing leave-policy, employee identity-schema and qualification/certification approval/retention decisions remain explicit product gates. Document/photo storage remains deferred and excluded from the completion estimate; `main` remains untouched.


## 2026-11-25 follow-up — leave decisions refresh staff audit history

- Successful staff leave request creation, approval/rejection and cancellation now invalidate employee audit-history queries, so the History & Activity panel cannot keep recently cached leave events after a profile is reopened.
- Added Playwright coverage for opening a staff member's history, approving their pending leave request, reopening the profile and asserting that audit history is fetched again.
- Backend CI [45619016333](https://github.com/TheSumitNain/school-management-system/actions/runs/45619016333) **PASS**: complete migration chain, Go/PostgreSQL integration suite and `go vet`. Frontend CI [45619016246](https://github.com/TheSumitNain/school-management-system/actions/runs/45619016246) **PASS**: TypeScript, Vite build and complete Playwright suite.
- No schema or persistent data change. Leave entitlement policy remains approval-gated; document/photo storage remains deferred and excluded from Staff Management completion estimates; `main` remains untouched.


## 2026-11-25 follow-up — staff qualification, certification and experience transaction rollback

- Added direct PostgreSQL failure-injection coverage for all six qualification/certification/experience repository write paths (create and update). If the matching audit event cannot be inserted, the operation must fail atomically: create leaves no row behind, while update retains the original field values.
- Backend CI [45627964262](https://github.com/TheSumitNain/school-management-system/actions/runs/45627964262) **PASS** on `4c07ed148cd939add6dffca03635c67f8fb6a53e`, including full migrations, Go/PostgreSQL integration tests and `go vet`.
- This is regression-test hardening only; no production code or schema migration changed. Verification approval and archive/retention policy remain undefined product decisions and are not enabled. Document/photo storage remains deferred and excluded from the completion estimate; `main` remains untouched.


## 2026-11-25 follow-up — leave request creation transaction regression

- Added a PostgreSQL failure-injection test for staff leave request creation. When the required `staff.leave.requested` audit event cannot be inserted, the transaction must leave neither a request row nor an audit row. Existing integration coverage already verifies rollback for decisions, cancellation and holiday creation.
- Backend CI [45630342631](https://github.com/TheSumitNain/school-management-system/actions/runs/45630342631) **PASS** on `c9ee6e8671b0fcf3faa76fa2ec0aa02fb58a68af`: all migrations, full Go/PostgreSQL integration tests and `go vet`.
- Test-only hardening; no production code or schema migration changed. School leave quotas, accrual and carry-forward remain approval-gated; `main` remains untouched.


## 2026-11-25 follow-up — leave-type audit transaction regressions

- Added PostgreSQL failure-injection checks for leave-type creation and update. Both operations must roll back when their required audit event fails; the new type must not persist, the original type must remain unchanged, and no false audit event may be committed.
- Backend CI [45631108229](https://github.com/TheSumitNain/school-management-system/actions/runs/45631108229) **PASS** on `67267c6a7c2b5f9c4fc240d6df34fe0c0148b85c`: full migrations, Go/PostgreSQL integration suite and `go vet`.
- Test-only hardening; no production code or schema migration changed. School leave entitlement rules remain approval-gated; `main` remains untouched.


## 2026-11-25 follow-up — attendance correction audit rollback

- Added PostgreSQL regression coverage for an audit insert failure during individual attendance correction. The prior attendance status must remain unchanged and no additional `school.staff_attendance.updated` audit event may commit. This complements existing single-mark and bulk-mark rollback tests.
- Backend CI [45632375019](https://github.com/TheSumitNain/school-management-system/actions/runs/45632375019) **PASS** on `236eac8c11764f9e12a3057ab3c08e29c2d629f1`: all migrations, full Go/PostgreSQL integration suite and `go vet`.
- Test-only hardening; no production behavior or schema change. `main` remains untouched.


## 2026-11-25 follow-up — holiday update audit rollback

- Extended the holiday audit-failure regression to cover both create and update. A failed update audit must leave the existing holiday's date and name intact and must not append a false success event; failed creation must leave no partial holiday row or audit event.
- Backend CI [45633050577](https://github.com/TheSumitNain/school-management-system/actions/runs/45633050577) **PASS** on `27bea4e68dbdf6bb2e4c5997d9f602d3b3523dbc`: migrations, full Go/PostgreSQL integration tests and `go vet`.
- Test-only hardening; no production behavior or schema change. `main` remains untouched.


## 2026-11-25 follow-up — leave creation and cancellation history refresh

- Extended browser acceptance coverage beyond leave decisions: after creating a pending request and after cancelling it, reopening the employee profile must trigger a fresh History & Activity read. The test confirms both invalidation paths work through the UI.
- Backend CI [45634722560](https://github.com/TheSumitNain/school-management-system/actions/runs/45634722560) **PASS** and Frontend CI [45634722478](https://github.com/TheSumitNain/school-management-system/actions/runs/45634722478) **PASS** on `117b25a6ec0820d0371fdf7c7cafda79b305c5c0`.
- Test-only hardening; no production behavior or schema change. Leave entitlement policy remains approval-gated; `main` remains untouched.


## 2026-11-25 follow-up — completed substitution cancellation enforced by backend

- Consolidated audit found that the Substitutions UI correctly hides cancellation for past/completed cover dates, but the repository cancellation operation previously accepted any active row. A caller with the manage permission could bypass the UI and cancel historical coverage.
- The repository now locks and checks the target record using the Asia/Kolkata school date and rejects cancellation of completed covers with a stable conflict response. The update itself repeats the date predicate to keep the write condition authoritative; cancelled and unknown records retain the existing not-found behavior.
- Added PostgreSQL integration coverage proving a past substitution remains active and retained when cancellation is attempted. Existing browser acceptance already verifies that completed covers show no cancellation action.
- Backend and Frontend CI are pending for the new code checkpoint; do not mark this fix verified until both complete successfully.
- No schema migration or persistent database change. `main` remains untouched.

## 2026-11-26 — Leave and substitution result-set capacity checkpoint

- Removed the former 1,000-row SQL caps from the school-scoped Staff Leave Requests and Substitution History queries. The APIs no longer silently return an incomplete result set when a date/filter combination exceeds that threshold.
- Backend CI [45648554311](https://github.com/TheSumitNain/school-management-system/actions/runs/45648554311) **PASS** on `5304b86609762741b500046e730e91c874a6bb81`: migrations, Go tests including PostgreSQL integration tests, and `go vet` passed.
- This is a capacity/truncation correction, **not** server-side pagination. Bounded Leave/Substitution pages with total counts and complete all-pages CSV/report export remain open; do not describe these workflows as fully scalable until those are implemented and verified.
- `main` remains untouched. No schema migration or persistent database change was made.



## 2026-11-26 follow-up — read-only leave/holiday permissions and substitution tenant boundary

- Added browser acceptance for leave-read-only and holiday-read-only principals. Both can reach the permitted workspace without triggering Staff Directory requests; mutation actions are absent for these read-only principals.
- Frontend CI [45745435651](https://github.com/TheSumitNain/school-management-system/actions/runs/45745435651) **PASS** with TypeScript, production build and the full Playwright suite. Backend CI [45745435658](https://github.com/TheSumitNain/school-management-system/actions/runs/45745435658) **PASS**.
- Added PostgreSQL integration assertions using a School Admin with home-school substitution permissions: cross-school create, cancel and list attempts must all return access denied. A separate test covers foreign-school authorization before input/record handling.
- Backend CI [45746067897](https://github.com/TheSumitNain/school-management-system/actions/runs/45746067897) **PASS**: full migrations, Go/PostgreSQL integration suite and `go vet`.
- These are regression-test improvements, not a claim that Staff Management is complete. Identity-schema approval for onboarding/bulk import, school policy approval for leave entitlements, document-storage approval and authenticated School Admin browser sign-off remain outstanding. `main` remains untouched.



## 2026-11-26 follow-up — staff record and attendance write isolation

- Added cross-tenant regression assertions for Qualification, Certification and Experience reads/creates/updates, including database row-count checks after rejected writes. Backend CI [45746562607](https://github.com/TheSumitNain/school-management-system/actions/runs/45746562607) **PASS**.
- Added forged-school-ID tests for single attendance mark, bulk mark and attendance update/correction. The existing daily/monthly read isolation tests remain in place; rejected bulk writes are verified to leave no rows. Backend CI [45746893796](https://github.com/TheSumitNain/school-management-system/actions/runs/45746893796) **PASS**.
- Both CI runs execute the complete migration chain, Go/PostgreSQL integration suite and `go vet`. These are test-only tenant-isolation improvements, not production behavior changes.
- Staff Management remains in progress pending remaining workflow audit and authenticated School Admin browser sign-off. `main` remains untouched.


## 2026-11-26 follow-up — operational report refresh and account/profile audit rollback

- Qualifications and Experience report Refresh now invalidates the correct filter-specific query cache and returns to page one. Browser acceptance covers the reduced-total case (50 rows after a prior 51-row result), confirms the last valid row remains visible, the removed row is absent, pagination is hidden and the first-page API request is repeated. Frontend CI [45757876613](https://github.com/TheSumitNain/school-management-system/actions/runs/45757876613) **PASS** on `88ed91af`.
- Added PostgreSQL failure injection for staff account/profile onboarding: failure to write `staff.account.created` must roll back the user and profile rows and leave no success audit record. Backend CI [45758112429](https://github.com/TheSumitNain/school-management-system/actions/runs/45758112429) **PASS** on `8468f1ad`, including full migrations, PostgreSQL integration tests and `go vet`.
- No schema migration or persistent database change. These checks do not resolve the separately approved/deferred items (identity-schema/Bulk Import, leave entitlement policy, sensitive personal fields, Payroll, private document/photo storage) or replace authenticated School Admin browser sign-off. `main` remains untouched.


## 2026-11-26 clarification — Leave and Substitution pagination status

- The earlier note that bounded Leave/Substitution pages were still open is superseded by the current code and existing PostgreSQL tests. Both workflows already have database-backed pagination: a school-scoped count query plus stable ordered `LIMIT/OFFSET`, with 1–100 page-size bounds and offset-overflow validation. The frontend uses 50-row pages and clamps page selection when totals shrink.
- Leave integration test `TestStaffLeaveRequestPaginationPostgresIntegration` covers page boundaries, filtered results, total counts, empty pages, date filters and cross-school denial. Substitution workflow integration covers first, second, empty and filtered pages plus cross-school denial. Handler/service tests cover pagination metadata, filter forwarding and invalid values.
- Both Substitution History and Leave Requests have complete all-pages CSV exports. Leave export fetches every matching page in bounded batches, validates pagination metadata and preserves its privacy allowlist; this was implemented and browser-verified in the 2026-11-26 Leave/Substitution pagination checkpoint recorded at the top of this roadmap. No schema migration or persistent data change; `main` remains untouched.


## 2026-11-26 follow-up — Staff Directory cross-school read regression

- Added PostgreSQL integration coverage proving a School Admin cannot use a forged foreign school ID to read either a paginated Staff Directory page or its aggregate directory summary. The page test also verifies the denied call returns no page; the summary test verifies no summary is returned.
- Backend CI [45759038621](https://github.com/TheSumitNain/school-management-system/actions/runs/45759038621) **PASS** on `5aeb16784a5f31ea5fa96a9c7f737ef7e9ff0bb6`: full migration chain, complete Go suite including PostgreSQL integration tests, and `go vet`.
- These are test-only defense-in-depth checks. Staff HTTP handlers obtain school scope from authenticated middleware context rather than client-supplied school IDs; repository tests protect against future internal callers passing a forged scope. No schema or persistent data change. `main` remains untouched.
- Staff Management remains in progress: authenticated School Admin browser acceptance/sign-off is still required, along with the previously documented approval-gated items. This checkpoint does not declare the module complete.


## 2026-11-26 follow-up — Staff Account listing cross-school regression

- Added PostgreSQL integration coverage proving a valid School Admin cannot pass a forged foreign school ID to the legacy Staff Account Listing repository operation; the call must return `ErrRolePermissionDenied` and no listing. This complements the paginated Directory and aggregate Summary forged-scope tests.
- Backend CI [45759426503](https://github.com/TheSumitNain/school-management-system/actions/runs/45759426503) **PASS** on `c87ecdb780083c5c2d4d7a671dadc2d49ad3d831`: full migration chain, complete Go suite including PostgreSQL integration tests, and `go vet`.
- Test-only defense-in-depth; no production behavior, schema or persistent data changed. Staff Management remains in progress pending authenticated School Admin browser acceptance/sign-off and previously documented approval-gated items. `main` remains untouched.


## 2026-11-26 follow-up — Attendance tenant-scope regression

- Added `TestStaffAttendanceOperationsRejectForeignSchoolScopePostgresIntegration`: a valid School Admin's Daily and Monthly attendance reads, single mark, bulk mark, and update of a home-school attendance record are all attempted with a forged foreign school ID and must be denied. The test also verifies no attendance row is written under the foreign school.
- Backend CI [45759983308](https://github.com/TheSumitNain/school-management-system/actions/runs/45759983308) **PASS** on `88852a78032195283c1ff5297c3fbb5d0ec25620`: full migration chain, complete Go tests including PostgreSQL integration, and `go vet`.
- Adjacent audit review confirmed existing Leave integration coverage for foreign-school list/cancel/holiday operations and audit-failure rollback of leave type, request creation, decisions, cancellation, and holiday writes; Substitution integration coverage already exercises foreign-school create/cancel/list, authorization-before-validation, and concurrent slot serialization. No duplicate tests added for those already-covered paths.
- This is regression-test coverage, not a production-code change. Staff Management remains in progress pending authenticated School Admin browser acceptance/sign-off and documented approval-gated scope. `main` remains untouched.


## 2026-11-26 follow-up — Staff profile and employment-record security review

- Reviewed Staff Profile create/update and account lifecycle integration coverage: same-school authorization, forged foreign-school rejection, profile/account creation atomicity, audit-failure rollback, optional email persistence, inactive-profile login guard, explicit re-enable behavior and refresh-session/token-version handling are covered.
- Reviewed Qualifications, Certifications and Experience repository integration coverage: all six create/update paths write mandatory audit events in the same transaction; injected audit failures roll back each mutation; forged foreign-school list/create/update calls are denied; qualification/certification and experience reports are school-scoped, bounded, paginated and exclude credential references/free-text experience descriptions. Client-supplied verification status is not accepted as authority; records remain pending and edits preserve the existing verification state.
- Reviewed Staff Records HTTP/service validation tests and route permission wiring, plus the Staff Profile History & Activity UI's permission gate, per-employee query key, refresh behavior and stable event pagination. No additional production defect was established in this pass; no duplicate regression tests added.
- Existing backend verification remains green: [CI 45759983308](https://github.com/TheSumitNain/school-management-system/actions/runs/45759983308) **PASS** on `88852a78032195283c1ff5297c3fbb5d0ec25620`; latest frontend acceptance [CI 45757876613](https://github.com/TheSumitNain/school-management-system/actions/runs/45757876613) **PASS** on `88ed91af` (TypeScript, Vite build and Playwright suite). These runs verify their respective code checkpoints, not the later documentation-only commit.
- Verification/archive/retention policy, profile-only onboarding and Bulk Import identity redesign, private document/photo storage, sensitive personal fields, Payroll and leave-balance policy remain deferred or approval-gated as already recorded. Authenticated School Admin browser sign-off remains a separate final gate. `main` remains untouched.

## 2026-11-26 follow-up — Academic assignment tenant scope and audit atomicity

- PostgreSQL integration coverage now rejects forged foreign-school scope for eligible-teacher listing and teacher-subject/class-in-charge assignment list, create and revoke operations.
- Audit-failure injection verifies that both assignment creates roll back their inserted rows and both revokes preserve active assignment state when the mandatory audit event cannot be written. Successful create/revoke paths still produce the four expected audit events.
- Backend CI [45761702269](https://github.com/TheSumitNain/school-management-system/actions/runs/45761702269) **PASS** on `a5725b85fc178f516305db710b470273066f86a7`: full migrations, Go tests including PostgreSQL integration, and `go vet`.
- Test-only defense-in-depth; no schema or persistent data change. `main` remains untouched. Authenticated School Admin browser acceptance/sign-off is still required before Staff Management can be called complete.

## 2026-11-26 follow-up — report-only access and academic-year assignment isolation

- Academic assignment repository integration now verifies foreign Academic Year isolation for Teacher Subject and Class In-charge assignment list/create paths. Backend CI [45762068728](https://github.com/TheSumitNain/school-management-system/actions/runs/45762068728) **PASS** on `ba65b619d53779b84564cdfe47492e75bdaa9976`.
- Staff Reports navigation now appears for users holding report-specific read permissions even when they do not have `users.read`. Directory summary and Qualifications/Experience reports remain protected by their own `users.read` gate. A Playwright regression confirms an Attendance-only user can open the report and fetch attendance without requesting the Staff Directory.
- Backend CI [45762500363](https://github.com/TheSumitNain/school-management-system/actions/runs/45762500363) and Frontend CI [45762500412](https://github.com/TheSumitNain/school-management-system/actions/runs/45762500412) **PASS** on `f5ebe69cab22423344ebcd1c84b76e06b4ede242`; frontend includes TypeScript, production build and full Playwright suite.
- ID Cards and Workload Report were re-audited against existing browser coverage: eligibility and privacy-safe card fields, joining-date timezone, responsive/print behavior, workload aggregation, filtered CSV formula escaping, and missing-year handling are covered. No duplicate tests or unsupported production changes were added.
- No schema or persistent data changes. `main` remains untouched. Authenticated School Admin browser sign-off and previously documented approval-gated scope are still required before Staff Management completion.


## 2026-11-26 — Report-only permission matrix and academic assignment access

- Added separate Playwright browser regressions for `teacher_assignments.read`-only and `class_incharge_assignments.read`-only principals. Each principal can open Reports, sees only its permitted academic-assignment report, and does not trigger the other assignment endpoint.
- Re-checked the report workspace permission gates: Attendance (`staff.attendance.read`), Leave (`staff.leave.read`), academic assignments (their respective read permissions), and Qualifications/Experience (`users.read`). The staff directory remains unloaded for report-only principals without `users.read`.
- Backend CI [45764093965](https://github.com/TheSumitNain/school-management-system/actions/runs/45764093965) **PASS** and Frontend CI [45764093995](https://github.com/TheSumitNain/school-management-system/actions/runs/45764093995) **PASS** on `a39e0c1552ef4951ff2a91ad4141282e7221d167`. Frontend verification includes TypeScript, Vite production build and the complete Playwright browser acceptance suite.
- Workload Report remains separately gated by `timetable.read` and is not conflated with the operational Reports tab. No additional production defect was confirmed in this permission-matrix pass.
- No schema migration or persistent data change. `main` remains untouched. Authenticated School Admin browser sign-off and the previously documented approval-gated scope remain outstanding; Staff Management is not marked complete.


## 2026-11-26 follow-up — report export integrity regressions

- Extended Staff Reports browser acceptance to simulate duplicate qualification record IDs and inconsistent experience-report pagination totals during multi-page CSV export. Both scenarios must abort export, show the existing safe error, and produce no partial download; the existing transient HTTP failure case remains covered.
- Re-checked report SQL tenant predicates and permission authorization: qualification/certification and experience report queries constrain rows by the authenticated school ID, join staff profiles on both principal and school, and exclude credential references/verifier notes or free-text experience descriptions from report payloads.
- No production behavior or schema change in this pass. Backend CI and frontend build/Playwright verification are required on the resulting work commit. main remains untouched; authenticated School Admin browser sign-off and documented approval-gated scope remain outstanding.


## 2026-11-26 follow-up — staff profile update validation batch

- Added service-level regression coverage for profile update normalization and authenticated actor/school/target forwarding, plus invalid employee code, Unicode name/designation limits, mobile number, email, employment status, future joining date, and missing identity/school/target rejection before repository mutation.
- Existing PostgreSQL integration coverage already verifies cross-school update denial, duplicate employee-code handling, optional email clearing, employment/login lifecycle, and transaction rollback when profile audit insertion fails.
- Backend CI must pass before considering this batch verified. Frontend CI from the preceding report-export batch passed. Authenticated School Admin acceptance/sign-off remains outstanding; `main` is unchanged.


## 2026-11-26 follow-up — staff account self-service boundary tests

- Added service regression tests proving a School Admin cannot disable or re-enable their own staff principal through the staff-account lifecycle service.
- Missing actor, school, or target identifiers are rejected before repository calls or temporary-password hashing/repository mutation.
- Existing PostgreSQL lifecycle tests continue to cover cross-school denial, protected peer School Admin accounts, session/token invalidation, and audit-failure rollback. CI verification is required for this added batch; authenticated School Admin acceptance remains pending.


## 2026-11-26 follow-up — legacy staff history access

- Fixed Staff History target verification so account audit history is available to same-school legacy staff accounts even when no `staff_profiles` row exists.
- Kept live `school.audit.read` permission resolution and strict staff-principal/school membership checks; qualification/certification/experience record access continues to require its employee profile target.
- Added PostgreSQL regression coverage for a profile-incomplete staff account and its `staff.account.created` event. Backend CI must pass before this fix is considered verified.


- Follow-up CI caught an overlong legacy-account fixture username; shortened the test fixture to comply with the database's 3–32 character rule.
- Added handler-level regression coverage for malformed, zero, oversized and out-of-range Staff History pagination parameters.


## 2026-11-26 follow-up — staff password reset scope guards

- Added service tests for self-reset and missing actor/school/target IDs; all reject before repository mutation or password hashing.
- Added handler regressions for malformed/zero target principal IDs and missing authenticated school scope; invalid requests never reach the reset service.
- Repository integration coverage continues to enforce same-school target scope, protected School Admin accounts, password/session invalidation and audit rollback. Authenticated School Admin browser acceptance remains outstanding.


## 2026-11-26 follow-up — reject empty staff password hashes

- Hardened `ResetStaffPassword` repository validation so a direct repository caller cannot replace a credential with an empty password hash.
- Added PostgreSQL regression assertions for empty-hash and self-target reset rejection, including preservation of the existing password hash.
- Added service coverage for an empty reset password; it is rejected before repository mutation.


## 2026-11-26 follow-up — role lifecycle and password-reset validation

- Corrected the staff password-reset guard placement so only `ResetStaffPassword` validates the supplied hash; this resolves the CI compile failure before further role work.
- Staff role revocation now rejects self-targets and prevents adding/removing non-admin roles on a protected peer School Admin account.
- Added PostgreSQL regressions for self-revocation and peer School Admin role-mutation denial.
- Cross-school role reads/writes, DENY-over-ALLOW resolution, delegation revocation and transactional audit coverage remain in the integration suite.


## 2026-11-26 follow-up — protected role/override targets and audit timeline

- Permission ALLOW/DENY override writes and deletes now refuse to mutate a protected peer School Admin account.
- PostgreSQL integration coverage verifies peer-admin override rejection and that staff History & Activity exposes both role-assigned and role-revoked audit events using the principal resource identifier.


## 2026-11-26 follow-up — role and override audit atomicity

- Added PostgreSQL failure-injection coverage proving staff role revocation and individual permission override writes roll back when their audit event insert fails.
- The regression checks the role assignment remains active and no permission override row survives the failed transaction.


## 2026-11-26 follow-up — protected School Admin UI

- Staff role assignment and individual permission override panels now detect a target holding the protected `school_admin` role and render existing access as read-only, without assignment, revoke, save, or delete controls.
- Added Playwright coverage asserting a peer School Admin profile exposes neither role nor permission-override mutation controls and issues no mutation requests.
- Backend remains authoritative: repository-level protected-target checks continue to reject direct mutation attempts.

- Follow-up hardening: the role-assignment submit handler now rechecks protected School Admin state as well as the caller's live UI permission, so a stale rendered form cannot initiate an assignment after the protected target state is known.

- Expanded RBAC PostgreSQL regressions: deletion of an existing permission override from a protected peer School Admin is rejected without deleting the row; cross-school role revocation and permission-override deletion are also explicitly denied. This closes delete-path gaps alongside existing create/set/read isolation checks.


## 2026-11-26 follow-up — protected peer School Admin override immutability

- Added PostgreSQL checks that a protected peer School Admin's existing permission override cannot be created, changed, or deleted by School Admin role/permission administration. Rejected update/delete operations must preserve the original effect and reason.
- Added explicit cross-school role revocation and permission-override deletion regression checks.
- Backend CI [45774065525](https://github.com/TheSumitNain/school-management-system/actions/runs/45774065525) **PASS** on `6ae620d3f2cc2b729ca40220614332d7c5d6576e`; frontend CI [45773653025](https://github.com/TheSumitNain/school-management-system/actions/runs/45773653025) **PASS** on `2100c56`, including the complete Playwright suite.
- Re-audited leave, attendance and substitution transaction/audit and concurrency regression coverage. No new production change was justified in this pass.
- No schema or persistent data changes. `main` remains untouched. Authenticated School Admin acceptance/sign-off and documented approval-gated scope remain outstanding; Staff Management is not complete.


## 2026-11-26 follow-up — shared modal keyboard focus containment

- Hardened the shared modal focus trap to ignore hidden wizard-step controls and wrap keyboard focus correctly when the dialog container itself has initial focus.
- Added browser acceptance for Shift+Tab/Tab containment, Escape close and trigger focus restoration. Frontend CI verification is required before treating this accessibility regression as closed.
- No backend or database changes. Authenticated School Admin sign-off and the previously recorded approval gates remain outstanding.

## 2026-11-26 follow-up — workload scope and browser acceptance

- Clarified and regression-verified the distinction between School Admin and Teacher workload visibility: School Admin sees every same-school staff profile in the school-wide report, while Teacher-role workload reads remain self-only and require an active Teaching profile. Teacher-specific timetable filters reject Non-teaching, Unclassified and inactive targets.
- Added PostgreSQL fixtures and Playwright coverage for Non-teaching, Unclassified and inactive employees, active-only report filtering, and filtered CSV export. Full Backend CI [45803817474](https://github.com/TheSumitNain/school-management-system/actions/runs/45803817474) and Frontend CI [45803817695](https://github.com/TheSumitNain/school-management-system/actions/runs/45803817695) **PASS** on 71f64e6, including the complete Playwright suite.
- This closes the workload visibility/filter/export acceptance item for the implemented scope; it does not close authenticated School Admin sign-off or the documented approval gates. No persistent migration or school-data change; main remains untouched.


## 2026-11-26 follow-up — substitution login lifecycle calendar consistency

- Added V67 to align the database guard that blocks disabling a substitute's login while future cover is active with the Asia/Kolkata school calendar date. This removes dependence on the PostgreSQL session timezone at midnight boundaries.
- Added a PostgreSQL integration regression that inspects the installed guard function; V67 migration/rollback and Backend CI [45809288242](https://github.com/TheSumitNain/school-management-system/actions/runs/45809288242) **PASS**.
- Existing substitution history is preserved; no data rewrite. Authenticated School Admin acceptance/sign-off and the previously documented approval gates remain outstanding.
- Verification update: Backend CI [45809288242](https://github.com/TheSumitNain/school-management-system/actions/runs/45809288242) **PASS** on `fe6c7ae67d96e1767471b1af9282d3f3b16946c0`; full migrations, PostgreSQL integration (including V67 regression) and `go vet` all passed.


## 2026-11-26 follow-up — staff schema and constraint review

- Rechecked staff profile, attendance, leave/holiday, qualifications/certifications/experience and substitution table constraints, school-composite foreign keys, uniqueness rules, lookup indexes, audit actor references and append-only substitution state constraints.
- Confirmed attendance has one row per school/staff/date; leave requests enforce date ordering, valid half-day shape, decision actor/timestamp consistency and rejection comments; substitution enforces same-school references, distinct original/substitute teachers, cancellation actor/timestamp consistency and active-slot uniqueness.
- No additional schema defect was confirmed in this review. Existing policy approvals (leave balance/accrual, qualification/certification verification, archive retention and private document storage) remain intentionally outside implementation scope.
- V67 full migration, PostgreSQL integration and `go vet` verification passed in Backend CI [45809288242](https://github.com/TheSumitNain/school-management-system/actions/runs/45809288242). `main` remains untouched.


## 2026-11-26 follow-up — profile inactivation and authentication lock ordering

- V68 serializes the database profile-inactivation trigger with principal refresh-session creation/rotation and account lifecycle operations by using the same `refresh-principal:{principal_id}` transaction lock.
- V69 closes the lock-order deadlock window for direct SQL profile updates: because the AFTER trigger runs while the profile row is held, it now uses a non-blocking advisory lock and raises retryable SQLSTATE `40001` when an authentication lifecycle transaction already owns that lock. The profile change rolls back atomically; normal repository profile updates acquire the lock before touching the principal/profile rows.
- PostgreSQL regression coverage verifies that inactivation increments token version and revokes active refresh sessions, and that a direct profile update fails fast without partial state changes while the refresh lock is held.
- Backend CI [45811037214](https://github.com/TheSumitNain/school-management-system/actions/runs/45811037214) **PASS** on `87de3be8f5110ebfaa4d78fb72c76b3a23ef9a18`, including V68/V69 migrations, full Go/PostgreSQL integration and `go vet`.
- This closes the automated account/profile inactivation serialization regression. It does not close the authenticated School Admin sign-off or previously documented approval gates; no existing school data is rewritten and `main` remains untouched.


## 2026-11-26 — Add Staff request-to-profile contract regression

- Strengthened the backend HTTP handler test so the fake create service captures the `StaffProfile` payload. The test now verifies Staff Type, Employee Code, Full Name, Designation, Mobile Number, optional Email/Joining Date and active employment status are forwarded, while the response still excludes plaintext credentials and password hashes.
- Backend CI [45811766096](https://github.com/TheSumitNain/school-management-system/actions/runs/45811766096) **PASS** on `4762ec3a471525084898bd05db3e0a6959cba3ac`: full migrations, Go/PostgreSQL integration tests and `go vet`.
- No production code, migration or persistent data changed. This verifies the existing login-backed create request contract; it does not implement profile-only onboarding or automatic role assignment, which remain blocked on the separately documented identity-schema and role-mapping approvals.


## 2026-11-27 follow-up — duplicate-submit protection and regression coverage

- Added synchronous in-flight guards to the Qualifications / Certifications / Experience record form and the employee account action form. Repeated submit events, including keyboard-triggered form submissions while a request is pending, are ignored until the active request settles.
- Added Playwright regression coverage for a pending staff-record save and extended the staff-create retry scenario to hold the successful retry, issue a second form submit, and assert that no third create request is sent.
- Existing pending-state UI disables the relevant Save / Create button; failed requests continue to preserve entered values for retry. Backend API contracts and database schema are unchanged.
- Verification is pending on the latest `work` commit; do not treat this batch as CI-verified until the latest Backend CI and Frontend CI complete successfully. `main` remains untouched.
- Staff Profile acceptance is still in progress. Secure document upload remains deferred pending the private storage service decision.


## 2026-11-27 CI follow-up — pending-submit regression

- The latest browser acceptance run on `6692b4d7` completed with 166 tests passing and one failure in `staff record save prevents duplicate submissions while the request is pending`.
- Failure cause was the test retaining the old `Save record` locator after the UI correctly renamed the disabled button to `Saving…`; the failure was a stale test locator, not a duplicate API request or a production mutation failure.
- Updated the regression test to assert the current `Saving…` button is disabled before issuing a programmatic second form submission. The assertion still verifies the actual pending UI state and the request-count guard.
- Fix commit: `92d70b76`. Backend and Frontend CI for this fix are pending; do not mark browser acceptance green until the rerun completes.
- Document upload remains explicitly deferred; Staff Profile is not yet declared 100% complete.


## 2026-11-27 follow-up — record-save modal lifecycle and E2E fixture

- The `92d70b76` rerun passed employee-create duplicate-submit coverage but exposed a second issue in the record-save regression: its custom POST mock returned a saved qualification without updating the helper's in-memory GET fixture, so the post-save refetch correctly returned an empty list. The application save path was not the cause of this assertion failure.
- Corrected the E2E fixture to persist the successful mock qualification before fulfilling the POST, preserving the follow-up GET/refetch assertion.
- Also fixed a real pending-state UX gap: the employee profile dialog could still close via its close control, Escape or backdrop while a qualification/certification/experience mutation was pending. The profile modal now receives `closeDisabled` during all six create/update mutation states; both record-form Cancel controls are disabled until the request settles. The Save button shares the same pending-state predicate.
- Expanded the browser regression to verify close-button and Cancel disabled state, Escape/backdrop close prevention, duplicate `requestSubmit()` suppression, successful refetch/list rendering, and re-enabling close after completion. Removed the redundant duplicate pending-button assertion.
- Code checkpoints: `2cdc1b4a` (profile modal lifecycle guard), `ae5b27c9` (E2E fixture and acceptance coverage). CI is pending on the latest `work` code checkpoint; do not mark this batch or Staff Profile browser acceptance verified until CI completes.
- Document upload remains explicitly deferred. Authenticated School Admin sign-off and separately documented identity-schema/leave-policy/product approval gates remain outstanding; `main` remains untouched.


## 2026-11-27 — Staff Profile pending-save lifecycle acceptance

- On code checkpoint `73e954afa24d4a8bad330b9145bbc8297e1ae605`, Backend CI [45930688479](https://github.com/TheSumitNain/school-management-system/actions/runs/45930688479) **PASS** and Frontend CI [45930688713](https://github.com/TheSumitNain/school-management-system/actions/runs/45930688713) **PASS**. Frontend verification includes TypeScript, Vite production build and the complete Playwright suite.
- Qualifications, Certifications and Experience create/edit forms become inert while a mutation is pending. Profile tab navigation and add/edit actions are disabled; Save/Cancel and modal close controls are guarded; Escape/backdrop close is blocked. The synchronous in-flight guard rejects duplicate form submissions.
- Playwright verifies the pending state, modal lifecycle, duplicate submission suppression, successful persisted mock record/refetch and close re-enablement. No production schema or persistent school data changed.
- This closes the automated pending-save lifecycle regression for the implemented Staff Profile record forms; it does **not** declare the entire Staff Profile or Staff Management module complete. Authenticated School Admin sign-off and the previously documented identity/role, leave-policy and other product gates remain distinct. Documents upload remains explicitly deferred pending private storage approval; `main` remains untouched.

## 2026-11-27 — Add Staff retry and credential handoff acceptance

- Code checkpoint: `348dd0a2dd3b47ce8b53a949b79bf8ef2627fa51` on `work`.
- Backend CI [45932817055](https://github.com/TheSumitNain/school-management-system/actions/runs/45932817055) **PASS**: full migration chain, Go/PostgreSQL integration tests and `go vet`.
- Frontend CI [45932816994](https://github.com/TheSumitNain/school-management-system/actions/runs/45932816994) **PASS**: TypeScript, Vite production build and complete Playwright browser acceptance suite.
- Add Staff server field errors now return the wizard to the correct step for employee-code/username conflicts, compromised-password rejection and password-safety verification outage. Entered values remain available for correction and retry; the regression verifies the successful retry payload and credential handoff.
- Credential handoff browser coverage verifies explicit copy, clipboard permission denial without false success, retention of the handoff for a safe alternate action, and the “Do this later” dismissal. No credentials are automatically sent by email or SMS.
- Role assignment and permission override backend restrictions were reviewed: school scoping, protected School Admin restrictions, self-escalation prevention, audit history and transaction rollback remain enforced by the backend integration coverage. UI duplicate-submit hardening and remaining authenticated School Admin acceptance are separate open checks; this checkpoint does not declare Staff Profile or Staff Management 100% complete.
- No schema migration or persistent school-data change. Document upload remains deferred pending the private storage service decision; profile-only onboarding and leave-policy/product approvals remain open. Current work remains on `work`; `main` remains untouched.


## 2026-11-27 — Account & Access duplicate-submit safeguards verified

- Verified code checkpoint `c0d08e078200e72a0d4500f14cd4deaf92506660` on `work`.
- Frontend CI [45933605769](https://github.com/TheSumitNain/school-management-system/actions/runs/45933605769) **PASS**: TypeScript, Vite production build and complete Playwright browser acceptance suite.
- Backend CI [45933605721](https://github.com/TheSumitNain/school-management-system/actions/runs/45933605721) **PASS**: full migration chain, Go/PostgreSQL integration tests and `go vet`.
- Role Assignment and Permission Override save handlers have synchronous in-flight guards in addition to disabled pending-state buttons. Browser regressions simulate repeated form submission while the request is deliberately held and verify a single mutation request plus successful completion.
- This closes only the duplicate-submit acceptance item for these two Account & Access operations. It does not close all Account & Access requirements or declare Staff Profile/Staff Management complete. Authenticated School Admin sign-off and the recorded product approval gates remain outstanding. Documents upload remains deferred; `main` is untouched.


## 2026-11-27 — Attendance duplicate-write protection

- Verified code checkpoint: `bf8afa8caf1da613dd378e5e113e986952951c14` on `work`.
- Frontend CI [45937271014](https://github.com/TheSumitNain/school-management-system/actions/runs/45937271014) **PASS** and Backend CI [45937271059](https://github.com/TheSumitNain/school-management-system/actions/runs/45937271059) **PASS**.
- A shared synchronous in-flight guard now serializes individual attendance marks, existing-record updates/historical corrections and bulk marking. Playwright holds individual and bulk requests open and verifies that repeated submit events issue only one request.
- Attendance still has explicit browser acceptance work outstanding: same-day update flow, historical-correction confirmation flow, and failed-write retry. Do not mark Attendance or Staff Management complete until those and the remaining page-level acceptance criteria are verified.
- No migration or schema change. Document upload remains deferred pending private-storage selection; `main` remains untouched.


## 2026-11-27 — Attendance lifecycle and narrow-viewport regression coverage

- Verified checkpoint: `88607972d5b8e547bd551176d17e6c4f28b523da` on `work`.
- Frontend CI [45939039578](https://github.com/TheSumitNain/school-management-system/actions/runs/45939039578) **PASS** with **172 Playwright tests**; Backend CI [45939039547](https://github.com/TheSumitNain/school-management-system/actions/runs/45939039547) **PASS** with migrations, PostgreSQL integration tests and `go vet`.
- Attendance now has explicit browser regression coverage for updating an existing record, recovering from a failed write, confirming a historical correction once, and suppressing duplicate individual/bulk submissions while requests are pending.
- Daily and Monthly Attendance browser layouts are checked at 320, 360, 390, 768 and 1280px, including inner-table horizontal scrolling on narrow screens and no document-level horizontal overflow. Staff Directory also gained 320/360px coverage.
- These tests close the previously listed Attendance browser-flow gaps, but do not alone declare Attendance, Staff Profile or the Staff Management module fully complete. Continue with the remaining page acceptance audit and manual authenticated-school sign-off. Document upload remains deferred pending private-storage selection.
- No schema/API change or persistent data change in this batch; `main` remains untouched.


## 2026-11-27 — Leave & Holidays duplicate-submit acceptance verified

- Verified implementation checkpoint `5e4e866b6f1bee56db79d2fae9342f37d539d007` on `work`.
- Frontend CI [45940558979](https://github.com/TheSumitNain/school-management-system/actions/runs/45940558979) **PASS** with **177 Playwright tests passed**; TypeScript and Vite production build passed. Backend CI [45940558964](https://github.com/TheSumitNain/school-management-system/actions/runs/45940558964) **PASS** with full migrations, PostgreSQL integration tests and `go vet`.
- Five deferred-request browser regressions now prove one mutation per in-flight operation for leave request creation, leave decision, cancellation, leave-type creation and holiday creation. Existing leave/holiday validation, permissions, confirmation dialogs, filters, pagination, CSV integrity and responsive layout regressions also passed.
- This closes the recorded duplicate-submit browser gap for these Leave & Holidays operations, not every acceptance requirement for the page. Keep the page short of 100% until authenticated-school sign-off and outstanding product/policy decisions are closed. Document upload remains deferred. No schema or persistent data change; `main` remains untouched.


## 2026-11-27 — Substitute Teacher Coverage verification checkpoint

- Frontend CI [45942707460](https://github.com/TheSumitNain/school-management-system/actions/runs/45942707460) **PASS** on `550d9dd44d4a065624663672eaa55c17ea1e9d02`: TypeScript/Vite build and 180 Playwright tests. Responsive acceptance passed at 320px, 360px and 844×390 landscape. Duplicate assignment and cancellation submissions are suppressed while requests remain pending.
- V71 database guards now prevent an employee with approved leave from being assigned as a substitute, and prevent approving overlapping leave while an active substitute assignment exists. The initial V71 guards covered both conflict directions sequentially, but did not yet prove concurrent serialization. A later audit found the leave-side lock differed from the V60 substitution slot lock; V72 below corrects this and adds a real PostgreSQL race test.
- Backend CI [45943122223](https://github.com/TheSumitNain/school-management-system/actions/runs/45943122223) **PASS** on `be038afa9c314770c62f57026c711a2811262132`: all migrations, PostgreSQL integration and `go vet`.
- Exit gate remains open: authenticated School Admin acceptance in a real school, plus outstanding product/policy approvals. Do not mark Substitute Teacher Coverage or Staff Management 100% complete until those gates are signed off. Document upload remains deferred pending private-storage selection; `main` remains untouched.


## 2026-11-27 — V72 leave/substitution race verification

- Corrected the V71 concurrency-lock mismatch: leave approval now acquires the same `school:teacher:ISO-weekday:period` advisory keys as V60 substitution writes for every period/day in the leave range, using deterministic ordering.
- Added a PostgreSQL race test that holds the actual slot lock, starts leave approval and substitute assignment concurrently, then verifies exactly one write can commit.
- Backend CI [45944248099](https://github.com/TheSumitNain/school-management-system/actions/runs/45944248099) **PASS** on `67d130760772ed84c9b09f8a7759dfd091c2a4ea`: full migrations, Go/PostgreSQL integration and `go vet`.
- The technical concurrency gate is closed. Authenticated School Admin real-school sign-off and outstanding product/policy approvals remain open; do not mark this page or Staff Management 100% yet. Document upload remains deferred; `main` is untouched.


## 2026-11-27 — Conflict messaging and final technical CI checkpoint

- Substitution conflict responses now explicitly explain that approved leave can make a teacher unavailable; the shared leave conflict response also mentions active substitute coverage while remaining generic enough for duplicate school-record conflicts. Handler tests cover both response messages.
- Backend CI [45944728147](https://github.com/TheSumitNain/school-management-system/actions/runs/45944728147) **PASS** on `f26e635e8cb776902325fe16868cee90e7ec451e`: migration chain, Go unit/integration tests including the V72 real concurrent leave/assignment race, and `go vet`.
- Remaining page exit gate is a real authenticated School Admin sign-off. Execute against a test timetable in the target school: (1) assign cover for a lesson on the matching weekday inside the active academic year; (2) verify only active Teaching staff with the matching class/subject assignment are eligible; (3) verify an approved-leave substitute is rejected with a clear message; (4) verify overlapping leave approval is rejected and remains pending; (5) cancel a future cover and confirm the cancelled history remains; (6) confirm completed coverage cannot be cancelled; (7) verify read-only access exposes history but no management controls; (8) verify mobile/landscape layout, filters, pagination and CSV export.
- Do not mark Substitute Teacher Coverage or Staff Management 100% until that sign-off and the outstanding product/policy approvals are recorded. Document upload remains deferred; `main` remains untouched.

## 2026-11-28 — Staff Management access audit continuation protocol

- The canonical source of truth for role/page visibility, permission controls, staff status lifecycle, confirmed-vs-unverified behaviour and cross-chat continuation is [STAFF-MANAGEMENT-ACCESS-MATRIX.md](STAFF-MANAGEMENT-ACCESS-MATRIX.md).
- Batch 1 source audit has confirmed the shared navigation and Staff workspace JSX gates, profile tab visibility, Account & Access panel gates, default School Admin/Teacher role bundles, and the exact locations for role grants, individual overrides, employment status and login enable/disable.
- Remaining work is not another generic page test: reconcile each UI permission with its backend route/repository authorization; inspect Platform Admin delegation and School Admin custom-role workflows; verify authority ceilings, protected accounts, self-escalation, tenant isolation and effective-permission refresh.
- Continue in batches on `work` only. Every batch must update the access matrix and this roadmap; include exact commit SHA, tests actually run, CI status, manual acceptance still pending and the next batch. Read these documents first in every new chat.
- Do not declare Staff Management or a page 100% based only on unit/Playwright success. Document upload remains deferred and excluded.

## 2026-11-28 — Account & Access route and test-coverage audit

- Added section 19 to [STAFF-MANAGEMENT-ACCESS-MATRIX.md](STAFF-MANAGEMENT-ACCESS-MATRIX.md), mapping Platform Admin delegation, School Admin custom-role grants, employee role assignment and individual overrides to their UI screens, permission keys and backend routes.
- Located existing Playwright and PostgreSQL/HTTP integration coverage for read-only access, protected School Admin accounts, role assign/revoke, Teacher eligibility, ALLOW/DENY overrides, self-escalation, cross-school denial and audit rollback. Test presence is not treated as a passing result.
- ACCESS-16/17 remain documented permission-model constraints: role assignment UI requires role-read capability to load the role list; override viewing and mutation share `permissions.override`.
- Next batch: complete permission-key dictionary and end-to-end employment/login lifecycle authorization audit. Local Windows focused tests and authenticated acceptance remain required.

## 2026-11-28 — Employment/login lifecycle audit checkpoint

- Confirmed Active/Inactive employment and Enabled/Disabled login are separate state machines. Employment inactivation is enforced by V28/V29 database triggers and revokes sessions; reactivation of employment alone does not re-enable login. Login enable requires Active employment, a complete profile and a new temporary password.
- Added ACCESS-21 for the future formal Relieved/Archived/exit workflow. No new status or migration is approved in this batch.
- Recorded the red Frontend CI checkpoint and green Backend CI checkpoint in the canonical access matrix. Frontend build passed in the failed run; Playwright did not. Focused local Account & Access/lifecycle tests remain the next acceptance gate.

## 2026-11-28 — Batch 4 continuation checkpoint

- Canonical access map and user-facing quick reference are in STAFF-MANAGEMENT-ACCESS-MATRIX.md. Read it before continuing this project in a new chat.
- Current default role outcomes: School Admin gets the full Staff workspace; Teacher gets My Workload only (plus student/academic pages); a new Non-teaching account with no role gets Dashboard/Settings only; Platform Admin uses the platform workspace and delegates school permission ceilings.
- Access controls have explicit screen locations: Platform Admin → Delegate school permissions; School Admin → Roles & permissions; employee profile → Account & Access; Edit employee profile → Employment; Directory account actions → Enable/Disable.
- Code checkpoint fbcfd8c76895cb193c92f5d6aa6dd567c89cdf44: fixed lifecycle test assertions/selectors, aligned the Teacher workload-only test with the My Workload UI, and disabled Academic Assignment create actions when assignment state fails to load.
- Backend CI [46114885133](https://github.com/TheSumitNain/school-management-system/actions/runs/46114885133) passed. Frontend CI [46114885123](https://github.com/TheSumitNain/school-management-system/actions/runs/46114885123) was still running when this note was written; verify its final result before acceptance.
- Continue on work only. Do not report Staff Management 100% or invent an overall percentage. Run focused local Windows acceptance and real School Admin role verification before closing Account & Access.

## 2026-11-28 — Permission dictionary added

- Added STAFF-MANAGEMENT-PERMISSION-DICTIONARY.md as the canonical key-by-key reference for Staff Directory, Account & Access, academic assignments, attendance, leave/holidays, substitutions and workload.
- Each permission records its meaning, UI effect, delegability and granting screen. The dictionary is sourced from V4/V58/V59/V60 and current UI/backend authorization.
- Read the dictionary together with STAFF-MANAGEMENT-ACCESS-MATRIX.md before changing role or permission behaviour.

## 2026-11-28 — Open access-policy decisions recorded

- Added ACCESS-22: no delegated HR/Staff Manager role because Staff Directory and staff operations are non-delegable.
- Added ACCESS-23: no Teacher self-service staff attendance/leave because there are no own-record permission keys or endpoints.
- These are product/security design decisions, not quick toggles. Keep current School Admin-only behaviour until a scoped HR Manager or own-record Teacher workflow is explicitly approved.

## 2026-11-28 — Current code checkpoint 9506a04

- Role-wise page map and permission dictionary are now documented and linked from project status.
- Current code commit 9506a04 fixes the remaining known Staff/Platform permission navigation selectors and workload heading; Backend CI passed, Frontend CI 46115928660 was still running.
- Previous Frontend CI 46115486523 had 182 passed, 10 failed and 1 flaky. Staff lifecycle and profile-record/date-picker tests passed after fixes; remaining Platform Admin and workload heading failures were corrected in 9506a04, while Student Management failures are outside this Staff Management batch.
- Next: read final Frontend CI, run focused local Windows tests, and complete authenticated School Admin acceptance for Account & Access. Do not move to the next page or claim 100% before acceptance.


## 2026-11-28 — Local verification and CI result reconciliation

- User-run local verification at branch head `8ad794d70c260050d774d63c3360fd1628efbd82`: complete Go/PostgreSQL integration tests **PASS**, `go vet` **PASS**, frontend design-token check/typecheck **PASS**, Vite production build **PASS**.
- Frontend CI [46115928660](https://github.com/TheSumitNain/school-management-system/actions/runs/46115928660) completed **FAIL**: build and Chromium setup passed; Playwright **185 passed, 5 failed, 3 flaky**. All failed/flaky tests are Student Management strict-locator conflicts where `getByRole('button', {name: 'Students'})` matches both the sidebar item and dashboard shortcut. The job log showed no Staff Management test failures. Backend CI [46115928661](https://github.com/TheSumitNain/school-management-system/actions/runs/46115928661) **PASS**.
- This does not replace local Account & Access/lifecycle browser acceptance or authenticated School Admin sign-off. Keep the Account & Access page open; do not advance to another Staff Management page until those gates pass.
- Next batch is one combined Windows Playwright run for Staff Account & Access/lifecycle, workload-only Teacher, failed Teacher Assignment refresh, Role Management and Platform Admin. Keep the page scope unchanged; document upload remains deferred and excluded. `main` remains untouched.


## 2026-11-28 — Account & Access browser acceptance batch (automated) PASS

- Local focused Playwright run: Staff Account & Access **8/8**, workload-only Teacher visibility **1/1**, failed Teacher Assignment refresh **1/1**, Role Management **3/3**, Platform Admin **3/3** — **16/16 passed, zero failures**.
- This verifies the listed automated workflows but is not manual School Admin sign-off and does not close the page at 100%. The Account & Access page remains the active page; next gate is authenticated School Admin manual acceptance of the visible UI and effective role scope. Do not start another Staff Management page before this gate.
- Full Frontend CI remains red only on the already-recorded Student Management ambiguous Students-button locator cases; it must not be represented as green. main untouched; document upload remains deferred/excluded.


## 2026-11-28 — Tablet icon-rail navigation

- Applied the shared workspace tablet navigation requested during Account & Access acceptance: desktop (901px+) keeps the full labeled sidebar; tablet (521–900px) uses a fixed 64px icon-only rail; mobile (520px and below) retains the hamburger drawer.
- Tablet navigation buttons retain accessible names, native title tooltips, focus-visible treatment and active-page styling. The sidebar remains permission-filtered exactly as before.
- Added Playwright coverage at 521/768/900px and retained mobile/desktop boundary checks. Verification remains pending until local Windows tests and GitHub Actions complete.
- This is a shared-shell UX improvement, not a Staff permission change. Account & Access remains open pending verification.

- Follow-up verification note (2026-11-28): user confirms tablet rendering looks correct; local typecheck and production build passed. Corrected the responsive test's multi-element hidden assertion (strict-mode issue, not an observed visual defect). Re-run `workspace-responsive.spec.ts` and the complete `staff-management.spec.ts` suite before closing Account & Access.

- 2026-11-28 responsive regression follow-up: the desktop sidebar assertion also treated the 8 `.nav-item-label` elements as a single locator. Updated it to assert that every desktop navigation label is rendered and visible, matching the tablet assertion's collection-safe approach. Awaiting local responsive and Staff Management Playwright rerun; Account & Access is not yet marked complete.


## 2026-11-28 — Responsive and Staff Management regression rerun

- Local responsive Playwright: **1/1 PASS**.
- Full Staff Management Playwright: **144/145 PASS**. Account & Access automated checks passed in this run.
- The one failing mobile directory test expected a desktop-only standalone View button, while the current mobile design correctly exposes `View profile` inside the accessible three-dot actions menu. Updated the test to exercise the actual mobile menu action and verify the same profile-detail fetch/open behavior. No production UI behavior was changed in this correction.
- Pending user rerun of the focused mobile directory test and full Staff Management suite. Account & Access stays the active page until verification and remaining acceptance gates are complete. Do not mark 100% or start the next page. `main` untouched; document upload remains deferred/excluded.

## 2026-11-28 — History & Activity acceptance batch started

- Account & Access automated acceptance is now confirmed by the user-run full staff-management.spec.ts suite **145/145 PASS**, plus local responsive **1/1 PASS**, frontend typecheck/build, full backend PostgreSQL test suite and go vet; the user also manually confirmed the mobile/tablet layout and the disabled Effect control when no delegation exists. This closes the previously pending local regression run, not the whole Staff Profile or Staff Management module.
- Next profile tab in scope: **History & Activity**. Source review confirms the panel gates requests on school.audit.read, fetches 50 events with offset pagination, supports refresh/retry, and renders action, actor username, outcome and timestamp without intentionally rendering metadata.
- Added three Playwright regressions in commit 20a704be5d5fbd8afb4e3e20817f053f7429db69: no audit API call without school.audit.read; pagination at offsets 0/50 with safe-summary-only UI; retry after a failed request. These tests have **not yet been run locally or in CI**.
- Backend route/repository audit is still pending: prove same-school isolation, server permission enforcement, response-field allowlist, bounded pagination, deterministic ordering and correct has_more.
- Current page remains History & Activity. Do not declare it complete or move to the next Staff page until backend and browser gates are verified. Document upload remains deferred/excluded; main untouched.

- 2026-11-28 backend source review follow-up: audit route is protected by authentication + school.audit.read; handler and repository both enforce the permission; target principal must be a same-school staff principal; the SQL response allowlist excludes metadata; pagination is bounded (limit 1–100, offset 0–1,000,000), ordered by created_at DESC/id DESC, and uses limit+1 for has_more. This is source-review evidence only; run backend integration tests and inspect the exact regression coverage before closing the page.

### Retry regression test update (2026-11-28)

- The prior fixture allowed a successful response to arrive before the error-state assertion, as confirmed by the captured Playwright snapshot. That was a test-fixture determinism problem; no production component defect has been established.
- The E2E test now keeps the audit endpoint at HTTP 503 until the user explicitly clicks **Try again**. It waits for the visible error state, then enables the successful response and verifies that the manual retry recovers. It does not assume a fixed number of background requests.
- The updated test is committed on work; local focused test, full Staff suite, PostgreSQL integration tests and go vet are still pending. History & Activity remains incomplete until those checks pass.


## 2026-11-28 — Qualifications & Experience source audit (next page; approval gate open)

- History & Activity verification was completed locally on 2026-11-28 after pulling `work`: focused tests **3/3 PASS**, complete `staff-management.spec.ts` **148/148 PASS**, frontend typecheck/design-token check/production build **PASS**, PostgreSQL-backed `go test -count=1 -p 1 ./...` **PASS**, and `go vet ./...` **PASS**. This closes that tab's automated verification slice; it does not certify the whole Staff Profile or Staff Management as 100%.
- Current page under review: Staff Profile → **Qualifications & Experience**. The tab covers qualification, certification and previous-employment records. Existing browser coverage exercises create/edit, required and field-level validation, date ordering/calendar validation, retry after failed writes, unchanged-value no-op, and duplicate-submit suppression.
- Backend source review: read routes require `users.read`; create/update routes require `users.update`; repository methods independently resolve live permissions and verify the target employee belongs to the authenticated school. Create/update writes and their audit events share a database transaction, so audit failure prevents the record mutation from committing.
- **Confirmed functional gaps:** there are List/Create/PATCH routes only; no delete or archive API/UI action exists. Qualification and certification creation rely on the database's default verification state; ordinary update SQL deliberately omits `verification_status`, preserving it. There is no dedicated verification endpoint or verification-specific permission. The current experience response model does not expose a verification status.
- **Security/product approval required before implementation:** decide who may transition a qualification/certification to Verified or Rejected and which permission authorizes it. The current permission dictionary contains no verification permission; `users.update` is non-delegable and currently governs profile/record edits. Do not silently broaden that permission or add a new permission key/migration. Also do not introduce delete/archive semantics until retention and audit behavior are explicitly defined; existing records must not be hard-deleted.
- Document upload remains deferred and excluded. No schema migration or persistent database change in this audit. Work remains on `work`; `main` untouched.


### 2026-11-28 — credential verification product decision

- The user delegated the usability/security design decision. Approved V1 policy: create a separate non-delegable `staff.credentials.verify` permission, automatically granted to every School Admin system role by migration (existing and future schools). No manual setup or custom-role configuration is needed.
- This supersedes the immediately preceding proposal to reuse `users.update`. Backend contract review explicitly requires verification to remain separate from record editing; preserve that separation.
- Verify/reject only education qualifications and professional certifications. Previous employment stays self-reported. Rejection requires a short reason; verification supports an optional note. Display Pending/Verified/Rejected and verifier/time.
- Editing credential facts after verification resets the record to Pending and clears verifier metadata transactionally; this prevents stale approvals. Status changes and edits are audited in the same transaction as the data mutation.
- Do not hard-delete records. Archive/retention policy remains separate. Document upload remains deferred and excluded.
- Implementation work still pending: migration + down migration, permission allowlist/bundle integration tests, verification endpoints/service/repository transaction tests, UI actions/status/reason handling, Playwright permission/tenant/rollback/responsive tests, and docs/CI/local verification. Do not mark the tab complete until all gates pass.

## 2026-11-29 — Qualifications & Experience credential action polish

- User manually verified Add/Edit/Verify/Reject functionality and approved the current mobile/tablet modal layout.
- Standardized Verify, Reject, Edit, Confirm rejection and Cancel button typography, height, spacing, alignment, hover, focus and disabled states inside credential cards. Existing modal/responsive layout was intentionally left unchanged.
- Added E2E layout assertions to ensure Verify, Reject and Edit controls use identical computed typography/height and share the same vertical alignment. Existing permission tests cover both absence and presence of `staff.credentials.verify`.
- Latest implementation commits are on `work`: `88908673c499d5ec7d87e697e850b993dac770f1` (CSS) and `115a6d9ac381d1c63b37895fe2f3e8e01f6f06f5` (Playwright). Automated local verification/CI remains pending.


## 2026-11-29 — Qualifications & Experience marked complete

**Status: COMPLETE for approved scope; document upload/storage/download remains deferred and excluded.**

- Manual acceptance: user confirmed Add/Edit/Verify/Reject for qualifications/certifications and approved mobile/tablet modal layout.
- Automated acceptance: local typecheck/design-token check, production build, Staff Management E2E 150/150, responsive E2E 1/1, backend PostgreSQL test suite, Go vet and app/test database migrations all passed (user-provided outputs).
- Permission-negative scenario is covered by Playwright with users.update but without staff.credentials.verify; a separate manual no-permission account was unavailable. Do not claim a manual role session that did not occur.
- Backend integration coverage includes tenant isolation, transactional audit rollback, verify/reject metadata, no-op preservation and factual-edit reset.
- Next sequential page: Staff Profile → Account & Access. Scope the next batch to role assignment/removal, ALLOW/DENY overrides, protected School Admin/self-escalation constraints, permission refresh and responsive access controls.


## 2026-11-29 — Account & Access batch 1: no-op override save

- Completed source review of role assignment/revocation, individual ALLOW/DENY overrides, exact Platform Admin delegation linkage, protected School Admin targets, self-escalation denial, school isolation, and audit transaction boundaries.
- Fixed identical permission override re-submission: when permission key, effect, trimmed reason and exact active delegation ID match the existing override, the UI now blocks the API call and displays “No changes to save.” A changed effect/reason/delegation continues through the normal audited update path.
- Added a Playwright regression in the existing override workflow to assert the informational toast and that the POST count remains unchanged.
- Commits: 4578b5cb16e79893b6c9a6c534c7d3adb425de39 (UI fix), 833fccd1e5080b9ae29a8502464b1e91c292fd50 (E2E test). Local typecheck/build/full staff suite/responsive suite pending.
- Next: verify locally; then continue remaining Account & Access edge cases and role-wise responsive acceptance. Do not widen permissions or change ACCESS-16/17 policy without explicit approval.


## 2026-11-29 — Account & Access batch 1 local regression verified

- User-run Windows verification after pulling work commit `2b279d1d7fbf6a90f0d6391e7976a3789a45b70f`: frontend typecheck/design-token check PASS; Vite production build PASS; full `e2e/staff-management.spec.ts` **150/150 PASS**; `e2e/staff-responsive.spec.ts` **1/1 PASS**.
- The full Staff Management run includes the unchanged permission-override no-op regression: identical permission/effect/reason/delegation shows “No changes to save.” and skips the duplicate POST. Account & Access role, override, protected School Admin, delegation and responsive regression cases also passed.
- Backend files are unchanged since the previously user-verified PostgreSQL integration suite and `go vet ./...` at `1fd84fad`; a GitHub commit comparison confirms the intervening commits modify only docs and frontend/E2E files. The earlier backend PASS therefore remains applicable; no new backend code or migration was introduced in this batch.
- GitHub combined status and PR-triggered workflow lookup returned no status/workflow entries for `2b279d1d`; do not report a new CI pass based on that result.
- Account & Access remains open for final authenticated School Admin acceptance and remaining source/edge-case reconciliation. Do not mark the page 100% or advance to the next Staff Profile page yet. `main` untouched; document upload remains deferred and excluded.


## 2026-11-29 — Account & Access individual override manual acceptance

- Authenticated School Admin session manually confirmed that individual override controls remain unavailable until Platform Admin delegates a permission with **School Admin can grant individual user overrides** enabled. The test used only `attendance.mark`; custom-role assignment delegation was left unchecked.
- School Admin created an ALLOW override for `test.rahul27` with a required reason. UI showed the saved override and success feedback; History & Activity recorded **Individual permission override saved** by `abcadmin` with Successful outcome.
- User then removed the same override through the confirmation dialog. The row disappeared, the UI showed **Permission override removed**, and History & Activity recorded **Individual permission override removed** by `abcadmin` with Successful outcome.
- Manual create → audit → remove → audit workflow: **PASS**. This verifies the individual override lifecycle only; it does not by itself close the full Account & Access page. Role assignment/removal acceptance and final page close-out review remain separate gates. Existing local frontend results remain 150/150 Staff Management E2E and 1/1 responsive E2E PASS; no new code or CI claim is made by this manual test.


## 2026-11-29 — Account & Access manual role lifecycle verified

- Authenticated School Admin manually removed the Teacher system role from `test.rahul27`. The Access roles panel showed no additional roles; the UI displayed **Role removed**; History & Activity recorded **Role removed**, actor `abcadmin`, outcome Successful (09:54 IST).
- The same School Admin then reassigned Teacher. The role appeared again in Access roles; the UI displayed **Role assigned**; History & Activity recorded **Role assigned**, actor `abcadmin`, outcome Successful (09:56 IST).
- The assignment flow completed directly without a confirmation dialog; the successful UI result and audit event were observed. Removal used and passed its confirmation dialog.
- Manual acceptance: Teacher role removal + reassignment and both audit-history entries **PASS**. Combined with the previously recorded individual override create/remove acceptance, role and override lifecycle manual checks are now covered. Account & Access remains open for final source/edge-case reconciliation and page close-out; do not mark 100% until that review is complete. No code changed in this manual test. `main` untouched; document upload remains deferred and excluded.


### 2026-11-29 — role lifecycle E2E confirmation

- Renamed the role lifecycle Playwright test to accurately describe the implemented UX: role assignment is direct after selecting a role; role removal requires explicit confirmation. The old test title incorrectly implied confirmation for both actions.
- User pulled commit `9b9226e8d787492a53fcd53699490c1e9ba5537a` and ran the focused test: **1/1 PASS (14.2s)**.
- This is a test-name-only change; no production code or permission behaviour changed.
- Role/override manual acceptance remains PASS. Account & Access is still under final scope reconciliation; review account enable/disable, password reset/credential sharing, effective-permission refresh and responsive gates before deciding page closure.


## 2026-11-29 — Account & Access manual account lifecycle acceptance

- Authenticated School Admin disabled `test.rahul27`. Directory `Login account = Disabled` filter returned exactly that staff member; Employment Details correctly retained `Employment status = active` while showing `Login status = Disabled`. History & Activity recorded **Account disabled** by `abcadmin` with Successful outcome.
- The same School Admin re-enabled the account using a locally entered temporary password. UI showed Login Enabled; success feedback stated **Staff account enabled. A password change is required at next sign-in.** History & Activity recorded **Account enabled** by `abcadmin` with Successful outcome.
- School Admin reset the staff password. Success feedback stated **Password reset. The staff member must change it at next sign-in.** History & Activity recorded **Password reset** by `abcadmin` with Successful outcome.
- End-to-end forced-change test: staff signed in with the temporary password and was routed to **Update your password** rather than the dashboard; after setting a new password, the user returned to login, signed in again and reached the Teacher dashboard as `test.rahul27`. No password values were shared in chat.
- Manual acceptance: account disable, disabled-filter visibility, employment/login status separation, enable, reset, forced password change and successful re-login **PASS**.
- This does not yet close Account & Access. Remaining close-out gates: verify effective-permission refresh after role/override changes (including a fresh protected request/session as appropriate), reconcile whether credential handoff/share needs separate manual acceptance under the approved scope, and complete final responsive/permission matrix review. Do not mark 100% until these are explicitly resolved. No production code or permission policy changed in this manual test. `work` only; `main` untouched; document upload remains deferred/excluded.

## 2026-11-29 — Account & Access live permission refresh manually verified

- Authenticated School Admin removed the Teacher role from `test.rahul27`; History & Activity recorded **Role removed**, actor `abcadmin`, outcome Successful (10:30 IST).
- The existing Rahul Incognito session was kept signed in (no logout/re-login). After refreshing the page, the available workspace navigation changed from Dashboard, My Workload, Students, Attendance and Timetable to Dashboard and Settings only. The page stated that no additional workspaces were assigned to the account.
- Manual acceptance: role removal audit + effective-permission refresh in an already-authenticated session **PASS**. This is consistent with the backend middleware loading current effective permissions on each protected request; the browser observation confirms the changed workspace access after the next protected requests.
- This closes the live permission-refresh acceptance item for role removal. It does not yet close the full Account & Access page: credential handoff/share scope and final responsive/permission-matrix close-out still require reconciliation. Do not mark 100% until those are resolved. No code or permission policy changed in this manual test. `work` only; `main` untouched; document upload remains deferred/excluded.


### 2026-11-29 — Password-reset credential handoff verified locally

- User-run local verification after pulling `f7b39cbe`: design-token check and TypeScript typecheck **PASS**; production Vite build **PASS**; focused password-reset Playwright tests **2/2 PASS**; full Staff Management Playwright suite **150/150 PASS**; responsive Staff Management Playwright **1/1 PASS**.
- Authenticated School Admin manually reset Rahul Sharma's password; History & Activity recorded **Password reset** by `abcadmin` with Successful outcome. The one-time credential handoff displayed the staff name, username, actual temporary password (redacted in chat by the user), and first-sign-in password-change instruction. User confirmed the displayed credential data was intentionally hidden in the chat, not missing from the UI.
- The approved handoff now has both implementation and local automated/manual evidence for create/reset paths. Copy is clipboard-only; nothing is sent automatically; **Do this later** clears the transient handoff; sharing later requires another reset.
- Backend unchanged in this batch; no new Go test or migration run was needed. Working tree was clean at `f7b39cbe`; `main` untouched.
- Account & Access still needs the final page-wide responsive/permission-matrix reconciliation before closure. Do not declare the whole Staff Management area complete. Document upload remains deferred/excluded.


### 2026-11-29 — Account & Access permission dependency correction (verification pending)

- Final route audit confirmed the distinct route permissions: role assignment list uses `roles.read`; role assign/revoke uses `roles.assign`; override list/create/remove uses `permissions.override`. Repository checks independently enforce active same-school School Admin authority, target school membership, protected School Admin/self-target restrictions and exact active override delegation; role and override mutation audit writes are transactional.
- Found and fixed an accidental frontend dependency: `StaffPermissionOverrides` queried the target's role assignments (a `roles.read`-protected endpoint) only to identify protected School Admin accounts. It now reads the `protected_school_admin` flag already returned with the staff profile. Backend protected-target checks remain authoritative and unchanged.
- Added E2E assertions for an override-authorized account without `roles.read` and that protected School Admin override controls remain read-only using the profile's protected-account flag. No backend source, migration, permission catalogue or role bundle changed.
- Code commits on `work`: `69933f59` (component fix), `79e410a0` (no-role-read override regression), `68488402` (protected-target no-role-read assertion).
- Local verification pending. Next: run focused role/override tests, full Staff Management and responsive suites; then complete Account & Access responsive/permission matrix acceptance. `main` untouched; document upload deferred/excluded.


### 2026-11-29 — Account & Access permission dependency verification PASS

- User ran `npm run typecheck` (including design-token check) and production `npm run build`: PASS.
- Focused Account & Access tests: 3/3 PASS.
- Full `staff-management.spec.ts`: 150/150 PASS.
- `staff-responsive.spec.ts`: 1/1 PASS across mobile, tablet, desktop and landscape.
- Local checkout clean after test run at `9024db6b`; no uncommitted test artifacts reported.
- The role-read dependency fix is now locally verified. Account & Access still needs final matrix reconciliation/manual responsive acceptance before completion sign-off. `main` untouched; document upload remains deferred/excluded.


### 2026-11-29 — Account & Access route and onboarding cross-check

- Reviewed the Staff Management permission gates against API routes: `users.read` for profile/directory; `users.create` for staff creation; `users.disable` for disable; `users.update` for profile update and re-enable; `roles.read` for assigned-role listing; `roles.assign` for role mutation; `permissions.override` for individual override lifecycle.
- Confirmed Teaching onboarding is a single transaction that checks effective `roles.assign` before creating account/profile/default Teacher role; Non-teaching onboarding receives no default Teacher role. No new mismatch or policy expansion identified.
- Automated responsive suite is green, but final visual acceptance of Account & Access at narrow phone/tablet widths remains a separate sign-off gate.


## 2026-11-29 — Staff Profile: Account & Access completion sign-off

- Final authenticated manual acceptance completed for role assignment/revocation, individual permission override save/removal, account disable/re-enable, password reset and one-time credential handoff, forced password change/re-login, and live effective-permission refresh in an existing signed-in session. Audit History entries and resulting access states were checked by the user.
- Final visual review: desktop/tablet layout was reported correct; the remaining narrow-phone delegated-permission selector issue was fixed. The selected permission label and dropdown options now wrap instead of overflowing or truncating. User confirmed the full permission label is visible on the following line on mobile.
- Latest user-run verification after pulling 496ac279: design-token check + TypeScript typecheck PASS; production build PASS; focused permission-override test 1/1 PASS; full staff-management.spec.ts 150/150 PASS; staff-responsive.spec.ts 1/1 PASS.
- Route-level permission matrix and onboarding checks found no remaining mismatch. Protected School Admin/self-target rules, same-school boundaries, exact active delegation checks, transactional audit writes and fresh effective-permission loading remain enforced by backend code.
- **Account & Access page: COMPLETE for the currently approved scope.** This is a page-level sign-off, not completion of the entire Staff Management area. Document upload/storage/download remains explicitly deferred and excluded. main untouched; work performed on work.


## 2026-11-29 — Staff Profile: History & Activity completion sign-off

- Source review confirmed the audit history is gated by `school.audit.read`, scoped to the selected staff principal and school, ordered newest-first, and fetched in bounded pages of 50. The response/UI expose safe audit summaries rather than raw metadata; refresh, empty, loading, retry, employee-switch and pagination behavior are covered.
- Reviewed audit writers and event mapping for account/profile, credentials, role/permission changes, qualifications/certifications/experience, attendance, leave, substitutions and academic assignments. No missing event association or cross-employee mixing defect was identified in this pass.
- User-run verification before the final visual polish: design-token check/typecheck PASS; production build PASS; targeted History & Activity Playwright 5/5 PASS; Go backend tests PASS; `go vet ./...` PASS; responsive Staff Management Playwright 1/1 PASS.
- Following the user's visual feedback, reduced Successful/Failed status badge typography, aligned Refresh to the right of the heading/description block, and reordered pagination controls to **Older events | Page number | Newer events**. Newer returns toward the latest page; Older moves toward earlier events. Added E2E assertions for the compact status size and control order.
- User-run verification after the polish commits: `npm run typecheck` (including design-token check) PASS; production build PASS; focused bounded-history/safe-summary Playwright 1/1 PASS; responsive Playwright 1/1 PASS. User manually reviewed desktop, mobile and tablet layouts and reported all look correct.
- **Staff Profile → History & Activity: COMPLETE for the currently approved scope.** This is a page-level sign-off, not completion of the whole Staff Management area. Document upload/storage/download remains explicitly deferred/excluded. Work performed on `work`; `main` untouched.


## 2026-11-29 — Staff Profile: Workload & Timetable verification close-out

- Workload & Timetable scope reviewed: teacher's own timetable/workload, School Admin school-wide workload report, weekly multi-day aggregation, busiest-day calculation, sections/subjects/teaching days, missing-current-academic-year handling, search/filter and CSV export, teacher self-scope, and the rule that an unscheduled period is not evidence of teacher availability.
- Frontend automated coverage includes multi-day workload fixtures (Monday + Wednesday), aggregate totals and busiest day, CSV contents/quoting, teacher-only access, employee-switch isolation, school-wide report, missing academic year, and timetable conflict preview. User-run focused multi-day CSV assertion passed **1/1**; earlier focused workload scenarios passed **5/5**, timetable conflict preview **1/1**, and responsive check **1/1**. TypeScript/design-token check and production build passed after the Refresh alignment change.
- Backend PostgreSQL integration fixture now verifies two weekday rows for one teacher (Monday and Wednesday), correct per-day counts, school-wide inclusion of non-teaching/inactive/legacy staff, teacher self-scope, and cross-school/academic-year denial. User ran the focused PostgreSQL integration test with `RUN_POSTGRES_INTEGRATION_TESTS=1`: **PASS**.
- Final user-run backend verification on 2026-11-29: `go test ./...` **PASS** across all packages, including PostgreSQL-backed repository tests; `go vet ./...` **PASS**.
- Workload Refresh control is right-aligned consistently with History & Activity; user visually accepted the alignment. Automated responsive coverage passed.
- **Staff Profile → Workload & Timetable: COMPLETE for the implemented and approved code scope.** Real-school-data acceptance remains pending because the user's school currently has no populated timetable records; no dummy timetable data was added to the live school. Validate real teacher schedules/report values after timetable setup. This data-dependent check does not block code-scope completion.
- Document upload/storage/download remains explicitly deferred and excluded from completion scope. Work performed on `work`; `main` untouched.

## 2026-11-30 — Staff employment end-date lifecycle (V81)

- Added `employment_end_date` and `employment_end_reason` (`relieved` / `terminated`) to `staff_profiles`. The date is inclusive; it cannot precede `joining_date`. Date and reason must either both be present or both be empty. Added a school-scoped partial index for profiles with an end date.
- Staff Profile → Employment now displays the final working date and exit reason. Edit profile exposes a date picker and reason selector; clearing the date clears the reason. UI validation rejects end dates before joining and requires a reason whenever an end date is set.
- Staff profile API/model/repository now persist and return both fields. Profile update audit metadata includes the end date and reason.
- Daily attendance roster and counts exclude dates after the employment end date. Monthly summaries include staff whose employment overlaps the month and aggregate only attendance records inside the employment date range; historical rows are preserved in storage.
- Individual attendance, bulk attendance and correction writes validate the date under the existing staff-profile row lock. Leave request creation validates both the first and last requested dates; approval revalidates the full range before creating attendance projections. The final working date remains eligible; the following day is rejected.
- Added PostgreSQL schema and inclusive-boundary integration assertions. **Pending local verification:** V81 migration on the test database, full backend tests + vet, frontend typecheck/build, Staff Management Playwright suite, and visual review. Do not apply V81 to the application database until the pre-migration backup is verified.
- Employment end dates do not delete attendance/leave/audit history. Existing login enable/disable controls remain separate from the employment date; automatic scheduled login revocation on a future end date is not part of this batch.
- `main` remains untouched; all changes are on `work`. Document upload remains deferred and excluded from scope.


## 2026-12-01 — Daily Staff Attendance: simplified page-level bulk actions

- Replaced the configurable mixed-status bulk composer with the two approved school-facing actions: **Mark All Present** and **Mark All Absent**. Individual P/A/HD/L marking and historical correction remain separate row-level workflows.
- Bulk actions apply only to unmarked staff in the currently displayed server-paginated page (50 rows maximum). Search and status filters continue to run before pagination. Existing P/A/L/HD records are skipped and never overwritten.
- Confirmation names the selected status, current page's eligible count, and already-marked skipped count. Backend atomic bulk endpoint remains the source of truth for rechecking eligibility, duplicates, tenant scope and all-or-nothing persistence.
- Reset remains limited to unsaved local drafts; it never deletes saved attendance.
- Added browser coverage for the two-action UI, skip counts, all-absent batch behavior and a 51-record fixture proving that page 1 submits exactly its 50 visible staff rather than page 2.
- Work only; main untouched. Local typecheck/build and focused/full Staff Management Playwright verification pending.


## 2026-12-01 — Employment end-date eligibility consistency follow-up

- Staff Attendance remains governed by the approved employment-period rule: joining date inclusive, employment end date inclusive, and no attendance after the end date. Student Attendance is a separate later task and was not changed in this batch.
- Fixed a lifecycle edge case: when an employee has a recorded relieving/termination date and the profile is also changed to Employment Status = Inactive, the final working date remains eligible for attendance. The next date is rejected. Inactive profiles without an employment end date remain ineligible.
- Applied the same date-aware eligibility to the Daily Attendance roster and count, individual/bulk attendance writes, and staff leave request/approval checks. Monthly summaries already retain ended employees' historical in-period attendance and continue to exclude records outside the employment period.
- Added PostgreSQL integration coverage for an inactive ended employee: final-day roster visibility and marking succeed; post-end marking is rejected and the employee is absent from the post-end roster.
- Product policy clarification added to [Calendar and Date Eligibility Policy](CALENDAR-DATE-ELIGIBILITY-POLICY.md).
- Verification is intentionally deferred per user instruction; no local tests were run in this batch. Automated CI may run from the pushed commits. Do not mark Staff Attendance 100% complete until the later agreed testing/acceptance phase.


### Follow-up — monthly summary employment-boundary regression coverage (2026-12-01)

- Added a PostgreSQL integration scenario for an employee whose profile is Inactive and whose relieving date is 31 December 2024.
- Confirms the employee's final-day attendance remains visible in the December monthly summary, while the employee is absent from the January summary after the employment end date.
- This is regression coverage only; testing remains deferred until the user starts the agreed test phase.


### Follow-up — employment-date changes versus existing leave (2026-12-01)

- Staff profile updates now serialize against leave-request creation for the same school/staff pair and reject a new Joining Date or Employment End Date that would place an existing Pending or Approved leave request outside the employment period.
- The API returns HTTP 409 with code `staff_has_conflicting_leave_requests`; the administrator must explicitly resolve or cancel the conflicting request before saving the employment dates. Existing leave and attendance history is not silently deleted or truncated.
- Added PostgreSQL integration regression coverage for a pending leave request extending beyond the proposed employment end date.
- Local tests remain deferred as requested. Do not mark Staff Attendance 100% complete until the agreed verification/acceptance phase.


### Follow-up — serialize leave approval with employment-date changes (2026-12-01)

- Staff leave approval now takes the same per-school/staff advisory transaction lock used by leave creation and employment-date updates.
- This closes the race where an in-flight approval could be invisible to the employment-date conflict query. The approval then rechecks the staff employment period before projecting leave attendance; an out-of-period approval is rejected.
- The API client preserves the backend HTTP 409 message, and the existing Staff Profile edit error feedback displays that message. No additional frontend change was required.
- Local tests remain deferred as requested; this is not a 100% completion claim.


### Follow-up — consistent leave-timeline lock ordering (2026-12-01)

- Manual leave attendance creation and linked leave-attendance correction now acquire the per-school/staff leave-timeline advisory lock before locking the staff profile row.
- This matches employment-date updates and leave-request creation, preventing a lock-order inversion in which a profile update held the timeline lock while waiting for a profile row already shared-locked by a leave-attendance transaction.
- Local tests remain deferred; CI verification is pending for the latest commit.


### Follow-up — approval request-row lock order (2026-12-01)

- Leave approval now reads the pending request's staff ID without taking a row lock, acquires the per-school/staff leave-timeline advisory lock, then locks and rechecks the pending request.
- This aligns approval with attendance correction and other leave-timeline mutations, avoiding the request-row/advisory-lock inversion that could otherwise deadlock concurrent operations.
- Local tests remain deferred; latest CI is pending.


### Follow-up — bulk attendance race-safe skip behavior (2026-12-01)

- The daily attendance UI sends only eligible, unmarked staff from the currently visible server-paginated page (maximum 50); it does not submit staff from other pages.
- The backend repository retains its existing 1,000-record capacity for non-UI callers and preserves atomic batch semantics: if a concurrent request has already marked one of the requested staff, the unique constraint rejects the batch rather than overwriting or partially applying it.
- Already-marked staff visible in the UI are excluded before submission. A concurrent conflict is returned as an error and the register can be refreshed; it is not reported as a successful partial skip.
- Local tests remain deferred; Backend CI is running for the latest changes.


### Follow-up — correction attendance-row lock order (2026-12-01)

- Linked leave-attendance correction now reads the attendance identity without a row lock, acquires the per-school/staff timeline advisory lock, then locks and rechecks the attendance row.
- If the attendance row's staff, date, or linked leave-request identity changed while waiting, the correction returns a conflict rather than applying a stale edit.
- This aligns correction with leave approval's timeline-before-row order and removes the remaining attendance-row/timeline inversion.
- Local tests remain deferred; CI is pending for the latest code changes.


### Follow-up — leave approval staff identity recheck (2026-12-01)

- After acquiring the timeline lock, approval now locks the pending leave request and verifies that its staff principal still matches the initially observed principal before proceeding.
- This prevents applying an approval under a stale staff timeline lock if request ownership were ever changed concurrently.
- No local tests have been run; latest CI verification is pending.


### Follow-up — normal attendance correction lock order and end-date regression (2026-12-01)

- The standard P/A/L/HD attendance correction path now reads the attendance identity, takes the per-school/staff timeline advisory lock, then locks and rechecks the attendance row before validating the employment period and changing the record.
- This brings normal corrections into the same timeline-before-row lock order as linked leave corrections and leave approval.
- Added a PostgreSQL integration regression that creates a legacy attendance row after the employee's end date and asserts that the normal correction endpoint rejects it with the employment-end-date error.
- Local tests remain deferred; CI for the latest code commit is pending.


### Correction — bulk attendance API contract (2026-12-01)

- CI exposed that applying the UI's 50-row page limit to the general repository API broke an existing 1,000-record integration contract. The repository capacity is restored to 1,000; only the UI request remains page-scoped to at most 50 staff.
- CI also confirmed that the established atomic conflict behaviour is relied upon by concurrent-write and existing-record regression tests. Conflict-safe partial insertion was reverted. The database unique constraint continues to prevent overwrites; concurrent conflicts fail the whole transaction atomically.
- The UI success toast reports only the actual successful created count; it does not claim a concurrent conflicting batch was partially skipped.

## 2026-12-01 — Staff attendance pagination and bulk ceiling

- Daily and monthly staff attendance pages are limited to 50 rows per server request. Staff beyond the first 50 remain available through subsequent pages; pagination remains database-backed and does not load the whole staff directory into one request.
- Both attendance bulk repository paths now reject batches above 50 targets. The UI's existing page size is 50, so a bulk action is naturally confined to the current page. The backend uses `ON CONFLICT DO NOTHING` for an attendance row already created for the same staff/date, preserving the original status; the audit CTE records only newly inserted rows. The UI reports how many page targets were marked and how many were skipped.
- Replaced the obsolete 1,000-target bulk integration scenario with a regression asserting that both bulk write paths reject 51 targets without creating attendance rows.
- The PostgreSQL scale regression still creates more than 1,000 staff to verify that daily and monthly pagination can traverse the complete result set in 50-row pages. This is pagination coverage, not a 1,000-person bulk feature.
- Local tests remain deferred until the user starts the testing phase.


---

## 2026-12-01 — Staff Leave & Holidays product scope locked

- Added the canonical [Staff Leave & Holiday Management Specification](STAFF-LEAVE-HOLIDAYS-SPECIFICATION.md), based on public school ERP documentation and Indian school-calendar references.
- **Locked:** Staff Leave Year = School Academic Year; School Holiday Calendar = School Academic Year. Both use the school's configured AY start/end dates; neither defaults to January–December.
- **Locked:** holiday create/edit uses inclusive From Date–To Date. One-day holidays use equal endpoints; long summer/winter vacations are stored as one range, not dozens of daily rows. A December–January range is allowed when wholly inside the selected AY.
- Phase 1 page scope: Leave Applications, Leave Calendar, School Holiday Calendar, Leave Reports, Attendance integration, 50-row pagination, permission isolation, audit/rollback and responsive acceptance.
- Holiday categories, range/AY/overlap validation, deactivate/reactivate, selected-AY list/calendar and complete filtered CSV export are specified. Holidays remain separate from staff leave and must not silently mutate attendance or approved leave projections.
- Phase 2 remains employee self-service, AY-based entitlement/balance ledger, mid-year joining policy, carry-forward, notifications and delegation. No balance/carry-forward is added to Phase 1.
- Supporting document upload remains explicitly deferred until secure storage is purchased/selected and go-live; it is excluded from current completion percentage. Payroll remains out of scope.
- **Implementation status:** documentation only. Existing single-date holiday implementation is not yet claimed to satisfy the new date-range requirement. Inspect schema, API, UI and tests before implementation; no migration or persistent DB change was made. Continue one page at a time on `work`; `main` untouched.

### Correction — Academic Year has no fixed calendar convention (2026-12-01)

- School Admin controls the Academic Year name, start date and end date in the existing Academic Year setup. Valid duration and month boundaries are school-configurable; the product must not assume April–March, January–December or exactly 12 months.
- Staff Leave Year and School Holiday Calendar use the selected Academic Year record and its exact stored boundaries. No year-label parsing or calendar-year fallback.
- Holiday ranges are inclusive and must be fully contained within that AY. One-day holidays use the same start/end date; long summer/winter vacations remain one range record. Crossing calendar boundaries is valid when contained in the selected AY.
- This correction supersedes any roadmap example or regional research reference that might imply April–March as a product default. See the canonical specification §2 and §10.


## 2026-12-05 — Academic Assignments rules finalized; implementation queued

- Added the canonical [Academic Assignments Product & Technical Specification](ACADEMIC-ASSIGNMENTS-SPECIFICATION.md). Permanent Subject Teacher and Class In-charge responsibilities remain separate from timetable scheduling; temporary/acting Class In-charge coverage remains a later separate workflow.
- Confirmed one permanent Class In-charge per section on any date, with no Primary/Additional designation. Effective From is required; Effective To is optional and inclusive. Both dates must be within the selected Academic Year. Same teacher + section + subject Subject Teacher assignments may not overlap; intentional co-teaching by different teachers remains possible. Permanent Class In-charge date ranges for one section may not overlap.
- Existing implementation already has create/list/revoke APIs and UI, same-school/eligible-Teaching guards, immutable history, separate permissions and timetable links. It does not yet persist effective dates or notes/reason. V26 prevents revocation while timetable entries depend on the assignment; preserve this until date-aware timetable dependency handling is implemented and verified.
- Implementation sequence: Batch 1 Subject Teacher lifecycle; Batch 2 Class In-charge lifecycle; Batch 3 timetable dependency integration; Batch 4 acting coverage. Update schema, API, UI, tests and documentation together. No implementation or test pass is claimed by this planning entry.


## 2026-12-05 — Academic Assignments simplicity and data-minimization correction

- User-approved rule: keep Academic Assignments simple and fast; show only fields required to create and manage the responsibility, and do not store speculative data.
- Subject Teacher form: Academic Year, Section (Class derived/displayed), Subject, Teacher, Effective From; Effective To is optional.
- Permanent Class In-charge form: Academic Year, Section, Teacher, Effective From; Effective To is optional.
- Explicitly exclude Notes/Reason, free-text revoke reasons, periods-per-week, Primary/Additional and unneeded categories/fields. Keep only server-generated audit metadata needed for accountability.
- This correction supersedes the earlier Notes/Reason wording in the Academic Assignments checkpoint/specification. No application code or schema has changed in this docs-only correction.


## 2026-12-05 — Academic Assignments Phase 1 dependency audit

- Migration head on `work` is V86; the next additive migration number is V87. V17 stores assignment creation/revocation timestamps, V18 enforces append-only history, and V26 binds weekly timetable entries to Subject Teacher assignments and blocks revocation while timetable entries depend on them.
- Phase 1 cannot update only the assignment form/API: current Subject Teacher assignment dates also affect student-roster authorization (`academic_enrollment_repository.go`) and substitution eligibility by `cover_date` (V60). These consumers must be updated together so future/expired assignments do not continue granting access.
- Weekly timetable entries have no occurrence date. Until Phase 3 adds date-aware integration, future-dated or finite-range assignments must not be used by weekly timetable entries; preserve V26's existing dependency guard.
- Legacy effective-date backfill policy is recorded in the canonical specification: derive Effective From from `assigned_at` in IST, clamp to the selected Academic Year's exact boundaries, leave Effective To unknown/NULL, and preserve original audit timestamps. No guessed historical end dates.
- This is an audit/specification update only. No application code, migration or database changed; implementation and tests remain pending.


### Phase 1 implementation progress — V87 migration authored (2026-12-05)

- Added `000087_add_teacher_subject_assignment_effective_dates.up.sql` and its down migration on `work`.
- V87 adds `effective_from` / nullable `effective_to`, backfills legacy Effective From from `assigned_at` in Asia/Kolkata and clamps it to the Academic Year's saved boundaries, while preserving `assigned_at` and `revoked_at`.
- V87 enforces date ranges within the Academic Year, uses an advisory-lock-protected overlap check for the same teacher + section + subject (different teachers may co-teach), and adds a lookup index. It contains no Notes/Reason fields.
- For rolling compatibility, the database trigger supplies a current-IST/clamped Effective From when an older client omits it. The new API/UI will still make Effective From explicit and required.
- Migration has been authored/committed only; it has NOT been run against any database. No backend/frontend code or automated tests have yet been changed/run for this migration.


### Phase 1 — Subject Teacher dates: repository, API and UI batch (2026-12-05)

- Added date fields to the Subject Teacher repository model and list/create queries; the public API requires `effective_from`, accepts optional `effective_to`, validates date syntax/order, and maps same-teacher overlap to HTTP 409 with a field error.
- Preserved the existing service/repository interfaces for legacy callers while adding the date-aware creation method. Legacy internal callers use the V87 DB trigger's IST/current-year-clamped default; the public endpoint does not permit omission.
- Updated the existing Staff Management assignment screen: required Effective From, optional Effective To, Academic Year min/max constraints, IST-based default clamped to the selected year, and effective period in the assignment list. No new page or unnecessary fields.
- Added PostgreSQL integration assertions for returned effective dates and rejection of overlapping ranges.
- These changes are committed on `work`, but have not been built or tested in a local runtime. The V87 migration has not been run against a database. Student roster authorization and substitution date checks remain a required follow-on before Phase 1 can be called complete.


### Phase 1 — assignment date enforcement across consumers (2026-12-05)

- Updated the teacher student-enrollment roster authorization to grant Subject Teacher roster visibility only when today's Asia/Kolkata date falls inside the assignment's effective range. Class In-charge authorization remains unchanged pending Phase 2 date support.
- Added V88 database guards: weekly timetable entries can only reference an assignment effective today with no Effective To (weekly timetable has no occurrence date); dated substitute coverage requires the substitute's matching Subject Teacher assignment to be effective on `cover_date`.
- V88 retains V26's timetable dependency/revoke guard and V60's substitution validation; the new guards are additive.
- V88 and the roster query change are authored/committed but have not been run against PostgreSQL. No build, Go test, vet, typecheck, build or Playwright run has been performed in this environment. Phase 1 remains unverified until local validation and any resulting fixes.

## Academic Assignments — Batch 2 progress

Permanent Class In-charge effective dates are now implemented in source on `work`:
- V89 date columns, IST legacy backfill, Academic Year range checks and serialized overlap protection.
- Required Effective From / optional Effective To in the API and existing assignment form.
- Effective period and Scheduled / Active / Expired / Revoked status in the assignment list.
- Current-IST date enforcement in student roster, enrollment-history and attendance authorization.
- PostgreSQL integration assertions for adjacent successor periods, inclusive overlap and out-of-year rejection.

**Not yet verified:** local V89 migration application, backend tests/vet, frontend typecheck/build and focused Playwright. Batch 2 remains in progress until these pass. Timetable integration and Acting Class In-charge remain later phases.


## 2026-12-06 — Academic Assignments permanent lifecycle implemented; acceptance pending

- Implemented the permanent Academic Assignments lifecycle on `feature/academic-assignment-lifecycle`: Subject Teacher and Class In-charge effective dates, inclusive overlap protection, effective-date authorization, history retention, dependency preview, transactional end operations, explicit atomic timetable replacement/removal, and one-step atomic permanent Class In-charge replacement.
- Latest backend CI [47619722367](https://github.com/TheSumitNain/school-management-system/actions/runs/47619722367) passed migrations, full Go/PostgreSQL integration tests and `go vet`.
- Frontend production build passed in CI. Full Playwright suite reported 197 passed, 11 failed and 1 flaky; all Academic Assignment-related scenarios passed, including the legacy Staff Management assignment workflow and dedicated end/replacement flows. Failures are in other Staff/Leave/Attendance/Settings/report/responsive scenarios and remain visible as broader-suite failures.
- PR #8 remains Draft. User can begin authenticated manual testing from the feature branch; local Windows validation and manual acceptance are still required before marking the tab complete or merging.
- Acting/temporary Class In-charge remains deferred Phase 4. Do not apply migrations to the persistent `school_management` database during validation.


## 2026-12-06 — Academic Assignments latest local verification checkpoint

- Supersedes the earlier “Not yet verified” / “acceptance pending” wording above for the implementation and automated validation listed here; those entries remain as chronological history.
- User-run Windows checks passed on the latest feature branch: backend full PostgreSQL integration suite, `go vet`, frontend typecheck/design-token check, production build, and dedicated Academic Assignments Playwright (**6/6**).
- The End Assignment empty dependency-preview UI was corrected and covered by Playwright. User manually confirmed the empty-state message in the actual app and cancelled without changing the assignment.
- Qualification mismatch advisory was manually verified for both mismatch and missing-specialization cases.
- Remaining authenticated acceptance: inspect a Subject Teacher assignment that actually has linked weekly timetable entries, verify the dependency preview and resolution choices without committing a timetable change, and finish read-only/no-manage access-scope review. PR #8 remains Draft; no merge approval has been given.
