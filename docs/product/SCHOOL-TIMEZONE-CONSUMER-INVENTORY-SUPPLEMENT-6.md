# School Timezone Consumer Inventory — Supplement 6

**Branch:** `feature/academic-assignment-lifecycle`

## Scope

This supplement records the first frontend source audit after the trusted staff timezone context was transported to the authenticated workspace. It is an implementation inventory, not a claim that all frontend date consumers have been migrated. Existing UI behavior remains unchanged in this batch.

## Frontend date-only / calendar-date consumers

The shared legacy helper `frontend/src/shared/date/schoolDate.ts` still hardcodes `Asia/Kolkata` for:
- `schoolDateValue`
- `schoolDateValueYearsAgo`
- `schoolDateValueYearsAhead`

The shared `frontend/src/shared/components/DatePicker.tsx` derives “today” from `schoolDateValue()`, and formats visible labels with browser-default locale/timezone behavior. This component is shared widely, so it must be migrated only after its caller context and unresolved-school behavior are defined.

Date-only helper call sites observed in this audit:
- `features/school-admin/pages/StaffManagementPage.tsx` — joining-date bounds; staff directory CSV date stamp; joining/employment-end display explicitly uses Asia/Kolkata.
- `features/school-admin/pages/StudentManagementPage.tsx` — current date helper and date-only display parsing.
- `features/school-admin/pages/AttendanceManagementPage.tsx` — current attendance date.
- `features/school-admin/components/StaffAttendanceWorkspace.tsx` — today, attendance month defaults and weekday/date arithmetic.
- `features/school-admin/components/StaffLeaveWorkspace.tsx` — today and submitted/decision/cancellation timestamp display.
- `features/school-admin/components/StudentBasicDetailsSection.tsx` — today and DOB minimum/maximum bounds.
- `features/school-admin/components/StudentPromotionDialog.tsx` — current date.
- `features/school-admin/components/StudentHealthSection.tsx` — current date and date-only display parsing.
- `features/school-admin/components/StaffIDCardsWorkspace.tsx` — validity-date minimum and date display.
- `features/school-admin/components/StaffOperationalReportsWorkspace.tsx` — current month and today.
- `features/school-admin/components/StaffAcademicAssignmentsPanel.tsx` — today and explicit Asia/Kolkata display.
- `features/school-admin/components/StaffSubstitutionWorkspace.tsx` — month range derived from explicit Asia/Kolkata today.
- `features/school-admin/pages/TeacherAssignmentsPage.tsx` — explicit Asia/Kolkata date derivation for assignment history.
- `features/school-admin/components/StaffHistoryActivityPanel.tsx` — audit/history timestamps explicitly formatted in Asia/Kolkata.
- `features/school-admin/components/StudentProfileDetail.tsx` — date-only values parsed and displayed separately from timestamps.
- `features/school-admin/components/StudentFamilySection.tsx` — revoked timestamp currently uses browser-default date formatting.

## Timestamp display consumers

- Staff leave application submitted/decision/cancelled timestamps use browser-default `toLocaleString`.
- Platform Admin audit event timestamps and administrator creation dates use browser-default formatting. These are Platform Admin UI values and require a separately documented platform display timezone policy; do not blindly apply a school timezone.
- Staff qualification/certification review timestamps use browser-default formatting in the staff management profile.
- Staff history and activity timestamps explicitly use Asia/Kolkata.
- Student-family revocation timestamps use browser-default formatting.

## Migration rules for these consumers

1. Keep calendar DATE values as `YYYY-MM-DD` strings end-to-end. Do not parse them as UTC instants and then render them in a tenant timezone.
2. For calendar calculations (today, age bounds, weekday, month range), require the authenticated school timezone explicitly. Do not read the browser timezone or machine timezone.
3. For actual timestamps (audit, submitted/decided/revoked/verified), keep the stored instant and format it in the authenticated school's timezone for school-scoped views. Platform Admin screens must use the separately defined platform display policy.
4. Do not silently substitute `Asia/Kolkata` when `school_timezone_configured=false`. Resolve existing school metadata first or keep date-dependent actions gated behind an explicit unresolved-timezone state.
5. Avoid adding timezone lookups per date-picker, component, or page. Consume the already-loaded authenticated `SchoolTimezoneProvider` context.
6. Do not change the shared DatePicker default or any API payload until the complete caller inventory and unresolved-school rollout gate are satisfied.

## Current state

The backend authenticated principal query, middleware context, `/auth/me` response and frontend provider now transport the exact configured staff-school timezone. The provider is not yet consumed by date helpers or UI date components. Existing IST helpers, SQL consumers, date-picker behavior and timestamp display remain unchanged. This is intentional: tenant-local behavior must not be partially activated.

## Existing-school timezone update concurrency guard

The Platform Admin timezone update now carries the exact `expected_previous_timezone` value shown during review (including `null` for an unresolved school). The repository compares this snapshot with the row-locked current value before treating the request as a no-op, requiring confirmation, or writing an update.

- If the stored value differs from the reviewed value, the repository returns a dedicated stale-state error and does not update the school or write an audit event.
- The handler returns HTTP 409 with `state_changed=true`; the frontend closes the stale confirmation, refreshes the school directory, and requires a fresh review.
- The comparison is performed after `SELECT ... FOR UPDATE`, so concurrent administrators cannot confirm against an obsolete timezone snapshot.
- Integration coverage simulates a concurrent timezone change and verifies that the stale approval is rejected.
- This guard protects configuration metadata only. It does not enable tenant-local date behavior or rewrite stored DATE values / UTC timestamps.

## Explicit-timezone frontend calendar helpers — implemented, not yet adopted by pages

`frontend/src/shared/date/schoolDate.ts` now exposes:
- `schoolDateValueForTimezone(timeZone, instant)`
- `schoolDateValueYearsAgoForTimezone(years, timeZone, instant)`
- `schoolDateValueYearsAheadForTimezone(years, timeZone, instant)`

These functions require a non-empty, whitespace-exact timezone identifier and a valid instant. Invalid timezone identifiers fail closed through `Intl.DateTimeFormat`; year offsets must be non-negative safe integers and resulting calendar years must remain within 0001–9999. Leap-day clamping uses Gregorian calendar arithmetic without converting the instant or date-only value through the browser timezone.

The old `schoolDateValue`, `schoolDateValueYearsAgo`, and `schoolDateValueYearsAhead` exports remain as deprecated Asia/Kolkata compatibility wrappers so existing pages do not change behavior in this foundation batch. New school-scoped callers must use the explicit-timezone exports with `useSchoolTimezone()` context and must handle `configured=false` rather than falling back.

Playwright coverage in `frontend/e2e/school-timezone-date.spec.ts` verifies timezone boundary differences (Asia/Kolkata, Asia/Dubai, Europe/London and America/Los_Angeles), leap-day year offsets, invalid/missing zones, invalid instants and invalid year offsets.

The shared DatePicker and page callers are intentionally not switched yet. DatePicker remains a broad shared dependency; switching it before existing-school timezone reconciliation and an explicit unresolved-school UX would either partially activate tenant-local behavior or block date workflows for unresolved schools.

## Shared DatePicker timezone integration — implemented

`frontend/src/shared/components/DatePicker.tsx` now reads the authenticated `SchoolTimezoneProvider` context. Its `Today` action and current-day marker are derived from `schoolDateValueForTimezone(timeZone)` only when the tenant timezone is configured.

For an unresolved school timezone:
- The picker remains usable for manually selecting a date-only value.
- The `Today` shortcut and current-day marker are omitted; the component does not silently use IST or the browser timezone as the school's current date.
- If no value is selected, the browser's current date is used only as an initial visual navigation month. It is not marked as today, returned from the picker, or used as a date default. A selected `YYYY-MM-DD` value remains authoritative.

The calendar continues to parse, compare, navigate and emit date-only `YYYY-MM-DD` values without converting them through UTC. The shared component's selected date, min/max bounds, keyboard navigation, month/year selection, clear behavior and modal portal behavior remain unchanged.

This is a narrow shared-component integration, not a full page migration. All date consumers still need audit for default values and API semantics; the browser-month navigation behavior for unresolved schools should be revisited once timezone reconciliation policy is finalized.


## Staff leave timestamp and date-only display migration — implemented

The staff leave workspace now formats its audit timestamps (`created_at`, `decided_at`, and `cancelled_at`) through `formatSchoolTimestamp` using the authenticated school timezone. These are actual instants and are displayed in the tenant's configured IANA timezone. If the school timezone is unresolved, the original timestamp string is shown unchanged; the browser timezone is not used as a fallback.

Holiday and leave calendar dates are date-only values. Their display now uses `formatSchoolDateOnly`, which preserves the calendar day and does not interpret the value as an instant. This does not change leave eligibility or cancellation decisions: those still use the legacy IST `today` helper pending coordinated backend service, repository, and SQL trigger migration. Attendance marking remains on the same legacy behavior until those server-side guards are migrated together.


## Staff attendance and leave eligibility — backend migration prerequisite

The staff attendance UI still uses the deprecated IST `schoolDateValue()` for its initial date, past/current permission classification, and holiday upcoming/past grouping. The staff leave UI still uses it for request minimum dates, backdating validation, and approved-leave cancellation eligibility. These are not safe to replace with a frontend-only timezone helper: backend repository writes and authorization checks must use the same school-local DATE, and SQL guards/triggers must agree.

Current backend inventory for this workflow:
- `attendance_repository.go` validates future dates with Go `schooltime.TodayDate()`; attendance permission classification also derives past/current status from that global date. Its teacher/class-in-charge visibility queries still contain explicit `Asia/Kolkata` expressions.
- `staff_attendance_repository.go` uses `schooltime.TodayDate()` across daily/monthly read scope, same-day vs past permissions, and write validation.
- `staff_leave_repository.go` uses `schooltime.TodayDate()` for request backdating and approved leave cancellation boundaries.
- Existing migration guards also need a row-owned school timezone audit before changing SQL. Preserve current transaction boundaries, row/advisory lock order, and atomic leave/attendance behavior.

Do not remove these legacy calls or enable tenant-local eligibility until the authenticated school timezone is passed into the relevant service/repository operations and the SQL guards use the same trusted school-local date. Unresolved school timezone must return an explicit configuration error for date-sensitive writes; it must not silently fall back to IST or DB session timezone.


## Explicit tenant calendar and authenticated-context bridge — implemented

A reusable Go `schooltime.Calendar` now represents one explicitly configured tenant calendar:
- `NewCalendar` validates and loads the exact IANA identifier using the shared timezone policy.
- `CalendarForTimezone` rejects nil/empty school timezone with `ErrTimezoneNotConfigured`; it does not fall back to the legacy global Asia/Kolkata calendar.
- `DateAt` / `TodayDateAt` derive a school-local `YYYY-MM-DD` from an explicitly supplied instant. Callers can capture one instant per operation and reuse its date consistently.
- `StartOfDayAt` computes local midnight only when an operation genuinely needs a timestamp boundary; persisted DATE values remain DATE values.
- The zero value fails closed instead of implicitly selecting a timezone.

The middleware helper `SchoolCalendarFromContext` reads only the timezone and configured flag already populated by the authenticated principal lookup. It performs no DB call and accepts no client-supplied timezone. Missing, unresolved, malformed or invalid context returns an explicit error.

Tests cover timezone boundary divergence, local-midnight calculation, unresolved/invalid/zero calendar behavior, and trusted auth-context extraction. These helpers are a foundation only: Staff Attendance read defaults and write-context propagation are now wired, while Staff Leave and other date-sensitive consumers remain pending. Staff Attendance write eligibility remains legacy IST until coordinated backend service, repository, and SQL trigger migration is complete.


## Database date-guard inventory — expanded audit

The migration history contains additional fixed-IST database consumers that must be included in the coordinated tenant-calendar rollout:

