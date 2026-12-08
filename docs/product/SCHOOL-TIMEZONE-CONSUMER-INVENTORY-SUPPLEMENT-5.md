# School Timezone Consumer Inventory — Supplement 5

**Status:** Authentication-context propagation and attendance consistency review  
**Branch:** feature/academic-assignment-lifecycle  
**Date:** 2026-12-08

## Critical attendance inconsistency confirmed

File: `backend/internal/repository/attendance_repository.go`

The attendance write path currently has two different "today" sources:

- `validateAttendanceAcademicYearDate` rejects future attendance using Go `schooltime.TodayDate()` (currently fixed Asia/Kolkata).
- `MarkAttendance` and `UpdateAttendance` classify past-vs-current permission using SQL `$1::date < CURRENT_DATE`, which follows the PostgreSQL session timezone.

This is a concrete correctness issue even before multi-timezone rollout: the same attendance date can pass one boundary check and be classified differently by the permission check if app and DB session timezone differ.

The read path's `attendanceSectionAllowed` and `ListAttendance` class-in-charge visibility predicates use explicit `CURRENT_TIMESTAMP AT TIME ZONE 'Asia/Kolkata'`. These also need to converge on one school-local date.

**Required invariant:** For a given request/transaction and school, future-date validation, past-vs-current permission classification, assignment effective-date authorization, and SQL trigger checks must use the same resolved school-local DATE.

## Authentication context can avoid an extra query

Current path:

1. `backend/internal/middleware/auth.go` calls `PrincipalLoader.LoadPrincipalForAuthentication` for every protected request.
2. `backend/internal/repository/principal_authorization_repository.go` implements that query and already joins `schools s ON s.id = u.school_id`.
3. `models.AuthPrincipal` carries staff `SchoolID` and username but no timezone.
4. Middleware stores the authenticated staff `SchoolID` in Gin context; handlers pass actor and school IDs through service/repository calls.

This provides a low-query-cost propagation path for staff requests:

- Add a non-serialized internal timezone field to the authentication principal model.
- Select `s.timezone` in the existing principal-load query and scan it with the school status.
- Validate it using the shared timezone identifier policy; do not silently fall back to Asia/Kolkata for a configured multi-tenant school.
- Put the validated timezone/calendar value into request context alongside authenticated school ID.
- Handlers that need default "today" (e.g. staff attendance daily/monthly) read the already-resolved calendar instead of global `schooltime.TodayDate()`.
- Services/repositories receive the same immutable calendar explicitly or through a typed request context. Prefer explicit dependency/argument where the repository API already accepts a school ID; avoid hidden DB calls inside date helpers.

This should not create an additional DB query per request because the existing authentication query already joins the owning school row.

## Scope limitations: parents and platform admins

- Platform Admin principals have no single school timezone. Platform-level directory/audit actions must not inherit an arbitrary school timezone.
- Parent principals may be linked to guardians/students across multiple schools. A parent principal cannot have one global school timezone. A school-specific parent operation must resolve timezone from the explicitly selected/authorized school context for that operation.
- Never take timezone from a client-supplied string or JWT claim. The authoritative value comes from the database school row after authentication/authorization.
- If a route has no single school context, it must not call school-local date helpers without first establishing which school owns the operation.

## SQL transaction contract

Application request context alone does not change SQL trigger behavior. Database triggers must independently resolve the owning school timezone using the row's `school_id` (or a procedure's trusted school ID) inside the write transaction.

For consistency and race safety:
- Use a validated IANA timezone value from the school row.
- Do not use database session timezone or a global constant.
- Define the behavior for unresolved/null timezone explicitly; safest rollout behavior is to block enabling tenant-local date-sensitive writes until the school is configured, rather than silently treating it as India.
- If timezone can be changed while requests are in flight, define a serialization/consistency rule. A possible design is to lock/read the school row within each date-sensitive write transaction and pass the same value to all statements/triggers; ensure lock acquisition order is reviewed against existing attendance, assignment, leave and substitution locks before implementation.
- Do not add a school-row lock blindly: it could introduce a new lock-order edge. Analyze and test it with the existing concurrency graph first.

## Shared Go/SQL date contract proposal

A single conceptual contract should provide:

1. **Validated timezone identity:** immutable IANA identifier and loaded Go `*time.Location`; aliases/canonicalization governed by one documented policy.
2. **Clock input:** injected instant/clock for deterministic boundary tests; never mix repeated `time.Now()` calls in one logical operation.
3. **Date-only output:** derive `YYYY-MM-DD` from the same instant in that school's location. Keep business DATE values as DATE.
4. **Go API:** context-free helpers such as `DateAt(location, instant)` and a calendar value's `TodayDate(instant)`; avoid global mutable/default school location.
5. **SQL API:** a row-aware helper/function that receives the owning school ID or timezone and converts `statement_timestamp()` (or a transaction-consistent instant selected once) into a DATE in that timezone. Decide transaction vs statement instant semantics and use consistently.
6. **Unresolved policy:** explicit error/blocked state, not a hidden Asia/Kolkata fallback.
7. **Compatibility period:** temporary legacy IST wrappers only while all callers are migrated; they must be visibly deprecated and removed before enabling multiple timezones.

