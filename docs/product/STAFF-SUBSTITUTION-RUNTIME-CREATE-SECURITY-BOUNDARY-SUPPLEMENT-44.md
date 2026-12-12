# Restricted Runtime Create — SECURITY DEFINER Boundary Review (Supplement 44)

> **Historical analysis boundary (12 Dec 2026):** The proposed “next batch” steps and pending items below record the state when this source/trigger analysis was written. They must not be treated as today's implementation queue: subsequent restricted-runtime operation tests and the consolidated disposable-fixture matrix are documented in [Supplement 99](STAFF-SUBSTITUTION-OPERATION-GRANT-MATRIX-SUPPLEMENT-99.md), with current CI/release status in the [ledger](STAFF-SUBSTITUTION-CURRENT-STATUS.md). Backend CI run [48932310680](https://github.com/TheSumitNain/school-management-system/actions/runs/48932310680) passed on source head `528df2243cd37527968cf2b6a549af0f35ecda76`. This does not approve production provisioning or certify each historical recommendation independently.


**Date:** 2026-12-11  
**Batch:** 59  
**Status:** Design review only; no migration or privilege change.

## Verified repository behavior

`CreateStaffSubstitution`:

1. Begins a transaction and authorizes `staff.substitutions.manage` through the existing timetable/RBAC authorization path.
2. Requires a school calendar already attached to context via `schooltime.CalendarFromContext`; absence is an error. The repository does not infer a timezone.
3. Calls `lockAndVerifySchoolTimezone`, which reads `schools.timezone` and calls V103's `public.lock_school_timezone_row(bigint)` helper. V103 is SECURITY DEFINER, has `search_path=pg_catalog,public`, revokes PUBLIC EXECUTE, and conditionally grants EXECUTE to `school_runtime`.
4. Reads the selected `timetable_entries` row, inserts `staff_substitutions`, inserts an assignment event into `audit_events`, reads the created snapshot, and commits.

## Trigger-side security surface

| Function | Trigger event | Sensitive operation | Candidate owner-executed behavior |
|---|---|---|---|
| `validate_v60_staff_substitution()` | substitution INSERT and selected UPDATE | SELECT + row locks on timetable, staff, users, teacher assignments; snapshot reads | trusted validation/locking under migration-owner privileges |
| `guard_v106_staff_substitution_employment_end_date()` | substitution INSERT and selected UPDATE | SELECT FOR SHARE on staff profiles | trusted employment-date serialization |
| `guard_v107_staff_substitution_effective_leave_end()` | substitution INSERT and selected UPDATE | SELECT FOR SHARE on approved leave row | trusted effective-leave serialization |
| `resolve_v105_staff_substitution_uncovered_period()` | substitution AFTER INSERT | UPDATE only a matching open declaration to resolved | constrained transition under migration-owner privileges |
| `audit_v105_staff_substitution_uncovered_period()` | uncovered-period INSERT/UPDATE | INSERT audit event | audit append under migration-owner privileges |

`guard_v105_staff_substitution_uncovered_period()` also protects direct uncovered-period INSERT/UPDATE/DELETE. Its immutability checks must remain effective if the nested resolver is changed to SECURITY DEFINER.

## Important security limitation

A trigger function made SECURITY DEFINER runs with the function owner's authority. This removes the need to grant `school_runtime` UPDATE merely to obtain row locks or to resolve an uncovered declaration, but it also means every caller capable of firing that trigger can cause owner-privileged code to execute. The trigger function must therefore be treated as a privileged API, not as a generic privilege workaround.

Existing function bodies use schema-qualified `public.*` relation references and `SET search_path=pg_catalog,public`. The migration must retain this property and must not add dynamic SQL, caller-controlled object names, or unqualified object resolution.

## Required migration controls before implementation

- Run migration through `school_migrator` with `SET ROLE school_owner`; assert each altered trigger function owner is `school_owner`.
- Convert only the specific trigger functions needed for the create path; do not alter unrelated trigger functions.
- Preserve each function body and all current validation/immutability checks; only change execution privilege attributes and explicit function configuration.
- Explicitly revoke PUBLIC EXECUTE on helper functions where applicable. Trigger invocation itself must remain attached only to the intended table/event; do not expose a callable general-purpose helper unnecessarily.
- Assert `prosecdef=true`, exact `proconfig` search path, exact owner, trigger enabled state, and expected trigger table/event in the migration ownership audit.
- Do not grant runtime UPDATE on `schools`, `timetable_entries`, `staff_profiles`, `users`, `teacher_subject_assignments`, `staff_leave_requests`, or `staff_substitution_uncovered_periods`.
- Runtime receives only the direct repository DML required for substitution INSERT and audit INSERT, plus the SELECT relations proven by the actual authorization/trigger/read path. Avoid schema-wide or all-table grants.

## Integration acceptance matrix

1. **Context gate:** runtime Create with no calendar in context returns `ErrSchoolTimezoneNotConfigured`; no substitution/audit row is written.
2. **Successful create:** attach `schooltime.NewCalendar("Asia/Kolkata")` via `schooltime.WithCalendar`; runtime identity remains `school_runtime`; create exactly one substitution and one `staff.substitution.assigned` audit row.
3. **Optional leave:** valid approved full-day leave reference succeeds; invalid, partially cancelled, wrong-teacher, wrong-school, or uncovered-date references fail.
4. **Uncovered resolution:** an existing open declaration for the exact timetable entry/date transitions once to resolved; exactly one resolution audit is appended.
5. **No declaration:** create does not add an unnecessary uncovered-period row or extra API/DB round trip.
6. **Atomicity:** force audit failure after substitution insert and verify transaction rollback removes the substitution and leaves any open declaration unchanged.
7. **Guard failures:** inactive staff, disabled login, missing teacher-subject assignment, recurring conflict, wrong weekday/academic year, employment end-date violation, and invalid leave must reject the create.
8. **Direct-DML denial:** runtime cannot UPDATE/DELETE `schools`, timetable, staff profiles, users, teacher assignments, leave requests, uncovered declarations, or audit events; cannot mutate protected trigger columns directly.
9. **Audit immutability:** runtime cannot UPDATE/DELETE/TRUNCATE `audit_events` even after audit INSERT is granted.
10. **Tenant boundary:** a principal from one school cannot create/read substitutions in another school, and trigger predicates remain school-scoped.

## Next batch sequence

1. Add a reusable runtime fixture builder for one active School Admin, two eligible teachers, one matching subject assignment/timetable entry, and a deterministic Monday cover date.
2. Attach the authenticated school calendar to the runtime Create context; add the no-calendar negative test first.
3. Add migration V108 for the narrowly scoped trigger-function execution changes only after the negative-DML matrix is encoded.
4. Add disposable grants for the direct INSERT/audit INSERT and SELECT surface, then run the actual Create repository call through the separate `school_runtime` pool.
5. Record the first real PostgreSQL privilege failure and adjust only the exact missing capability; never broaden grants speculatively.

## Validation and safety

Backend run `48720937003` passed the corrected non-empty SELECT-only runtime test and full Go/PostgreSQL suite plus `go vet ./...`. This is not create/write proof. No grants, migrations, or database objects changed in Batch 59. All future write experiments remain confined to `school_management_test`; production grants are out of scope.
