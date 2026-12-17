# School Timezone Consumer Inventory

**Status:** Source inventory in progress; no implementation changes.  
**Branch:** feature/academic-assignment-lifecycle  
**Baseline:** 6952edb46827124176600e13a5e61066c1f9219f  
**Date:** 2026-12-08

This inventory records active source consumers found during read-only inspection. It distinguishes school-local "today" comparisons from stored DATE values and lock mechanics. It is not a migration authorization.

## Go consumers

### Shared helper
- `backend/internal/schooltime/date.go`: global `Asia/Kolkata` location; `DateAt`, `Today`, `TodayDate` all use the singleton.
- The package embeds `time/tzdata`; fallback is a fixed UTC+05:30 zone. That fallback is India-specific and cannot represent other tenant zones or DST.
- Required change: explicit timezone/location argument and injected clock; no hidden DB lookup inside helpers.

### Student attendance and teaching access
- `backend/internal/repository/attendance_repository.go`
  - `validateAttendanceAcademicYearDate` compares requested attendance DATE with `schooltime.TodayDate()`.
  - Mark/update classify past attendance against `schooltime.TodayDate()`.
  - Teacher class-incharge eligibility SQL uses `CURRENT_TIMESTAMP AT TIME ZONE 'Asia/Kolkata'` for effective_from/effective_to in two queries.
- These are separate concerns: attendance date policy and "is this teacher's assignment effective today?" both need school-local date input.

### Staff attendance
- `backend/internal/repository/staff_attendance_repository.go`
  - `schooltime.TodayDate()` is used in future-date validation and same-day vs past-day permission classification across single and bulk write paths.
  - The list methods accept a caller-supplied DATE and enforce joining/employment-end eligibility; those are stored DATE comparisons and should remain DATE comparisons, not be shifted as instants.
- Preserve existing joining-date inclusive and employment-end inclusive policy. Only the definition of current school-local day changes.

### Staff leave
- `backend/internal/repository/staff_leave_repository.go`
  - `schooltime.TodayDate()` is used to reject backdated leave applications and in leave decision validation.
  - Leave start/end are DATE values. Do not rewrite them when timezone changes.

### Staff substitutions
- `backend/internal/repository/staff_substitution_repository.go`
  - SQL checks compare `cover_date` with `CURRENT_TIMESTAMP AT TIME ZONE 'Asia/Kolkata'` when determining future/current substitution lifecycle.
  - The repository uses stored cover DATE and timetable/period snapshots; these must remain unchanged.

### Remaining Go audit
- A complete repository-wide import/call-site scan is still required. In particular, inspect handlers/services and non-repository packages for `schooltime`, direct IST SQL, `CURRENT_DATE`, and `time.Now()` used to classify a school DATE. Do not treat this inventory as exhaustive.

## SQL migrations and active lifecycle rules

### Student attendance and student dates
- V20 originally compared attendance DATE to session `CURRENT_DATE`; V49 replaces the trigger with an explicit Asia/Kolkata calendar date. V20's old expression is superseded, not an additional active rule.
- V49 `validate_v20_attendance_record()`: future attendance guard uses `(CURRENT_TIMESTAMP AT TIME ZONE 'Asia/Kolkata')::date`.
- V49 adds student DOB and physical measurement future-date CHECK constraints using Asia/Kolkata.
- Important design issue: PostgreSQL CHECK constraints cannot safely perform a cross-table lookup for the owning school's timezone. Determine whether those entities are school-scoped and whether the rules should become trigger/write-path checks before proposing DDL.

### Staff attendance
- V58 staff attendance validation declares `v_school_today := (NOW() AT TIME ZONE 'Asia/Kolkata')::date`.
- This trigger is independent of the Go `schooltime.TodayDate()` checks. Both paths must use the same tenant timezone after rollout.

### Staff substitution and assignment lifecycle
- V60 defines the core substitution validation and lifecycle guards. Its source contains a mix of school-local IST comparisons and one legacy session `CURRENT_DATE` comparison; later migrations replace selected functions, so the active function definitions must be traced in migration order before altering them.
- V61 adds slot-write serialization. It is a lock protocol, not a timezone conversion; preserve key shape and ordering.
- V63 uses an IST `v_today_ist` to prevent timetable edits that would affect active substitutions on/after the current school calendar day.
- V67 replaces the substitution login-disable guard's session `CURRENT_DATE` with the Asia/Kolkata date.
- V70 guards staff account/profile disablement when active substitutions cover today or later, using Asia/Kolkata.
- V71 prevents approval of leave overlapping active future substitution coverage using Asia/Kolkata; it also validates cover DATE against approved leave DATE ranges.
- V72 expands leave ranges to calendar days and acquires deterministic weekday/period slot advisory locks, then checks active future substitution overlap. Its slot-key format and lock ordering must not change as a side effect of timezone work.
- V92 changes substitution eligibility row-lock mode/order to avoid FK lock inversion. It is primarily concurrency behavior; preserve its FOR SHARE and assignment/entry/advisory-lock sequence.
- V93 blocks assignment end/revocation when future active substitution dependencies remain. It computes `v_today` in Asia/Kolkata.
- V94 narrows V72's slot lock set to academic years overlapping the leave range while preserving the same slot key and ordering. Preserve this contention/concurrency correction.

## Migration design consequences

1. There are two classes of DATE logic:
   - **Stored DATE comparisons:** joining/effective dates, leave ranges, academic-year boundaries, cover dates. Keep these as DATE and do not convert them to timestamps.
   - **Current-day boundary:** deciding whether a stored DATE is past/current/future. This must use the owning school's configured timezone.
2. Resolve timezone from the same school context/row; never rely on DB session timezone.
3. A timezone change changes future interpretation of "today" only. It must not mutate stored attendance, leave, cover, assignment, academic-year or publication DATE values.
4. Keep UTC instants for created/updated/audit timestamps.
5. Migrate Go and SQL consumers in a coordinated, gated rollout. Mixed IST and tenant-local writers would disagree around midnight.
6. Concurrency changes are out of scope for timezone refactoring. Preserve existing advisory key formats, lock ordering, row-lock modes and transaction boundaries unless a separate reviewed design explicitly changes them.

## Required completion before implementation

- Complete the Go call-site scan across all backend packages and classify every use.
- Inspect the final installed definitions of V60/V63/V67/V70/V71/V72/V92/V93/V94 in migration order, including down migrations and any later replacement.
- Inventory SQL functions/triggers/constraints using `CURRENT_DATE`, `NOW() AT TIME ZONE`, `CURRENT_TIMESTAMP AT TIME ZONE`, and bare `CURRENT_DATE`.
- Determine whether student DOB/physical measurement are tenant-scoped and how their school timezone can be validated without a cross-table CHECK.
- Define one timezone provider/contract for handlers, repositories and triggers, with no N+1 lookups.
- Add multi-timezone boundary and existing concurrency regression tests before enabling tenant-local semantics.

**Current status:** This is a partial but source-backed inventory. No migrations, APIs, frontend or production Go code were changed.
