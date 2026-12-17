> **Current evidence boundary (12 Dec 2026):** The historical deadlock and correction narrative below remains relevant to why V92 `FOR SHARE` lock modes must be preserved. The corrected cumulative backend suite passed in run [48936494113](https://github.com/TheSumitNain/school-management-system/actions/runs/48936494113) on docs checkpoint `0507a535`, with source unchanged at `528df224`; consult the current-status ledger for present gates. V111/V112 school-timezone guards do not authorize reverting V92 profile locks to `FOR UPDATE` or adding redundant pre-locks.

# Staff Substitution — V92 Eligibility Lock Concurrency Review Supplement 71

## Existing lock protocol verified

The active database function is not the original V60 function body. Migration V92 replaced the profile/user eligibility locks with `FOR SHARE` to avoid an assignment-end foreign-key lock inversion:

- Original teacher profile: `FOR SHARE`.
- Substitute teacher profile and user: `FOR SHARE OF sp,u`.
- Matching teacher-subject assignment: `FOR UPDATE`.
- Timetable entry: `FOR UPDATE`.
- Substitute slot serialization: V61 transaction-scoped advisory lock.

PostgreSQL SHARE locks are mutually compatible across concurrent Create requests and compatible with foreign-key KEY SHARE locks. They conflict with profile/status UPDATE locks, preserving serialization against V109 employment-date edits and lifecycle changes.

## Decision: no additional lock-order migration

A proposed V111 migration was explored after reading the original V60 migration body. That was the wrong baseline: V92 had already replaced the relevant profile locks. Reintroducing V60's original `FOR UPDATE` profile locks caused the existing assignment-end concurrency integration test to deadlock, proving why V92's lock mode must be preserved.

The proposed V111 migration and its redundant pre-lock were removed. No production schema change is required for this concurrency concern. Keep V92's lock modes intact; do not replace them with `FOR UPDATE` or add redundant row-lock queries.

## Employment-date race

V109's BEFORE UPDATE trigger runs after PostgreSQL has acquired the profile row's UPDATE lock. Create's V60/V92 eligibility path takes a conflicting SHARE lock:
- Create-first: profile update waits, then V109 sees the committed active substitution and rejects an incompatible date change.
- Profile-update-first: Create waits, then V106/V110 evaluate the committed employment dates and reject an out-of-range cover.

This preserves the employment-period invariant without a second profile-lock query.

## Validation notes

The CI run using the original V60 `FOR UPDATE` body failed the existing assignment-end/substitution concurrency test with SQLSTATE `40P01`. The function was restored to the V92 `FOR SHARE` implementation; the V109 repository integration fixture was also corrected to pass authenticated school calendar context. Validate the corrected cumulative branch with PostgreSQL integration and `go vet` before considering this review closed.
