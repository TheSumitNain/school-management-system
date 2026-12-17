# School Timezone Consumer Inventory — Supplement 4

**Status:** Enrollment write-path audit and archive-date confirmation  
**Branch:** feature/academic-assignment-lifecycle  
**Date:** 2026-12-08

## Enrollment insert-path audit

File: `backend/internal/repository/academic_enrollment_repository.go`

The three production enrollment creation paths all explicitly provide DATE values; the schema's `DEFAULT CURRENT_DATE` is not used by these normal application writes:

1. **Combined first admission** (`CreateStudentAdmission`): inserts `admission_date` and sets `enrolled_at` to the same explicitly parsed admission date (`$8,$8`). This is a user-selected historical/business date, not a "today" default. Preserve it exactly; do not replace it with the school's current date.
2. **Additional enrollment** (`CreateStudentEnrollment`): inserts explicit `admission_date` and `enrolled_at` arguments. The handler requires both values and parses them as date-only values.
3. **Promotion** (`PromoteStudentEnrollment`): closes the source enrollment with the supplied destination `enrolledAt` and inserts the destination enrollment with explicit admission/enrollment dates. Preserve the supplied dates and existing checks against source enrollment and recorded attendance.

The integration fixture `academic_foundation_v17_integration_test.go` contains direct SQL inserts that omit `enrolled_at`, so it exercises the schema default. Those test fixtures should use an explicit fixture date where deterministic behavior matters, or explicitly document that they are testing the database default. Do not infer a production path from that fixture.

**Conclusion:** No normal production enrollment write path found in this pass relies on the `enrolled_at DEFAULT CURRENT_DATE`. The default remains a schema-level fallback for direct SQL/other future writers. It should be removed only after a complete writer audit and a deliberate compatibility decision; do not silently change admission/enrollment dates.

## Student archive current-date defect candidate

File: `backend/internal/repository/student_profile_repository.go`

- Archiving a student closes active enrollments using `ended_at = GREATEST(CURRENT_DATE, enrolled_at)`.
- This expression uses the PostgreSQL session timezone, not the owning school's timezone.
- The operation already has `schoolID` and runs inside a transaction, so it can be changed to use a trusted, once-resolved school-local DATE supplied by the request/transaction context.
- Preserve `GREATEST(local_today, enrolled_at)`; it protects the existing CHECK constraint when a future-dated admission is archived before its first attendance day.
- Keep the archive update and audit event in the same transaction. Do not rewrite historical enrollment dates.

## Enrollment list authorization date consumers

File: `backend/internal/repository/academic_enrollment_repository.go`

- Enrollment history/directory predicates use explicit IST current date to decide whether the actor's Class In-charge assignment is effective.
- These are read authorization/visibility predicates. They must use the same resolved school-local DATE as the rest of the request.
- Existing assignment effective_from/effective_to values remain DATE-only inclusive comparisons.

## Exact migration semantics clarification

V17's `enrolled_at DEFAULT CURRENT_DATE` is an original schema default. Production admission/enrollment/promotion paths inspected here explicitly write their DATE values. V49's active replacements apply to the student attendance trigger, DOB CHECK, and physical measurement CHECK; they do not alter the enrollment column default.

## Implementation guardrails updated

1. Keep explicit user-supplied admission/enrollment/promotion DATEs unchanged.
2. For archive, supply the school's local current DATE and retain `GREATEST(local_today, enrolled_at)`.
3. Decide separately whether to retain or remove the `enrolled_at DEFAULT CURRENT_DATE` after all direct SQL writers and integrations are audited.
4. Do not treat the V17 default as evidence that the current production API silently defaults enrollment dates.
5. The school-local date provider must be resolved once per transaction/request; no per-field timezone DB calls.
6. Preserve enrollment row locking, source/destination ordering, attendance checks, and atomic audit behavior.

**No production code or migration changed in this supplement.**


---

## Additional Go timezone/date call-site audit

### Global helper limitation confirmed

`backend/internal/schooltime/date.go` currently defines one global `Asia/Kolkata` location. `DateAt`, `Today`, and `TodayDate` all use that process-wide zone. The fixed UTC+05:30 fallback is India-specific. This cannot support simultaneous tenants in different IANA timezones.

### Staff joining-date validation

`backend/internal/services/staff_account.go` defines `validStaffJoiningDate`, used by both profile creation and profile update. It directly loads `Asia/Kolkata`, falls back to fixed UTC+05:30, converts `time.Now()` into that location, and computes a date-only upper bound one calendar year ahead (including month-end clamping).

This is a school-local business date rule, not an absolute timestamp rule. The service already receives `schoolID`; pass an explicitly resolved school timezone into this validation. Preserve the one-year calendar-date rule and month-end behavior. Add tests for local midnight, leap day, and month-end in at least two different IANA zones.

