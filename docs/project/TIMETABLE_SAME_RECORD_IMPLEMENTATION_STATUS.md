# Timetable same-record implementation status — 2026-12-26

## Final behavior

- Draft and Published timetables use the same original timetable record and the same editor. Editing never creates a clone, child timetable, revision row, or duplicate version.
- A Published edit withdraws and republishes atomically inside one transaction, preserving the same timetable version ID and Published status. Historical publication snapshots/events remain immutable.
- School Start (first bell) and School End (dismissal bell) are version-level settings shared across weekdays. Existing rows remain unset until configured; no defaults are invented.
- Weekly Timetable shows the current effective weekly grid Monday–Saturday, with a compact details card above it for timetable name, academic year, effective dates, School Start and School End. No date picker.
- Versions includes Academic Year filtering and Refresh while preserving the selected/expanded timetable. Draft and Published share the same grid and controls.
- Legacy Published Edit Workspace and Move to Draft are not part of the active workflow.

## Implemented

- **V201:** same-record Published edit transaction boundary and School Start/School End persistence. SECURITY DEFINER begin/finish wrappers use the runtime transaction, signed withdrawal/publication lifecycle, school write mutex and a commit guard. No broad direct DML is granted to runtime or publisher roles.
- **V201–V203:** supporting timetable lifecycle/read-model updates and school-hours snapshot/operational projection changes.
- **V204:** removed legacy edit-workspace and Move to Draft API routes; revoked the workspace create/read/mutate/apply database entrypoints from runtime and publisher roles. Legacy tables/history are retained, not dropped. Fixed deletion ordering for scheduled Auto-publish.
- **V205:** added a private transaction marker so a deletion holding the school mutex can safely cancel a claimed/processing Auto-publish schedule without weakening ordinary editor guards. The marker is inaccessible to application roles and must be cleared before commit.
- **Frontend:** same Draft/Published editor and weekly grid, School Start/End settings, Weekly Timetable details card, Versions year selector and Refresh are present. The PublishedEditWorkspaceEditor component and its state are absent from the active page.
- **Integration coverage:** same-record settings and period edits assert unchanged timetable row count/ID, Published status, immutable prior snapshots, append-only publication history and no pending edit marker. Concurrent worker/delete coverage accepts either safe lock winner and asserts no active publication remains.

## Verification

- Backend CI completed successfully in runs 51886695747 and 51886690376 (migration application, Go tests, PostgreSQL integration tests and vet).
- Frontend TypeScript/Vite production build passed in run 51886695746. Three Playwright shards passed. The remaining shard failure is an unrelated Staff Management last-working-date calendar assertion (staff-management-staff-lea-146d5); timetable browser tests passed.
- V205 migration assertions passed in CI. The local database has not been changed: last confirmed local schema is V200, dirty=false. V201–V205 still require local preflight and application.
- No production database or deployment has been touched.


## Recipient-notification source audit — 2026-12-26

- Added [TIMETABLE_RECIPIENT_NOTIFICATIONS_DESIGN.md](TIMETABLE_RECIPIENT_NOTIFICATIONS_DESIGN.md) with the recipient contract and implementation sequence. The existing V156/V158 publication alerts remain Admin-only; the shared frontend toast helper is transient and is not a notification centre.
- Source audit confirmed the immutable V172 publication snapshot stores allocation teacher and section identity under `content_snapshot.allocations[].entry`. Applied notices must resolve recipients from the exact publication snapshot, not the mutable same-record timetable row.
- Parent recipients must be resolved through active enrollment → active student-guardian relationship → active portal-enabled guardian → active Parent Guardian link → active verified Parent account. Guardian contact records alone are not authenticated Parent accounts.
- The current API router has Parent OTP authentication but no authenticated Parent notification route or school-selection context. A Parent API must validate the selected school against the live link chain; it must not reuse staff-only school auth or assume one home school. Parent UI is not currently present, so no new dashboard surface is being invented.
- The V60 composite-key migration fix was committed as `673d7992546bff0a34603d5774cea1a3b7cadacf`; exact-head Backend CI run [51887409498](https://github.com/TheSumitNain/school-management-system/actions/runs/51887409498) completed **SUCCESS**. The index adds the exact composite uniqueness PostgreSQL requires for the tenant-scoped FK; local DB remains untouched.
- No V206 migration or notification runtime code has been created yet. Next implementation batch: recipient-scoped storage/SECURITY DEFINER expansion + refresh/list/read functions, then repository/service/routes, staff notification surface, and integration tests. Existing Admin alerts remain unchanged.

## Remaining

- Implement persisted timetable notifications for affected teachers and linked parent/guardian accounts, not a school-wide Admin-only broadcast. Upcoming Auto-publish reminders must remain visible for the full seven-day lead-up until due or cancelled; show an applied notice after the effective date. Audience must come from actual timetable teachers and affected class/section enrollments.
- Complete local migration preflight and focused manual smoke tests before providing pull/migration commands.
- Do not rerun unrelated Staff Management tests as part of timetable work. Continue focusing on Timetable and Staff Substitution.

This document is the current source of truth for timetable implementation status. Older dated audit notes in STATUS.md and the historical staging design below are superseded wherever they conflict with this document.