- **V49 — student attendance:** `validate_v20_attendance_record()` compares the row's DATE to `CURRENT_TIMESTAMP AT TIME ZONE 'Asia/Kolkata'`. The existing enrollment and academic-year DATE boundaries remain independent and must not be rewritten.
- **V49 — student DOB and physical measurements:** CHECK constraints compare date-only columns against an IST-derived current date. A PostgreSQL CHECK constraint cannot safely look up a tenant timezone through another table; a tenant-aware replacement needs a row-local trusted timezone strategy or a trigger, with careful handling of updates to the school's timezone.
- **V58 — staff attendance:** `validate_staff_attendance_date()` derives `v_school_today` from `NOW() AT TIME ZONE 'Asia/Kolkata'`.
- **V80 and V86 — staff attendance:** both redefine `validate_staff_attendance_date()`; V86 also preserves canonical approved-leave projection checks. Any tenant-aware replacement must retain the V86 leave-link validation, approved request identity, effective-end-date behavior, and the existing trigger contract.
- **V71, V72 and V94 — leave/substitution concurrency:** `guard_v71_leave_approval_against_substitution()` compares substitution `cover_date` against an IST-derived current date while serializing leave approval against substitution slot writes. This date comparison must be migrated without changing advisory-lock keys, lock acquisition order, affected academic-year scope, or conflict checks.
- **V86 — partial leave cancellation:** leave projection uses `effective_end_date`; timezone work must not weaken its canonical leave projection checks or partial cancellation semantics.
- **V59 — leave request schema:** date range integrity is enforced with DATE constraints; it does not itself impose a current-day/backdating rule. The Go repository currently enforces backdating and cancellation boundaries using global `schooltime.TodayDate()`.

Important rollout constraints:
1. A tenant-local SQL trigger must obtain timezone from the affected row's trusted `school_id` (or a validated immutable operation context), never `current_setting('TimeZone')` or a client-settable session variable.
2. Existing schools may still have `schools.timezone IS NULL`. Do not deploy a trigger that rejects unresolved timezone until a deliberate reconciliation/backfill policy is approved and all date-sensitive writes are handled safely.
3. Avoid cross-table lookups inside CHECK constraints. PostgreSQL does not guarantee CHECK constraints remain valid when referenced rows change; use an appropriately scoped trigger or a stable row-local representation instead.
4. A school timezone change affects the interpretation of "today" immediately but must not rewrite historical DATE values or UTC event timestamps. Confirm concurrent timezone-change locking is compatible with the business row locks used by attendance and leave operations.
5. The future migration must replace the latest definitions, not just V49/V58 originals. In particular, preserve V86 canonical leave validation and V94's overlapping-academic-year lock scope.


## Staff Attendance write-path lock and date contract — source audit

The current repository implementation has six distinct date-sensitive write paths. They all still use the legacy global `schooltime.TodayDate()`; none is yet tenant-calendar-aware:

| Operation | Repository method | Existing transactional protections |
|---|---|---|
| Mark present/absent/half-day | `Mark` | Permission check, leave-timeline advisory lock, approved-leave conflict check, active-profile row lock, attendance insert and audit in one transaction |
| Manually record leave | `MarkLeave` | Permission and leave-type checks, leave-timeline advisory lock, active-profile row lock, overlap check, canonical leave request + attendance row + both audit events in one transaction |
| Correct leave attendance | `UpdateLeave` | Same-day/past permission checks, observe row, timeline advisory lock, attendance row lock and identity recheck, canonical leave request validation/update |
| Correct ordinary attendance | `Update` | Same-day/past permission checks, observe row, timeline advisory lock, attendance row lock and identity recheck |
| Bulk mark | `MarkBulk` | Permission check, sorted per-staff timeline advisory locks, approved-leave checks, profile locks, atomic insert/audit CTE |
| Mixed bulk mark | `MarkBulkMixed` | Permission check, sorted per-staff timeline advisory locks, approved-leave checks, profile locks, atomic insert/audit CTE |

Staff Attendance daily and monthly read handlers now resolve the validated calendar from authenticated middleware and attach it to the operation context. Omitted daily date and monthly month defaults derive from one captured UTC instant converted through the school IANA timezone; an unconfigured timezone fails closed rather than falling back to IST or browser time. Explicit date/month reads also require configured timezone. Date-only query values remain DATE semantics. Repository read queries authorize `staff.attendance.read` and apply employment-date roster eligibility; they do not classify current-day versus historical scope. The six write paths still use legacy IST for date eligibility and permission classification, and V86 remains IST-based, so this read-default change is intentionally narrower than a full attendance date migration.

### Required order for the eventual tenant-calendar integration

1. At the authenticated handler boundary, obtain the validated `schooltime.Calendar` only from `SchoolCalendarFromContext`; never accept a timezone from request JSON/query parameters.
2. Capture one UTC instant for the operation and derive one school-local DATE from that calendar. Pass the calendar (or the immutable derived date plus the expected exact timezone identifier) explicitly through service and repository interfaces. Do not recalculate `today` independently at multiple layers.
3. In every date-sensitive write transaction, acquire `schools FOR SHARE` and verify the database timezone still equals the authenticated snapshot before acquiring any staff timeline advisory lock, staff profile lock, attendance row lock, or leave request row lock. This is the serialization point against Platform Admin timezone changes.
4. Keep each operation's existing business lock order after that school-row lock. In particular, do not move the leave timeline lock behind the profile or attendance row lock, and preserve sorted staff-ID acquisition for bulk operations.
5. Update the database trigger using `NEW.school_id` to resolve the tenant timezone, and retain all later migration behavior (including V86 canonical leave projection checks). The trigger must fail closed for an unresolved timezone only after the approved existing-school reconciliation gate is complete.
6. Add integration coverage for all six write paths across at least Kolkata/Dubai/London midnight boundaries, stale authenticated timezone snapshots, unresolved schools, and concurrent Platform Admin timezone updates. Verify audit rows and canonical leave rows roll back with the attendance operation on every rejected path.

### Current implementation boundary

The repository helper `lockAndVerifySchoolTimezone` is now consumed by all six Staff Attendance write paths (`Mark`, `MarkLeave`, `UpdateLeave`, `Update`, `MarkBulk`, and `MarkBulkMixed`). The authenticated handler attaches the validated `schooltime.Calendar` to the operation context; each repository transaction checks authorization, then acquires `schools FOR SHARE` and verifies the exact timezone snapshot before any staff timeline/profile/attendance/leave locks. The V58/V80/V86 trigger definition remains IST-based, and date eligibility/defaults in these paths still use legacy IST. This is a transaction-concurrency/configuration guard, not yet the full tenant-local attendance date migration.


## Staff Attendance trigger migration — V58/V80/V86 source-level design

Source review confirms that V86 is the effective definition of `public.validate_staff_attendance_date()`; editing V58 alone would have no effect on an upgraded database. V80 introduced the approved-future-leave projection exception, and V86 changed that exception to use `effective_end_date`. The next migration must therefore replace the V86 function body, not replay an earlier definition.

The safe tenant-aware function contract is:

- Resolve `schools.timezone` using `NEW.school_id` inside the trigger. Never use the connection's `TimeZone` setting, an application-supplied school ID, or a session variable.
- If the timezone is NULL/blank/invalid, raise a distinct configuration SQLSTATE (not `23514`, which is already mapped to an ordinary future-date validation error). The application must map that configuration SQLSTATE to a stable domain error.
- Compute the local date from one transaction-stable instant: `(statement_timestamp() AT TIME ZONE v_school_timezone)::date`. This keeps all rows in a bulk statement on the same school-local date; do not call `clock_timestamp()` separately per row.
- Preserve the V86 approved-leave exception exactly: only a leave projection linked to the same school/staff, approved canonical request, and date within `start_date..effective_end_date` may be future-dated.
- Preserve the separate V86 canonical-leave trigger unchanged. Its school/staff identity, effective range, duration, and leave-type checks remain authoritative.
- Do not alter trigger names/order or the repository's sorted advisory-lock acquisition. The timezone row lock remains the first row lock in the application transaction; the trigger is a second, row-owned database guard.

### Why the trigger is not switched in this batch

`schools.timezone` is nullable by design and existing schools have not yet been reconciled. A tenant-aware trigger that fails closed would immediately reject attendance writes for every unresolved school. A temporary IST fallback would silently preserve incorrect behavior and defeat the rollout requirement. Therefore the V86 trigger remains unchanged until a separately approved, observable reconciliation gate proves every active school has a valid IANA timezone and all writers are prepared to handle the configuration SQLSTATE.

### Handler error mapping boundary

The Staff Attendance handler now maps repository timezone configuration/stale-snapshot/missing-school domain errors to explicit HTTP responses. The PostgreSQL configuration SQLSTATE still needs to be introduced and mapped when the trigger migration is implemented; it is intentionally not guessed or overloaded onto SQLSTATE `23514`.


## Existing-school reconciliation visibility — implemented

The Platform Admin school directory now reports two distinct facts for every school in its existing single directory query:

- `timezone_configured`: a non-null, non-empty timezone value exists.
- `timezone_valid`: the exact stored identifier is accepted by both Go's bundled `time/tzdata` (`time.LoadLocation`) and PostgreSQL's `pg_timezone_names` catalog.

The timezone management table displays **Unresolved**, **Validated**, or **Invalid identifier** instead of treating every non-empty value as trustworthy. The directory's Validated state now requires both Go and PostgreSQL to accept the exact stored identifier; a value accepted by only one runtime remains Invalid. The API type and repository integration test cover the field. The list remains permission-gated by `platform.schools.read`; timezone mutation remains separately gated by `platform.schools.update`.

This is a visibility/review aid, not automatic reconciliation. No timezone is inferred or bulk-assigned, and no tenant-local lifecycle enforcement is enabled. The directory check is diagnostic; the update service independently validates both runtimes before persisting a replacement. A valid IANA identifier still does not prove it is the correct timezone for that school.

## Tenant-local SQL date resolver — foundation only

Migration V96 adds `public.school_local_date(school_id, instant)`. It resolves the timezone exclusively from the matching `schools` row and converts the supplied UTC instant to that tenant's calendar DATE. Its default instant is `statement_timestamp()`, allowing a caller to use one statement-stable reference time. The helper rejects missing schools, unresolved timezones, invalid/non-catalog timezone identifiers, and null instants with distinct SQLSTATE values (`PZ001`–`PZ004`).

The PostgreSQL integration test covers Kolkata, Dubai, London, and Los Angeles around a UTC date boundary, plus all four failure classes. The helper is deliberately not yet wired into triggers or application writes: this creates a reusable database primitive without changing current behavior for schools whose timezone has not been reconciled. Future trigger migration must still use the affected row's `NEW.school_id`, preserve V86 canonical-leave semantics, and coordinate with the application transaction's `schools FOR SHARE` lock.



## Staff Attendance SQL timezone error translation — implemented

The Staff Attendance repository now translates the tenant-local SQL resolver's reserved SQLSTATE family into stable domain errors: `PZ001` (school row missing), `PZ002` (timezone unresolved), `PZ003` (timezone identifier invalid), and `PZ004` (invalid/null instant). The HTTP handler returns explicit 404/409 responses for missing, unresolved, and invalid school timezone configuration; an invalid instant is treated as invalid attendance input. Unit tests cover all four SQLSTATE mappings and the invalid-timezone HTTP response.

This is forward-compatible error handling only. V96 is still not invoked by Staff Attendance queries or writes, and the V86 IST-based trigger remains active. No date eligibility behavior has changed in this batch.


## School-row timezone lock validation — implemented

`lockAndVerifySchoolTimezone` now validates the timezone read under the school-row `FOR SHARE` lock against PostgreSQL's `pg_timezone_names` catalog before accepting the authenticated snapshot. A stored but invalid IANA identifier returns the distinct `ErrSchoolTimezoneInvalid`; unresolved and stale values retain their existing errors. This prevents a future write-path integration from treating a catalog-invalid value as a valid tenant calendar. The PostgreSQL integration test covers the invalid-identifier case and restores the original school timezone after execution.