### Handler date parsing

- `backend/internal/handlers/attendance_handler.go` parses `YYYY-MM-DD` with `time.Parse`. This creates a UTC-midnight Go representation of a date-only value. Do not reinterpret it as an instant or shift it when storing/returning the date.
- `backend/internal/handlers/academic_handler.go` parses academic-year start/end dates and assignment effective dates the same way. These remain date-only values; timezone affects current-day/eligibility comparisons, not the stored date.
- Attendance repository future-date and past-vs-current checks use global `schooltime.TodayDate()`; teacher assignment/class-in-charge SQL predicates still use explicit IST. These must share one school-local date resolved once for the authorized request/transaction.

### Do not blanket-replace time.Now()

The code-search results include `time.Now()` in JWT validation, TOTP verification, OTP and refresh/MFA challenge expiry, and password-breach cache TTL. These are absolute-instant or elapsed-time operations. Keep them based on UTC instants (prefer an injected clock for deterministic tests); do not convert them to school-local wall time.

By contrast, staff joining-date validation uses `time.Now()` only as the source for a school-local date-only business rule and must receive the school's timezone. Test helpers using `time.Now().UnixNano()` solely for unique fixture IDs are not timezone consumers.

### Branch-specific search limitation

GitHub code search returns results from the repository default branch, not necessarily this active feature branch. Its snippets/counts are not exhaustive evidence for the PR branch. For branch-specific verification, inspect files through the exact feature-branch ref or its Git tree/blob contents.

## Updated implementation guardrails

1. Resolve the school timezone once at an authorized boundary and pass it explicitly through service/repository calls and the transaction; helpers must not perform database lookups.
2. Keep date-only values as SQL `DATE` / validated `YYYY-MM-DD`; do not convert them as instants.
3. Keep actual event timestamps as UTC instants / `TIMESTAMPTZ`; format for display in the school's timezone.
4. Do not change authentication/security expiry, TOTP, token claims, or cache TTL to school-local time.
5. Trigger/function calendar decisions must derive timezone from the affected row's `school_id`, never the DB session timezone.
6. Preserve authorization, lock ordering, transaction boundaries, and existing eligibility rules.
7. Do not enable tenant-local date behavior until Go, SQL, frontend, scheduled jobs, and multi-timezone boundary tests are migrated.
8. The 240-file Go / 188-file migration tree count is a scope measurement, not proof every file has been exhaustively audited. Full branch-specific Go/SQL/frontend/job inventory remains open.


---

## Active SQL timezone consumers — branch-ref verification

The following `.up.sql` files were fetched from the exact `feature/academic-assignment-lifecycle` ref. These findings describe the active definitions introduced/replaced by those migrations; migration history must still be considered when determining which function body is current.

### Student attendance, DOB, and physical measurements — V49

`backend/migrations/000049_use_ist_school_calendar_for_attendance.up.sql`:

- Replaces `validate_v20_attendance_record()`; the future-attendance boundary is `CURRENT_TIMESTAMP AT TIME ZONE 'Asia/Kolkata'`.
- Replaces the `student_basic_details_birth_date` CHECK with a global IST date comparison.
- Adds `student_physical_details_measured_on_not_future`, also using global IST.
- Attendance identity immutability, enrollment-period bounds, and academic-year bounds are separate invariants and must remain intact.
- DOB and physical detail rows carry `school_id`, but a CHECK constraint cannot safely perform a cross-table lookup of `schools.timezone`. For tenant-local validation, use a row-aware trigger (or trusted application validation plus an appropriately designed DB guard), preserving DOB nullability and physical-history append-only rules.

### Staff attendance — V58

`backend/migrations/000058_create_staff_attendance.up.sql` defines `validate_staff_attendance_date()` with `v_school_today := (NOW() AT TIME ZONE 'Asia/Kolkata')::date`.

- This is a direct staff-attendance future-date trigger and remains a global IST consumer in the inspected definition.
- The trigger has the affected row's `NEW.school_id`; a tenant-aware replacement can resolve that school's timezone without relying on session timezone.
- Preserve the one-record-per-staff-per-school-date uniqueness and the existing school-scoped foreign keys.

### Substitution lifecycle — V60, V63, V67, V70, V92, V93

The migration history contains several replacement definitions. Relevant current behavior from the inspected files:

- V60 creates the core substitution validator and lifecycle guards. Its validator itself checks academic-year membership, timetable weekday/period, active employment/login, matching assignment, and approved leave reference. Its assignment-revoke, staff-inactivation, and canonical-principal-disable guards include current/future cover checks.
- V63 replaces the recurring-timetable history guard and introduces a global IST `v_today_ist` for current/future substitution checks. It retains historical substitutions while blocking conflicting edits for current/future active coverage.
- V67 replaces the login-disable guard to use explicit global IST instead of V60's session-dependent `CURRENT_DATE`.
- V70 replaces the canonical principal-disable and staff-inactivation lifecycle guards; both use global IST current-date comparisons and cover both original and substitute teachers.
- V92 replaces `validate_v60_staff_substitution()` to change row-lock modes from `FOR UPDATE` to `FOR SHARE` for staff/user rows. This is a concurrency/deadlock correction; preserve its lock compatibility and ordering when changing date semantics.
- V93 adds `guard_v93_teacher_assignment_future_substitutions()`, with a global IST `v_today`. It protects future active cover when an assignment is ended/revoked, including the alternate-effective-assignment exception. Preserve that exception and assignment-row serialization.

**Important:** V60's login guard is superseded by V67; V70 replaces the canonical-principal and staff-profile lifecycle definitions; V63 replaces the timetable-history guard; V92 replaces the substitution validator. Do not edit an old migration definition and assume it is the live function body. Add a forward migration that replaces the latest function definitions.

### Leave approval versus substitution — V71, V72, V94

- V71 introduces leave-approval and substitution-overlap guards. Its leave-approval check uses global IST for deciding which active cover dates are current/future.
- V72 replaces the leave-approval function to acquire per-school/per-teacher/per-weekday/per-period advisory locks in deterministic order before checking overlap. Its date boundary remains global IST.
- V94 is the latest replacement of that leave-approval function. It narrows lock acquisition to timetable periods belonging to academic years overlapping the leave interval, preserving the existing advisory-lock key format and deterministic order. The active-cover overlap predicate still uses global IST.
- V71's substitution-side approved-leave overlap check is date-range based and has no current-date timezone expression; preserve it and its trigger semantics.
- The V94 replacement must be the base for any future tenant-timezone change. Preserve V72/V94 lock ordering, key format, academic-year scoping, and the V92/V60 substitution-side lock protocol.

### Concurrency-only migrations

- V61 adds a substitution slot-lock trigger and does not introduce a calendar-timezone expression.
- V63's timetable guard includes date semantics as described above; its advisory lock format and history checks are concurrency/integrity invariants.
- V70's active-principal lock ordering and V92's compatible row-lock modes are unrelated to timezone but must not be disturbed by the migration.

### SQL rollout requirements from this pass

1. Add a trusted helper/function contract that resolves the IANA timezone by the affected row's `school_id`; do not use PostgreSQL session timezone or a process-wide default.
2. Replace the latest active definitions, not historical migration files: student attendance V49; staff attendance V58; substitution timetable guard V63; login guard V67; principal/profile lifecycle V70; assignment dependency V93; leave approval V94. Also inspect the still-active V60 assignment lifecycle guard before implementation.
3. For DOB and physical measurements, replace global-timezone CHECK constraints with a row-aware validation design; do not put cross-table timezone lookup into a CHECK constraint.
4. Keep DATE comparisons as DATE comparisons. Do not convert attendance, cover, leave, DOB, or measurement dates to timestamps.
5. Preserve all existing error SQLSTATE/constraint names, trigger timing, lock keys, lock ordering, row-lock modes, and transaction behavior.
6. This is an inventory only. No production code or migration was changed.


---

## Frontend date and notification utility audit — branch-ref verification

### Shared school date helper

File: `frontend/src/shared/date/schoolDate.ts`

- Defines a module-level `SCHOOL_TIME_ZONE = "Asia/Kolkata"`.
- `schoolDateValue()`, `schoolDateValueYearsAgo()`, and `schoolDateValueYearsAhead()` all derive the calendar day using that fixed zone.
- The helper has no school/timezone parameter, so every tenant currently receives the same India date.
- The year-offset helpers clamp the day to the target month's last day. Preserve this month-end behavior when making the timezone explicit.
- Replace the global constant with an explicit, validated IANA timezone input sourced from the authorized school context. Do not infer timezone from the browser/device.

### Shared DatePicker

File: `frontend/src/shared/components/DatePicker.tsx`

- Imports `schoolDateValue()` for today's highlight and initial calendar date; therefore its current-day behavior inherits the global IST limitation.
- The component accepts DATE strings (`value`, `min`, `max`) and does not currently accept a school timezone.
- Calendar grid arithmetic uses JavaScript local `Date` operations (`getFullYear`, `getMonth`, `getDate`, `setFullYear`) after parsing date-only strings. Keep DATE values as strings at the API boundary; avoid converting them to UTC instants or formatting them through the browser's timezone.
- When adding tenant timezone support, pass the authorized school timezone (or a precomputed school-local today DATE) to the date utility/DatePicker. Keep min/max comparisons lexicographic ISO DATE comparisons and preserve keyboard navigation, focus restoration, modal positioning, and date eligibility behavior.
- Audit every DatePicker call site to ensure it receives the same school-local context as server validation; do not independently fetch timezone per picker.

