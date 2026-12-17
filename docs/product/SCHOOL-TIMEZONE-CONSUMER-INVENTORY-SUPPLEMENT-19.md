# School Timezone Consumer Inventory — Supplement 19

**Date:** 2026-12-09  
**Scope:** Recheck the staff leave-approval / substitution slot-lock protocol before changing the remaining V94 fixed-IST predicate.

## Verified lock sequence

### Staff substitution creation

The repository path in `staff_substitution_repository.go` first acquires and verifies the school timezone row lock. The INSERT then invokes the V60 substitution validation trigger. The trigger locks the timetable entry, checks staff eligibility using the V92 `FOR SHARE` profile/user locks, locks the matching teacher assignment `FOR UPDATE`, and finally acquires the established per-school / substitute / weekday / period advisory slot lock.

### Staff leave approval

`StaffLeaveRepository.Decide` acquires the school timezone row lock, then the per-staff leave-timeline advisory lock, reads the pending request, locks that request `FOR UPDATE`, and updates its status. V94's BEFORE UPDATE trigger then acquires the affected substitution slot advisory locks in deterministic `(weekday, period_id)` order. After the update/trigger completes, the repository locks the staff profile through `lockActiveStaffProfiles`, which uses `FOR SHARE`, before projecting attendance rows.

## Lock compatibility finding

- V92 deliberately uses `FOR SHARE` for staff profile and user eligibility rows. The leave-approval projection helper also uses `FOR SHARE` for staff profiles. Those row locks are mutually compatible; the apparent slot-lock/profile-lock order difference alone does not establish a deadlock.
- V94 retains the V72 advisory key format and deterministic slot ordering. Substitution creation takes the matching single slot lock after its timetable/profile/assignment validation.
- The leave request row lock is acquired before V94's slot locks. The substitution-creation trigger does not lock the leave request row when it validates an optional approved-leave reference, so the inspected paths do not establish a reverse request-row dependency.
- The application paths acquire the school timezone row lock before their domain/advisory locks. This is required for serializing tenant timezone changes with these operations.

## Remaining blocker

V94 still calculates its current/future substitution boundary with `CURRENT_TIMESTAMP AT TIME ZONE 'Asia/Kolkata'`. Replacing that expression in isolation is not approved: the V94 trigger runs after the target leave-request row has entered its UPDATE lock path, and arbitrary direct SQL writers are not yet constrained by a verified least-privilege / controlled-write boundary. The existing repository ordering is not proof for every direct-SQL transaction or multi-statement writer.

The six active fixed-IST lifecycle trigger residuals remain:
- V60/V63 timetable substitution history;
- V60/V67/V70 substitution assignment, login, principal and staff lifecycle guards (with later function replacements);
- V94 leave approval against active substitution coverage.

Do not add a trigger-only school-row or advisory lock. Continue to require deployment evidence for separate migration/runtime roles and a controlled direct-DML boundary, or a deployment-owner-approved bounded direct-SQL contract, before changing these trigger lock protocols.

## Outcome

No code or trigger behavior changed in this audit. The inspected application lock paths preserve the existing slot-key protocol and use compatible shared staff-profile locks. The remaining fixed-IST predicate and direct-SQL boundary remain explicit rollout blockers. Backend/Frontend CI for the current PR head is still running; this audit does not claim local tests.