## Additional inventory item: handler defaults

File: `backend/internal/handlers/staff_attendance_handler.go`

- Missing `date` defaults to global `schooltime.TodayDate()`.
- Missing `month` defaults to global `schooltime.Today()`.
- These must use the same authenticated staff school's resolved calendar as repository validation and trigger checks.

## Implementation ordering recommendation

1. Finalize timezone identifier/alias policy and unresolved-tenant rollout policy.
2. Add nullable `schools.timezone` (if not already present) and onboarding capture; do not assign existing schools automatically.
3. Extend existing authentication principal load query to return timezone for staff, avoiding another request-time query; define parent selected-school context separately.
4. Add typed calendar value/context and deterministic clock tests; migrate handler defaults.
5. Migrate Go repository date consumers, including the attendance permission check currently using SQL `CURRENT_DATE`.
6. Add additive SQL migration for active triggers/functions/constraints, preserving lock order and DATE columns.
7. Run two-school boundary tests at the same UTC instant, plus existing concurrency suites.
8. Shadow-compare legacy IST and tenant-local dates before enabling the new behavior per school.
9. Remove global IST wrappers and old SQL expressions only after all consumers are migrated.

**No production code or migration changed in this supplement.**


---

## Exact SQL lifecycle audit — V60 through V94

**Baseline:** exact branch commit `0851a45fe0ff75c5c9fe83ddf922e8b0f1899e94`.

### V60 — original substitution guards

File: `backend/migrations/000060_create_staff_substitutions.up.sql`

- `validate_v60_staff_substitution()` validates academic-year containment, weekday, matching timetable entry/period, staff employment/login state, matching subject assignment, recurring timetable conflicts, optional approved leave reference, and snapshot fields. It has no current-date timezone expression. V92 later replaces its staff/user row locks from FOR UPDATE to FOR SHARE; preserve that concurrency fix and existing timetable/assignment locks.
- `guard_v60_timetable_substitution_history()` initially blocks timetable edits when active substitutions exist. V63 replaces its live definition with current/future-only behavior.
- `guard_v60_substitution_assignment_lifecycle()` is a separate BEFORE UPDATE OF revoked_at trigger on teacher_subject_assignments. It blocks revocation if an active substitution exists with cover_date >= (CURRENT_TIMESTAMP AT TIME ZONE 'Asia/Kolkata')::date for the same school, substitute teacher, academic year, section and subject. **No later migration in this audited range replaces or drops this function/trigger. It remains an active hard-coded IST consumer.**
- `guard_v60_substitution_staff_lifecycle()` initially blocks staff profile inactivation for active current/future substitution dates. V70 replaces its live function definition.
- `guard_v60_substitution_login_lifecycle()` initially uses database-session CURRENT_DATE for login disable. V67 replaces its live function definition with explicit IST.

### V63 — timetable history guard replacement

File: `000063_allow_timetable_edits_after_completed_substitutions.up.sql`

Replaces `guard_v60_timetable_substitution_history()` and uses one IST current DATE for:
- blocking timetable edits when active cover is on/after today;
- blocking a teacher weekly-slot assignment when that teacher has active cover on/after today.

Preserve the independent all-history DELETE restriction, active-cover status filter, weekly-slot advisory-lock key and acquisition before conflict lookup. Tenant-local conversion must derive one trusted school-local DATE for the affected timetable row's school_id.

### V67 — login disable guard replacement

File: `000067_use_ist_date_for_substitution_login_guard.up.sql`

Replaces `guard_v60_substitution_login_lifecycle()`. It checks active substitution cover on/after explicit IST current DATE before disabling the substitute user's login. The affected user row carries school_id. Preserve the status-transition condition, active-only filter and SQLSTATE 23514.

### V70 — staff account/profile lifecycle replacements

File: `000070_guard_staff_disable_active_substitutions.up.sql`

- Replaces `guard_v60_substitution_principal_lifecycle()` to cover both original and substitute teachers when disabling the canonical auth principal. It resolves school_id from staff_profiles and checks active cover on/after IST today.
- Replaces `guard_v60_substitution_staff_lifecycle()` to cover both original and substitute teachers when employment_status becomes inactive; uses NEW.school_id and active cover on/after IST today.
- Also changes principal locking: deterministic refresh-principal advisory locks, canonical principal row locks ordered by ID, then profile locks in the V60 validator. Preserve this lock order and stable constraint name.
- V70 does not replace the V60 assignment-revocation guard.

### V71/V72/V94 — leave approval versus substitution

- V71 adds approved-leave overlap validation against active substitution cover. It uses explicit IST today for the current/future cover filter and the shared principal advisory lock.
- V72 replaces leave approval to acquire per-school/per-teacher/per-weekday/per-period advisory locks in deterministic (weekday, period_id) order, matching V60's substitution-side slot-key format.
- V94 replaces the V72 lock query to include only timetable periods in academic years overlapping the leave interval. It preserves the same lock-key format and deterministic ordering. Its overlap check still uses explicit IST today.
- The substitution-side leave overlap function is date-range based and has no current-date timezone expression in this migration.
- Preserve V92's staff/user FOR SHARE correction and the V60/V61/V72/V94 compatible slot lock protocol. Do not reorder or narrow locks as part of a timezone-only change.