### Notification helper and scheduled work

File: `frontend/src/shared/notifications.ts` only dispatches in-app toast events and generates sequence IDs; it does not calculate calendar dates or schedule delivery.

The active branch tree contains no backend Go source files whose filenames match common scheduler/worker/cron/notification/reminder/background/queue terms. This filename-based result is not proof that scheduled work is absent: scheduling may be implemented under generic service/command names or external infrastructure. A full backend call-site and deployment workflow audit remains required before claiming scheduled jobs are timezone-safe.

### Frontend implementation guardrails

1. The browser/device timezone must never become the tenant's authoritative calendar timezone.
2. DatePicker value/min/max remain date-only ISO strings; no timezone conversion is applied to them.
3. Resolve the school's timezone once in the authenticated school context and pass it down; do not add per-picker API calls.
4. Keep frontend date eligibility aligned with backend/SQL rules, including academic-year, admission, joining, employment-end, and no-future-date restrictions.
5. This pass is an inventory only. No frontend or production code changed.


### Date helper and picker call-site findings

The following feature-branch consumers were inspected directly:

- `frontend/src/features/school-admin/pages/AttendanceManagementPage.tsx`: imports `schoolDateValue()` for its current date and passes derived min/max DATE strings to the shared DatePicker. Both inherit the global IST assumption.
- `frontend/src/features/school-admin/components/StaffAttendanceWorkspace.tsx`: imports `schoolDateValue()` for the current-day boundary used by the daily and monthly attendance pickers. Month labels explicitly format a UTC-midnight month value with `timeZone: "UTC"`; this is appropriate for a date-only month label and should not be changed to a tenant timestamp conversion. The component also uses UTC-based date arithmetic for monthly calendar iteration and weekday calculations; preserve this date-only approach.
- `frontend/src/features/school-admin/pages/AcademicStructurePage.tsx`: academic-year start/end values use the shared DatePicker as DATE strings. Server-side eligibility remains authoritative; the picker needs the same tenant-local today context when date bounds are applied.
- `frontend/src/features/school-admin/components/StaffAcademicAssignmentsPanel.tsx`: contains a hard-coded `todayIST` current-date calculation. Its `formatDate` helper currently parses a value with `new Date(value)` and formats it in `Asia/Kolkata`. This helper is used for both DATE fields (effective_from/effective_to) and timestamp fields (assigned_at/revoked_at). These must be separated: format DATE strings from their year/month/day components without timezone shifting; format actual timestamps as instants in the school's IANA timezone. A date-only string parsed as UTC midnight and formatted in a timezone west of UTC can display the previous calendar day.
- `frontend/src/features/school-admin/components/StaffOperationalReportsWorkspace.tsx`: uses `schoolDateValue()` for month defaults and also computes `todayIST` directly with `toLocaleDateString(..., { timeZone: "Asia/Kolkata" })`. Both need the explicit tenant timezone; preserve DATE-only month boundary arithmetic.

### Additional frontend rollout requirements

1. Audit and split mixed formatters that currently accept both DATE strings and timestamp strings. DATE fields must not be formatted as instants; TIMESTAMPTZ fields must be formatted as instants in the school's timezone.
2. Remove duplicate hard-coded IST calculations such as `todayIST`; route all current-school-date decisions through the shared school context/date helper.
3. Keep UTC arithmetic for DATE-only month/day iteration where it is deliberately used to avoid browser DST shifts. Do not switch those values to local-midnight instants.
4. Server-side validation remains authoritative; frontend date-picker min/max are usability constraints and must match the same tenant-local DATE.


### Further frontend date/timestamp consumers

Additional feature-branch files inspected:

- `StaffLeaveWorkspace.tsx`: current date comes from `schoolDateValue()`. Request/holiday/leave values are date-only strings. Its date label helper constructs a local `Date(year, month, day)` and formats in the browser locale; keep the DATE component stable independently of browser timezone. In contrast, `created_at`, `decided_at`, and `cancelled_at` are timestamps currently rendered with browser-default `toLocaleString`; change these to the school's timezone when formatting instants.
- `StaffSubstitutionWorkspace.tsx`: `todayIST()` hard-codes Asia/Kolkata for the current date and month range. Its `formatDate()` explicitly parses DATE strings as UTC midnight and formats with `timeZone: "UTC"`, which correctly avoids shifting a date-only cover/leave value; preserve that behavior while removing the hard-coded current-date source.
- `StudentBasicDetailsSection.tsx` and `StudentPromotionDialog.tsx`: both use `schoolDateValue()` for DOB/admission/promotion picker bounds. These are DATE-only eligibility rules and need the tenant-local current DATE.
- `StaffHistoryActivityPanel.tsx`: audit activity timestamps are explicitly formatted with `timeZone: "Asia/Kolkata"`. Keep the stored audit instant unchanged and display it in the owning school's timezone.
- `StaffIDCardsWorkspace.tsx`: ID-card validity is a DATE field and uses `schoolDateValue()` for its minimum. Its formatter currently parses a date-only value at noon UTC and formats in Asia/Kolkata; replace this with a timezone-independent DATE formatter rather than shifting the date as an instant.
- `StudentManagementPage.tsx`: admission-date picker bounds use `schoolDateValue()`. Its date display helper explicitly recognizes date-only strings and constructs a local date for display; preserve the calendar day while avoiding browser-dependent behavior.
- `StaffManagementPage.tsx`: joining-date validation uses `schoolDateValueYearsAhead(1)`; the date-only display for joining/final-working dates currently parses DATE strings and formats them with Asia/Kolkata. CSV filename generation also uses Asia/Kolkata. Credential `verified_at` timestamps use browser-default formatting. Separate DATE formatting from timestamp formatting and route both through the appropriate date-only/school-instant utilities.
- `StaffOperationalReportsWorkspace.tsx` and `StaffAcademicAssignmentsPanel.tsx` findings above remain applicable.

### Frontend formatting rule clarified

Use two distinct formatter contracts:

- **DATE formatter:** accepts validated `YYYY-MM-DD`, preserves the exact calendar day, and does not apply a timezone conversion. It can localize the month/day text, but must not shift the underlying date.
- **Instant formatter:** accepts a real timestamp/instant and formats it with the owning school's IANA timezone.

Do not use one ambiguous `formatDate(value)` helper for both DATE and TIMESTAMPTZ fields. Do not use browser timezone as the fallback tenant timezone.


### Tenant timezone delivery into the frontend — API/auth contract findings

Files inspected on the exact feature branch:

- `frontend/src/lib/api.ts`: `Principal` and `AuthUser` include `school_id` for staff principals but have no timezone or school-context field. The current browser session identity is pinned to principal ID/type/school ID; timezone must not be inserted into the identity key or treated as authentication identity.
- `frontend/src/features/platform-admin/api.ts`: `CreateSchoolInput` accepts name, code, initial school-admin username/password only. `CreateSchoolResponse.school` returns id/name/code/status only. `PlatformSchool` and `GET /platform/schools` client contract return id/name/code/status/created_at only. No timezone or configured/unresolved indicator exists in these frontend contracts.
- `frontend/src/features/school-admin/api.ts`: inspected current exported API types; no school timezone/context type is present.
- `frontend/src/app/providers.tsx`: global providers currently initialize React Query and theme/toast controllers only; there is no school-context/timezone provider. Do not add a second per-feature timezone fetch. Introduce one authenticated school-context source and distribute its resolved timezone through the app.
- `frontend/src/features/platform-admin/pages/PlatformAdminPage.tsx`: platform audit/admin timestamps currently use browser-default `Intl.DateTimeFormat`. Platform-level timestamps need an explicitly defined platform display timezone policy; they must not accidentally inherit an arbitrary school's timezone. For school-specific audit events, use the event's owning school timezone where that is the intended display contract.

### Teacher assignment date consumers

File: `frontend/src/features/school-admin/pages/TeacherAssignmentsPage.tsx`

- `getISTDateISO()` calculates a global IST current date and is used to display the revocation date derived from `revoked_at`.
- `effective_from` and `effective_to` are date-only strings and are rendered by a dedicated DATE formatter that extracts YYYY-MM-DD components. Preserve this date-only behavior.
- `revoked_at` is a timestamp. Its displayed calendar day must be computed by formatting the instant in the owning school's timezone, not by converting it to a DATE in fixed IST.
- The DatePicker values/min/max for teacher and class-in-charge assignment effective dates are DATE strings; no timezone conversion should be applied to those values.

### Frontend timezone contract implications

1. Extend the authenticated school context/API contract to deliver a validated school timezone and a configured/unresolved state. Avoid a separate request from every page or DatePicker.
2. Keep principal identity and authorization claims distinct from mutable school metadata. A timezone change should refresh the school-context cache without changing the principal identity key.
3. Platform Admin views need a separately defined platform timestamp display policy; school-specific records may require an owning-school timezone field or server-provided display context.
4. Onboarding must accept and validate the timezone before creating the school, persist it atomically with school/principal/audit records, and return it in the creation response. Existing schools without verified timezone remain unresolved rather than silently defaulting to IST.
5. Do not derive a tenant timezone from browser locale, browser offset, IP geolocation, or a presumed India default.


