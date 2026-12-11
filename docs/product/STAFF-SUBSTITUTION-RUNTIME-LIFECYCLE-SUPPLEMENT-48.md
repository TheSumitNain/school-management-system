# Restricted Runtime Substitution Lifecycle Dependencies (Supplement 48)

**Date:** 2026-12-11  
**Batch:** 63  
**Status:** Test extended; backend CI pending.

## Lifecycle repository SQL

Reviewed `CancelStaffSubstitution` and `ReplaceStaffSubstitution` in
`backend/internal/repository/staff_substitution_repository.go`.

Both methods:
- Start a transaction and call `staffSubstitutionAuthorize` for
  `staff.substitutions.manage`.
- Resolve the authenticated school calendar and call
  `lockAndVerifySchoolTimezone`.
- Lock the target `staff_substitutions` row with `SELECT ... FOR UPDATE`.
- Change only the active row's status and cancellation metadata.
- Append audit event(s) in the same transaction.

Replace then inserts a new substitution by selecting the original's
immutable timetable/date/original-teacher/leave context and substituting only
the replacement teacher and reason. Existing database triggers revalidate
the new assignment and protect substitution history.

## Narrow runtime write grant

The disposable test fixture now grants column-level UPDATE only for:

- `status`
- `cancelled_by_principal_id`
- `cancelled_at`
- `updated_at`

The runtime role receives no table-level UPDATE on `staff_substitutions`,
and no UPDATE on timetable entries, staff profiles, users, teacher-subject
assignments, auth principals, leave requests, uncovered-period declarations,
or audit events. Immutable identity/scope/reason columns remain non-updatable.
Existing INSERT is limited to `staff_substitutions` and `audit_events`.

The V60 history trigger enforces active-to-cancelled as the only permitted
update and rejects DELETE or changes to the immutable substitution identity
and snapshot fields. The application authorization check remains in each
repository method.

## Integration coverage

The restricted-runtime positive lifecycle test now uses the same separate
`school_runtime` connection to:
1. Create a valid substitution and verify its assignment audit event.
2. Replace it with a third eligible teacher; verify the original is cancelled
   and the replacement is active.
3. Cancel the replacement and verify its final status.
4. Verify the expected four lifecycle audit events.
5. Assert only the four cancellation columns have UPDATE privilege and all
   protected tables remain without table-level UPDATE.

The privileged setup pool remains fixture-only and performs independent
state/audit assertions. No production grants or production database changes
are made.

## Not yet proven

CI must validate the column-level UPDATE/row-lock interaction, trigger
history protection, replacement and cancellation paths, and full backend
regression suite. Additional negative tests for direct unauthorized
cancellation, cross-tenant IDs, duplicate submits, audit immutability, and
rollback remain required before claiming the runtime lifecycle is complete.
