# Uncovered-Period Decision Immutability (Supplement 54)

> **Historical evidence note.** This supplement records a focused trigger/workflow test and the CI state available when it was written. The present backend CI result and overall release-gate state are maintained in [STAFF-SUBSTITUTION-CURRENT-STATUS.md](STAFF-SUBSTITUTION-CURRENT-STATUS.md). Historical pending, cancelled or passed workflow references below must not be treated as the current dashboard.

**Date:** 2026-12-11  
**Batch:** 70  
**Status:** Historical-fixture date-variable collision corrected; backend CI validation pending.

## Scope

Extend the restricted-runtime PostgreSQL fixture to prove the V105 uncovered-period record is historical evidence, not an editable note that can be rewritten after coverage is assigned.

## Guard behavior covered

After the restricted `school_runtime` Create path resolves the seeded open decision, the test now attempts three mutations through the privileged setup pool:

1. Rewrite the recorded reason.
2. Reopen the resolved decision and clear its resolution metadata.
3. Delete the resolved decision.

Each statement must reach the V105 trigger and fail with PostgreSQL SQLSTATE `23514`. The privileged pool is intentional: the test is validating trigger semantics, not merely the runtime role's missing UPDATE/DELETE grants.

## Postconditions

The test reads the row again and requires:

- `status='resolved'`;
- the original reason remains unchanged;
- exactly the original two audit events remain (marked + resolved).

This proves rejected mutations neither rewrite the historical decision nor emit extra lifecycle audit records.

## Security boundary

- Runtime assignment creation still runs through the separate `school_runtime` connection.
- The trigger-guard probes use the privileged fixture connection to exercise V105 itself.
- Runtime broad UPDATE privileges remain absent.
- No production database, migration, or persistent grant is changed.

## Validation status

- Test commit: `41d4284aab2105865b3360edd3e9640d8a3e8873`.
- Earlier CI run `48728811500` was cancelled during backend integration after migrations, runtime privilege audit, and protected-object ownership checks had passed. It did not validate this new commit.
- First CI attempt (`48729256197`) reached `go test` but failed to compile because two existing variables (`todayText`, `todayDate`) were redeclared with `:=` in the expanded fixture; `go vet` was skipped.
- Corrective commit: `18b2c3d319b982671f9fab5d6a5940031fc2ddf0` initially changed those statements to assignments (`=`), but CI then exposed that the variables had not been declared earlier in this function. Follow-up commit `3fd8cfa4744f59feb42ab3d5925628bef8c5edf5` correctly restores short declarations (`:=`), which declare the new date variables while reusing the existing `err`. No test semantics or database grants changed.
- Backend CI run `48729779474` completed migration provisioning, all migrations, the restricted runtime privilege audit, and protected-object ownership assertions successfully. Its `go test -count=1 -p 1 ./...` step failed at compile time because the historical-fixture block redeclared `todayText` and `todayDate` already declared by the partially-cancelled-leave fixture (Go errors: `no new variables on left side of :=` at lines 574 and 576). PostgreSQL integration assertions and `go vet` therefore did not execute.
- Corrective commit `cb48446818f5752036bee99932b0081dc804bf17` gives the historical block its own `historicalTodayText` and `historicalTodayDate` identifiers. This is a compile-scope-only correction; test semantics, trigger probes, and database grants are unchanged.
- At this supplement's checkpoint, a fresh backend CI run was still required before it could be marked validated. Consult the current-status ledger for later full-suite evidence.