The helper remains a foundation: Staff Attendance transaction call sites have not yet been switched to require it. No attendance behavior is changed by this commit.

### Explicit operation-context calendar carrier — implemented, not yet consumed

- `backend/internal/schooltime/context.go` adds `WithCalendar` and `CalendarFromContext` for carrying an immutable, already authenticated school calendar through Go request/service/repository contexts.
- The carrier rejects nil contexts, missing calendars, and zero-value calendars. It performs no database lookup and has no browser, process-local, IST, or request-parameter fallback.
- Unit tests cover round-trip preservation, tenant-local date derivation, missing context, nil context, and zero-value calendar rejection.
- Staff Attendance write handlers now attach this calendar for Mark, Mark Leave, Update, Update Leave, and both bulk write modes. All six repository write transactions consume it through the shared timezone-lock guard. Missing context fails closed; stale authenticated snapshots and invalid stored identifiers are rejected before business row locks or writes.
- The bulk integration fixture now configures `Asia/Kolkata` explicitly and attaches its calendar. PostgreSQL integration coverage verifies missing-context rejection and stale-timezone rejection without creating attendance rows.
- Daily/monthly read handlers now require authenticated timezone context and use tenant-local defaults; their repository date-only filters remain unchanged. The V86 trigger and attendance write date eligibility still use legacy IST, so this batch does not claim complete tenant-local attendance semantics.


### Staff Attendance read-default timezone bridge — implemented

- `ListDaily` and `ListMonthly` require the authenticated school calendar, derive omitted defaults using the school-local calendar date, and pass the calendar context through the service layer to the repository.
- One captured UTC instant is used for each omitted default; the monthly default is the `YYYY-MM` prefix of that local date.
- Unit coverage exercises a UTC instant that crosses the Kolkata day boundary while remaining on the prior date in Dubai, London, and Los Angeles, plus a zero-calendar fail-closed case.
- Handler list fixtures supply authenticated timezone metadata. PostgreSQL attendance/leave/profile/report integration fixtures that directly invoke attendance write repositories explicitly configure `Asia/Kolkata` and attach a matching test calendar.
- This does not change repository write eligibility, read authorization, SQL trigger behavior, or existing DATE values. The legacy IST write-date checks and V86 trigger remain pending coordinated migration.


## Platform Admin timezone reconciliation workbench — implemented

The existing school directory remains a single permission-gated request; the timezone tab does not make per-school detail/API calls. It now derives an operator workbench from that directory response:

- Summary counts show unresolved, invalid, validated, active schools needing review, non-active (suspended/pending) schools needing review, and total schools.
- Configuration filter narrows the table to all, unresolved, invalid, or validated schools without changing the underlying directory data.
- The school selector continues to include every school, so an operator can deliberately configure a school even when the table filter is narrowed.
- Initial selection prioritizes the first unresolved or invalid school, reducing the chance that a review session starts on an already validated tenant.
- Empty filter results have an explicit message. Summary counts always represent the full directory, not just the filtered rows.
- The E2E coverage includes unresolved, invalid, and validated examples and exercises the configuration filters and active/non-active readiness counters.

The readiness counts are operational visibility only. They do not constitute proof of the correct timezone, do not record external verification evidence, and do not enable tenant-local SQL enforcement. An operator must still confirm the actual timezone with the school and retain the source in the audited change reason. Before rollout, review both active and non-active schools; no global fail-closed trigger may be enabled merely because active-school counts reach zero.

- The timezone form labels its required audit reason as **Reason and verification evidence** and instructs the operator to record the confirming school contact/role, verification date and reason. This text is persisted in the existing atomic `platform.school.timezone.updated` audit metadata; the UI explicitly warns against pasting passwords or sensitive documents.



## Student Attendance timezone consumer audit — migration pending

Source inspection of the current Student Attendance workflow found the following remaining fixed-IST/session-timezone dependencies. This is an audit-only batch; no runtime date behavior is changed here.

### Frontend

- `frontend/src/features/school-admin/pages/AttendanceManagementPage.tsx` derives its initial/current date from the deprecated `schoolDateValue()` wrapper, which is fixed to `Asia/Kolkata`.
- The same value drives historical-vs-current classification, future-date prevention, academic-year selection filtering, and the DatePicker maximum. A tenant-local migration must derive one date from the authenticated `SchoolTimezoneProvider` and use that same value for all of these decisions.
- The page currently has no explicit unresolved-timezone state. Do not replace the legacy wrapper with browser-local date or silently infer IST when timezone is missing. The page must expose an explicit unresolved configuration state and avoid marking a browser-derived date as today.
- Attendance dates are DATE values. Keep the selected `YYYY-MM-DD` unchanged; do not convert the selected date through UTC.

### Backend

- `backend/internal/repository/attendance_repository.go` uses `schooltime.TodayDate()` in `validateAttendanceAcademicYearDate` and in Mark's past/current permission classification. Both are legacy IST checks.
- Student attendance reads also scope Teacher class-in-charge assignments using `CURRENT_TIMESTAMP AT TIME ZONE 'Asia/Kolkata'` in both the assignment helper and list query. These are tenant-local authorization-effective-date decisions, not merely display formatting.
- `MarkAttendance` currently begins its transaction, locks the student row, and then locks/validates the academic-year row. A future timezone-aware write must acquire and verify the school row `FOR SHARE` before those existing business locks, using the same authenticated-calendar snapshot and the shared lock helper. Preserve the existing student/enrollment/academic-year lock semantics after that first school lock.
- `UpdateAttendance` must be reviewed as part of the same coordinated write migration; do not migrate Mark independently.
- `backend/migrations/000020_create_attendance_records.up.sql` installs `public.validate_v20_attendance_record()`, whose future-date rule uses PostgreSQL `CURRENT_DATE`. Replacing only the Go checks would leave Go and SQL disagreeing. A future replacement must resolve the timezone from `NEW.school_id` using `public.school_local_date`, retain academic-year/enrollment-period validation and immutable identity behavior, and preserve trigger ordering.
- The student attendance schema stores `attendance_date DATE`; existing attendance rows must not be shifted or rewritten as instants.

### Required coordinated migration and rollout gate

1. Resolve the school calendar only from authenticated middleware context and carry it explicitly through handler, service, and repository. Never accept a timezone from attendance request data.
2. Capture one UTC instant per operation and derive the tenant-local date once. Use that same value for future-date validation, past-correction permission selection, and assignment effective-date checks.
3. At the beginning of every date-sensitive write transaction, acquire the existing school timezone `FOR SHARE` lock and compare the database value with the authenticated snapshot before student, enrollment, academic-year, attendance, or other business locks.
4. Replace the V20 trigger future-date check in a new migration using the affected row's `NEW.school_id`; do not use PostgreSQL session `TimeZone` or a fixed `Asia/Kolkata` literal. Keep V20's academic-year and enrollment lifecycle checks intact.
5. Migrate Teacher class-in-charge effective-date checks in both read and write authorization paths in the same batch, so assignment access cannot differ by tenant timezone.
6. Add PostgreSQL integration coverage for Kolkata, Dubai, London and Los Angeles boundary instants, unresolved/invalid timezone errors, stale authenticated snapshots, concurrent Platform Admin timezone updates, and rollback of attendance/audit writes on rejection.
7. Do not enable the trigger or switch the application to tenant-local eligibility until every school—including inactive/suspended schools that may retain historical attendance—has been explicitly reconciled and validated in both Go and PostgreSQL timezone databases. Existing DATE records remain untouched.

Until that coordinated migration and reconciliation gate is complete, Student Attendance remains on legacy IST date eligibility. The authenticated timezone foundation and V96 SQL resolver do not by themselves make Student Attendance tenant-timezone complete.



## Student identity, admission, enrollment and lifecycle timezone audit — migration pending

This audit covers the student profile, first admission, later enrollment, promotion, archive, DOB and physical-measurement date consumers. It is intentionally documentation-only; no runtime behavior or existing DATE data is changed.

### Frontend consumers

- `frontend/src/features/school-admin/pages/StudentManagementPage.tsx` initializes the admission/enrollment date through the deprecated `schoolDateValue()` compatibility wrapper, fixed to `Asia/Kolkata`.
- The selected admission date is validated against the selected academic year's `starts_on` and `ends_on`. These are school-local DATE values and must remain literal `YYYY-MM-DD` strings; do not convert them through UTC.
- The shared DatePicker already reads the authenticated school timezone for its Today shortcut/current-day marker. However, this page's own default date and any date eligibility derived from it still use the legacy IST wrapper. A future migration must use one captured tenant-local date consistently and provide an explicit unresolved-timezone state rather than browser/IST fallback.
- Enrollment and admission history display must continue formatting DATE fields as calendar dates. Do not use browser timezone formatting for a database DATE serialized as midnight UTC.

### Backend consumers

- `student_basic_details_repository.go`: DOB validation compares the supplied calendar date against `schooltime.Today()` and a 130-year lower bound. This is school-local calendar eligibility, not an instant comparison. The same authenticated tenant calendar must be supplied explicitly after the coordinated migration.
- `student_health_repository.go`: physical measurement date validation compares `measured_on` against `schooltime.TodayDate()`. This is also a date-only rule and must use the same school-local date policy.
- `academic_enrollment_repository.go`: first admission, later enrollment and promotion validate admission/enrollment DATE values against academic-year boundaries and against each other. These are already date-only comparisons; preserve their semantics. The enrollment queries also determine teacher class-in-charge visibility with fixed `Asia/Kolkata` effective-date predicates in more than one query. Those authorization predicates must migrate together with the Student Attendance assignment checks.
- `student_profile_repository.go`: archiving a student closes active enrollments with `GREATEST(CURRENT_DATE, enrolled_at)`. This writes a date-only lifecycle boundary and must use the tenant-local date, while retaining the guarantee that a future-dated enrollment is never ended before it starts.
- `backend/migrations/000017_add_academic_foundation.up.sql`: `student_enrollments.enrolled_at` has a `DEFAULT CURRENT_DATE`. Current application admission/enrollment paths pass explicit dates, but any direct SQL writer or future insert omitting this column would inherit the database session date. A migration should remove the session-dependent default or replace the write contract so application paths always provide an explicit validated school-local DATE. Do not change existing enrollment dates.
- `backend/migrations/000020_create_attendance_records.up.sql`: the V20 trigger independently enforces the attendance date against `CURRENT_DATE`; this remains part of the coordinated Student Attendance migration documented above.

### DATE versus timestamp contract

- Student DOB, admission date, enrolled-at, ended-at, academic-year boundaries, attendance date and physical measurement date are calendar DATE values. Their stored values must not be timezone-shifted or rewritten.
- Audit `created_at`, `updated_at`, health-history `changed_at`, and other event timestamps remain UTC instants (`TIMESTAMPTZ`) and are formatted only for the relevant tenant or explicitly defined platform timezone.
- A date-only rule must derive its reference day from one captured UTC instant and the authenticated school's IANA timezone. Do not use PostgreSQL session `CURRENT_DATE`, browser local date, process-local timezone, or an implicit IST helper once that consumer is migrated.

### Coordinated migration requirements

