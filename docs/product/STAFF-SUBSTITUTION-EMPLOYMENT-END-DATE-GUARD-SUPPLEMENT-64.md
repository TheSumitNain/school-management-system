# Staff Substitution — V106 Both-Teacher Employment End-Date Guard Supplement 64

> **Historical implementation / validation note.** The status statements in this supplement describe the evidence available when this batch was recorded; they are not the live CI or release-gate dashboard. The current source SHA, latest backend result and remaining release gates are maintained in [STAFF-SUBSTITUTION-CURRENT-STATUS.md](STAFF-SUBSTITUTION-CURRENT-STATUS.md). Do not interpret an old “pending CI” statement below as the present result.

## Purpose

Prove that a substitution cannot extend beyond the inclusive final working date of either the original teacher or the substitute teacher.

## Guard contract

V106 runs before INSERT or relevant identity/date UPDATE on `staff_substitutions`. It locks both teacher profile rows for share and rejects a cover date later than either non-null `staff_profiles.employment_end_date`.

- The original teacher must remain employed through the cover date.
- The substitute teacher must remain employed through the cover date.
- The final working date itself is inclusive; the rejection condition is strictly `cover_date > employment_end_date`.

The trigger rejects the invalid row with SQLSTATE `23514`, which the repository maps to `ErrInvalidStaffSubstitution`.

## Integration proof

The restricted-runtime integration fixture has an approved full-day leave for the original teacher on **2027-01-04**. Before seeding the uncovered-period resolver fixture, the test performs two independent negative Create attempts through the real `school_runtime` repository connection:

1. Set only the original teacher's employment end date to **2027-01-03** and attempt a **2027-01-04** substitution.
2. Restore the original teacher profile, set only the substitute teacher's employment end date to **2027-01-03**, and repeat the same Create attempt.

For each attempt the test expects:

- `ErrInvalidStaffSubstitution` and a nil returned row;
- zero substitution rows for the timetable/date;
- zero assignment audit events for that date;
- restoration of the disposable profile's employment end date before continuing.

The approved leave link remains valid, isolating V106 from V107's leave-effective-date guard.

## Security and scope

- The application Create attempts run through the separate restricted `school_runtime` pool.
- Only the disposable test profiles are changed through the privileged setup pool; each value is restored immediately.
- V108 SECURITY DEFINER trigger boundary remains responsible for the protected staff-profile row locks. Runtime receives no staff-profile UPDATE privilege.
- No production grants, migrations, or persistent database state are changed.

## Validation status

- Test and documentation committed on `feature/academic-assignment-lifecycle`.
- At this supplement's checkpoint, backend PostgreSQL integration and `go vet` validation were pending CI. Consult the current-status ledger for later full-suite evidence.
