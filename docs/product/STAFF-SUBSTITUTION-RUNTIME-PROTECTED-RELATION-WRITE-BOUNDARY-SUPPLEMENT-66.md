# Staff Substitution — Restricted Runtime Protected-Relation Write Boundary Supplement 66

## Purpose

Extend the real `school_runtime` privilege proof to the relations whose rows V106 and V107 must lock while validating a substitution.

## Runtime boundary

The application runtime must not directly mutate the authoritative source records for employment, leave, recurring timetable, or teacher assignment eligibility. V108's trigger-only SECURITY DEFINER functions perform the required row locks and guarded checks without granting those UPDATE privileges to `school_runtime`.

## Integration proof

In the restricted-runtime lifecycle fixture, the test issues UPDATE statements with `WHERE false` against:

- `staff_profiles.employment_end_date`;
- `staff_leave_requests.status`;
- `timetable_entries.room`;
- `teacher_subject_assignments.revoked_at`.

Every statement must fail at PostgreSQL privilege checking, regardless of whether a row matches. These checks supplement the existing denials for protected substitution identity/reason, substitution DELETE, and audit UPDATE/DELETE/TRUNCATE.

The same fixture then exercises the permitted application workflow: V106 rejects Create after either teacher's end date, accepts the inclusive final date, V107 rejects a partially cancelled leave whose effective end no longer covers the date, and valid Create resolves the uncovered decision.

## Security and scope

- The privilege probes run as the actual `school_runtime` login.
- Fixture setup and assertions use the separate privileged setup connection.
- No broad UPDATE grant is introduced; no production grant or migration is modified.
- Trigger functions remain owned by `school_owner` with fixed `search_path`.

## Validation status

- Test and documentation committed on `feature/academic-assignment-lifecycle`.
- Backend PostgreSQL integration and `go vet` validation are pending CI.
