# School Timezone Consumer Inventory — Supplement 3

**Status:** Migration-order and database ownership findings; implementation remains blocked pending the remaining consumer scan and shared contract.  
**Branch:** feature/academic-assignment-lifecycle  
**Date:** 2026-12-08

## Confirmed tenant ownership for student date constraints

### `student_basic_details` (V37)
- Columns include `school_id NOT NULL` and `student_id`.
- Composite FK `(student_id, school_id) -> students(id, school_id)`.
- One row per student; DOB is a DATE.
- V37 initially defines DOB CHECK against bare `CURRENT_DATE`.
- V49 replaces it with `CURRENT_TIMESTAMP AT TIME ZONE 'Asia/Kolkata'`.
- Therefore DOB is school-owned and the current V49 constraint is still globally IST, not tenant-local.

### `student_physical_details` (V36)
- Columns include `school_id NOT NULL` and `student_id`.
- Composite FK `(student_id, school_id) -> students(id, school_id)`.
- Append-only dated measurement history; `measured_on` is DATE.
- V49 adds a future-date CHECK using global IST.
- This is also school-owned and needs tenant-local enforcement if the school timezone is configurable.

**Design implication:** Replace the two global-date CHECK rules with row-aware database enforcement (e.g. BEFORE INSERT/UPDATE trigger resolving `NEW.school_id` to the configured timezone), while preserving DOB nullability and physical history append-only rules. Validate transaction/trigger ordering and ensure missing/unresolved timezone policy is explicit. Do not add a cross-table lookup inside a CHECK constraint.

## Migration-order findings: original definitions vs final installed definitions

The relevant migration history is not a flat set of independent functions. Later migrations replace earlier trigger functions:

| Object / behavior | Initial definition | Later replacement / correction | Current inventory interpretation |
|---|---|---|---|
| Student attendance future-date trigger | V20 uses bare `CURRENT_DATE` | V49 replaces with explicit IST | Current final trigger is still globally IST; V49 down restores session date |
| DOB future-date CHECK | V37 uses bare `CURRENT_DATE` | V49 replaces with explicit IST | Current CHECK is globally IST; V49 down restores session date |
| Physical measurement future-date CHECK | V36 has no future-date check | V49 adds explicit IST CHECK | Current CHECK is globally IST; V49 down drops it |
| Staff attendance future-date trigger | V58 introduces explicit IST | No later replacement identified in this pass | Current trigger is globally IST |
| Substitution assignment/staff/principal guards | V60 introduces several lifecycle functions; one login guard initially uses bare `CURRENT_DATE` | V67 corrects login guard to explicit IST; V70 replaces principal/staff guards with explicit IST | V60's initial login implementation is superseded; do not edit only the old definition |
| Timetable substitution guard | V60 introduces history guard | V63 replaces it and derives `v_today_ist` | Current guard uses global IST |
| Leave-vs-substitution guard | V71 introduces guard | V72 replaces it to add deterministic slot locks; V94 replaces it again to scope locks to overlapping academic years | Current definition is V94; timezone change must preserve V94 lock scope and order |
| Substitution eligibility validation | V60 introduces validation | V92 replaces it to fix eligibility row-lock order | Current definition is V92; preserve `FOR SHARE`/FK-compatible lock semantics |
| Assignment future-substitution guard | — | V93 introduces explicit IST date | Current guard is global IST |

V61 is a slot-write serialization migration; no current-date expression was found in its migration body during this pass. It still belongs to the concurrency-sensitive migration chain and its lock protocol must remain untouched.

## Additional date semantics found

### Attendance permission classification
File: `backend/internal/repository/attendance_repository.go`

- Current code compares the requested day against `schooltime.TodayDate()` for past-vs-current permission classification. This Go path is consistent with the existing IST helper, but must receive the resolved school timezone after multi-tenant rollout.
- Other attendance eligibility predicates in the same repository use SQL `CURRENT_TIMESTAMP AT TIME ZONE 'Asia/Kolkata'` for teacher assignment effective dates. Those must become school-local too.
- Earlier V20 trigger's bare `CURRENT_DATE` is superseded by V49 in the forward migration chain; do not mistakenly treat V20 as the current installed function.

### Student enrollment default
File: `backend/migrations/000017_add_academic_foundation.up.sql`

- `student_enrollments.enrolled_at` has `DEFAULT CURRENT_DATE`.
- This default is session-timezone-dependent if an insert omits the value.
- Inspect every insert path and establish whether `enrolled_at` is always explicitly supplied. If not, the write path must supply the school's resolved local DATE (preferred) or a row-aware trigger must define the default behavior. A column default cannot look up the row's school ID.
- `student_profile_repository.go` archive currently uses bare `CURRENT_DATE` to choose `ended_at`; it is another school-local lifecycle decision.

## Rollback warning

V49 down migration deliberately restores session-date behavior for student attendance and DOB and removes the physical measurement date guard. The forward tenant-timezone implementation must be delivered as a new additive migration, not by rewriting historical migrations. Review rollback behavior before deployment; rolling back the new timezone feature must not silently reintroduce weaker or mismatched validation.

## Revised safety requirements

1. Treat V49 as the currently active student attendance/DOB/measurement date policy, not V20/V37/V36 initial definitions.
2. Resolve timezone from the owning `school_id` for student DOB, physical measurements, student attendance, staff attendance, assignments, timetable and substitution triggers.
3. Keep the current lock semantics in V61/V72/V92/V94 unchanged; only replace the current-date source.
4. Explicitly supply school-local `enrolled_at` when omitted by callers; audit all admission insert paths.
5. Explicitly supply school-local `ended_at` when archiving an active enrollment.
6. Add boundary tests with two schools whose local dates differ at the same UTC instant; include authorization visibility, attendance permissions, assignment effective dates, leave/substitution overlap, DOB and physical measurement writes.
7. Keep the legacy/unresolved-school behavior blocked from activation until a timezone is assigned and audited. Never silently treat unresolved tenants as Asia/Kolkata.

**No production code or migration changed in this supplement.**
