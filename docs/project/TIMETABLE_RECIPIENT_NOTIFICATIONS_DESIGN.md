# Timetable recipient notifications — implementation contract

Date: 2026-12-26  
Branch: `feature/academic-assignment-lifecycle`

## Purpose

Add persistent, in-app timetable notices for the people whose day-to-day schedule is affected. This complements (and does not replace) the existing School Admin publication alerts in `timetable_publication_alerts`.

The existing V156/V158 alerts are school-scoped Admin alerts. Their list function requires an active staff account, but the frontend renders them only for users with `timetable.manage`. They are not a recipient notification centre. `frontend/src/shared/notifications.ts` dispatches transient toast events only; it is not durable storage.

## Recipient rules

### Teachers

Resolve recipients from the timetable content itself:
- For an upcoming Auto-publish schedule, use the scheduled timetable version's current allocations.
- For an applied publication, use the immutable `timetable_publication_content_snapshots.content_snapshot` for that exact publication episode. Read each `allocations[].entry.teacher_principal_id`; do not resolve from the current mutable timetable version, because a later same-record edit may have changed it.
- Include only active same-school staff principals/accounts at delivery/list time. Deduplicate a teacher who has multiple allocations.

### Parents / guardians

Resolve recipients only through the full active relationship chain:
- snapshot allocation section IDs;
- active `student_enrollments` in the same school and academic year for those sections;
- active students;
- active `student_guardians` relationships;
- active guardians with Parent Portal enabled;
- active, unrevoked `parent_guardian_links`;
- active Parent principal/account with verified mobile identity.

Do not notify every guardian contact record: an unlinked contact is not an authenticated Parent account. Do not cross school or academic-year boundaries. Deduplicate a Parent principal linked to multiple affected students/guardians/sections.

## Notification lifecycle

1. **Upcoming Auto-publish**: create a durable reminder for each resolved recipient while the schedule is still `scheduled`, Auto-publish is ON, and its school-local effective date is in the next seven days (strictly after today, through today + 7). Keep the same deduplicated reminder visible through the whole window. It is non-dismissible while pending. Remove/cancel it only when the schedule is cancelled, Auto-publish is switched OFF, the schedule is superseded/rescheduled, or the effective date is reached.
2. **Applied timetable**: after the exact publication effective date has arrived in the school's timezone, create one durable notice per recipient for that publication episode. The notice must identify the timetable and exact effective date. Keep it available until read/acknowledged; never rewrite a prior notice when a later publication is created.
3. Refresh/delivery must be idempotent under concurrent workers. A unique key must bind school, recipient principal, notification kind, and schedule/publication episode.
4. Persist in-app notices only in this scope. Do not send SMS, OTP, email, or push notifications; no provider integration is implied.

## Data and API boundaries

- Keep the existing Admin alert table/functions and their semantics intact.
- Add a separate recipient-scoped notification table with immutable identity/content fields and only a monotonic read/acknowledgement transition.
- Store `school_id`, recipient principal/type, notification type, dedupe key, timetable version, schedule/publication reference, exact effective date, title/message, creation time, and read time.
- The database list/read operation must bind the authenticated principal to the requested school on every call. Staff must be active same-school users. Parents must have an active same-school Parent Guardian link to an active, portal-enabled guardian and active student relationship. A caller-supplied school ID alone is never authorization.
- Do not grant direct table DML to `school_runtime` or `school_timetable_publisher`; use narrowly scoped SECURITY DEFINER functions owned by `school_owner`, fixed search paths, PUBLIC revocation, explicit grants and privilege assertions.
- Parent principals can be linked to multiple schools, while the current API router exposes Parent OTP endpoints but no authenticated Parent notification route or school-selection context. Therefore, the Parent read API must explicitly validate the selected school against the live relationship chain; do not reuse the staff-only `/school` auth context or infer a single home school.
- The Phase 1 parent UI is not currently present. Persist Parent notices and expose a narrowly authorized API contract without inventing a new parent dashboard/navigation surface in this batch. Wire the Parent UI when that product surface is approved.

## Required tests

- Recipient expansion includes only teachers allocated in the exact version/publication and deduplicates multiple allocations.
- Parent expansion includes only active enrolled students in affected sections with active guardian links and active Parent accounts; revoked, inactive, unverified, non-portal, and cross-school links are excluded.
- Upcoming reminder appears for each of the seven lead-up days, retains one stable ID across refreshes, cannot be dismissed early, and is removed on cancel/OFF/reschedule/due.
- Applied notice is not created before the school-local effective date; is created after it; uses the exact date; and is deduplicated by publication episode.
- Same-record edits use the new publication's immutable snapshot for the applied audience; prior publication snapshots and their already-issued notifications remain unchanged.
- Concurrent refresh calls cannot create duplicate notices.
- A staff or Parent principal cannot list, read, or acknowledge another principal's notification or another school’s notification.
- School/timezone boundaries, Parent multi-school membership, and deleted/ended enrollment behavior are covered.

## Source audit completed

- V156/V158 provide Admin-only persistent publication alerts and a seven-day upcoming reminder.
- V172 snapshots store `allocations` as objects containing `entry`, `period`, `teacher`, `subject`, `section`, `class`, and `teacher_subject_assignment`. The exact teacher ID is available at `allocations[].entry.teacher_principal_id`; section ID is available at `allocations[].entry.section_id`.
- V17 provides academic-year/section-scoped student enrollments.
- V11/V12 provide school-scoped student/guardian relationships and authenticated Parent links. Parent accounts are distinct from guardian contact records.
- The current router has staff timetable routes and Parent OTP authentication routes, but no authenticated Parent notification route. This is a real integration boundary, not permission to expose Parent records through staff endpoints.

## Status

Design/source audit only. No V206 migration, repository/API implementation, notification UI, local DB operation, or production action has been performed by this document. Implement in this order: migration + SECURITY DEFINER recipient expansion/refresh/list/read functions; repository/service/handler routes for staff and Parent; staff timetable notification UI; focused SQL integration and browser tests; then local migration preflight. Keep the existing Admin alert UI unchanged.
