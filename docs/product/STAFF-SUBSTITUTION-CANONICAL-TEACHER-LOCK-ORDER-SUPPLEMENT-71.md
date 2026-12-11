# Staff Substitution — Canonical Teacher Lock Order Supplement 71

## Deadlock risk

V60 previously acquired staff-profile row locks in role order:
1. Original teacher.
2. Substitute teacher.

Two concurrent Create operations with reversed teacher roles could therefore acquire the same two profile rows in opposite orders. If their timetable entries and substitute-slot advisory locks differ, neither request is guaranteed to serialize before the profile locks. PostgreSQL would detect a deadlock and abort one transaction.

This was a database concurrency correctness issue, not an eligibility-rule issue.

## V111 correction

Migration `000111_canonicalize_staff_substitution_profile_lock_order` replaces the V60 trigger function body with one additional pre-lock:

- Select both staff profiles in the same school.
- Order rows by `principal_id`.
- Acquire compatible `FOR SHARE` locks in that canonical order. This preserves V92's compatibility with foreign-key `KEY SHARE` locks on users while preventing profile UPDATE races.
- Continue the existing original-teacher and substitute-teacher eligibility checks unchanged.

The existing timetable-entry lock remains first. Existing role-specific checks remain in place and re-acquire locks already held by the transaction. No API runtime grants are added: V60 is already executed through its migration-owner SECURITY DEFINER boundary established by V108.

## Assertions and rollback

- Migration asserts it runs as `school_owner`.
- Migration reasserts owner, SECURITY DEFINER and fixed `search_path=pg_catalog,public`.
- Migration verifies the deployed function contains the canonical `FOR SHARE` lock-order clause and that the V60 trigger is enabled.
- Restricted-runtime integration test reads `pg_get_functiondef` and asserts the canonical lock occurs before both role-specific eligibility locks.
- Down migration restores the original V60 function body while preserving V108's SECURITY DEFINER owner and fixed search path.

## Validation

The earlier CI run exposed two test-only issues in the V110 batch: nullable joining-date fixture restoration and case-sensitive message assertion. Both are corrected in the subsequent test commits. The latest cumulative backend run is tracked separately; do not treat the V111 migration as validated until PostgreSQL integration and `go vet` pass.