### V88/V90/V91/V93 — assignment effective dates and dependency guards

- V88's weekly timetable assignment guard uses IST today to require effective_from <= today and effective_to IS NULL. Substitution assignment eligibility uses explicit cover DATE and does not need timezone conversion.
- V90 adds one-way effective_to and revocation history semantics plus a weekly timetable dependency guard. It does not remove V60's substitution assignment-revocation trigger.
- V91 replaces the assignment history function for row-level BEFORE trigger compatibility; it does not remove V60's substitution assignment-revocation trigger.
- V93 adds a separate assignment dependency trigger for ending/revoking assignments while active substitution cover relies on them. It uses IST today for the revocation boundary and preserves an exception when another still-effective assignment covers that same substitution date. Assignment-row serialization with V60 substitution creation is a key concurrency invariant.

### Potential overlapping-guard inconsistency requiring a dedicated decision

V60's `guard_v60_substitution_assignment_lifecycle()` and V93's `guard_v93_teacher_assignment_future_substitutions()` are both installed as BEFORE UPDATE OF revoked_at triggers on `teacher_subject_assignments`.

- V93 permits a dependency when another active assignment for the same teacher/scope is effective on that substitution's cover_date.
- V60 does not have that alternate-assignment exception. It blocks revocation whenever any active cover exists in the same scope on/after IST today.
- Therefore, for a revocation that V93 would allow because an alternate assignment covers the date, the still-active V60 trigger can independently reject the update. Trigger firing order does not make the V93 exception effective if V60 still rejects it.
- This is not a timezone-only change. Before implementation, inspect repository semantics and integration tests for alternate assignment coverage. Decide whether V60's trigger should be retired/replaced by a forward migration or whether V93's exception is not intended to permit that revocation. Do not silently drop V60 as part of timezone work.
- When active guards are consolidated, preserve V60/V93 assignment-row serialization and existing SQLSTATE/constraint contracts unless separately approved.

### Tenant-timezone migration checklist from this pass

1. V60 assignment revocation guard: replace its IST boundary with the affected assignment's school-local DATE; resolve the overlapping V93 semantics first.
2. V63 timetable history guard: resolve timezone from NEW/OLD.school_id; preserve history and advisory-lock semantics.
3. V67 login guard: use the owning user's school timezone.
4. V70 canonical principal and staff profile guards: resolve the correct school scope; preserve original/substitute checks and lock ordering.
5. V71/V94 leave approval guard: use NEW.school_id timezone but preserve V72/V94 academic-year-scoped lock set and ordering.
6. V88 timetable assignment effective-date guard: use the timetable row's school-local current DATE; leave substitution cover_date comparisons date-only.
7. V93 assignment dependency guard: use OLD.school_id local DATE; preserve alternate-assignment predicate and assignment-row serialization.
8. V49 student attendance trigger and DOB/physical CHECK redesign, and V58 staff attendance trigger remain separate work items.
9. Keep DATE fields as DATE. Never use DB session timezone as fallback for unresolved school timezone.
10. Add boundary tests around each school's local midnight and run existing concurrency tests with real interleavings.

**No production code or migration changed in this audit.** This section records verified migration behavior and a guard-interaction issue for deliberate resolution before implementation.


---

## Repository assignment lifecycle call sites and test coverage

Exact branch files inspected:

- `backend/internal/repository/academic_assignment_repository.go`
- `backend/internal/repository/academic_assignment_substitution_concurrency_integration_test.go`
- `backend/internal/repository/staff_substitution_v60_workflow_integration_test.go`
- `backend/internal/repository/staff_substitution_v60_integration_test.go`
- `backend/internal/repository/staff_substitution_v67_calendar_integration_test.go`

### Additional application-side hard-coded IST boundaries

`AcademicRepository.RevokeTeacherSubjectAssignment`:
- The UPDATE includes `effective_to IS NULL OR effective_to >= (NOW() AT TIME ZONE 'Asia/Kolkata')::date`.
- This is an application repository write predicate in addition to the V60/V93 database triggers.
- Pass the single trusted school-local DATE into the repository operation or resolve it from the already-authorized operation context. Do not sample a separate clock/date inside the SQL statement.
- Keep the school-scoped UPDATE, one-way revoked_at transition, audit write and transaction atomic.

`AcademicRepository.EndTeacherSubjectAssignmentWithResolutions`:
- When linked weekly timetable entries exist, it fetches `(NOW() AT TIME ZONE 'Asia/Kolkata')::date` and requires `effectiveTo` to equal that day. The error is `ErrTimetableAssignmentEndDateMustBeToday`.
- Replacement teacher eligibility independently uses `effective_from <= (NOW() AT TIME ZONE 'Asia/Kolkata')::date`.
- Both boundaries must use the same operation-local school DATE. The selected replacement assignment's effective date remains a DATE comparison.
- Preserve authorization for `timetable.manage`, complete live dependency-set locking, ordered timetable-entry row locks, assignment row lock, replacement assignment FOR UPDATE, audit events, and all-or-nothing transaction.
- `EndTeacherSubjectAssignment` without linked timetable resolution does not derive today's date in its repository body; its database validation triggers remain authoritative.