---

## Backend authenticated-school context and onboarding — direct implementation audit

The following files were fetched from the exact feature branch.

### Authentication principal and middleware

- `backend/internal/models/auth_principal.go`: `AuthPrincipal` contains principal ID/type/status, school ID, username, token version, and session flags; it has no school timezone.
- `backend/internal/repository/principal_authorization_repository.go`: `LoadPrincipalForAuthentication` already joins `users` to `schools` to verify that a staff member's school is active. It currently selects school status only, not `schools.timezone`.
- `backend/internal/middleware/auth.go`: after loading the live principal, middleware sets principal ID/type/token version and, for staff, school ID in Gin context. It does not resolve or set a school timezone.
- `backend/internal/handlers/auth_handler.go`: login, MFA completion, and refresh responses serialize a principal response containing ID/type/status/school_id/username/password-change flag only. No timezone is returned.
- This is a promising single authenticated-boundary integration point for staff requests: the existing live principal load can carry the tenant timezone alongside school ID without putting mutable timezone metadata into JWT claims or the browser's pinned principal identity. However, timezone changes must become visible on the next request/context refresh, and the principal identity key must remain based on principal identity only.
- Parent principals can have links to multiple schools and do not have one canonical `school_id`; any parent-facing tenant context must resolve the explicitly selected/authorized school, not infer a default school. Platform Admin principals likewise have no tenant timezone and require a separate platform display policy.

### School repository

- `backend/internal/repository/school_repository.go` exposes `GetByID`, currently selecting only id/name/code/status.
- This repository is a natural explicit school-context lookup point if the application needs a reusable school metadata read independent of authentication. It should return the nullable/unresolved timezone state and should not silently fall back to IST.

### School onboarding path

- `backend/internal/handlers/school_onboarding_handler.go`: request currently accepts name, code, school-admin username, and initial password; response returns school id/name/code/status.
- `backend/internal/services/school_onboarding.go`: service validates school name/code/username, checks/hashes password, then delegates the atomic creation. There is no timezone input or validation.
- `backend/internal/repository/school_onboarding_repository.go`: a single transaction inserts the school, creates the first user principal, assigns School Admin, writes `platform.school.created` audit metadata, and commits. The school insert currently writes only name/code/status. The school list query returns id/name/code/status/created_at.
- The onboarding transaction is the correct place to persist an already validated timezone atomically with school creation and include the chosen timezone in the creation audit metadata. Validate the IANA identifier before beginning the transaction. Return timezone and configured state in the response/list contract.
- Do not add a fallback timezone to this repository. Legacy schools remain unresolved until explicitly verified.

### Architecture note

The existing per-request live principal load provides a low-N+1 path for staff timezone context, but it is not a universal school-context solution for parent/platform principals. Design one explicit tenant-context contract that:
1. derives staff school ID from the live authenticated principal;
2. derives parent school ID only from an explicitly selected, authorized school relationship;
3. keeps Platform Admin context separate;
4. carries the validated timezone and configured/unresolved state through request context/API;
5. never trusts a client-supplied school ID or timezone without authorization;
6. keeps timezone mutable metadata out of signed token identity claims unless a deliberate version/invalidation design is introduced.

No backend production code or migration was changed in this audit.


## Backend date-consumer and scheduler entrypoint audit

### API process and scheduled work

- Inspected backend/cmd/api/main.go around server startup and shutdown. The visible goroutine serves the HTTP listener; no in-process cron/ticker/worker scheduler is started in this API entrypoint.
- The active branch tree has no dedicated backend/cmd scheduler/worker executable or obvious Go source filename for cron/worker/notification/reminder/background jobs.
- This only establishes that no scheduler entrypoint was found in the inspected Go API/command tree. It does not rule out database-side scheduled jobs, deployment-platform cron, external queue consumers, or a future worker hidden under a generic name. Deployment manifests and external infrastructure still need review before declaring scheduled notifications covered.
- time.Now()/ticker use in API startup, HTTP timeouts, session/authentication, MFA/TOTP and token expiry is operational/absolute-time behavior, not a tenant-local calendar rule. Do not rewrite it to school wall time.

### Staff joining-date validation

File: backend/internal/services/staff_account.go

- validStaffJoiningDate(joiningDate, now) loads Asia/Kolkata directly, with a fixed UTC+05:30 fallback, then calculates the maximum allowed joining DATE as one calendar year ahead, clamping month-end day where necessary.
- CreateWithProfile calls this validator with time.Now(); the validator is also used by profile update paths (covered in the prior Go call-site inventory).
- This is a tenant-local business DATE rule, not a timestamp expiry. Pass an explicitly validated school timezone/location and an injected clock from the authorized school context. Preserve the one-calendar-year limit, leap-day/month-end clamping, and DATE-only comparison. Test identical instants near midnight across at least two tenant zones.