1. Add the authenticated calendar to academic handlers and pass it explicitly through service/repository contexts for DOB, measurement-date, admission, enrollment, promotion and archive operations. Never accept timezone identifiers from request bodies or query parameters.
2. Capture one UTC instant per operation; derive the tenant-local DATE once and reuse it for DOB future/130-year validation, measurement future validation, and archive end-date assignment.
3. For write transactions that depend on tenant-local date semantics, acquire and verify the school timezone `FOR SHARE` lock before existing student, enrollment, section, academic-year or attendance business locks. Preserve current lock ordering after the school row lock.
4. Keep admission/enrollment academic-year range checks and admission-before-enrollment ordering unchanged. These compare stored DATE values, not instants.
5. Replace the enrollment `CURRENT_DATE` default and archive `CURRENT_DATE` usage in a coordinated migration. Any SQL trigger or constraint added for these rules must resolve timezone from the affected row's `school_id`, never session `TimeZone`.
6. Migrate all teacher class-in-charge effective-date predicates in enrollment and attendance access paths together; otherwise assignment visibility may differ across modules for the same tenant.
7. Add PostgreSQL integration tests at UTC boundary instants for Kolkata, Dubai, London and Los Angeles; include DOB future/130-year boundaries, physical measurement future dates, admission/enrollment DATE preservation, archive of future-dated enrollment, unresolved/invalid timezone, stale snapshots, concurrent timezone update and rollback.
8. Keep all existing DATE records unchanged. Do not activate tenant-local validation until every school—including suspended/non-active schools—is explicitly reconciled and both Go and PostgreSQL timezone databases validate the selected IANA identifier.

Until that coordinated migration and the school-reconciliation rollout gate are complete, these student lifecycle consumers remain on legacy IST/session-date behavior. The tenant calendar foundation alone does not make Student Admission, DOB, enrollment, promotion or archive tenant-timezone complete.



## Academic Year, teacher assignments, timetable and substitutions timezone audit — migration pending

This batch traces the date-sensitive academic scheduling consumers. No runtime behavior is changed; existing assignment, timetable and substitution history remains intact.

### Academic Year

- `academic_years.starts_on` and `ends_on` are calendar DATE values. Creation/editing in `AcademicStructurePage.tsx` requires explicit user-selected dates and validates ordering; it does not need an automatic "today" default.
- Preserve academic-year boundaries exactly as entered. Do not reinterpret these DATE values as UTC instants or shift them when a school's timezone changes.
- Timetable periods' `starts_at` and `ends_at` are local wall-clock TIME values, not UTC timestamps. A period such as 09:00 must remain 09:00 in the school's timetable. Actual attendance/lesson event instants, where introduced, must be stored separately as UTC instants with the tenant timezone used for display and scheduling.

### Teacher subject and class-in-charge assignments

- `TeacherAssignmentsPage.tsx` derives today using `getISTDateISO()` and uses it for Active/Scheduled/Expired status, default Effective From dates, candidate eligibility, and assignment-ending decisions. Its revoked timestamp display also converts the timestamp into IST before extracting a date.
- `academic_assignment_repository.go` uses fixed `Asia/Kolkata` in subject and class-in-charge revoke eligibility, timetable replacement teacher eligibility, and current/future substitution dependency counts.
- V87 (`000087_add_teacher_subject_assignment_effective_dates.up.sql`) derives legacy `effective_from` backfill from `assigned_at AT TIME ZONE 'Asia/Kolkata'`; its compatibility trigger also supplies missing Effective From using IST. The one-time backfill has already established stored DATE values; do not silently rewrite historical assignment dates during timezone rollout. Any historical correction requires a separately reviewed reconciliation plan.
- V88 (`000088_enforce_teacher_assignment_effective_dates.up.sql`) checks whether a recurring timetable assignment is effective "today" using an IST date. Its dated substitution guard correctly compares the assignment range to the supplied `cover_date DATE`; that range comparison itself is timezone-independent.
- V93 (`000093_guard_assignment_future_substitutions.up.sql`) uses IST today to decide whether a revoked assignment still has current/future active substitution dependencies. Keep the future-cover comparison semantics and assignment-row locking contract intact when changing the reference day.

### Timetable and substitution operations

- `timetable_repository.go` uses IST today when protecting current/future substitutions during period timing edits and period reordering. These checks are school-local calendar decisions.
- `staff_substitution_repository.go` uses IST today to decide whether an active substitution can be cancelled. The requested `cover_date` is a date-only value and must remain unchanged.
- Substitution creation's assignment-effective-range check compares `cover_date` against the substitute teacher's effective DATE range. Keep that exact date-range rule; only "today/current/future" decisions should derive their boundary from the tenant calendar.
- Timetable recurring entries have no calendar date; V88 currently requires their linked subject assignment to be effective today and ongoing. Do not replace this with an arbitrary timezone conversion of the TIME columns. The eligibility date must be the tenant-local date.
- Existing V60 substitution creation / assignment-row lock ordering, V87/V88/V93 trigger ordering, timetable entry-first lock order for period edits, and assignment history protection must remain intact. The school timezone `FOR SHARE` lock must be introduced before existing business locks, not inserted between existing locks.

### Required coordinated migration

1. Resolve one authenticated `schooltime.Calendar` per operation and capture one UTC instant. Derive a single tenant-local date for all Active/Scheduled/Expired, revoke, cancellation, current/future substitution and timetable-protection decisions in that operation.
2. Frontend `TeacherAssignmentsPage.tsx` must use `useSchoolTimezone()` and `schoolDateValueForTimezone()` for date defaults/status/candidate filtering. If timezone is unresolved, do not silently use browser time or IST; disable date-sensitive mutations and explain that Platform Admin configuration is required. Continue to format stored DATE values with date-only formatting.
3. Repositories must receive the authenticated calendar explicitly. Every date-sensitive write transaction must acquire the school row `FOR SHARE` and verify the expected timezone before existing assignment, timetable-entry, period or substitution locks.
4. Replace V87's future-insert compatibility date, V88's recurring-assignment "today", and V93's current/future revocation boundary in new migrations using `public.school_local_date(NEW.school_id, ...)` (or the affected existing row's school ID in UPDATE triggers). Do not use session `TimeZone`, fixed IST, or a request-provided timezone.
5. Migrate all application SQL predicates together: assignment revoke, class-in-charge revoke, assignment replacement candidates, dependency preview counts, period edit/reorder substitution checks, and substitution cancellation. Do not leave one path on IST while another uses tenant-local date.
6. Preserve cover-date range comparisons, academic-year range checks, overlap constraints, assignment immutability/history, substitution history and lock ordering. The new trigger must keep existing V88/V93 protections and return distinct timezone configuration SQLSTATEs.
7. Add integration tests at UTC boundary instants for Kolkata, Dubai, London and Los Angeles. Cover assignment status and default dates, subject/class-in-charge revocation, recurring timetable eligibility, substitute effective-range, current/future cover dependency guards, cancellation eligibility, period edits/reorders, stale timezone snapshots, concurrent Platform Admin updates, and transaction rollback.
8. Do not enable tenant-local scheduling semantics until every school has been explicitly reconciled and validated in both Go and PostgreSQL timezone databases. Keep historical effective DATE values and existing cover DATE values unchanged; timezone configuration updates must not rewrite these records.

Until the coordinated migration and reconciliation gate is complete, Academic Year and timetable DATE/TIME storage remains structurally valid, but teacher assignment and substitution "today/current/future" semantics still depend on legacy IST. This audit does not mark scheduling timezone support complete.


## Exams, assessments, results and report cards — current implementation inventory

Repository inventory on this branch confirms that there is currently no Exams/Assessment/Results/Report Cards feature module, no corresponding Go handler/service/repository, no exam/result schema migration, and no school-admin exam/results page. Therefore there are no existing exam-date consumers to migrate in this batch. This is an implementation-scope finding, not a claim that exam timezone support is complete.

### Required timezone contract before these modules are introduced

- Exam date, assessment date, result publication date (when represented as a school calendar day), report-card issue date, and academic-year association must be stored as school-local calendar DATE values. Do not serialize them as midnight UTC instants or shift them when a school's timezone changes.
- Exam start/end clock times and session periods are local wall-clock TIME values tied to the school's timezone. A future implementation that needs to resolve an actual instant (for example, remote examination opening/closing, online proctoring, timed release, or notifications) must combine the local date + local time + configured IANA timezone using an explicit, documented ambiguity/nonexistent-time policy, then persist the resolved event as a UTC instant.
- Result publication, scheduled report-card release, reminder and exam-notification execution must use each school's configured timezone. Background workers must load the tenant timezone from the school record and must not use process timezone, browser timezone, database session timezone, or a fixed IST value.
- Actual event/audit timestamps (created_at, published_at, sent_at, updated_at) remain UTC instants (TIMESTAMPTZ) and are displayed in the school's timezone. Platform-wide audit events without a school timezone must retain an explicitly declared platform display timezone rather than silently using the viewer's browser zone.
- Date-only validation and scheduling must use the authenticated tenant calendar and the shared school-timezone transaction lock for date-sensitive writes. No request body or query parameter may select a timezone.
- If the school timezone is unresolved, exam creation/scheduling/publication operations that depend on "today", future/past classification, or local wall-clock execution must fail closed with an actionable configuration error. Do not infer the timezone from India locale, school address, or browser settings.
- Keep academic-year boundaries and exam dates as DATE comparisons. Validate that each exam date lies within its selected academic year; do not convert those values into instants merely to compare them.
- Tests must cover at least Asia/Kolkata, Asia/Dubai, Europe/London and America/Los_Angeles around UTC midnight, DST transitions (including ambiguous and nonexistent local times), unresolved/invalid timezone, stale authenticated snapshots, concurrent Platform Admin timezone changes, and scheduled worker execution per tenant.
- Timezone changes must not rewrite historic exam dates, result dates, report-card issue dates, or already-recorded UTC publication/notification instants. Any future rescheduling is an explicit business operation with audit history.

### Implementation gate

Before adding an Exams module, reuse schooltime.Calendar, authenticated calendar context, public.school_local_date, timezone validation/reconciliation, and the school-row FOR SHARE lock contract. Do not introduce another standalone IST helper or an independent date/time conversion utility. Add the feature's schema, handlers, services, repository, frontend date picker and worker together with cross-timezone tests.

This inventory records that the Exams/Results/Report Cards domain is not yet implemented on this branch; its timezone behavior must be tenant-aware from its first migration rather than retrofitted after fixed-IST rules become persistent.


## Fees, payments, receipts and financial reporting — current implementation inventory

A recursive repository tree audit on this branch found no Fees/Payments/Receipts/Billing/Finance feature, financial schema migrations, backend handlers/services/repositories, or frontend financial pages. The only filename matching transaction is an authentication refresh-session concurrency test, not a financial transaction. Therefore there are no existing financial date consumers to migrate in this batch. This is an implementation-scope finding, not a claim that financial timezone support is complete.

### Required timezone contract before financial modules are introduced

- Fee schedule effective dates, installment due dates, concessions/scholarship effective dates, waiver dates, and academic-year fee applicability are school-local calendar DATE values. Keep them as DATE and compare them to the school's academic-year boundaries without UTC conversion.
- A payment's successful/failed/initiated time, gateway callback time, settlement time, refund time, receipt creation time, and ledger posting time are actual instants. Persist them as UTC TIMESTAMPTZ values; display them in the school's configured IANA timezone. Never convert these instants into date-only values for storage.
- A receipt may have both a school-local receipt/issue date (DATE) and an actual generated-at timestamp (UTC instant). Keep the two fields semantically distinct. A timezone change must not rewrite historical receipt dates or payment timestamps.
- Due-date cutoffs require an explicit business rule. If the school defines a due date as the whole local calendar day, calculate the cutoff as the next local midnight in the configured school timezone and define whether the boundary is inclusive. If a fee has a specific local payment cutoff time, combine that DATE + TIME + IANA timezone using an explicit DST ambiguity/nonexistent-time policy, then persist the resolved cutoff instant. Do not assume midnight UTC or the server's local timezone.
- Payment gateway callbacks and webhook signatures must be validated independently of school wall-clock display. Provider event timestamps remain provider/UTC instants; idempotency, signature validation, retry windows, token expiry, and elapsed-time calculations must continue to use absolute instants, not tenant-local wall-clock time.
- Scheduled reminders, overdue marking, late-fee assessment, receipt delivery, reconciliation and settlement jobs must evaluate each tenant's configured timezone. A worker must resolve timezone from the authoritative school record and must not use process timezone, browser timezone, DB session timezone, or a fixed IST value.
- Date-sensitive fee creation, due-date changes, waivers and overdue state transitions must use the authenticated tenant calendar and the shared school-row FOR SHARE timezone lock before existing business locks. Never accept a timezone from a request body or query parameter.
- Unresolved or invalid school timezone must block operations whose correctness depends on local today, local cutoff, overdue classification or tenant-local scheduling. Do not infer a timezone from India locale, school address or browser settings.
- Financial reports must distinguish date-only business periods from timestamp instants. A report filtered by school-local date range must convert the start/end local calendar boundaries to the correct UTC instant range only when querying timestamp columns; DATE columns remain direct DATE comparisons. Use half-open instant ranges to avoid end-of-day precision errors.
- Tests must cover Kolkata, Dubai, London and Los Angeles date boundaries; DST ambiguous/nonexistent cutoffs; due-date inclusivity; webhook retries and idempotency; delayed callbacks crossing local midnight; unresolved/invalid timezone; stale authenticated snapshots; concurrent Platform Admin timezone changes; and tenant-specific scheduled jobs.
- Changing a school's timezone must not mutate existing due-date DATE values, receipt issue dates, ledger business dates, or recorded payment/refund/settlement instants. Any business rescheduling or correction must be explicit and auditable.