### What current tests establish — and what they do not

`TestTeacherAssignmentEndRejectsFutureSubstitutionOnEndingTeacherPostgresIntegration`:
- Creates a future active cover, serializes substitution creation against assignment-end on the matching assignment row, and asserts assignment-end fails while the future cover remains active.
- It proves the assignment-row serialization / no-orphan invariant for that scenario.

`staff_substitution_v60_workflow_integration_test.go`:
- Asserts that revoking the substitute's matching assignment fails while future cover remains active.
- Also tests staff inactivation/login disable guards, timetable edits, duplicate cover and audit rollback.

`staff_substitution_v60_integration_test.go`:
- Verifies the V60 assignment lifecycle trigger is installed.

`staff_substitution_v67_calendar_integration_test.go`:
- Verifies the V67 login guard no longer contains the old session-dependent `ss.cover_date >= CURRENT_DATE` expression.

**Coverage gap:** inspected tests do not create an alternate active assignment for the same teacher/scope and then verify whether revoking/ending the original assignment is allowed when future cover is still valid under the alternate assignment. They therefore do not establish V93's alternate-assignment exception as end-to-end behavior. V60's still-installed assignment-revocation guard has no equivalent alternate-assignment predicate and may independently reject that operation. Add a focused PostgreSQL integration test before deciding whether to consolidate/retire V60 or change V93 semantics. Do not change either behavior as a timezone-only refactor.

### V87/V89 historical backfill note

- V87 backfills teacher assignment `effective_from` from `assigned_at AT TIME ZONE 'Asia/Kolkata'`, clamped to academic-year bounds.
- V89 backfills Class In-charge `effective_from` using the same historical IST interpretation.
- These are one-time historical migrations. The resulting DATE values are persisted business history. Do not re-run or reinterpret existing dates when a school timezone is configured or changed.
- Future assignment defaults/validation in V87/V89 and V88's ongoing timetable assignment guard are separate live consumers. Replace only live default/eligibility calculations with tenant-local DATE semantics; retain persisted historical dates unchanged.

### Expanded implementation inventory

Application and SQL implementation must migrate together for assignment lifecycle:

1. Repository revoke eligibility predicate.
2. Repository timetable-resolution current-day requirement.
3. Repository replacement-teacher effective_from eligibility.
4. V60 assignment-revocation lifecycle trigger (resolve V93 alternate-assignment semantics first).
5. V88 recurring timetable assignment effective-date trigger.
6. V93 assignment future-substitution dependency trigger.
7. V87/V89 live omitted-effective_from defaults (after API callers are migrated to explicit trusted dates).
8. V87/V89 historical backfill values remain immutable; no retroactive timezone rewrite.

**No application code, tests, or SQL migrations changed in this pass.** This is an inventory and test-coverage clarification only.


## Class In-charge assignment date consumers in the same repository

The assignment audit also found tenant-date dependencies for permanent Class In-charge assignments in `academic_assignment_repository.go`:

- `RevokeClassInchargeAssignment` filters revocation with `effective_to IS NULL OR effective_to >= (NOW() AT TIME ZONE 'Asia/Kolkata')::date`. Replace with the same trusted operation-local school DATE used by teacher-assignment revocation.
- `PreviewTeacherSubjectAssignmentDependencies` counts active linked substitutions with `cover_date >= (CURRENT_TIMESTAMP AT TIME ZONE 'Asia/Kolkata')::date`. The preview is school-scoped; its blocking count must use the school's resolved local DATE so it agrees with the subsequent transaction/trigger decision. Preserve the single-query dependency preview and no per-row date lookup.
- `ReplaceClassInchargeAssignment` closes the previous row at `effectiveFrom - 1 day`; that is date arithmetic on an explicit DATE and must remain timezone-independent.
- `EndClassInchargeAssignment` stores the supplied inclusive DATE; it does not need a current-date conversion in the repository body.
- V89's omitted-effective_from trigger default uses explicit IST today, while its historical backfill from assigned_at is a one-time persisted DATE and must not be rewritten.

This expands the assignment migration batch to include both Teacher Subject and Class In-charge current-date boundaries. Keep effective_from/effective_to and cover_date as DATE values throughout.


## V60/V93 overlapping assignment-revocation guards — exact trigger verification

Exact migration files inspected on `feature/academic-assignment-lifecycle`:

- `backend/migrations/000060_create_staff_substitutions.up.sql`
- `backend/migrations/000093_guard_assignment_future_substitutions.up.sql`

Both migrations install independent BEFORE UPDATE triggers on `public.teacher_subject_assignments` for the `revoked_at` column:

- V60: `trg_guard_v60_substitution_assignment_lifecycle` calls `guard_v60_substitution_assignment_lifecycle()`. It rejects a transition from `revoked_at IS NULL` to non-NULL if an active substitution exists for the same school, substitute teacher, academic year, section and subject, with `cover_date >= IST today`. It does not look for another eligible assignment.
- V93: `trg_guard_v93_teacher_assignment_future_substitutions` calls `guard_v93_teacher_assignment_future_substitutions()`. It fires for `effective_to` and `revoked_at`. Before rejecting, it checks whether another assignment for the same school, academic year, section, subject and teacher (excluding the row being changed) remains unrevoked and covers the substitution date through `effective_from/effective_to`. Its revocation boundary is `cover_date >= v_today`.

Therefore, when a second assignment legitimately covers the same future substitution, V93's dependency query can consider the substitution still authorized after the first row is revoked, but V60 can still reject revocation solely because an active future substitution exists in the same scope. These are separate triggers; the V93 exception cannot override a V60 exception. Trigger execution order does not resolve the semantic conflict.

### Exact inspected coverage

- `staff_substitution_v60_workflow_integration_test.go` explicitly asserts that revoking the sole matching substitute assignment is rejected while future cover remains active.
- `academic_assignment_substitution_concurrency_integration_test.go` covers assignment-row serialization and rejection when a future substitution depends on the ending assignment.
- The inspected tests do not create a second overlapping eligible assignment and then assert the intended result when the first assignment is revoked. The V93 alternate-assignment exception is therefore not verified end-to-end by these tests.
- The V60 workflow fixture also verifies the legacy guard's installed behavior; it does not test the alternate-assignment case.

### Required resolution before timezone migration

Add a focused PostgreSQL integration test with two eligible assignments for the same substitute teacher and scope, where the future cover date is covered by both. Revoke/end one assignment while preserving the other, and assert the product's intended result, persisted assignment state, active substitution, and audit behavior. Also retain the existing sole-assignment rejection test.

Only after that semantic decision should a forward migration consolidate or replace the guards. Do not drop V60 or weaken its sole-assignment protection as part of a timezone-only change. When tenant timezone support is implemented, both guards must use the same trusted school-local DATE while preserving the alternate-assignment rule selected by the test.

**Audit-only finding: no production SQL, application code, or tests changed.**


## Precision correction: overlapping guards apply to revocation, not effective_to

A follow-up comparison of the exact trigger event columns and repository methods narrows the previous finding:

- V60 trigger is declared `BEFORE UPDATE OF revoked_at` only. Its function checks the NULL-to-non-NULL `revoked_at` transition. It does **not** fire for an `effective_to`-only update.
- V93 trigger is declared `BEFORE UPDATE OF effective_to, revoked_at`.
- Therefore, the V60/V93 alternate-assignment semantic conflict described above is specifically a **revocation** conflict. Do not describe it as a generic assignment-end conflict.
- `AcademicRepository.RevokeTeacherSubjectAssignment` updates only `revoked_at`; this is the repository path exposed to both guards.
- `AcademicRepository.EndTeacherSubjectAssignment` and `EndTeacherSubjectAssignmentWithResolutions` update `effective_to`; the V93 guard applies, but V60's assignment trigger does not.

### Required test matrix

1. **Revoke sole eligible assignment:** future active cover remains; revocation must be rejected (existing coverage should remain).
2. **Revoke one of two overlapping eligible assignments:** future cover date remains covered by the other unrevoked assignment; assert the intended product result. This is the missing test that directly decides whether V60 should be consolidated/replaced or V93's alternate exception changed.
3. **End one assignment with effective_to while another remains eligible:** assert V93 allows the end only when the alternate assignment covers the cover date; also assert it rejects when no alternate assignment covers the date.
4. For allowed cases, assert the surviving assignment remains eligible, the active substitution is unchanged, and audit events accurately represent only the assignment mutation. For rejected cases, assert no partial assignment/timetable/audit changes.

Timezone rollout must preserve this distinction: use the same trusted school-local DATE in both guards, but do not change the trigger event coverage or assignment eligibility semantics merely to remove the IST expression.

**No production code, tests, or migrations changed; this is a scope correction to the audit.**

## V87–V89 live assignment defaults and Class In-charge repository boundaries

Exact migration files re-opened on `feature/academic-assignment-lifecycle`:

- `backend/migrations/000087_add_teacher_subject_assignment_effective_dates.up.sql`
- `backend/migrations/000088_enforce_teacher_assignment_effective_dates.up.sql`
- `backend/migrations/000089_add_class_incharge_effective_dates.up.sql`

### V87 — teacher-subject assignment effective dates

- The one-time backfill sets `effective_from` from `(assigned_at AT TIME ZONE 'Asia/Kolkata')::date`, clamped to the owning academic year's start/end dates. This is persisted historical DATE data. Do not re-run or reinterpret it when a school timezone is configured or changed.
- The live `validate_v87_teacher_subject_assignment_dates()` BEFORE INSERT trigger fills a missing `effective_from` with IST today, clamped to the academic year. This compatibility default is an active tenant-date consumer.
- Explicit `effective_from` and `effective_to` validation is DATE-only and academic-year bounded. The overlap predicate and advisory-lock key are date/scope concurrency rules, not timezone conversions; preserve them.
- The trigger is installed for INSERT only. Do not widen its event columns as part of timezone migration.

