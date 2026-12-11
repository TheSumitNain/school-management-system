# Uncovered-Period Decision Immutability (Supplement 54)

**Date:** 2026-12-11  
**Batch:** 70  
**Status:** Follow-up declaration-scope correction committed; backend CI validation pending.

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
- A fresh backend CI run for the corrective commit must complete PostgreSQL integration tests and `go vet` before this supplement is marked validated.