### Implementation gate

Before introducing financial tables or APIs, reuse schooltime.Calendar, authenticated calendar context, public.school_local_date, timezone validation/reconciliation, and the school-row FOR SHARE lock contract. Model calendar dates as DATE, wall-clock cutoffs as TIME only when a local-time rule is genuinely required, and actual payment/event timestamps as TIMESTAMPTZ. Do not create a parallel IST date helper or use a timestamp as a substitute for a business calendar date.

This inventory records that Fees/Payments/Receipts/Billing are not yet implemented on this branch; tenant-aware date and timestamp semantics must be designed into the first financial migration and gateway integration.


## Notifications, background execution, security clocks and audit timestamp display — current inventory

### Notifications and background workers

- The current frontend shared notification module (`frontend/src/shared/notifications.ts`) is an in-app toast event dispatcher only. It has no scheduled delivery, persistence, tenant date logic or timestamp formatting.
- Recursive source-tree and code-search review found no application scheduler/cron package, worker executable, scheduled notification dispatcher, email sender or SMS sender. The existing `backend/cmd/guardianaudit` is a manually invoked, read-only maintenance command, not a scheduler.
- Consequently, tenant-local scheduled notification behavior is not implemented yet. When reminders, email/SMS delivery, scheduled reports or recurring jobs are added, each job must resolve the school timezone from the authoritative school record and compute school-local calendar dates explicitly. Do not use process timezone or a fixed IST default.
- If a job represents a real event instant (send time, delivery time, provider callback, retry schedule), persist UTC instants and use absolute time for retry/backoff/idempotency. If it represents a school-local schedule (e.g. "send at 08:00 school time"), store the local date/time rule and IANA timezone, then resolve each occurrence under an explicit DST ambiguity/nonexistent-time policy.
- No worker should be introduced by silently reusing frontend toast notifications; delivery, persistence, retries, tenant scoping, auditability and opt-out/consent need their own backend design.

### Security and authentication clocks — intentionally absolute

Code review found `time.Now()` usage in JWT issuance/verification, MFA/TOTP verification and challenge expiry, parent OTP challenge expiry, and other security/session flows. These are absolute instants or elapsed-time windows, not school calendar dates. They must remain based on UTC/absolute time and must not be changed to tenant-local wall-clock time. This includes JWT expiry/issued-at/not-before, TOTP time steps, OTP/MFA expiry, refresh/session expiry, lockout windows, cache TTL and rate-limit windows. Tenant timezone affects display only where an actual timestamp is shown; it must never extend or shorten a security validity window.

### Audit timestamp display

- Platform Admin audit events are stored as `created_at` timestamps and the Platform Admin audit table explicitly formats them in UTC. This is an intentional, documented display choice because the platform audit stream is global and has no single school timezone.
- Staff History & Activity previously formatted every event in hardcoded `Asia/Kolkata`. That was a remaining tenant-timezone display defect. It has now been corrected to use the authenticated `SchoolTimezoneProvider` and shared `formatSchoolTimestamp` helper. When a school's timezone is unresolved, the formatter preserves the original timestamp string rather than falling back to browser time or IST.
- Audit ordering and pagination remain timestamp-based; this display-only change does not rewrite or reinterpret stored audit instants.
- Other school-scoped audit/event timestamp surfaces still require a full UI consumer sweep before timezone rollout can be considered complete.

### Staff account joining-date validation — backend and frontend migration status

The backend `validStaffJoiningDate` helper has been migrated to the authenticated `schooltime.Calendar`; `CreateWithProfile` and `UpdateProfile` fail closed without the calendar, and profile write transactions verify the school timezone under a `FOR SHARE` lock before existing business locks. Service tests cover Kolkata, Dubai, London and Los Angeles boundaries plus leap-day clamping.

A subsequent frontend sweep found that `StaffManagementPage.tsx` still used the deprecated IST `schoolDateValueYearsAhead` helper in both create/edit validation and the joining-date picker maximum. Those consumers now use `useSchoolTimezone()` and `schoolDateValueYearsAheadForTimezone`; unresolved timezone does not silently substitute browser time or IST. Staff directory CSV filenames also previously derived their date in fixed `Asia/Kolkata`; they now use `schoolDateValueForTimezone`, or the explicit `date-unresolved` marker when the school timezone is unavailable.

This closes the joining-date frontend gap only. Employment end-date eligibility, staff attendance, leave eligibility, SQL trigger validation and other staff date rules remain governed by their separately documented coordinated migration gates.

### Rollout gate

No scheduled notification/worker capability is currently present to migrate. Before adding one, design tenant timezone resolution, per-school scheduling, UTC event persistence, DST behavior, retries/idempotency, delivery audit events and unresolved-timezone handling together. Preserve absolute security clocks. Audit timestamp display must be explicitly classified as tenant-local (school-scoped) or platform UTC (global), never left to the browser's implicit timezone.


## Staff joining-date validation — tenant calendar migration implemented

The previously identified `validStaffJoiningDate` fixed-IST dependency has now been migrated:

- `StaffAccountService.CreateWithProfile` and `UpdateProfile` require a validated `schooltime.Calendar` attached to the operation context. Missing context fails closed.
- The service derives the current school-local date from one explicit UTC instant and validates the date-only joining value against the one-year boundary. Leap-day clamping is preserved.
- The authenticated Staff handler obtains the calendar only through `middleware.SchoolCalendarFromContext`, attaches it to the operation context, and returns HTTP 409 when timezone context is missing or invalid. Request-supplied timezone values are never read.
- Both profile create and update transactions acquire the school row `FOR SHARE` timezone lock before existing authorization/profile/advisory locks and verify the database timezone matches the authenticated snapshot. Stale or unresolved timezone state is rejected without writing the profile.
- Timezone lock errors are mapped to explicit conflict/not-found API responses.
- Service tests cover Kolkata, Dubai, London and Los Angeles at a UTC-midnight boundary, leap-day clamping, and missing calendar context. Handler tests now supply an authenticated timezone fixture. The existing PostgreSQL staff-profile integration fixture already configures the school timezone and attaches its calendar, so it exercises the transaction guard.

This removes the service's hardcoded `Asia/Kolkata` / fixed-offset fallback for staff joining-date validation. It does not complete all staff lifecycle date consumers: employment end-date, staff attendance, leave eligibility, SQL trigger validation and other staff date rules remain governed by their separately documented coordinated migration gates.


## Staff employment end-date and lifecycle validation audit

The current employment end-date path was reviewed after migrating the joining-date consumer:

- `joining_date` and `employment_end_date` are PostgreSQL `DATE` values and API date-only values. They must remain school-calendar dates; do not convert them to UTC instants or shift them through JavaScript `Date` parsing.
- The Staff Management UI compares the end date with the joining date using ISO date-only string ordering, and the DatePicker minimum is the joining date. This is a valid comparison for strictly validated `YYYY-MM-DD` values and does not require a timezone conversion.
- The backend service validates joining-date future bounds using the authenticated school Calendar. Employment end-date ordering is validated as a date-only comparison against joining date; no school-local clock is needed for that comparison.
- `UserRepository.UpdateStaffProfile` acquires the school timezone `FOR SHARE` verification before the existing principal refresh advisory lock and staff leave timeline lock. It then serializes employment-period changes against leave creation/approval and checks pending/approved leave ranges against the proposed joining/end dates before writing.
- The profile update writes the date-only values unchanged and records the end date as a DATE in the audit metadata. Existing leave conflict comparisons are DATE-to-DATE comparisons; they must not be changed into timestamp comparisons during timezone migration.
- Product policy does not define the employment end date as necessarily past-only: it may represent a planned final working date. Do not add a blanket `max=today` restriction without a separate product decision. The final working date remains inclusive; attendance and leave are ineligible from the following day.

Remaining coordinated work is still the staff attendance and leave date-eligibility migration, including the V58/V86 SQL trigger behavior and all read/write paths. This audit does not claim those paths are tenant-timezone complete.


## Staff Attendance date enforcement — coordinated migration gate (re-audited)

A code-level re-audit confirmed that the Staff Attendance repository still uses the legacy global IST date for authorization and future-date decisions. The date-sensitive paths include:

- `Mark`: selects current-day versus past-correction permission and rejects future dates.
- `MarkLeave`: rejects future manual leave attendance and selects permission scope.
- `UpdateLeave`: classifies the stored attendance date as same-day or historical both before and after taking the staff timeline / attendance row locks.
- `Update`: performs the same-day versus historical permission check after reading and re-locking the attendance row.
- `MarkBulkMixed` and `MarkBulk`: select permission scope and reject future dates.
- Daily/monthly read defaults already use the authenticated Calendar in handlers, but the SQL authorization/roster predicates still need their own coordinated review.

The repository does already require an authenticated Calendar in the transaction via `lockStaffAttendanceSchoolTimezone`, and obtains a school-row `FOR SHARE` verification before the existing staff timeline/profile/attendance locks. That protects against stale timezone snapshots, but it does **not** make the current date comparisons tenant-local: they still call `schooltime.TodayDate()` (legacy IST).

The database is also still IST-based. V58 creates `public.validate_staff_attendance_date()` with `NOW() AT TIME ZONE 'Asia/Kolkata'`; the effective later definitions in V80 and V86 retain that same fixed zone. Therefore, changing only Go comparisons would create an application/trigger disagreement around midnight for schools outside India.

**No partial runtime migration was retained in this batch.** A temporary Go-only change was reverted before finalizing because it would have disagreed with the active SQL trigger. The safe implementation must be one coordinated migration that:
1. Uses the authenticated Calendar and captures one UTC instant per operation, deriving one school-local date and passing it through service/repository checks.
2. Preserves permission evaluation semantics, sorted bulk staff locks, timeline/profile/attendance/leave lock order, transaction boundaries, and historical correction rules.
3. Updates the effective SQL trigger to resolve timezone from `NEW.school_id` (using the tenant-owned timezone / `school_local_date` resolver), with distinct fail-closed SQLSTATEs and no session-timezone fallback.
4. Keeps the V86 canonical approved-leave projection behavior and trigger ordering intact.
5. Is activated only after all existing schools have explicit, verified timezone reconciliation; do not infer zones or silently default to IST.
6. Adds transaction integration tests across Kolkata, Dubai, London and Los Angeles midnight boundaries, including stale timezone snapshots, unresolved/invalid timezone, concurrent Platform Admin updates, rollback of attendance/audit/leave projections, and bulk paths.

The temporary Go-only edit was reverted in commit `bc3d496c70652882e69684a1a813d38e8e5a8a13`; current runtime behavior is unchanged. Staff Attendance remains an open, coordinated migration item.


## Staff Leave request / approval / cancellation — tenant-date and trigger audit

The Staff Leave code has a separate set of tenant-local date dependencies. This review is a source audit only; no Staff Leave runtime behavior was changed in this batch.