### V88 — recurring timetable and dated substitution assignment guards

- `guard_v88_timetable_assignment_effective_range()` computes IST today and requires the linked assignment's `effective_from <= today`, `effective_to IS NULL`, and matching school/year/section/subject/teacher identity. This is a live timezone consumer because a weekly timetable entry has no specific date.
- Replace only the current-day source with the trusted school-local DATE derived from the timetable row's `NEW.school_id`. Preserve the ongoing-assignment requirement, identity predicates, trigger event columns, error text, SQLSTATE 23514 and constraint name `timetable_entries_teacher_assignment_effective_range`.
- `guard_v88_substitution_assignment_effective_range()` compares assignment effective dates directly with `NEW.cover_date`. Both are DATE values; this check must remain timezone-independent. Preserve its school/year/section/subject/substitute identity checks and constraint name `staff_substitutions_assignment_effective_range`.

### V89 — Class In-charge effective dates

- The one-time `effective_from` backfill derives a DATE from `assigned_at AT TIME ZONE 'Asia/Kolkata'`, clamped to the academic year. Preserve stored historical DATE values; do not rewrite them after timezone onboarding or updates.
- The live `validate_v89_class_incharge_effective_dates()` BEFORE INSERT OR UPDATE trigger fills a missing `effective_from` with IST today, clamped to the academic year. This is a live tenant-date consumer.
- Explicit effective-date bounds and overlap checks are DATE-only. Preserve the per-school/year/section advisory-lock key and overlap semantics.
- Keep the trigger's existing event columns and the immutable-history behavior of the V18 guard.

### Additional repository consumers verified in `academic_assignment_repository.go`

- `RevokeClassInchargeAssignment` uses `effective_to IS NULL OR effective_to >= (NOW() AT TIME ZONE 'Asia/Kolkata')::date`. Replace with the same trusted school-local DATE used for teacher-assignment revocation; keep the school-scoped UPDATE, one-way revocation, audit and transaction atomic.
- `PreviewTeacherSubjectAssignmentDependencies` counts active linked substitutions whose `cover_date >= (CURRENT_TIMESTAMP AT TIME ZONE 'Asia/Kolkata')::date`. Resolve one school-local DATE for the school-scoped preview and use it in the single query. Do not introduce per-row lookups or split the preview into extra calls.
- `ReplaceClassInchargeAssignment` closes the previous row at `effectiveFrom - 1 day`. This is explicit DATE arithmetic and remains timezone-independent.
- `EndClassInchargeAssignment` stores a supplied inclusive DATE; its repository body does not need a current-date conversion.
- Earlier verified teacher-assignment consumers remain: revoke eligibility, timetable-resolution same-day requirement, replacement teacher `effective_from` eligibility, and assignment dependency preview.

### Updated assignment migration batch

The live tenant-date work for assignment lifecycle now includes:

1. V87 omitted `effective_from` default for teacher-subject assignments.
2. V88 recurring timetable assignment current-effectiveness guard.
3. V89 omitted `effective_from` default for Class In-charge assignments.
4. Teacher-subject assignment revocation repository predicate.
5. Class In-charge assignment revocation repository predicate.
6. Teacher-assignment dependency preview's current/future cover count.
7. Timetable-resolution same-day requirement and replacement-teacher eligibility.
8. V60/V93 revocation-guard interaction and V93 dependency guard, preserving the separately documented semantic test requirement.

The following remain DATE-only or historical and must not be converted as instants: V87/V89 backfilled effective dates, explicit effective_from/effective_to, substitution cover_date, Class In-charge replacement's previous-day calculation, and supplied end dates.

**Audit-only update:** no production code, tests, or SQL migrations changed. This section records the exact live V87/V88/V89 behavior and the additional repository call sites; it does not implement timezone support.

## API caller trace for V87/V89 compatibility defaults

The assignment creation path was traced through handler, service, repository and API wiring on the feature branch.

### Teacher-subject assignment

- The public POST handler requires `effective_from` and parses it as a date-only value before invoking `CreateTeacherSubjectAssignmentWithDates`.
- `AcademicService.CreateTeacherSubjectAssignmentWithDates` exists and delegates to the repository's date-aware method.
- The repository's legacy `CreateTeacherSubjectAssignment` method deliberately passes a zero `time.Time`, resulting in SQL NULL and allowing the V87 INSERT trigger to select IST today. This path is not used by the current HTTP handler, but it remains a compatibility/internal service method and can still reach the trigger.
- Therefore, the V87 omitted-date default is not required by the current public create endpoint, but it is still reachable through the legacy repository/service method. Before removing it, migrate or explicitly retire all internal callers and tests.

### Class In-charge assignment — verified service wiring gap

