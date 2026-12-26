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
- **V202–V203:** supporting timetable lifecycle/read-model updates and school-hours snapshot/operational projection changes.
- **V204:** removed legacy edit-workspace and Move to Draft API routes; revoked workspace create/read/mutate/apply database entrypoints from runtime and publisher roles. Legacy tables/history are retained, not dropped. Fixed deletion ordering for scheduled Auto-publish.
- **V205:** added a private transaction marker so deletion holding the school mutex can safely cancel a claimed/processing Auto-publish schedule without weakening ordinary editor guards. The marker is inaccessible to application roles and must be cleared before commit.
- **V206:** recipient-scoped timetable publication notifications. School Admin retains the oversight feed; affected active teachers and linked parents of actively enrolled students receive only alerts for their allocated timetable entries/sections. Per-recipient acknowledgement prevents one person's dismissal from hiding another person's alert. Upcoming Auto-publish reminders remain visible for the full seven-day lead-up, cannot be dismissed, and disappear when no longer scheduled. Applied notices persist per recipient until acknowledged.
- **Frontend:** same Draft/Published editor and weekly grid, School Start/End settings, Weekly Timetable details card, Versions year selector and Refresh. Teachers with timetable-read access see the Timetable updates panel. Parent alert list/acknowledgement API routes are supported; parent portal UI remains deferred with the broader parent app.
- **Integration coverage:** same-record settings and period edits assert unchanged timetable row count/ID, Published status, immutable prior snapshots and append-only publication history. Notification tests cover affected teacher/parent audiences, unrelated parent exclusion, independent acknowledgements, non-dismissible upcoming reminders and persistent applied notices.

## Verification

- Backend CI passed in push run `51890162462`; the matching pull-request run `51890167831` completed migration application, Go tests, PostgreSQL integration tests and `go vet` successfully (runner cleanup was the only remaining step at last inspection).
- Frontend run `51890167836`: TypeScript/Vite production build passed and all timetable-related Playwright coverage passed, including the updated “Timetable updates” alert-region assertion. Three shards passed completely; shard 4 had 62 passing tests and one unrelated Staff Management last-working-date calendar assertion at `staff-management.spec.ts:8725` (the expected disabled date button was not rendered). Keep this unrelated Staff Leave failure out of the Timetable/Substitution scope.
- Local migration application: V206 rollback-only SQL validation passed and confirmed the database/migration marker remained unchanged. A one-time DBA-run local grant gave `school_owner` REFERENCES on `public.auth_principals`, required by the recipient-state foreign key. V206 then applied successfully. Both direct `schema_migrations` and golang-migrate diagnostics confirm `version=206, dirty=false` (2026-12-26). The guarded recovery command refused because the DB was already at `205/false`; it made no changes. The subsequent one-step migrate attempt found no V207 migration file, and the diagnostic confirmed V206 clean.
- This local migration work did not touch production or deployment. Runtime and publisher direct SELECT privileges on `auth_principals` were not expanded.

## Remaining

- Run focused local real-data acceptance smoke tests: verify Published edits preserve the exact timetable row count/IDs, Published status, effective date, immutable publication history and substitution history; verify affected teacher/linked-parent notices and independent acknowledgement.
- Verify the seven-day Auto-publish reminder lifecycle in the running application.
- Do not rerun unrelated Staff Management tests as part of timetable work. Continue focusing on Timetable and Staff Substitution.


## V207 follow-up — recipient alert parent-account ACL (2026-12-26)

- Local runtime log reproduced the V206 alert failure: `permission denied for table parent_accounts (SQLSTATE 42501)` while iterating `ListPublicationAlerts`.
- The affected V206 SECURITY DEFINER functions are owned by `school_owner`; parent audience checks require only `parent_accounts.principal_id` and `parent_accounts.mobile_verified_at`.
- V207 grants column-level SELECT on those two columns to `school_owner` only. Migration assertions ensure neither `school_runtime` nor `school_timetable_publisher` receives the columns. Rollback revokes the scoped grant.
- Commits: up `2d61b6f6fb5010e0a3a182e643d2715195843ce8`, down `bef3744e22b2bdc2ae741ca82a87f31f3f9448ec`; status doc commit `44a2c25e0b50182796f75d5168d40e4301b19172`.
- Not yet locally applied or CI-verified. Do not manually grant privileges; use the migration after a fresh local backup.
- The versions endpoint later returned HTTP 200 in the same captured session, so the earlier timezone 409 is not the currently reproduced blocker. Re-check only if it recurs.
## Legacy workspace lock correction — 2026-12-26

- V204 retired the Published Edit Workspace API, but the Go repository still rejected source timetable edits, publication withdrawals and deletion whenever an old workspace row remained in `editing` state.
- Removed that obsolete source-lock check from the current same-record settings/period mutation path, publication withdrawal path and timetable deletion path. Existing workspace rows and child records remain retained as legacy history; no cleanup, merge, clone or new timetable revision is performed.
- The hidden-child guard remains in place so legacy child timetable IDs cannot be edited or exposed through normal timetable APIs.
- Added PostgreSQL integration coverage that seeds a legacy workspace row, verifies Published same-record editing succeeds on the original timetable ID, then verifies deletion withdraws/tombstones that same record while retaining the legacy workspace and publication history.
- Pending: run the focused PostgreSQL integration test and backend package tests, then repeat local ID 16 edit/delete and ID 19 settings/Weekly Timetable acceptance checks.