### Go repository paths

- `StaffLeaveRepository.CreateRequest` (current source around lines 206–239) derives `today` with `schooltime.TodayDate()` and rejects a leave request whose start date is before that date. The request dates themselves are strict DATE-only strings and must remain unchanged.
- `StaffLeaveRepository.Cancel` (around lines 327–408) uses `schooltime.TodayDate()` to decide whether an approved request can be cancelled, which suffix of the leave is cancelled, and whether the request becomes fully or partially cancelled. It also removes only attendance projections from the derived cancellation start date onward, preserving historical L records.
- `StaffLeaveRepository.Decide` does not independently compare against today in Go, but approval creates daily attendance projections for the full requested DATE range and invokes database triggers that serialize against substitutions and enforce attendance date rules.
- `ListRequests`, holiday range filters, and holiday save use caller-supplied DATE values / academic-year DATE bounds. They are not instants and must not be timezone-shifted.
- Leave decision, cancellation, creation, and attendance projection timestamps (`created_at`, `decided_at`, `cancelled_at`, `updated_at`) are TIMESTAMPTZ event instants. They remain UTC instants in storage and should be rendered in the configured school timezone where shown.

### Authenticated context and transaction locking gap

Unlike Staff Attendance handlers, the current Staff Leave handlers pass the raw Gin request context to the service; they do not call `middleware.SchoolCalendarFromContext` or attach a `schooltime.Calendar` using `schooltime.WithCalendar`. The repository therefore cannot safely derive a tenant-local current date today.

The leave write transactions also do not currently acquire the shared school-timezone row lock. Required future order for each date-sensitive leave mutation:

1. Resolve the authenticated Calendar at the handler boundary; never accept a timezone from the request body, query, or client.
2. Capture one UTC instant and derive the tenant-local DATE once for the operation.
3. Begin the transaction, authorize the operation, then acquire `schools FOR SHARE` through `lockAndVerifySchoolTimezone` and compare the authenticated timezone snapshot.
4. Acquire the existing per-school/staff advisory timeline lock.
5. Preserve the existing request-row `FOR UPDATE`, staff-profile locks, attendance-row/projection mutations, substitution slot locks and audit writes in their current established order.
6. Commit all leave state, canonical attendance projections, projection-removal audit events, and request audit events atomically.

The school row lock must precede the staff timeline advisory lock, not be inserted later in the transaction. The existing code intentionally takes the staff timeline lock before locking a leave request row; that ordering must remain intact. Approval's V72 substitution slot locks and the later staff-profile lock ordering must also remain intact.

### SQL migration dependencies that must move together

- V60 initially contains multiple lifecycle guards using fixed IST for active/future substitution dates, and one older login guard using session `CURRENT_DATE`.
- V67 replaces the login-disable guard with fixed `Asia/Kolkata`.
- V72 serializes leave approval against substitution slot writes and checks active substitution dates using fixed IST.
- V80 and V86 define the effective `public.validate_staff_attendance_date()`; V86 is the latest effective definition and still derives `v_school_today` from `NOW() AT TIME ZONE 'Asia/Kolkata'`. It permits future attendance only for valid approved canonical leave projections.
- V86's canonical leave validation also checks the effective approved range and must be preserved, including partial-cancellation semantics.
- V86's substitution-against-approved-leave guard compares DATE-only cover dates with the approved leave range. The comparison itself is DATE-to-DATE and does not need timezone conversion.
- V93 protects assignment end/revocation while future active substitution coverage remains. Its `v_today` is also fixed IST.
- V92 changed substitution eligibility lock behavior to `FOR SHARE` to avoid an assignment-row / users-row deadlock; this is independent of timezone and must not be regressed.

### Safe coordinated implementation requirements

1. Add authenticated Calendar context to the Staff Leave write handlers (CreateRequest, Approve/Reject, Cancel) and pass it through the service without changing public API payloads.
2. Add the school timezone `FOR SHARE` verification as the first row lock in each leave write transaction, before the existing staff timeline advisory lock. Keep permissions and error mapping consistent; stale or unresolved timezone must fail closed with HTTP 409.
3. Replace only the date-sensitive `schooltime.TodayDate()` comparisons in CreateRequest and Cancel with a date derived from one explicitly captured UTC instant and the authenticated Calendar. Do not change absolute timestamp operations such as `NOW()` or token/session expiries.
4. Coordinate the effective V86 attendance trigger and the V60/V67/V72/V93 substitution/lifecycle guards so every current/future decision uses the same tenant-local DATE derived from the affected row's `school_id`. Do not use session timezone or app-supplied timezone.
5. Preserve DATE columns, approved-leave projections, partial cancellation, past L history, all trigger names/order, V72 slot locking, V92 row-lock compatibility, and V93 assignment dependency checks.
6. Add integration coverage for Kolkata, Dubai, London and Los Angeles around local midnight; request backdating; same-day and future cancellation; partial cancellation; approval projection; substitution overlap; stale timezone snapshot; unresolved/invalid school timezone; concurrent Platform Admin timezone update; and rollback of canonical attendance and audit rows.
7. Do not enable fail-closed trigger behavior until all existing schools have been explicitly reconciled to verified IANA timezones. Runtime validation alone is not evidence that the chosen zone is correct for a school.

**Current status:** Staff Leave CreateRequest and Cancel still use legacy IST in Go; effective V86 attendance validation and multiple substitution/lifecycle guards still use fixed IST or session `CURRENT_DATE`. No partial Go-only migration was applied. Holiday/leave DATE values and UTC event timestamps remain correctly distinct.


## Student Attendance — Go, SQL trigger and frontend date audit

This batch re-audited the active Student Attendance implementation. No runtime date behavior was changed; the current fixed-IST behavior is still consistent across the existing Go and SQL paths, and must be migrated together.

### Backend Go consumers

File: `backend/internal/repository/attendance_repository.go`

- `validateAttendanceAcademicYearDate` validates the requested DATE against the selected academic year's `starts_on/ends_on`, then compares it with `schooltime.TodayDate()` to reject future attendance. The academic-year DATE comparison is already timezone-independent and must remain unchanged.
- `MarkAttendance` derives `isPast` by comparing the requested DATE with `schooltime.TodayDate()`, then chooses `attendance.mark` or `attendance.correct_past`.
- `UpdateAttendance` performs the same classification against the stored attendance DATE and chooses `attendance.update_same_day` or `attendance.correct_past`.
- `attendanceSectionAllowed` checks teacher class-in-charge `effective_from/effective_to` using SQL `CURRENT_TIMESTAMP AT TIME ZONE 'Asia/Kolkata'`.
- `ListAttendance` repeats the same fixed-IST effective-date condition in its class-in-charge visibility predicate. The section-scope helper and list query must use one consistent school-local date.
- These attendance reads/writes currently have no authenticated Calendar context and do not acquire the school timezone `FOR SHARE` verification lock. The write paths do take existing student/enrollment locks; the timezone guard must be added without reversing or weakening those locks.

The attendance service is a thin pass-through in `backend/internal/services/attendance_service.go`; it can carry an operation context without changing the public request or response shape.

### Database trigger

- V20's `validate_attendance_record()` rejects future attendance using session-dependent `CURRENT_DATE`.
- V49 replaces that future-date check with `(CURRENT_TIMESTAMP AT TIME ZONE 'Asia/Kolkata')::date`, making the product calendar explicitly IST and independent of DB session timezone.
- V82 is the latest effective attendance trigger definition. It retains V49's fixed-IST future-date check while changing eligibility so attendance is allowed before admission when it falls inside the enrollment's academic year.
- Preserve V82's academic-year ownership and enrollment lifecycle checks. Do not reintroduce the old admission-date restriction.
- Attendance `attendance_date` is a DATE and must not be converted to/from UTC instants.

### Frontend

File: `frontend/src/features/school-admin/pages/AttendanceManagementPage.tsx`

- The initial page date and `today` comparison both use the legacy `schoolDateValue()` wrapper, which is hardcoded to `Asia/Kolkata`.
- The selected academic-year start/end DATE bounds are correctly compared as date-only strings. The max date is the earlier of academic-year end and the current school date.
- `isPast`, `isFuture`, permission messages, save availability and selected date clamping all depend on the same legacy IST `today`.
- The shared DatePicker already reads authenticated SchoolTimezoneProvider context and deliberately withholds its Today action/current-day marker when timezone is unresolved. The page-level default and max-date calculation have not yet been migrated to that provider.
- When the page is migrated, it must not use the browser timezone or fall back to IST if the school timezone is unresolved. Keep date-only string comparisons for academic-year bounds.

### Required coordinated migration

1. Resolve the authenticated Calendar in Student Attendance handlers using the same middleware bridge as Staff Attendance. Do not accept timezone from the request.
2. Capture one UTC instant per operation and derive one tenant-local DATE. Pass that same date through service/repository methods so future-date validation, past/current permission selection, and teacher class-in-charge effective-date visibility cannot disagree around midnight.
3. For each write transaction, acquire and verify the school timezone row with `FOR SHARE` before the existing student/enrollment row locks. Keep authorization and student lifecycle checks intact; confirm exact lock order against the student archive / enrollment lifecycle transactions before implementation.
4. Update the effective attendance trigger (a new migration after V82) to resolve timezone from `NEW.school_id` via the school-owned timezone / `school_local_date` resolver. Keep V82's academic-year and enrollment semantics. Do not use DB session timezone, a client-supplied timezone, or an implicit fallback.
5. Update the class-in-charge `effective_from/effective_to` predicates to use the same tenant-local DATE for both section authorization and list visibility.
6. Migrate the page's initial date, `today`, max date, `isPast/isFuture`, and permission gating to `useSchoolTimezone()` plus `schoolDateValueForTimezone()`. For unresolved schools, do not guess a current date or silently permit a write; show a clear unavailable/unconfigured state until reconciliation.
7. Preserve DATE-only attendance and academic-year columns, existing per-student write behavior, audit atomicity, student identity checks, class-in-charge authorization and the V82 rule allowing attendance before admission within the same academic year.
8. Add Go, handler, PostgreSQL integration and Playwright tests around local midnight in Kolkata, Dubai, London and Los Angeles; include future-date rejection, same-day versus past permission selection, class-in-charge effective-date boundaries, unresolved/invalid timezone, stale authenticated snapshot, concurrent Platform Admin timezone update, trigger rollback, and the before-admission-within-academic-year case.

### Adjacent student date constraints (separate migration scope)

The same re-audit reconfirmed two adjacent consumers that must be handled separately rather than folded into attendance-date conversion:

- Student DOB validation in `student_basic_details_repository.go` uses `schooltime.Today()` for its age bounds. DOB remains a DATE; its validation should use the tenant-local current date.
- Physical measurement validation in `student_health_repository.go` rejects `measured_on` after `schooltime.TodayDate()`. `measured_on` remains DATE. V49's CHECK constraint for this field is fixed IST; PostgreSQL CHECK constraints cannot safely look up another table's timezone, so this needs a deliberate write-validation strategy and migration away from the cross-row timezone-dependent CHECK rather than a direct trigger substitution.

**Current status:** Student Attendance remains fixed IST end-to-end in Go, SQL and frontend. V82 is the effective SQL attendance trigger. No partial runtime change was applied. Existing-school timezone reconciliation remains a mandatory rollout gate before tenant-local fail-closed trigger activation.


## Academic assignments, timetable and staff substitutions — tenant-date audit

This batch re-audited the current assignment, timetable and dated-substitution Go repositories, frontend workspaces, and the effective migration chain. No runtime behavior was changed: the current code consistently treats India Standard Time as the school calendar, and a Go-only or frontend-only replacement would create inconsistent eligibility decisions.

### Teacher-subject and class-in-charge assignments

Backend: `backend/internal/repository/academic_assignment_repository.go`