- The public POST handler requires `effective_from`, parses it as a DATE, then dynamically asserts that the handler service implements `CreateClassInchargeAssignmentWithDates`.
- `AcademicService` has no such method in `academic_service.go`. Its exposed creation method is only `CreateClassInchargeAssignment`, which delegates to the repository's legacy insert omitting effective dates.
- The repository does have `AcademicRepository.CreateClassInchargeAssignmentWithDates`, but the service does not bridge to it.
- The production API wiring in `backend/cmd/api/main.go` constructs `academicService := services.NewAcademicService(academicRepo)` and passes that concrete service to `NewAcademicHandler`; the POST route is registered to this handler.
- Consequently, with the production service wiring currently present, the public Class In-charge create endpoint reaches the failed type assertion and returns HTTP 503 `Date-based class in-charge assignment is unavailable`. The legacy service method is present in the handler interface but the handler does not call it as a fallback.
- This is a verified existing API/service integration defect, not a timezone behavior. It should be fixed separately by adding the date-aware service bridge (and corresponding handler/service tests) before treating the V89 explicit-date path as fully wired.
- The legacy `AcademicService.CreateClassInchargeAssignment` → repository `CreateClassInchargeAssignment` path omits `effective_from`; the V89 trigger supplies IST today. Once the date-aware bridge is added, keep this legacy route only if a real internal caller still needs it; otherwise retire it after a caller/test audit.

### Caller migration gate

- Keep public API `effective_from` / `effective_to` as DATE strings; do not reinterpret them as timestamps or convert them through browser/server timezone.
- For remaining legacy paths that intentionally omit `effective_from`, replace trigger-side IST defaults with a trusted school-local DATE passed explicitly from the authorized tenant context, or retire the legacy path. Do not infer timezone from request payload or DB session.
- Add tests proving the production `AcademicService` wiring supports date-aware Class In-charge creation and that no active legacy caller silently falls back to IST.
- The exact V87/V89 trigger behavior and this service-wiring gap were audited only; no production code, tests or migrations were modified in this commit.

### Follow-up implementation — date-aware Class In-charge service bridge

The previously documented service-wiring gap has now been fixed on this branch:

- `AcademicService.CreateClassInchargeAssignmentWithDates` now exposes the exact method contract expected by `AcademicHandler`.
- The method delegates to repositories that implement the date-aware operation, forwarding actor, school, academic year, section, teacher, and explicit DATE range unchanged.
- A missing service/repository capability fails closed with `ErrAcademicAccessDenied`; there is no fallback to the legacy INSERT that omits `effective_from` and invokes the V89 IST default.
- Added `academic_class_incharge_assignment_test.go` to verify the handler-facing compile-time contract, delegation of all identifiers and both dates, and nil-service denial.
- The existing legacy `CreateClassInchargeAssignment` service/repository method remains for compatibility; its trigger-default dependency is still a separate V89 migration task and has not been silently reinterpreted.
- This is a focused code/test fix only. It does not implement school timezone resolution, change the V89 trigger, or alter any stored DATE semantics.

### Follow-up batch audit — assignment repository's remaining active IST consumers

Re-read the live `academic_assignment_repository.go` implementation after the Class In-charge service bridge fix. The following are distinct live paths and must be migrated together once trusted school timezone context exists:

| Repository path | Current tenant-date dependency | Required migration shape |
|---|---|---|
| `RevokeTeacherSubjectAssignment` | SQL predicate compares `effective_to` with `(NOW() AT TIME ZONE 'Asia/Kolkata')::date` | Resolve one trusted school-local DATE before transaction; bind it as a DATE parameter in the scoped UPDATE. Preserve `revoked_at=NOW()`, audit atomicity and V60/V93 trigger behavior. |
| `EndTeacherSubjectAssignmentWithResolutions` | Loads IST today only when linked timetable entries exist; requires inclusive `effective_to` to equal today for timetable resolution | Pass the same trusted school-local DATE into the transaction; preserve conditional timetable authorization and all row locks/resolution checks. |
| Replacement teacher eligibility during assignment end | SQL requires replacement `effective_from <=` IST today | Bind the same school-local DATE used by the operation; do not introduce a second date lookup. |
| `RevokeClassInchargeAssignment` | SQL predicate compares `effective_to` with IST today | Bind trusted school-local DATE; preserve scoped update and same-transaction audit. |
| `PreviewTeacherSubjectAssignmentDependencies` | Correlated substitution count compares `cover_date` with IST today | Resolve one school-local DATE and bind it in the single query; do not add per-row lookups. |
| `ResolveTimetable` | Opens transaction and queries IST today, then uses that date for assignment eligibility | Supply one tenant-local DATE from authorized context; keep it consistent across all assignment resolution predicates. |

Important distinctions confirmed in the current code:

- `CreateTeacherSubjectAssignmentWithDates` and `CreateClassInchargeAssignmentWithDates` already accept explicit DATE values and pass them to INSERT. Their legacy siblings omit the start date and rely on V87/V89 trigger defaults.
- The public teacher-assignment handler uses the date-aware service method. The public Class In-charge handler now reaches its date-aware service bridge (added in this batch).
- The date-aware INSERT methods should remain the canonical application write path. Legacy methods must not silently acquire a guessed timezone; audit their callers and either migrate them to explicit dates or retire them before removing trigger defaults.
- `EndTeacherSubjectAssignment` / `EndClassInchargeAssignment` persist caller-supplied inclusive DATE values; their date arithmetic is not itself a timezone conversion.
- `ReplaceClassInchargeAssignment` closes the prior row using `effectiveFrom - 1 day`, a pure DATE operation.
- `CreateTeacherSubjectAssignmentWithDates` currently accepts a zero `effectiveFrom` when `effectiveTo` is nil, allowing SQL NULL to reach the V87 default. The public handler requires an explicit date, but internal callers and tests still need a caller audit before this permissive edge can be tightened.