### Service-layer delegation

The inspected attendance_service.go, staff_attendance.go, staff_leave.go, staff_substitution.go, and academic_service.go do not independently calculate calendar dates in their service bodies; they delegate to repositories. The date/time contract therefore needs to reach repository calls/transactions, not merely service-layer formatting.

### Shared Go helper status

The current backend/internal/schooltime/date.go is a package-global Asia/Kolkata singleton:
- DateAt, Today, and TodayDate have no tenant timezone parameter.
- Fallback is fixed UTC+05:30 and cannot represent arbitrary IANA zones or daylight-saving transitions.
- Today() calls time.Now() internally, so deterministic boundary tests require a clock-injected variant.
- Keep temporary compatibility wrappers only during migration; new tenant-aware paths must use an explicit validated timezone/location and must not perform DB lookups inside the helper.


---

## Backend repository cross-check — active feature branch

This pass inspected the current production repository implementations (not only migration definitions). Findings below are confirmed in the fetched feature-branch source. This is a targeted high-impact repository pass, not yet a claim that every one of the 128 repository Go files has been line-by-line audited.

### Student attendance and enrollment authorization

Files:
- backend/internal/repository/attendance_repository.go
- backend/internal/repository/academic_enrollment_repository.go
- backend/internal/repository/academic_enrollment_directory_repository.go

Confirmed global IST SQL predicates remain in:
- Class In-charge effective-date authorization in student attendance reads/writes.
- Class In-charge and teacher-assignment visibility predicates in enrollment/directory queries.
- Existing attendance future-date checks also use package-global schooltime.TodayDate().

The same trusted school-local date must be used consistently for both authorization/visibility and attendance eligibility. Do not change the inclusive effective_from/effective_to DATE semantics or widen authorization.

### Teacher assignment and timetable dependency rules

Files:
- backend/internal/repository/academic_assignment_repository.go
- backend/internal/repository/timetable_repository.go
- backend/internal/repository/staff_substitution_repository.go

Confirmed global IST SQL dependencies include:
- Teacher assignment revocation eligibility: effective_to must not be before current school-local date.
- Timetable assignment-end resolution: supplied effective_to must equal current school-local date when linked timetable entries exist.
- Replacement teacher eligibility: effective_from must be on/before current school-local date.
- Assignment dependency preview: active substitution cover dates are counted from current school-local date.
- Timetable period edit/reorder guards: active substitutions on/after current school-local date block incompatible changes.
- Substitution create/update guards: cover_date is compared with current school-local date.

These rules govern business eligibility and historical/current/future classification. Resolve the date once for the owning school and bind it as a DATE parameter, or use a vetted SQL helper that resolves the affected school timezone. Keep all existing locks, authorization checks, transaction boundaries, and assignment replacement exceptions unchanged.

### Staff attendance and leave

Files:
- backend/internal/repository/staff_attendance_repository.go
- backend/internal/repository/staff_leave_repository.go

Confirmed:
- Staff attendance uses schooltime.TodayDate() for future-date rejection, past-versus-same-day permission selection, and correction eligibility.
- Manual leave attendance uses the same global date boundary.
- Leave request creation and decision validation use schooltime.TodayDate() for backdated-date rules.
- Staff attendance month iteration and date serialization are DATE-only UTC calendar arithmetic; do not convert these to timezone instants.
- Joining/employment-end/leave range comparisons remain DATE comparisons and must preserve inclusive boundaries.

All those current-day rules must receive the same resolved tenant-local DATE. A page-specific or independently sampled timezone calculation could otherwise disagree at midnight.

### Student DOB update validation

File: backend/internal/repository/student_basic_details_repository.go

- DOB update validation uses schooltime.Today() and rejects dates later than today or earlier than 130 calendar years before today.
- Preserve the 130-year bound, nullable DOB behavior, and date-only comparison.
- Pass the school-local today DATE (or explicit validated location + injected clock) into validation before the existing transaction. Keep authorization and student row locking unchanged.

### Student archive

File: backend/internal/repository/student_profile_repository.go

- Archive closes active enrollment rows with ended_at = GREATEST(CURRENT_DATE, enrolled_at).
- CURRENT_DATE uses the database session timezone, not the school's timezone.
- Preserve the GREATEST guard for future-dated admissions and the existing archive/enrollment/audit transaction.
- Replace the implicit session date with a trusted school-local DATE supplied to the operation or a safe row-aware SQL helper. Do not rewrite historical enrollment dates.

### Non-consumers distinguished from calendar consumers