- Subject assignment revoke eligibility compares `effective_to` with `NOW() AT TIME ZONE 'Asia/Kolkata'`.
- Class-in-charge revoke eligibility uses the same fixed-IST date.
- Ending a subject assignment that has linked recurring timetable entries loads `todayIST` in SQL and requires the end date to be exactly today before resolving those weekly entries. Replacement teacher selection also tests assignment effectiveness against fixed IST.
- Dependency preview counts active substitutions with `cover_date >= (CURRENT_TIMESTAMP AT TIME ZONE 'Asia/Kolkata')::date`.
- Assignment effective start/end values and academic-year bounds are DATE values. Comparing these DATE values to one another remains timezone-independent.
- Assignment history timestamps such as `assigned_at`, `revoked_at` and audit event timestamps are instants; they must remain UTC-backed TIMESTAMPTZ values and be rendered in the school's configured timezone where appropriate.

Migrations:

- V87 adds `effective_from/effective_to` DATE columns. Its historical `effective_from` backfill derives dates from `assigned_at AT TIME ZONE 'Asia/Kolkata'`. This is historical data interpretation; do not rewrite already established DATE values as part of runtime timezone migration.
- V87's compatibility trigger fills omitted `effective_from` using fixed IST. Application writes already send explicit dates; keep that requirement and migrate the compatibility behavior deliberately.
- V88 uses fixed IST for the current active-assignment predicate and validates substitution cover dates against the selected assignment's DATE range.
- V93 uses fixed IST to decide whether a revoked assignment still has current/future active substitutions. Its comparisons between `cover_date` and `effective_from/effective_to` are DATE-to-DATE and do not need conversion.

Frontend: `frontend/src/features/school-admin/pages/TeacherAssignmentsPage.tsx`

- `getISTDateISO()` is used for assignment status (scheduled/active/expired), revoked display dates, default effective dates, successor assignment candidate eligibility, assignment end preview and the special “must end today” rule when recurring timetable entries need resolution.
- The year-bound checks and assignment DATE-to-DATE comparisons are already date-only and should remain string/date comparisons.
- Replace the current-date helper with authenticated school timezone context; when timezone is unresolved, do not infer status/defaults from browser time or silently fall back to IST. Disable date-sensitive mutations and explain that the school timezone must be configured/reconciled.

### Dated staff substitutions

Backend: `backend/internal/repository/staff_substitution_repository.go`

- Create validates the cover date's syntax and delegates timetable, academic-year, staff eligibility and leave checks to database triggers. The cover date is a DATE.
- Cancel classifies cancellability in SQL using `cover_date >= (CURRENT_TIMESTAMP AT TIME ZONE 'Asia/Kolkata')::date`, and repeats the same predicate in the UPDATE.
- List filters are explicit DATE ranges; no timezone conversion is needed for those supplied DATE values.
- Cancellation timestamps remain instants and must not be converted into DATE values.

Migrations and lock contract:

- V60's substitution validation enforces academic-year membership, weekday matching, active employment/login, assignment eligibility and approved-leave coverage. These comparisons against `cover_date` and leave DATE ranges are DATE-to-DATE and remain unchanged.
- V60 contains a staff-login guard using session `CURRENT_DATE`; V67 replaces that guard with fixed IST. Other V60 guards use fixed IST to protect active/future substitutions during user, principal, employment and assignment lifecycle changes.
- V72 serializes leave approval against the exact substitution slot advisory locks and uses fixed IST when deciding whether an active substitution is current/future. Preserve its sorted/stable lock acquisition and leave/substitution serialization.
- V92 deliberately changed substitution eligibility profile/user row locks from `FOR UPDATE` to `FOR SHARE` to avoid a row-lock/FK KEY SHARE inversion with assignment-end transactions. Do not regress these lock modes or reorder existing locks casually.
- V93 guards assignment end/revocation while future active substitutions still rely on the teacher/assignment. It captures a fixed-IST `v_today`; assignment DATE range checks remain date-only.

Frontend: `frontend/src/features/school-admin/components/StaffSubstitutionWorkspace.tsx`

- `todayIST()` determines the default current-month list range, completed/scheduled status, and whether an active substitution can be cancelled.
- `monthRange()` derives month boundaries from that current school date; cover date weekday validation is pure DATE/calendar arithmetic and should remain unchanged.
- The DatePicker already uses the shared authenticated timezone context, but the workspace's own month default and current/completed/cancellable classification remain hardcoded IST.
- Migrate all of these together to the authenticated school date. If timezone is unresolved, do not calculate the default month or allow a date-sensitive cancellation decision using browser time/IST.

### Recurring timetable protection

Backend: `backend/internal/repository/timetable_repository.go`

- Period timing edits and period reorder check active substitutions with `cover_date >= (CURRENT_TIMESTAMP AT TIME ZONE 'Asia/Kolkata')::date`.
- These operations are not simply display concerns: the predicate determines whether recurring schedule changes are blocked by dated cover records.
- Preserve existing transaction/advisory locking. Period edit explicitly matches substitution creation's entry-first lock order; period rows are locked in stable order. A school timezone `FOR SHARE` guard must be introduced only after tracing and coordinating all paths that acquire timetable-entry, period, assignment and substitution locks.
- Timetable weekday and period `TIME` values are local recurring schedule values, not UTC instants. Do not shift them when changing timezone. A school's timezone changes the interpretation of local schedule times for actual occurrences, but this repository currently has no occurrence scheduler to migrate.

Frontend: `TimetableManagementPage.tsx` has no direct current-date calculation; the current/future dependency checks are server-enforced. It edits recurring local `TIME` values and weekdays, which remain unchanged.

### Coordinated migration contract

1. Add authenticated Calendar propagation to assignment, timetable and substitution handlers/services where current-date decisions are made. Never accept timezone from request payloads.
2. For each operation, capture one UTC instant and derive one school-local DATE. Pass the same date through repository predicates and trigger validation so the same operation cannot disagree around midnight.
3. Use `school_local_date(school_id, instant)` or an equivalent row-owned resolver in SQL. Do not use DB session `CURRENT_DATE`, fixed IST, or a client-supplied timezone.
4. Add the school timezone `FOR SHARE` verification lock before existing domain row/advisory locks in each write transaction, but only after explicitly tracing lock acquisition order across assignment-end, substitution-create, timetable-edit, leave-approval, staff-disable and profile/employment lifecycle paths. Preserve V92 `FOR SHARE` profile/user lock compatibility, V72 stable slot locks, V60 entry/slot locks, and V87 assignment advisory locks.
5. Keep `effective_from`, `effective_to`, `cover_date`, leave dates, academic-year boundaries and historical backfilled dates as DATE values. Keep recurring timetable `TIME`/weekday values local. Keep audit/created/cancelled/assignment lifecycle timestamps as UTC instants.
6. Update frontend current-date helper consumers in Teacher Assignments and Staff Substitution Workspace using `useSchoolTimezone()` and `schoolDateValueForTimezone()`; no browser/IST fallback. Keep date-only date range and weekday calculations.
7. Update V87 compatibility defaults, V88 active-assignment predicate, V60/V67 lifecycle guards, V72 leave/substitution current-date predicate, V93 assignment revocation predicate, and repository predicates in a coordinated migration. Do not rewrite V87 historical DATE backfills.
8. Add cross-zone boundary tests for Kolkata, Dubai, London and Los Angeles; cover assignment scheduled/active/expired status, revoke and end-today rule, substitution completion/cancellation, leave approval slot conflict, timetable period edit/reorder protection, invalid/unresolved timezone, stale authenticated snapshot, concurrent Platform Admin timezone update, and preserved lock-order concurrency cases.

**Current status:** assignment, timetable and substitution current-date decisions are still fixed IST across SQL, Go and relevant frontend consumers. No partial runtime change was applied. Existing-school timezone reconciliation remains a mandatory rollout gate before tenant-local fail-closed trigger activation.


## Student admission, enrollment, DOB, physical measurements and archive — tenant-date audit

This batch re-audited the current student lifecycle repository, handlers, frontend page and V49 date constraint. No runtime behavior was changed: date-sensitive backend rules still use fixed IST or the database session date, while the frontend uses the legacy IST wrapper. A frontend-only migration would disagree with backend validation.

### Student admission and enrollment

Backend: `backend/internal/repository/academic_enrollment_repository.go`

- `CreateStudentAdmission`, `CreateStudentEnrollment` and `PromoteStudentEnrollment` receive explicit admission/enrollment dates from the API and validate those DATE values against the selected academic year's DATE bounds. These comparisons are timezone-independent and should remain unchanged.
- The current handlers parse `admission_date` / `enrolled_at` from request strings and pass them to the repository. They do not derive the school date, and the frontend page uses the legacy `schoolDateValue()` helper for its initial date.
- The first-admission flow persists the same selected date as `admission_date` and `enrolled_at`. Returning-student enrollment and promotion persist the supplied DATE values. Do not convert these DATE values to UTC or shift them when timezone configuration changes.
- Promotion checks existing attendance DATE values against the proposed promotion/enrollment DATE and closes the source enrollment on the selected date. This is a DATE-to-DATE lifecycle invariant; preserve it.
- Class-in-charge visibility in `ListStudentEnrollments` has fixed-IST predicates for `effective_from/effective_to` in two authorization subqueries. These must use the same tenant-local date as the assignment and attendance scope logic, not a separate clock calculation.

Frontend: `frontend/src/features/school-admin/pages/StudentManagementPage.tsx`

- `schoolDateValue()` supplies the default admission/enrollment date and is a legacy `Asia/Kolkata` wrapper.
- Academic-year start/end bounds are compared as DATE strings and correctly remain date-only.
- The page sends explicit dates for first admission, additional enrollment and promotion. Migrate only the current-date default to authenticated school timezone; do not alter selected DATE values.
- When timezone is unresolved, do not default using browser time or IST. Require a configured/reconciled school timezone before enabling a date-sensitive create/enroll action, while retaining read-only access to existing DATE records.

### DOB validation

Backend: `backend/internal/repository/student_basic_details_repository.go`

- `SaveStudentBasicDetails` validates DOB before opening the transaction using `schooltime.Today()`. It rejects future DOB and DOB earlier than 130 years before the current date.
- DOB is a DATE. The validation boundary must be the tenant-local current DATE, but the submitted DOB itself must not be timezone-converted.
- The current ordering means the operation captures/derives its date before authorization and before the database transaction. The coordinated implementation should resolve the authenticated Calendar at the handler boundary, capture one UTC instant, derive the tenant-local date, and pass that date through the service/repository. Do not let a helper perform its own DB lookup.
- The save transaction authorizes `students.update` and `students.read_sensitive`, then locks the student row `FOR UPDATE`. Add the school timezone `FOR SHARE` verification before that student row lock, preserving authorization and the existing student lifecycle serialization.

### Physical measurement date

Backend: `backend/internal/repository/student_health_repository.go`

- `SaveStudentPhysicalDetails` rejects missing `measured_on` and dates after `schooltime.TodayDate()` before opening the transaction. `measured_on` is a DATE.
- The write transaction authorizes update and sensitive-read permissions, then locks the student row `FOR UPDATE`, loads the current measurement and appends history/audit atomically. A timezone guard belongs before the student row lock.
- V49 added `student_physical_details_measured_on_not_future` as a table CHECK comparing `measured_on` to `CURRENT_TIMESTAMP AT TIME ZONE 'Asia/Kolkata'`.
- A PostgreSQL CHECK constraint cannot safely query `schools.timezone` for the row's tenant. Do not try to embed a cross-table lookup in this CHECK. Replace it through a deliberate migration: drop/replace the fixed-IST CHECK only when the application transaction and/or a row trigger enforces the tenant-local date from `NEW.school_id`, and only after existing schools are reconciled. Preserve rejection of future measurements and transactional history/audit behavior.
- The same principle applies to the V49 DOB CHECK: it is currently fixed IST. Inspect the exact active constraint before choosing whether to replace it with a row trigger or application validation backed by a safe database guard. Do not leave the Go and DB rules disagreeing.

### Student archive and enrollment close