No further production code or migration was changed in this audit batch. It would be unsafe to replace these SQL expressions with browser-local dates or a hard-coded IST value: the authenticated school timezone is not yet available in the service/repository call context. Implementing a shared tenant-date resolver and passing one immutable school-local DATE through each operation is the prerequisite.

### Implementation batch — V95 nullable timezone + onboarding dual validation

Implemented on this branch after the assignment-consumer audit:

- `backend/migrations/000095_add_nullable_school_timezone.up.sql` adds nullable `schools.timezone`; down migration removes only that column and its local CHECK. No existing school receives an inferred timezone.
- `backend/internal/schooltime/timezone.go` validates the exact identifier using bundled Go tzdata. It rejects blank/surrounding whitespace, Local, UTC, common abbreviations and fixed numeric offsets; it intentionally preserves aliases as entered.
- `SchoolOnboardingService` requires timezone and validates it in Go, then asks the repository to validate the exact same value against PostgreSQL `pg_timezone_names`. This happens before password hashing and before the onboarding transaction. A database lookup outage is preserved as an operational error.
- `SchoolOnboardingRepository` inserts timezone with the school row and includes it in the existing school-creation audit event in the same transaction. The school directory projects nullable timezone and derives `timezone_configured`.
- Platform Admin onboarding API and form now carry the required timezone and return the persisted value. No automatic India/IST default was added.
- Tests were added/updated for Go identifier policy and onboarding validation paths.

The onboarding change is configuration foundation only. Existing-school update and authenticated staff timezone context are documented in the implementation sections below. No legacy NULL timezone is resolved and no DATE/timestamp consumer or SQL trigger is changed. V87/V89 and all previously inventoried IST consumers remain active until the complete tenant-context migration is ready.

### Existing-school timezone metadata update — implemented

The next configuration batch adds the explicit update path without enabling tenant-local date behavior:

- `PATCH /platform/schools/:schoolID/metadata/timezone` uses `platform.schools.update` permission middleware. Repository authorization independently requires an active Platform Admin with the same permission.
- The service performs Go tzdata validation and one PostgreSQL `pg_timezone_names` lookup before opening the update transaction. Lookup outages remain operational errors.
- The repository authorizes inside the transaction, locks the school row with `FOR UPDATE`, then compares the current timezone. An identical value is an idempotent no-op and does not create an audit event.
- A configured timezone cannot be changed without explicit confirmation. Every actual change requires a trimmed 10–500 character reason.
- School timezone update and `platform.school.timezone.updated` audit event (old/new identifiers and reason) commit atomically. Failure to write audit rolls back the metadata change.
- Platform Admin now has a permission-gated School timezones tab showing each school's configured/unresolved status and current IANA identifier. Existing timezone changes require a confirmation dialog.
- A PostgreSQL integration test covers initial configuration, missing confirmation, successful change, audit metadata and denial for a staff principal.

No existing school is backfilled or inferred. This batch does not add trusted tenant context, migrate Go/SQL/frontend date consumers, change historical DATE values or UTC instants, or enable enforcement for unresolved schools.

### Trusted authenticated staff timezone context — implemented

- `AuthPrincipal` carries the nullable school timezone loaded by `PrincipalAuthorizationRepository.LoadPrincipalForAuthentication`. The existing query joins the school row and returns `schools.timezone` in the same database round trip used for live principal validation.
- `AuthMiddleware` attaches `auth_school_timezone` and `auth_school_timezone_configured` only for school-scoped staff principals. It never accepts a client-provided timezone or school ID as the source of this context.
- A NULL/empty timezone is represented as an empty value plus `configured=false`. It does not block login or authenticated requests; tenant-local date operations must remain fail-closed until the school is configured and the consumer migration is complete.
- The restricted temporary-password staff path also receives the same trusted school timezone context for identity inspection. Platform Admin and Parent principals do not inherit a school timezone.
- `GET /auth/me` returns `school_timezone` and `school_timezone_configured` for staff. The frontend `AuthUser` contract now includes both fields.
- Middleware tests cover configured/unresolved staff timezone context and prove Platform Admin requests do not receive it. A PostgreSQL integration test verifies the principal query loads a configured value and continues authenticating when the school timezone is NULL.

The authenticated frontend workspace wraps its content in `SchoolTimezoneProvider` and exposes `useSchoolTimezone()` with school ID, exact timezone and configured state. `AuthUser` carries the two timezone response fields. The provider deliberately returns `timeZone: null` when unresolved and never falls back to the browser or fixed IST. No date component consumes this provider yet.

This is a context transport step only. It does not yet activate school-local date calculations, frontend formatting, SQL trigger behavior, scheduler behavior, or Parent multi-school selection. Existing IST consumers remain unchanged.