- Staff records certification/experience issue, expiry, start, and end fields are DATE values; the inspected writes use explicit DATE parameters. They do not derive a current date in the repository.
- created_at, updated_at, assigned_at, revoked_at, decided_at, cancelled_at, and verified_at are event timestamps. Keep them as UTC instants in storage; format them in the owning school's timezone only at presentation boundaries.
- NOW() used solely to populate audit/event/update timestamps is not a reason to replace it with school-local wall time.

### Implementation contract reinforced by this pass

1. Resolve a validated school timezone at an authorized request boundary, then derive one stable school-local DATE for the operation and pass it through services/repositories.
2. Do not add one timezone lookup per row, per picker, or per SQL predicate. Avoid N+1 reads.
3. For repository SQL, prefer explicit DATE bind parameters when the operation already has trusted school context. For row-level trigger enforcement, resolve timezone from NEW/OLD.school_id using a controlled helper.
4. CURRENT_DATE must not remain in tenant-sensitive business-date operations such as student archive. CURRENT_TIMESTAMP/NOW() for actual event timestamps remains appropriate.
5. Preserve DATE-only data, inclusive boundaries, authorization scope, transaction atomicity, advisory locks, row-lock modes, deterministic lock ordering, and audit rollback behavior.
6. This repository pass is still not the complete all-layer inventory; deployment/external scheduled work and remaining generic repository/service call sites still require review.


---

## Handler/service and deployment scheduling cross-check — active feature branch

### Handler-level current-date defaults

File: backend/internal/handlers/staff_attendance_handler.go

- When attendance date is omitted, the handler defaults to schooltime.TodayDate().
- When monthly attendance month is omitted, it defaults from schooltime.Today().
- These are user-facing defaults, so the request must receive the authenticated tenant's timezone context before deriving the default. Do not silently default to the process-wide India timezone.
- Explicit YYYY-MM-DD request values remain DATE-only and must not be converted through UTC or browser-local instants.

Other inspected handlers:
- staff leave, staff substitution, timetable, student attendance, and academic handlers do not contain direct current-time or timezone calculations in their handler bodies in this pass. They parse/forward explicit date values or delegate to services/repositories.
- This is a targeted consumer pass, not proof that no date behavior exists in other handlers.

### Service-layer boundary

Inspected:
- attendance_service.go
- staff_attendance.go
- staff_leave.go
- staff_substitution.go
- academic_assignment_pagination_service.go
- staff_leave_pagination.go
- staff_substitution_pagination.go
- academic_service.go
- academic_service_assignment_dates.go
- timetable_service.go
- school_onboarding.go

No direct global timezone, current-date, or clock calculations were found in these service bodies during this pass. Attendance/leave/substitution services primarily delegate to repositories. This supports carrying an explicit validated tenant timezone and/or operation-local DATE through the service boundary into repositories rather than letting repositories independently sample global time.

Exception already separately documented:
- staff_account.go directly loads Asia/Kolkata and uses time.Now() for joining-date validation. This remains a confirmed service-layer migration item; preserve the one-calendar-year limit and month-end clamping.

### Scheduler and deployment inventory

Feature-branch recursive tree inspection found:
- No deployment, infrastructure, Kubernetes/Helm, Docker Compose, Terraform, Procfile, or dedicated worker/scheduler directory or manifest.
- The only checked-in GitHub Actions workflows are backend-ci.yml and frontend-ci.yml. They define CI jobs; no scheduled workflow trigger was found in the inspected workflow content.
- backend/cmd/api/main.go starts the HTTP server; the goroutine found there is server lifecycle/listener work, not evidence of an in-process business scheduler.
- No dedicated backend worker/scheduler executable or obvious worker/cron source file is present in the current tree.

Important scope limitation:
- Repository inspection cannot rule out hosting-provider cron, deployment-platform scheduled tasks, database extensions/jobs, external queue consumers, or infrastructure configured outside this repository.
- Before changing scheduled notifications/reminders or any scheduled business action, obtain the deployment/runtime inventory and identify the actual execution owner, schedule timezone, tenant fan-out, retry/idempotency behavior, and timestamp storage policy.
- Do not infer that scheduled work does not exist merely because no scheduler is checked into this repository.

### Time handling classification

Keep separate:
- Tenant calendar DATE: school attendance day, leave dates, academic dates, DOB/admission and other date-only eligibility.
- UTC instant: created_at/updated_at/audit timestamps, authentication/session expiry, token/MFA/TOTP validity, cache TTL and elapsed-time measurements.
- API display: tenant-owned event timestamps should be formatted in the owning school's timezone; platform-level events require a separately defined platform display policy.

Do not replace all time.Now()/NOW() calls indiscriminately. Only business-calendar boundaries become tenant-local; elapsed-time and instant semantics remain absolute.