Backend: `backend/internal/repository/student_profile_repository.go`

- `ArchiveStudent` marks the student archived, then closes all active enrollments in the same transaction using `ended_at = GREATEST(CURRENT_DATE, enrolled_at)`.
- `CURRENT_DATE` is database-session-timezone-dependent, not tenant-local. It must become the school-local current DATE for this school.
- The `GREATEST` behavior is intentional: a future-dated enrollment archived before its first day must close no earlier than its `enrolled_at` date, preserving the enrollment end-date constraint. Keep that invariant.
- Archive currently obtains the student row lock through the `UPDATE students` statement before updating enrollment rows. Promotion explicitly locks permanent student first, then enrollment. Any timezone `FOR SHARE` guard must precede both and must not reverse the established student-before-enrollment lock order.
- Idempotent retries for an already archived student must remain no-op reads with no duplicate enrollment or audit writes.

### Coordinated migration contract

1. Resolve authenticated Calendar in the relevant student handlers; do not accept timezone from request fields. Capture one UTC instant per operation and pass the derived tenant-local DATE through the service/repository.
2. Apply this to DOB upper/lower bounds, physical measurement future-date validation, archive enrollment `ended_at`, admission default date, and class-in-charge effective-date authorization. Keep explicit admission/enrollment/promotion DATE comparisons unchanged.
3. For each date-sensitive write transaction, acquire and verify the school row `FOR SHARE` after authorization but before student/enrollment/section row locks. Confirm and preserve student-before-enrollment lock ordering for promotion/archive, section allocation locks, and existing audit atomicity.
4. Migrate V49 fixed-IST DOB and physical-measurement CHECK constraints using a safe tenant-aware enforcement strategy. PostgreSQL CHECK constraints cannot consult another tenant table; use a row trigger or transactional application validation with an enforceable database guard, not a cross-table CHECK.
5. Replace archive's session-dependent `CURRENT_DATE` with `school_local_date(school_id, captured_instant)` or equivalent explicit resolver; preserve `GREATEST(local_today, enrolled_at)`.
6. Keep DOB, measured_on, admission_date, enrolled_at, ended_at and academic-year boundaries as DATE. Keep `created_at`, `updated_at`, `assigned_at` and audit timestamps as UTC instants.
7. Update Student Management page's initial date and date-sensitive mutation gating to `useSchoolTimezone()` / `schoolDateValueForTimezone()`; no IST/browser fallback. Keep academic-year range checks as DATE-string comparisons.
8. Add cross-zone boundary tests for Kolkata, Dubai, London and Los Angeles; DOB future/130-year boundary, physical measurement future rejection, archive before future enrollment start, promotion/archive concurrency, unresolved/invalid timezone, stale authenticated snapshot, concurrent Platform Admin timezone update, trigger rollback, and before-admission attendance within the same academic year.

**Current status:** student lifecycle date rules are still fixed IST or session-date based in backend, with the Student Management default also using legacy IST. No partial runtime change was applied. Existing-school timezone reconciliation remains a mandatory rollout gate before tenant-local fail-closed database enforcement.


## Background jobs, notifications and scheduler ownership — implementation audit

Current branch source review covered the API process entrypoint, backend configuration/dependencies, frontend notification helper, notification-related docs and product requirements.

### Verified current implementation

- `backend/cmd/api/main.go` starts the HTTP API server and handles OS interrupt/SIGTERM for graceful shutdown. Its goroutine runs `server.Serve(listener)`; this is not a scheduler or background worker.
- Backend configuration has no scheduler/worker/notification-provider settings.
- Backend dependencies do not show a cron, durable queue, task scheduler or workflow engine dependency.
- Repository code search found no `robfig/cron`, `time.AfterFunc`, durable queue API, scheduled-at/next-run persistence, email delivery or SMS delivery implementation. The only `time.NewTicker` match was a refresh-session concurrency test.
- `frontend/src/shared/notifications.ts` is a small in-browser toast dispatcher using a window CustomEvent. It is not a persistent notification store, server delivery channel, job queue or scheduled notification system.
- `frontend/src/lib/api.ts` contains cross-tab authentication/session notifications only; those are browser coordination events, not user notifications.
- Product requirements explicitly defer Parent OTP login and OTP/SMS delivery. Staff document expiry reminders and notification/balance features are also deferred in the staff roadmap.
- No external scheduler/provider configuration or deployment ownership contract was found in the repository. This does not prove that no external infrastructure exists; its existence and owner must be confirmed outside this codebase.

### Timezone implications

There is currently no in-repository scheduled notification execution path to migrate. Do not add a cron dependency, notification table, worker, email/SMS provider or paid OTP integration as part of the timezone foundation.

If/when scheduled school events are approved, their contract must distinguish:
- **School-local schedule intent:** e.g. a notice/reminder intended for 08:00 in a school's IANA timezone. Persist the intended local date/time, IANA timezone identifier and explicit DST ambiguity/nonexistent-time policy (or persist a resolved UTC execution instant plus enough source intent to recalculate safely).
- **Execution instant:** worker claims and executes jobs using UTC instants, lease/lock/attempt timestamps and elapsed-time semantics. Never compare execution deadlines using a server's local timezone.
- **Timezone change:** a Platform Admin timezone update must not silently reinterpret already-published/queued events. Define whether each event is pinned to its originally resolved UTC instant or follows the school's new wall-clock timezone. Recalculate only future, eligible jobs according to that explicit product policy; retain completed/cancelled history and audit old/new schedule resolution.
- **Idempotency and concurrency:** durable unique event keys, transactional outbox/queue insertion with the business mutation, lease-based claiming, retry/backoff, dead-letter visibility and idempotent provider delivery. Multiple workers and timezone edits must not duplicate or skip a notification.
- **DST:** tests must cover nonexistent spring-forward local times and repeated fall-back local times; the product must define reject/shift/earlier/later behavior rather than relying on Go/PostgreSQL defaults.
- **Tenant isolation:** every job carries an authorized school_id; resolve timezone from the school's persisted IANA identifier, never from client input or worker host/session timezone. Revalidate timezone/version at claim/reschedule boundaries.
- **Provider policy:** no SMS/OTP provider is assumed or added. Any email/push/SMS provider, costs, consent, retention and delivery guarantees require separate approval.

### Required future acceptance tests

- Two schools in different IANA zones schedule the same wall-clock time and execute at their respective UTC instants.
- Updating a school's timezone concurrently with a worker claim follows the chosen pin-vs-follow policy deterministically.
- Duplicate enqueue, worker crash after claim, provider timeout and retry do not cause duplicate user-visible delivery.
- DST gap/fold cases have deterministic outcomes.
- A missing/invalid timezone blocks scheduling/rescheduling with an actionable configuration error; no IST/browser/server fallback.
- Completed jobs and historical audit timestamps remain immutable UTC instants.

**Current status:** no backend scheduler, notification worker, durable queue or external delivery integration is present in the inspected branch. External infrastructure ownership remains unknown. This is an audit/specification only; no worker, schema, provider or runtime behavior was introduced.


## First coordinated runtime slice — Student Attendance implementation design

The latest source-level recheck identified the exact integration points and one lock-order constraint that must be resolved before implementation. This section is the executable design for the first student attendance migration; it does not change runtime behavior.

### Current source locations

- `backend/internal/handlers/attendance_handler.go`: List, Mark and Update handlers currently pass the raw request context and have no `SchoolCalendarFromContext` bridge.
- `backend/internal/repository/attendance_repository.go`: `validateAttendanceAcademicYearDate` calls `schooltime.TodayDate()`; Mark and Update independently call the same helper to classify past-vs-current permission. `attendanceSectionAllowed` and List's class-in-charge scope query use fixed-IST SQL expressions.
- `backend/migrations/000082_allow_student_attendance_before_admission_within_academic_year.up.sql`: effective `validate_v20_attendance_record()` is the active V82 definition; future-date enforcement is fixed IST.
- `backend/internal/repository/attendance_v20_integration_test.go`: an existing test explicitly asserts the trigger contains Asia/Kolkata. This assertion must be replaced by tenant-local behavior tests, not simply deleted.
- `backend/internal/repository/student_archive_attendance_lock_integration_test.go`: proves archive queues on the permanent student row before attendance mark; attendance must continue to lock the permanent student before inserting the record, so archive cannot be bypassed.
- `backend/internal/repository/academic_enrollment_repository.go`: promotion locks permanent student before enrollment. Keep this lifecycle order.
- `frontend/src/features/school-admin/pages/AttendanceManagementPage.tsx`: `localDateValue()` drives year selection, date min/max, future/past classification and save gating. Replace only after backend and SQL use the same authenticated school calendar.
- `backend/internal/middleware/auth.go`, `middleware/school_calendar_context.go`, `schooltime/context.go` and `repository/school_timezone_lock.go`: existing authenticated timezone snapshot, Calendar context carrier and school-row shared-lock guard can be reused.

### Required implementation order

1. Handler boundary: for authenticated school staff, call `SchoolCalendarFromContext`; capture one UTC operation instant; derive one school-local YYYY-MM-DD; attach the validated Calendar and captured instant/date to the operation context. Reject unresolved/invalid timezone with the existing 409 configuration errors. Never accept a timezone or current date from request JSON/query.
2. Permission-before-lock: today Mark locks `students FOR UPDATE` before checking `attendance.mark` versus `attendance.correct_past`; Update locks `attendance_records FOR UPDATE` before checking `attendance.update_same_day` versus `attendance.correct_past`. Since the school timezone guard must be acquired after authorization but before domain locks, compute the required permission from the captured school-local date and authorize it before acquiring the school lock. Recheck the selected operation's scope under the transaction as needed; do not weaken authorization.
3. Transaction lock order: acquire `schools FOR SHARE` and compare its current timezone with the authenticated Calendar snapshot before locking student or attendance rows. Then preserve Mark's permanent-student `FOR UPDATE` lock before attendance insert, and Update's existing attendance-row lock. Preserve archive-vs-attendance and promotion-vs-attendance concurrency guarantees.
4. Single instant: use one captured operation instant for Go future/past classification and the SQL trigger's future-date decision. Do not allow Go and SQL to independently sample clocks across a tenant midnight. The SQL trigger still resolves timezone from `NEW.school_id`; the app supplies no timezone to SQL.
5. Read scope: pass the captured school-local date into `attendanceSectionAllowed` and List's class-in-charge predicates, replacing their fixed-IST SQL. Explicit requested attendance DATE and academic-year DATE bounds remain date-only.
6. SQL: add a new forward migration replacing the effective V82 function, retaining identity immutability, enrollment/academic-year bounds, enrollment ended_at bound, and the rule that attendance may precede admission when still inside the same academic year. Replace only the fixed-IST future boundary with `school_local_date(NEW.school_id, operation_instant)` using the shared instant contract.
7. Frontend: use `useSchoolTimezone()` and timezone-aware date helpers for current date, year eligibility, min/max, past/future classification and save gating. An unresolved timezone must not use browser/IST fallback; display an actionable configuration state and disable date-sensitive writes.
8. Tests: replace the legacy fixed-IST function-definition assertion; cover Kolkata/Dubai/London/Los Angeles midnight boundaries, same-day vs past permissions, future rejection, explicit date bounds, unresolved/invalid/stale timezone, SQLSTATE mapping, audit rollback, archive queue ordering, promotion lock ordering, and timezone-update concurrency.

### Critical rollout prerequisite

Do not ship this slice as a frontend-only change or a Go-only change. The V82 trigger and Go repository must switch in the same forward migration/release, and the existing-school reconciliation gate must be satisfied before the school-first guard is enabled for all schools. If reconciliation is phased, the DB and application need an explicit per-school rollout state; `timezone IS NOT NULL` alone is insufficient.

**Implementation decision:** Student Attendance is the next appropriate runtime slice because its write paths, effective trigger and lifecycle lock tests are identifiable. It is not safe to start by changing only one layer; implement the above as one coordinated batch.
